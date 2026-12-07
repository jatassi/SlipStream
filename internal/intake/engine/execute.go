package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/torrent/clients"
	"github.com/jatassi/slipstream/internal/works"
)

// batch is how many rows one Write brings in.
const batch = 100

var (
	ErrReconciling = errors.New("SlipStream is Reconciling")
	ErrNotBrought  = errors.New("the run isn't brought in")
)

// Owners are the writes execute brings rows in through, each inside the
// batch's Write, and what they publish once it commits.
type Owners struct {
	Library interface {
		AddIn(ctx context.Context, tx *storage.Tx[file], p works.Prepared, a library.Adding) (works.Summary, bool, error)
	}
	Requests interface {
		BringInIn(ctx context.Context, tx *storage.Tx[file], n requests.NewRequest) (requests.ID, error)
		BringInMemberIn(ctx context.Context, tx *storage.Tx[file], a identity.AccountID, m requests.Member) error
		SettleAll(ctx context.Context) error
	}
	Notifications interface {
		BringInIn(ctx context.Context, tx *storage.Tx[file], owner *identity.AccountID, d notifications.Draft) (notifications.ConnectionID, error)
		BringInEmailIn(ctx context.Context, tx *storage.Tx[file], a identity.AccountID, on []entry.Kind) error
		BroughtIn(ctx context.Context)
	}
	Grabs interface {
		SaveSettingsIn(ctx context.Context, tx *storage.Tx[file], patch setting.Patch) error
		SettingsSaved(ctx context.Context, patch setting.Patch)
	}
	Naming interface {
		SaveIn(ctx context.Context, tx *storage.Tx[file], t works.TypeID, patch setting.Patch) error
		Saved(ctx context.Context, t works.TypeID)
	}
	Mail interface {
		SetUpIn(ctx context.Context, tx *storage.Tx[file], p mail.Patch) (bool, error)
		Saved(ctx context.Context)
	}
	Clients interface {
		Saved(ids []downloadclients.ClientID, nodes ...role.NodeID)
	}
	Identity interface {
		IssueResetLinks(ctx context.Context, by identity.Admin, ids []identity.AccountID) (identity.ResetLinks, error)
		SendResetLinks(b identity.ResetLinks, sent func(context.Context, identity.IssuedLink, mail.Outcome))
	}
	Accounts interface {
		Publish(ctx context.Context, v identity.AccountsChanged)
	}
	Sealer *secret.Sealer
}

// Start moves a ready run to bringing-in, in the Write that reads the
// jobs gate and checks every email once more, after counting each Work's
// folder again. On a run already bringing in it changes nothing.
func (in *Intake) Start(ctx context.Context, _ identity.Admin, id RunID) (View, error) {
	var run Run
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) (err error) {
		run, err = getIn(ctx, r, id)
		return err
	})
	if err != nil {
		return View{}, err
	}
	if run.State == BringingIn {
		v, _, err := in.current(ctx)
		return v, err
	}
	if err := ready(run); err != nil {
		return View{}, err
	}
	s, err := readV1(ctx, in.snapshotPath(id), in.cfg.Parts)
	if err != nil {
		return View{}, err
	}
	var all map[roots.ID]roots.Root
	err = in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) (err error) {
		all, err = rootsIn(ctx, r)
		return err
	})
	if err != nil {
		return View{}, err
	}
	found := in.locate(ctx, s, run.Mappings, all)
	started := false
	err = in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		now, err := getIn(ctx, tx, id)
		if err != nil || now.State == BringingIn {
			return err
		}
		if err := ready(now); err != nil {
			return err
		}
		switch reason, err := in.cfg.Gate.Start(ctx, tx); {
		case err != nil:
			return err
		case reason == jobs.Reconciling:
			return ErrReconciling
		case reason == jobs.Updating:
			return jobs.ErrUpdating
		}
		if err := checkPeople(ctx, tx, s, now.Mappings, now.CreatedBy); err != nil {
			return err
		}
		rows, err := rowsIn(ctx, tx, id)
		if err != nil {
			return err
		}
		if err := in.plan(ctx, tx, now, s, fetchedOf(rows), found, now.Mappings); err != nil {
			return err
		}
		n, err := db.New(tx).StartRun(ctx, db.StartRunParams{StartedAt: storage.Now(), ID: id.UUID})
		started = n > 0
		return err
	})
	if err != nil {
		return View{}, err
	}
	if started {
		run.State = BringingIn
		in.publish(ctx, run)
		in.poke()
	}
	v, _, err := in.current(ctx)
	return v, err
}

