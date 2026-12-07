package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/nodes"
	intakev1 "github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Found is what one Ready Node found at v1's default place.
type Found struct {
	Node role.NodeID
	Name string
	// Account is the account SlipStream runs as there.
	Account string
	Paths   []string
}

// findWait bounds each Node's Find, so one slow Node doesn't hold the
// answer.
const findWait = 10 * time.Second

// Found asks every Ready Node for v1's database at its default place,
// while a v1 run may start. A Node that doesn't answer is left out.
func (in *Intake) Found(ctx context.Context, _ identity.Admin) ([]Found, error) {
	if err := in.cfg.Library.Read(ctx, in.mayStart); err != nil {
		return nil, err
	}
	all, err := in.cfg.Roster.List(ctx)
	if err != nil {
		return nil, err
	}
	var out []Found
	for _, n := range all {
		if !in.cfg.Roster.InStep(n.ID) {
			continue
		}
		fctx, cancel := context.WithTimeout(ctx, findWait)
		res, err := in.cfg.Nodes(n.ID).Find(fctx, &intakev1.FindRequest{})
		cancel()
		if err != nil {
			in.cfg.Log.Info("a Node didn't say whether SlipStream v1 is there", "node", n.Name, "error", err)
			continue
		}
		out = append(out, Found{Node: n.ID, Name: n.Name, Account: res.GetAccount(), Paths: res.GetPaths()})
	}
	return out, nil
}

// Create starts a run that reads the file at path on node, replacing a
// run before bringing-in. A v1 run needs first setup open and no Work.
func (in *Intake) Create(ctx context.Context, by identity.Admin, src Source, node role.NodeID, path string) (Run, error) {
	if !in.cfg.Roster.InStep(node) {
		return Run{}, ErrNodeAway
	}
	run := Run{ID: RunID{storage.NewUUID()}, Source: src, Node: node, Path: path, State: Reading}
	var created *identity.AccountID
	if a, ok := by.Account(); ok {
		run.CreatedBy = a.Profile().ID
		created = &run.CreatedBy
	}
	var replaced *Run
	err := in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		if err := in.mayStart(ctx, tx); err != nil {
			return err
		}
		open, ok, err := OpenIn(ctx, tx)
		if err != nil {
			return err
		}
		q := db.New(tx)
		if ok {
			if !open.State.discardable() {
				return ErrRunStarted
			}
			if err := q.DeleteRun(ctx, open.ID.UUID); err != nil {
				return err
			}
			replaced = &open
		}
		return q.InsertRun(ctx, db.InsertRunParams{ID: run.ID.UUID, Source: string(src), NodeID: node, Path: path, CreatedBy: created})
	})
	if err != nil {
		return Run{}, err
	}
	if replaced != nil {
		in.setProgress(replaced.ID, nil)
		in.cfg.Changed.Publish(ctx, Changed{Run: replaced.ID.UUID})
	}
	in.publish(ctx, run)
	in.poke()
	return run, nil
}

// mayStart refuses a v1 run once first setup is finished or a Work
// exists.
func (in *Intake) mayStart(ctx context.Context, r storage.Reader[file]) error {
	open, err := firstrun.OpenIn(ctx, r)
	if err != nil {
		return err
	}
	if !open {
		return ErrNotFirstSetup
	}
	held, err := works.AnyIn(ctx, r)
	if err != nil {
		return err
	}
	if held {
		return ErrLibraryNotEmpty
	}
	return nil
}

// Discard deletes a run before bringing-in, and with it its snapshot.
func (in *Intake) Discard(ctx context.Context, _ identity.Admin, id RunID) error {
	err := in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		run, err := getIn(ctx, tx, id)
		if err != nil {
			return err
		}
		if !run.State.discardable() {
			return ErrRunStarted
		}
		return db.New(tx).DeleteRun(ctx, id.UUID)
	})
	if err != nil {
		return err
	}
	in.setProgress(id, nil)
	in.cfg.Changed.Publish(ctx, Changed{Run: id.UUID})
	in.poke()
	return nil
}

// View is a run as the step shows it. Folders, Profiles and People are
// read from the snapshot, so only a run with one has them.
type View struct {
	Run      Run
	Progress *Progress
	Counts   []Count
	Folders  []FolderView
	Profiles []ProfileView
	People   []PersonView
	// Waiting is the Content Type whose source didn't answer the last
	// read while fetching, "" for none.
	Waiting works.TypeID
	// Kinds is how far bringing in got, per kind, once it started.
	Kinds []KindProgress
	// Roots is how matching goes on each root, once brought in.
	Roots []RootMatching
	// Unsent is how many people brought in could get a Reset link and
	// weren't sent one, and Sent how many were.
	Unsent, Sent int
}