// execute brings in run's rows that have no target yet, kind by kind in
// order and in batches, then records every root as carried-only and
// moves the run to brought-in. Every Controller start resumes it.
func (in *Intake) execute(ctx context.Context, run Run) error {
	s, err := readV1(ctx, in.snapshotPath(run.ID), in.cfg.Parts)
	if err != nil {
		return err
	}
	x, err := in.executor(ctx, run, s)
	if err != nil {
		return err
	}
	for _, k := range x.kinds() {
		if err := in.bringInKind(ctx, x, run, k); err != nil {
			return err
		}
	}
	err = in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		all, err := roots.All(ctx, tx)
		if err != nil {
			return err
		}
		q := db.New(tx)
		now := storage.Now()
		for _, root := range all {
			if err := q.PutRoot(ctx, db.PutRootParams{RootID: root.ID, FromAt: now}); err != nil {
				return err
			}
		}
		return q.EndRun(ctx, db.EndRunParams{EndedAt: now, ID: run.ID.UUID})
	})
	if err != nil {
		return err
	}
	in.cfg.Log.Info("SlipStream v1 brought in", "run", run.ID)
	run.State = BroughtIn
	if err := in.sweep(ctx); err != nil {
		return err
	}
	in.publish(ctx, run)
	return nil
}

// bringInKind brings in run's rows of kind k that have no target yet, a
// batch at a time.
func (in *Intake) bringInKind(ctx context.Context, x *executor, run Run, k Kind) error {
	for {
		var due []db.IntakeRow
		err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) (err error) {
			due, err = db.New(r).ListDue(ctx, db.ListDueParams{RunID: run.ID.UUID, Kind: string(k), Lim: batch})
			return err
		})
		if err != nil || len(due) == 0 {
			return err
		}
		if err := x.read(ctx, k, due); err != nil {
			return err
		}
		if in.cfg.BeforeBatch != nil {
			if err := in.cfg.BeforeBatch(ctx, string(k)); err != nil {
				return err
			}
		}
		if err := in.bringIn(ctx, x, k, due); err != nil {
			return err
		}
		in.publish(ctx, run)
	}
}

// bringIn writes rows in one Write. When that Write fails for what the
// rows hold, each row is written in its own Write, and a row whose Write
// fails stays behind with the error. A failure of the database or the
// call leaves the rows for the next pass.
func (in *Intake) bringIn(ctx context.Context, x *executor, k Kind, rows []db.IntakeRow) error {
	err := in.write(ctx, x, k, rows)
	if err == nil || storage.Failed(err) {
		return err
	}
	for _, row := range rows {
		err := in.write(ctx, x, k, []db.IntakeRow{row})
		switch {
		case err == nil:
		case storage.Failed(err):
			return err
		default:
			in.cfg.Log.Warn("a row of SlipStream v1 stays behind", "kind", row.Kind, "row", row.SourceKey, "error", err)
			if err := in.stay(ctx, row, err); err != nil {
				return err
			}
		}
	}
	return nil
}

func (in *Intake) write(ctx context.Context, x *executor, k Kind, rows []db.IntakeRow) error {
	var w wrote
	err := in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		w = wrote{}
		q := db.New(tx)
		for _, row := range rows {
			target, err := x.one(ctx, tx, &w, k, row)
			if err != nil {
				return fmt.Errorf("%s: %w", row.Label, err)
			}
			if err := q.SetTarget(ctx, db.SetTargetParams{TargetID: &target, RunID: row.RunID, Kind: row.Kind, SourceKey: row.SourceKey}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	x.saved(ctx, w)
	return nil
}

func (in *Intake) stay(ctx context.Context, row db.IntakeRow, cause error) error {
	raw, err := json.Marshal(intake.Because(intake.Failed, "error", sentenceOf(cause)))
	if err != nil {
		return fmt.Errorf("encode a row's reason: %w", err)
	}
	return in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return db.New(tx).StayRow(ctx, db.StayRowParams{Reason: new(string(raw)), RunID: row.RunID, Kind: row.Kind, SourceKey: row.SourceKey})
	})
}

// sentenceOf is err's innermost words, as an Admin reads them.
func sentenceOf(err error) string {
	for {
		next := errors.Unwrap(err)
		if next == nil {
			return err.Error()
		}
		err = next
	}
}

// wrote is what one Write wrote, published once it commits.
type wrote struct {
	grabs    setting.Patch
	naming   []works.TypeID
	mail     bool
	clients  []downloadclients.ClientID
	notified bool
	accounts bool
	added    []works.Prepared
	requests bool
}

// executor is one pass of execute over a run's snapshot: what each row
// names, indexed, and the records each batch read before its Write.
type executor struct {
	in       *Intake
	run      Run
	settings map[string]intake.Setting
	clients  map[string]Client
	conns    map[string]Connection
	people   map[string]Person
	works    map[RowKey]TypedWork
	requests map[string]Request
	limits   map[intake.PersonID][]Limit
	profiles map[intake.ProfileID]Profile
	folders  []Folder
	// accounts is each v1 person's Account once it is written.
	accounts map[intake.PersonID]identity.AccountID
	// clientsIn is how many clients the plan brings in.
	clientsIn int
	records   map[typeKey]answer
}

func (in *Intake) executor(ctx context.Context, run Run, s Snapshot) (*executor, error) {
	x := &executor{
		in: in, run: run, folders: s.Folders,
		settings: map[string]intake.Setting{}, clients: map[string]Client{}, conns: map[string]Connection{},
		people: map[string]Person{}, works: map[RowKey]TypedWork{}, requests: map[string]Request{},
		limits: map[intake.PersonID][]Limit{}, profiles: map[intake.ProfileID]Profile{},
		accounts: map[intake.PersonID]identity.AccountID{}, records: map[typeKey]answer{},
	}
	for _, st := range s.Settings {
		x.settings[st.SourceID] = st
	}
	for _, c := range s.Clients {
		x.clients[c.SourceID] = c
	}
	for _, c := range s.Connections {
		x.conns[c.SourceID] = c
	}
	for _, p := range s.People {
		x.people[personKey(p.ID)] = p
		if run.Mappings.People[p.ID].You {
			x.accounts[p.ID] = run.CreatedBy
		}
	}
	for _, w := range s.Works {
		x.works[RowKey{WorkKind(w.Type), w.SourceID}] = w
	}
	for _, q := range s.Requests {
		x.requests[q.SourceID] = q
	}
	for _, l := range s.Limits {
		x.limits[l.Person] = append(x.limits[l.Person], l)
	}
	for _, p := range s.Profiles {
		x.profiles[p.ID] = p
	}
	err := in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		q := db.New(r)
		rows, err := q.ListRows(ctx, run.ID.UUID)
		if err != nil {
			return err
		}
		for _, row := range rows {
			switch {
			case Kind(row.Kind) == KindClient && Outcome(row.Outcome) == Bring:
				x.clientsIn++
			case Kind(row.Kind) == KindAccount && row.TargetID != nil:
				x.accounts[x.people[row.SourceKey].ID] = identity.AccountID{UUID: *row.TargetID}
			}
		}
		return nil
	})
	return x, err
}