type KindProgress struct {
	Kind        Kind
	Done, Total int
}

// RootMatching is a root's first comparison after a run: of the Works
// brought in to it, how many have files.
type RootMatching struct {
	Root roots.Root
	// Label is the root's words, such as "Movies library root on den".
	Label          string
	Works, Matched int
	Compared       bool
	// Waiting is the root's Node while it isn't Ready and the comparison
	// hasn't finished, "" otherwise.
	Waiting string
}

type Count struct {
	Kind    Kind
	Outcome Outcome
	N       int
}

type FolderView struct {
	Folder
	Works int
	To    *roots.ID
	// Found is how many of its Works' folders are under To.
	Found int
}

type ProfileView struct {
	Profile
	Works int
	To    *targets.ProfileID
}

type PersonView struct {
	Person
	Choice
}

// Current is the open run, or else the run brought in; false for none.
func (in *Intake) Current(ctx context.Context, _ identity.Admin) (View, bool, error) {
	return in.current(ctx)
}

func (in *Intake) current(ctx context.Context) (View, bool, error) {
	var (
		v    View
		rows []Row
	)
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		row, err := db.New(r).GetCurrentRun(ctx)
		if err != nil {
			return err
		}
		if v.Run, err = runOf(row); err != nil {
			return err
		}
		if v.Counts, err = countsIn(ctx, r, v.Run.ID); err != nil {
			return err
		}
		if rows, err = rowsIn(ctx, r, v.Run.ID); err != nil {
			return err
		}
		return in.progressIn(ctx, r, &v)
	})
	if errors.Is(err, storage.ErrNoRows) {
		return View{}, false, nil
	}
	if err != nil {
		return View{}, false, err
	}
	if p, ok := in.progressOf(v.Run.ID); ok {
		v.Progress = &p
	}
	v.Waiting = in.waitingOf(v.Run.ID)
	if v.Run.State != Ready && v.Run.State != BringingIn {
		return v, true, nil
	}
	s, err := readV1(ctx, in.snapshotPath(v.Run.ID), in.cfg.Parts)
	if err != nil {
		return View{}, false, err
	}
	v.Folders, v.Profiles, v.People = views(s, v.Run.Mappings, rows)
	return v, true, nil
}

// progressIn reads what a run that started bringing in has done: its
// counts per kind, and once brought in each root's matching and the
// people not sent a Reset link.
func (in *Intake) progressIn(ctx context.Context, r storage.Reader[file], v *View) error {
	if v.Run.State != BringingIn && v.Run.State != BroughtIn {
		return nil
	}
	q := db.New(r)
	counts, err := q.CountBrought(ctx, v.Run.ID.UUID)
	if err != nil {
		return err
	}
	var all Progress
	for _, c := range counts {
		v.Kinds = append(v.Kinds, KindProgress{Kind: Kind(c.Kind), Done: int(c.Done), Total: int(c.Total)})
		all.Done, all.Total = all.Done+int(c.Done), all.Total+int(c.Total)
	}
	if v.Run.State == BringingIn {
		v.Progress = &all
		return nil
	}
	if v.Roots, err = in.matchingIn(ctx, r); err != nil {
		return err
	}
	unsent, err := unsentIn(ctx, r, v.Run.ID)
	if err != nil {
		return err
	}
	v.Unsent = len(unsent)
	sent, err := q.CountSent(ctx, v.Run.ID.UUID)
	v.Sent = int(sent)
	return err
}

func (in *Intake) matchingIn(ctx context.Context, r storage.Reader[file]) ([]RootMatching, error) {
	q := db.New(r)
	carried, err := q.ListRoots(ctx)
	if err != nil {
		return nil, err
	}
	brought, err := q.ListBroughtWorks(ctx)
	if err != nil {
		return nil, err
	}
	ids := make([]works.WorkID, len(brought))
	for i, b := range brought {
		ids[i] = works.WorkID{UUID: *b}
	}
	homes, err := roots.HomesOf(ctx, r, works.Only(ids))
	if err != nil {
		return nil, err
	}
	held, err := files.Holding(ctx, r, ids)
	if err != nil {
		return nil, err
	}
	named, err := nodes.Names(ctx, r)
	if err != nil {
		return nil, err
	}
	words, err := roots.WordsWith(ctx, r, in.cfg.Catalog.Describe)
	if err != nil {
		return nil, err
	}
	out := make([]RootMatching, 0, len(carried))
	at := map[roots.ID]int{}
	for _, c := range carried {
		m, err := in.matchingOf(ctx, r, c, named)
		if err != nil {
			return nil, err
		}
		m.Label = words[c.RootID]
		at[c.RootID] = len(out)
		out = append(out, m)
	}
	for _, id := range ids {
		if i, ok := at[homes[id]]; ok {
			out[i].Works++
			if _, ok := held[id]; ok {
				out[i].Matched++
			}
		}
	}
	return out, nil
}