// kinds is every kind in the order execute brings them in.
func (x *executor) kinds() []Kind {
	out := []Kind{KindSetting, KindMail, KindClient, KindConnection, KindAccount}
	for _, t := range slices.Sorted(maps.Keys(x.in.cfg.Parts)) {
		out = append(out, WorkKind(t))
	}
	return append(out, KindRequest, KindMember, KindMine, KindEmail)
}

// read reads the records rows of k need, before their Write. A source
// that doesn't answer leaves the rows for the next pass; one that has no
// record fails its row.
func (x *executor) read(ctx context.Context, k Kind, rows []db.IntakeRow) error {
	var keys []typeKey
	if _, ok := k.Type(); ok {
		for _, row := range rows {
			w := x.works[RowKey{k, row.SourceKey}]
			keys = append(keys, typeKey{w.Type, w.Key})
		}
	}
	if k == KindRequest {
		for _, row := range rows {
			q := x.requests[row.SourceKey]
			keys = append(keys, typeKey{q.Type, q.Key})
		}
	}
	for _, key := range keys {
		var p works.Prepared
		var err error
		if k == KindRequest {
			p, err = x.in.cfg.Catalog.Record(ctx, key.t, key.key, works.ForPreview)
		} else {
			p, err = x.in.cfg.Catalog.Prepare(ctx, key.t, key.key, works.ForPreview)
		}
		if errors.Is(err, works.ErrUnavailable) || ctx.Err() != nil {
			return fmt.Errorf("%w: %w", errUnavailable, err)
		}
		x.records[key] = answer{p, err}
	}
	return nil
}

// one writes row of kind k in tx and answers what it became: the row it
// wrote, or the run's id for a row that writes no row of its own.
func (x *executor) one(ctx context.Context, tx *storage.Tx[file], w *wrote, k Kind, row db.IntakeRow) (storage.UUID, error) {
	if t, ok := k.Type(); ok {
		return x.work(ctx, tx, w, t, x.works[RowKey{k, row.SourceKey}])
	}
	switch k {
	case KindSetting:
		return x.run.ID.UUID, x.setting(ctx, tx, w, x.settings[row.SourceKey])
	case KindMail:
		return x.run.ID.UUID, x.mail(ctx, tx, w, x.conns[row.SourceKey])
	case KindClient:
		return x.client(ctx, tx, w, x.clients[row.SourceKey])
	case KindConnection:
		w.notified = true
		d, err := draftOf(x.conns[row.SourceKey], x.in.cfg.Parts)
		if err != nil {
			return storage.UUID{}, err
		}
		id, err := x.in.cfg.Owners.Notifications.BringInIn(ctx, tx, nil, d)
		return id.UUID, err
	case KindAccount:
		return x.account(ctx, tx, w, x.people[row.SourceKey])
	case KindRequest:
		return x.request(ctx, tx, w, x.requests[row.SourceKey])
	case KindMember:
		return x.member(ctx, tx, x.people[row.SourceKey])
	case KindMine:
		return x.mine(ctx, tx, w, x.conns[row.SourceKey])
	case KindEmail:
		a, ok := x.accountOf(x.people[row.SourceKey].ID)
		if !ok {
			return storage.UUID{}, errors.New("their Account stayed behind")
		}
		w.notified = true
		return a.UUID, x.in.cfg.Owners.Notifications.BringInEmailIn(ctx, tx, a, requests.BroughtInEmail())
	case KindIndexer:
	}
	return storage.UUID{}, fmt.Errorf("intake: no row of kind %s comes over", k)
}

// saved publishes what w wrote, once its Write committed.
func (x *executor) saved(ctx context.Context, w wrote) {
	o := x.in.cfg.Owners
	if len(w.grabs) > 0 {
		o.Grabs.SettingsSaved(ctx, w.grabs)
	}
	for _, t := range w.naming {
		o.Naming.Saved(ctx, t)
	}
	if w.mail {
		o.Mail.Saved(ctx)
	}
	if len(w.clients) > 0 {
		o.Clients.Saved(w.clients, x.run.Node)
	}
	if w.accounts {
		o.Accounts.Publish(ctx, identity.AccountsChanged{})
	}
	if len(w.added) > 0 {
		x.in.cfg.Catalog.AddedMany(ctx, w.added)
	}
	if w.requests {
		if err := o.Requests.SettleAll(ctx); err != nil {
			x.in.cfg.Log.Warn("Requests settle at their next pass", "error", err)
		}
	}
	if w.notified {
		o.Notifications.BroughtIn(ctx)
	}
}