// matchingOf is carried root c before its Works are counted, with the
// name of the Node its comparison waits for.
func (in *Intake) matchingOf(ctx context.Context, r storage.Reader[file], c db.IntakeRoot, named []nodes.Named) (RootMatching, error) {
	root, err := roots.Get(ctx, r, c.RootID)
	if err != nil {
		return RootMatching{}, err
	}
	m := RootMatching{Root: root, Compared: !c.ComparedAt.IsZero()}
	if !m.Compared && !in.cfg.Roster.InStep(root.Node) {
		if i := slices.IndexFunc(named, func(n nodes.Named) bool { return n.ID == root.Node }); i >= 0 {
			m.Waiting = named[i].Name
		}
	}
	return m, nil
}

// unsentIn is each Account run brought in that a Reset link reaches,
// one never signed in, with an email and not disabled, that wasn't sent
// one.
func unsentIn(ctx context.Context, r storage.Reader[file], id RunID) ([]identity.AccountID, error) {
	got, err := db.New(r).ListUnsent(ctx, id.UUID)
	if err != nil {
		return nil, err
	}
	var out []identity.AccountID
	for _, g := range got {
		a := identity.AccountID{UUID: *g}
		c, err := identity.Contact(ctx, r, a)
		if err != nil {
			return nil, err
		}
		if !c.SignedIn && c.Email != "" && !c.Disabled {
			out = append(out, a)
		}
	}
	return out, nil
}

func views(s Snapshot, m Mappings, rows []Row) ([]FolderView, []ProfileView, []PersonView) {
	found := map[RowKey]bool{}
	for _, r := range rows {
		found[r.RowKey] = r.Folder != ""
	}
	folders := make([]FolderView, len(s.Folders))
	at := map[intake.FolderID]int{}
	for i, f := range s.Folders {
		folders[i] = FolderView{Folder: f, To: m.Folders[f.ID]}
		at[f.ID] = i
	}
	profiles := make([]ProfileView, len(s.Profiles))
	pat := map[intake.ProfileID]int{}
	for i, p := range s.Profiles {
		profiles[i] = ProfileView{Profile: p}
		if to, ok := m.Profiles[p.ID]; ok {
			profiles[i].To = &to
		}
		pat[p.ID] = i
	}
	for _, w := range s.Works {
		f, _, _ := folderOf(w.Work, s.Folders)
		if i, ok := at[f.ID]; ok {
			folders[i].Works++
			if found[RowKey{WorkKind(w.Type), w.SourceID}] {
				folders[i].Found++
			}
		}
		if i, ok := pat[w.Profile]; ok {
			profiles[i].Works++
		}
	}
	people := make([]PersonView, len(s.People))
	for i, pe := range s.People {
		people[i] = PersonView{Person: pe, Choice: m.People[pe.ID]}
	}
	return folders, profiles, people
}

func countsIn(ctx context.Context, r storage.Reader[file], id RunID) ([]Count, error) {
	got, err := db.New(r).CountRows(ctx, id.UUID)
	if err != nil {
		return nil, err
	}
	out := make([]Count, len(got))
	for i, c := range got {
		out[i] = Count{Kind: Kind(c.Kind), Outcome: Outcome(c.Outcome), N: int(c.N)}
	}
	return out, nil
}

func rowOf(r db.IntakeRow) (Row, error) {
	row := Row{RowKey: RowKey{Kind(r.Kind), r.SourceKey}, Label: r.Label, Outcome: Outcome(r.Outcome)}
	if r.Reason != nil {
		row.Reason = &intake.Reason{}
		if err := json.Unmarshal([]byte(*r.Reason), row.Reason); err != nil {
			return Row{}, fmt.Errorf("read row %s's reason: %w", row.RowKey, err)
		}
	}
	if r.Folder != nil {
		row.Folder = *r.Folder
	}
	return row, nil
}

func rowsIn(ctx context.Context, r storage.Reader[file], id RunID) ([]Row, error) {
	got, err := db.New(r).ListRows(ctx, id.UUID)
	if err != nil {
		return nil, err
	}
	out := make([]Row, len(got))
	for i, g := range got {
		if out[i], err = rowOf(g); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// Page asks for rows after After in key order, of Kind and Outcome when
// set.
type Page struct {
	Kind    Kind
	Outcome Outcome
	After   RowKey
	Limit   int
}

// Rows is one page of a run's rows.
func (in *Intake) Rows(ctx context.Context, _ identity.Admin, id RunID, p Page) ([]Row, error) {
	var out []Row
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		if _, err := getIn(ctx, r, id); err != nil {
			return err
		}
		got, err := db.New(r).PageRows(ctx, db.PageRowsParams{
			RunID: id.UUID, Kind: string(p.Kind), Outcome: string(p.Outcome),
			AfterKind: string(p.After.Kind), AfterSource: p.After.SourceID, Lim: int64(p.Limit),
		})
		if err != nil {
			return err
		}
		out = make([]Row, len(got))
		for i, g := range got {
			if out[i], err = rowOf(g); err != nil {
				return err
			}
		}
		return nil
	})
	return out, err
}

// Patch changes a ready run's mappings and plans its rows again. It
// refuses a mapping that doesn't fit with *MappingError and the first
// email that can't be its person's with *EmailError.
func (in *Intake) Patch(ctx context.Context, _ identity.Admin, id RunID, p Patch) (View, error) {
	var run Run
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) (err error) {
		run, err = getIn(ctx, r, id)
		return err
	})
	if err != nil {
		return View{}, err
	}
	if err := ready(run); err != nil {
		return View{}, err
	}
	s, err := readV1(ctx, in.snapshotPath(id), in.cfg.Parts)
	if err != nil {
		return View{}, err
	}
	m := run.Mappings.with(p)
	var all map[roots.ID]roots.Root
	err = in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) (err error) {
		all, err = rootsIn(ctx, r)
		return err
	})
	if err != nil {
		return View{}, err
	}
	found := in.locate(ctx, s, m, all)
	err = in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		now, err := getIn(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := ready(now); err != nil {
			return err
		}
		if err := p.check(ctx, tx, s); err != nil {
			return err
		}
		if err := checkPeople(ctx, tx, s, m, run.CreatedBy); err != nil {
			return err
		}
		rows, err := rowsIn(ctx, tx, id)
		if err != nil {
			return err
		}
		return in.plan(ctx, tx, run, s, fetchedOf(rows), found, m)
	})
	if err != nil {
		return View{}, err
	}
	in.publish(ctx, run)
	v, _, err := in.current(ctx)
	return v, err
}

func ready(r Run) error {
	switch r.State {
	case Ready:
		return nil
	case BringingIn, BroughtIn:
		return ErrRunStarted
	case Reading, Refused, Fetching:
	}
	return ErrNotReady
}

// fetchedOf is the record reads' reasons rows keep.
func fetchedOf(rows []Row) map[RowKey]*intake.Reason {
	out := map[RowKey]*intake.Reason{}
	for _, r := range rows {
		if r.Reason != nil && fetchedCodes[r.Reason.Code] {
			out[r.RowKey] = r.Reason
		}
	}
	return out
}

// ResetLinks issues a Reset link to each person run brought in who could
// get one and wasn't sent one, and sends them in the background,
// recording each outcome on its row.
func (in *Intake) ResetLinks(ctx context.Context, by identity.Admin, id RunID) (identity.ResetLinks, error) {
	var ids []identity.AccountID
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		run, err := getIn(ctx, r, id)
		if err != nil {
			return err
		}
		if run.State != BroughtIn {
			return ErrNotBrought
		}
		ids, err = unsentIn(ctx, r, id)
		return err
	})
	if err != nil {
		return identity.ResetLinks{}, err
	}
	b, err := in.cfg.Owners.Identity.IssueResetLinks(ctx, by, ids)
	if err != nil {
		return identity.ResetLinks{}, err
	}
	if !b.Mail {
		return b, nil
	}
	in.cfg.Owners.Identity.SendResetLinks(b, func(ctx context.Context, l identity.IssuedLink, out mail.Outcome) {
		err := in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
			return db.New(tx).SetSent(ctx, db.SetSentParams{Sent: new(string(out.Kind)), RunID: id.UUID, TargetID: &l.Account.UUID})
		})
		if err != nil {
			in.cfg.Log.Warn("a Reset link's outcome isn't recorded", "error", err)
			return
		}
		in.cfg.Changed.Publish(ctx, Changed{Run: id.UUID, State: BroughtIn})
	})
	return b, nil
}