func (x *executor) setting(ctx context.Context, tx *storage.Tx[file], w *wrote, s intake.Setting) error {
	switch s.Section {
	case intake.SectionGrabs:
		if w.grabs == nil {
			w.grabs = setting.Patch{}
		}
		maps.Copy(w.grabs, s.Patch)
		return x.in.cfg.Owners.Grabs.SaveSettingsIn(ctx, tx, s.Patch)
	case intake.SectionImports:
		return imports.SaveImportingIn(ctx, tx, s.Patch)
	case intake.SectionHistory:
		return history.SaveIn(ctx, tx, s.Patch)
	case intake.SectionRequests:
		return requestSettingIn(ctx, tx, s)
	case intake.SectionNaming:
		saved, err := naming.SavedIn(ctx, tx, s.Type)
		if err != nil || saved {
			return err
		}
		w.naming = append(w.naming, s.Type)
		return x.in.cfg.Owners.Naming.SaveIn(ctx, tx, s.Type, s.Patch)
	case intake.SectionAddDefaults:
		return x.in.cfg.Catalog.SetAddDefaultsIn(ctx, tx, s.Type, s.Patch)
	}
	return fmt.Errorf("intake: setting %s has no section", s.SourceID)
}

func requestSettingIn(ctx context.Context, tx *storage.Tx[file], s intake.Setting) error {
	for key, raw := range s.Patch {
		var err error
		switch {
		case key == requests.Open.Key:
			var on bool
			if err = json.Unmarshal(raw, &on); err == nil {
				err = requests.SetOpenIn(ctx, tx, on)
			}
		case key == requests.Searches.Key:
			var n int
			if err = json.Unmarshal(raw, &n); err == nil {
				err = requests.SetSearchesIn(ctx, tx, n)
			}
		case strings.HasPrefix(key, "requests.limit."):
			err = requestLimitIn(ctx, tx, s.Type, raw)
		default:
			err = &setting.UnknownKeyError{Key: key}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func requestLimitIn(ctx context.Context, tx *storage.Tx[file], t works.TypeID, raw json.RawMessage) error {
	var v setting.LimitValue
	if err := json.Unmarshal(raw, &v); err != nil {
		return fmt.Errorf("read %s's default limit: %w", t, err)
	}
	l := requests.NoLimit()
	if !v.NoLimit {
		var err error
		if l, err = requests.WeeklyOf(int(v.Count)); err != nil {
			return err
		}
	}
	return requests.SetDefaultLimitIn(ctx, tx, t, l)
}

// mail sets SlipStream's mail server up from v1's Email connection c,
// unless one is set up by now.
func (x *executor) mail(ctx context.Context, tx *storage.Tx[file], w *wrote, c Connection) error {
	text := func(k string) *string {
		v, _ := c.Settings[k].(string)
		return &v
	}
	security := mail.StartTLS
	tls, _ := c.Settings["useTLS"].(bool)
	switch {
	case c.Settings["encryption"] == "never":
		security = mail.None
	case tls:
		security = mail.TLS
	}
	port, _ := c.Settings["port"].(float64)
	p := mail.Patch{
		Host: text("server"), Username: text("username"), Password: text("password"), FromAddress: text("from"),
		Port: new(uint16(port)), Security: &security,
	}
	set, err := x.in.cfg.Owners.Mail.SetUpIn(ctx, tx, p)
	w.mail = w.mail || set
	return err
}

func (x *executor) client(ctx context.Context, tx *storage.Tx[file], w *wrote, c Client) (storage.UUID, error) {
	a, ok := addressOf(c)
	if !ok {
		return storage.UUID{}, errors.New("SlipStream can't read the client's address")
	}
	kind := clients.Kind(c.Type)
	label, err := clients.ParseLabel(cmpOr(c.Category, clients.DefaultLabel), kind)
	if err != nil {
		return storage.UUID{}, err
	}
	id, err := downloadclients.Import(ctx, tx, x.in.cfg.Owners.Sealer, downloadclients.Imported{
		Node: x.run.Node, Kind: kind, Name: c.Name, Address: a, Username: c.Username,
		Secrets: clients.Secrets{Password: c.Password, APIKey: c.APIKey}, Label: label, ImportDelay: c.ImportDelay,
	}, storage.Now())
	if err != nil {
		return storage.UUID{}, err
	}
	w.clients = append(w.clients, id)
	if x.clientsIn == 1 {
		if _, err := downloadclients.SetGrabsToIn(ctx, tx, x.run.Node, id); err != nil {
			return storage.UUID{}, err
		}
	}
	return id.UUID, nil
}

func cmpOr(s, or string) string {
	if s == "" {
		return or
	}
	return s
}

func (x *executor) account(ctx context.Context, tx *storage.Tx[file], w *wrote, p Person) (storage.UUID, error) {
	if a, ok := x.accounts[p.ID]; ok {
		return a.UUID, nil
	}
	name, _, _ := strings.Cut(p.Username, "@")
	id, err := identity.BringInIn(ctx, tx, identity.NewAccount{
		Email: x.run.Mappings.People[p.ID].Email, DisplayName: name, Admin: p.Admin, Disabled: p.Disabled,
	})
	if err != nil {
		return storage.UUID{}, err
	}
	x.accounts[p.ID] = id
	w.accounts = true
	return id.UUID, nil
}

// accountOf is the Account person came over as, false when it stayed
// behind.
func (x *executor) accountOf(p intake.PersonID) (identity.AccountID, bool) {
	a, ok := x.accounts[p]
	return a, ok
}

func (x *executor) work(ctx context.Context, tx *storage.Tx[file], w *wrote, t works.TypeID, tw TypedWork) (storage.UUID, error) {
	rec := x.records[typeKey{t, tw.Key}]
	if rec.err != nil {
		return storage.UUID{}, rec.err
	}
	folder, _, _ := folderOf(tw.Work, x.folders)
	root := x.run.Mappings.Folders[folder.ID]
	if root == nil {
		return storage.UUID{}, fmt.Errorf("no library root is chosen for %s", folder.Path)
	}
	none := works.PresetNone
	a := library.Adding{
		Type: t, Key: tw.Key, Root: root, Preset: &none, LevelFolders: &tw.LevelFolders,
		By: works.AddedByAdmin, AddedAt: storage.FromTime(tw.AddedAt),
	}
	if p, ok := x.run.Mappings.Profiles[tw.Profile]; ok {
		a.Profile = &p
	}
	s, created, err := x.in.cfg.Owners.Library.AddIn(ctx, tx, rec.p, a)
	if err != nil || !created {
		return s.ID.UUID, err
	}
	tree, _ := rec.p.Tree()
	detail, _ := rec.p.Detail()
	if err := x.in.cfg.Parts[t].Monitor(ctx, tx, s, tree, detail, tw.Own); err != nil {
		return storage.UUID{}, err
	}
	w.added = append(w.added, rec.p)
	return s.ID.UUID, nil
}

func (x *executor) request(ctx context.Context, tx *storage.Tx[file], w *wrote, q Request) (storage.UUID, error) {
	rec := x.records[typeKey{q.Type, q.Key}]
	if rec.err != nil {
		return storage.UUID{}, rec.err
	}
	tree, _ := rec.p.Tree()
	detail, _ := rec.p.Detail()
	picked, ok := x.in.cfg.Parts[q.Type].Picks(q.Entity, tree, detail)
	if !ok {
		return storage.UUID{}, errors.New("none of what this Request picks is in its record")
	}
	n := requests.NewRequest{
		Type: q.Type, Key: q.Key, Label: rec.p.Label(), Poster: rec.p.Poster(), Future: q.Future, MadeAt: q.CreatedAt,
		Picks: requests.PicksIn(picked, tree),
	}
	if a, ok := x.accountOf(q.Requester); ok {
		n.Requester = &a
	}
	decided := q.ApprovedAt
	if decided.IsZero() {
		decided = q.UpdatedAt
	}
	var approver *identity.AccountID
	if q.ApprovedBy != nil {
		if a, ok := x.accountOf(*q.ApprovedBy); ok {
			approver = &a
		}
	}
	switch {
	case q.Status == "denied":
		n.Decision, n.DecidedBy, n.DecidedAt = requests.Denied, approver, decided
		reason, err := requests.ParseReason(cmpOr(q.Denied, "Denied in SlipStream v1."))
		if err != nil {
			return storage.UUID{}, err
		}
		n.Reason = reason
	case approved[q.Status]:
		n.Decision, n.DecidedAt, n.Approval = requests.Approved, decided, x.approvalOf(q)
		if n.Approval == requests.ByAdmin {
			n.DecidedBy = approver
		}
		if q.Status == "available" {
			n.AvailableAt = q.UpdatedAt
		}
	default:
		n.Decision = requests.Pending
	}
	for _, wt := range q.Watchers {
		if a, ok := x.accountOf(wt.Person); ok {
			n.Watchers = append(n.Watchers, requests.NewWatcher{Account: a, At: wt.At})
		}
	}
	id, err := x.in.cfg.Owners.Requests.BringInIn(ctx, tx, n)
	w.requests = true
	return id.UUID, err
}

// approvalOf is how an approved v1 Request was approved: its Admin
// requester's own, an approver's, or auto-approve's when the requester or
// their quality profile had it.
func (x *executor) approvalOf(q Request) requests.Approval {
	requester := x.people[personKey(q.Requester)]
	switch {
	case requester.Admin:
		return requests.ByOwn
	case q.ApprovedBy != nil:
		return requests.ByAdmin
	case requester.AutoApprove:
		return requests.ByAuto
	}
	for _, l := range x.limits[q.Requester] {
		if l.Type == q.Type && l.Profile != nil && x.profiles[*l.Profile].AutoApprove {
			return requests.ByAuto
		}
	}
	return requests.ByAdmin
}

func (x *executor) member(ctx context.Context, tx *storage.Tx[file], p Person) (storage.UUID, error) {
	a, ok := x.accountOf(p.ID)
	if !ok {
		return storage.UUID{}, errors.New("their Account stayed behind")
	}
	m := requests.Member{AutoApprove: p.AutoApprove, Limits: map[works.TypeID]requests.Limit{}}
	for _, l := range x.limits[p.ID] {
		switch {
		case l.Quota == nil:
		case *l.Quota == 0:
			m.Limits[l.Type] = requests.NoLimit()
		default:
			weekly, err := requests.WeeklyOf(int(min(*l.Quota, intake.MaxLimit)))
			if err != nil {
				return storage.UUID{}, err
			}
			m.Limits[l.Type] = weekly
		}
	}
	return a.UUID, x.in.cfg.Owners.Requests.BringInMemberIn(ctx, tx, a, m)
}

func (x *executor) mine(ctx context.Context, tx *storage.Tx[file], w *wrote, c Connection) (storage.UUID, error) {
	a, ok := x.accountOf(*c.Owner)
	if !ok {
		return storage.UUID{}, errors.New("its owner's Account stayed behind")
	}
	d, err := draftOf(c, x.in.cfg.Parts)
	if err != nil {
		return storage.UUID{}, err
	}
	w.notified = true
	id, err := x.in.cfg.Owners.Notifications.BringInIn(ctx, tx, &a, d)
	return id.UUID, err
}
