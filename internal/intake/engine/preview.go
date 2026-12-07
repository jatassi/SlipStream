package engine

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/jatassi/slipstream/internal/intake"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/intake/engine/internal/db"
	"github.com/jatassi/slipstream/internal/mail"
	intakev1 "github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1/intakev1connect"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/torrent/clients"
	"github.com/jatassi/slipstream/internal/works"
)

// Run drives the open run on the Controller until ctx ends: it takes and
// pulls the snapshot while reading, reads records while fetching, and
// deletes every snapshot no run keeps. A Node or provider that doesn't
// answer is asked again after Retry.
func (in *Intake) Run(ctx context.Context) error {
	if err := os.MkdirAll(in.cfg.Dir, 0o700); err != nil {
		return fmt.Errorf("make the intake folder: %w", err)
	}
	for ctx.Err() == nil {
		var again <-chan time.Time
		if err := in.pass(ctx); err != nil && ctx.Err() == nil {
			in.cfg.Log.Warn("SlipStream v1 step will try again", "error", err)
			again = time.After(in.cfg.Retry)
		}
		select {
		case <-ctx.Done():
		case <-in.wake:
		case <-again:
		}
	}
	return nil
}

func (in *Intake) pass(ctx context.Context) error {
	if err := in.sweep(ctx); err != nil {
		return err
	}
	run, ok, err := OpenIn(ctx, in.cfg.Library)
	if err != nil || !ok {
		return err
	}
	switch run.State {
	case Reading:
		return in.take(ctx, run)
	case Fetching:
		return in.preview(ctx, run)
	case BringingIn:
		return in.execute(ctx, run)
	case Refused, Ready, BroughtIn:
	}
	return nil
}

func (in *Intake) snapshotPath(id RunID) string {
	return filepath.Join(in.cfg.Dir, id.String()+".db")
}

// sweep deletes every file in the intake folder but the snapshot of a
// run that is fetching, ready or bringing in. A .part is never whole.
func (in *Intake) sweep(ctx context.Context) error {
	ids, err := db.New(in.cfg.Library).ListRunIDs(ctx)
	if err != nil {
		return err
	}
	keep := map[string]bool{}
	for _, r := range ids {
		switch State(r.State) {
		case Fetching, Ready, BringingIn:
			keep[r.ID.String()+".db"] = true
		case Reading, Refused, BroughtIn:
		}
	}
	entries, err := os.ReadDir(in.cfg.Dir)
	if err != nil {
		return fmt.Errorf("list the intake folder: %w", err)
	}
	var errs []error
	for _, e := range entries {
		if !keep[e.Name()] {
			errs = append(errs, os.RemoveAll(filepath.Join(in.cfg.Dir, e.Name())))
		}
	}
	return errors.Join(errs...)
}

// take has the run's Node snapshot the file, pulls the snapshot into the
// intake folder and recognizes it.
func (in *Intake) take(ctx context.Context, run Run) error {
	node := in.cfg.Nodes(run.Node)
	if _, err := node.Take(ctx, &intakev1.TakeRequest{RunId: run.ID.String(), Path: run.Path}); err != nil {
		if r, ok := takeRefusal(err); ok {
			return in.refuse(ctx, run, r)
		}
		return fmt.Errorf("snapshot %s: %w", run.Path, err)
	}
	snap := in.snapshotPath(run.ID)
	if err := pull(ctx, node, run.ID, snap+".part"); err != nil {
		return err
	}
	if err := os.Rename(snap+".part", snap); err != nil {
		return fmt.Errorf("keep the snapshot: %w", err)
	}
	if _, err := node.Drop(ctx, &intakev1.DropRequest{RunId: run.ID.String()}); err != nil {
		in.cfg.Log.Info("the Node keeps its copy of the snapshot until it starts again", "error", err)
	}
	refusal, err := recognize(ctx, snap, run.Path)
	if err != nil {
		return err
	}
	if refusal != "" {
		return in.refuse(ctx, run, refusal)
	}
	err = in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		if err := move(ctx, tx, run, Fetching, ""); err != nil {
			return err
		}
		return db.New(tx).SetSnapshotAt(ctx, db.SetSnapshotAtParams{SnapshotAt: storage.Now(), ID: run.ID.UUID})
	})
	if errors.Is(err, errMoved) {
		return nil
	}
	if err != nil {
		return err
	}
	run.State = Fetching
	in.publish(ctx, run)
	in.poke()
	return nil
}

// takeRefusal is the refusal a Node's Take answered, false for an error
// to try again.
func takeRefusal(err error) (Refusal, bool) {
	if d, ok := rpc.DetailOf[*intakev1.TakeRefused](err); ok {
		switch d.GetReason() {
		case intakev1.TakeRefusal_TAKE_REFUSAL_NOT_A_DATABASE:
			return NotV1, true
		case intakev1.TakeRefusal_TAKE_REFUSAL_WAL_WITHOUT_SHM:
			return WALWithoutSHM, true
		case intakev1.TakeRefusal_TAKE_REFUSAL_UNSPECIFIED:
		}
	}
	if slices.Contains([]rpc.Code{rpc.CodeNotFound, rpc.CodePermissionDenied, rpc.CodeInvalidArgument}, rpc.CodeOf(err)) {
		return Unreadable, true
	}
	return "", false
}

func pull(ctx context.Context, node intakev1connect.IntakeServiceHandler, id RunID, part string) (err error) {
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o600) //nolint:gosec // G304: the run's id names it in the intake folder
	if err != nil {
		return fmt.Errorf("write the snapshot: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	var offset int64
	for {
		res, err := node.Read(ctx, &intakev1.ReadRequest{RunId: id.String(), Offset: offset})
		if err != nil {
			return fmt.Errorf("pull the snapshot: %w", err)
		}
		if len(res.GetData()) == 0 {
			if offset != res.GetSize() {
				return fmt.Errorf("pull the snapshot: %d of %d bytes", offset, res.GetSize())
			}
			if err := f.Sync(); err != nil {
				return fmt.Errorf("write the snapshot: %w", err)
			}
			return nil
		}
		if _, err := f.Write(res.GetData()); err != nil {
			return fmt.Errorf("write the snapshot: %w", err)
		}
		offset += int64(len(res.GetData()))
	}
}

func (in *Intake) refuse(ctx context.Context, run Run, r Refusal) error {
	err := in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return move(ctx, tx, run, Refused, r)
	})
	if errors.Is(err, errMoved) {
		return nil
	}
	if err != nil {
		return err
	}
	run.State, run.Refusal = Refused, r
	if err := in.sweep(ctx); err != nil {
		return err
	}
	in.publish(ctx, run)
	return nil
}

// errUnavailable is a provider that didn't answer: the run stays
// fetching, or bringing in.
var errUnavailable = errors.New("a metadata source didn't answer")

// unavailableError is type t's source not answering a preview's read.
type unavailableError struct {
	t   works.TypeID
	err error
}

func (e *unavailableError) Error() string { return fmt.Sprintf("%s: %v", errUnavailable, e.err) }

func (e *unavailableError) Unwrap() []error { return []error{errUnavailable, e.err} }

// preview reads every record the snapshot names, counts the folders
// found, sets the default mappings and plans the rows.
func (in *Intake) preview(ctx context.Context, run Run) error {
	s, err := readV1(ctx, in.snapshotPath(run.ID), in.cfg.Parts)
	if err != nil {
		return err
	}
	fetched, err := in.fetch(ctx, run, s)
	in.wait(ctx, run, err)
	if err != nil {
		return err
	}
	var all map[roots.ID]roots.Root
	err = in.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[file]) error {
		all, err = rootsIn(ctx, r)
		return err
	})
	if err != nil {
		return err
	}
	m := Mappings{Plex: plexOf(s)}
	if m.Folders, err = in.defaultFolders(ctx, run, s, all); err != nil {
		return err
	}
	m.People = defaultPeople(s, run)
	found := in.locate(ctx, s, m, all)
	err = in.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		if m.Profiles, err = defaultProfiles(ctx, tx, s); err != nil {
			return err
		}
		if err := in.plan(ctx, tx, run, s, fetched, found, m); err != nil {
			return err
		}
		return move(ctx, tx, run, Ready, "")
	})
	in.setProgress(run.ID, nil)
	if errors.Is(err, errMoved) {
		return nil
	}
	if err != nil {
		return err
	}
	run.State = Ready
	in.publish(ctx, run)
	return nil
}

// wait keeps which type's source didn't answer run's reads, err being
// the reads' outcome, and publishes when that changed.
func (in *Intake) wait(ctx context.Context, run Run, err error) {
	var t works.TypeID
	if u, ok := errors.AsType[*unavailableError](err); ok {
		t = u.t
	}
	in.mu.Lock()
	was := in.waiting[run.ID]
	if t == "" {
		delete(in.waiting, run.ID)
	} else {
		in.waiting[run.ID] = t
	}
	in.mu.Unlock()
	if was != t {
		in.publish(ctx, run)
	}
}

func (in *Intake) waitingOf(id RunID) works.TypeID {
	in.mu.Lock()
	defer in.mu.Unlock()
	return in.waiting[id]
}

// plan writes run's rows and mappings in tx, from s and the facts tx
// reads.
func (in *Intake) plan(ctx context.Context, tx *storage.Tx[file], run Run, s Snapshot, fetched map[RowKey]*intake.Reason, found map[RowKey]string, m Mappings) error {
	f, err := in.facts(ctx, tx, s)
	if err != nil {
		return err
	}
	f.Fetched, f.Found = fetched, found
	raw, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("encode the mappings: %w", err)
	}
	q := db.New(tx)
	if err := q.SetMappings(ctx, db.SetMappingsParams{Mappings: string(raw), ID: run.ID.UUID}); err != nil {
		return err
	}
	if err := q.DeleteRows(ctx, run.ID.UUID); err != nil {
		return err
	}
	for _, row := range Plan(s, f, m) {
		p := db.InsertRowParams{RunID: run.ID.UUID, Kind: string(row.Kind), SourceKey: row.SourceID, Label: row.Label, Outcome: string(row.Outcome)}
		if row.Reason != nil {
			b, err := json.Marshal(row.Reason)
			if err != nil {
				return fmt.Errorf("encode a row's reason: %w", err)
			}
			reason := string(b)
			p.Reason = &reason
		}
		if row.Folder != "" {
			p.Folder = &row.Folder
		}
		if err := q.InsertRow(ctx, p); err != nil {
			return fmt.Errorf("write row %s: %w", row.RowKey, err)
		}
	}
	return nil
}

func (in *Intake) facts(ctx context.Context, r storage.Reader[file], s Snapshot) (Facts, error) {
	f := Facts{On: map[works.TypeID]bool{}, Held: map[string]bool{}}
	var err error
	for t := range in.cfg.Parts {
		if f.On[t], err = works.Enabled(ctx, r, t); err != nil {
			return Facts{}, err
		}
	}
	if f.Roots, err = rootsIn(ctx, r); err != nil {
		return Facts{}, err
	}
	settings, err := mail.ReadSettings(ctx, r)
	if err != nil {
		return Facts{}, err
	}
	f.MailSet = settings.Host != ""
	for _, c := range s.Clients {
		a, ok := addressOf(c)
		if !ok {
			continue
		}
		if f.Held[c.SourceID], err = downloadclients.AddressHeldIn(ctx, r, a); err != nil {
			return Facts{}, err
		}
	}
	return f, nil
}

// addressOf is a v1 client's address, false for a type SlipStream
// doesn't connect to or one that isn't an address.
func addressOf(c Client) (clients.Address, bool) {
	if !clientTypes[c.Type] {
		return clients.Address{}, false
	}
	scheme, base := "http", c.URLBase
	if c.SSL {
		scheme = "https"
	}
	if c.Type == string(clients.Transmission) {
		base = "/transmission/rpc"
	}
	raw := fmt.Sprintf("%s://%s:%d/%s", scheme, c.Host, c.Port, strings.TrimPrefix(base, "/"))
	a, err := clients.ParseAddress(raw, clients.Kind(c.Type))
	return a, err == nil
}

func rootsIn(ctx context.Context, r storage.Reader[file]) (map[roots.ID]roots.Root, error) {
	all, err := roots.All(ctx, r)
	if err != nil {
		return nil, err
	}
	out := make(map[roots.ID]roots.Root, len(all))
	for _, root := range all {
		out[root.ID] = root
	}
	return out, nil
}

type typeKey struct {
	t   works.TypeID
	key works.Key
}

type answer struct {
	p   works.Prepared
	err error
}

// fetch reads the record of every Work and Request with a key, up to
// Parallel at once, publishing the count done. A record the source
// doesn't have is a no_record row; a Request whose picks its record
// lacks is no_picks.
func (in *Intake) fetch(ctx context.Context, run Run, s Snapshot) (map[RowKey]*intake.Reason, error) {
	answers := in.prepareAll(ctx, run, keysOf(s))
	out := map[RowKey]*intake.Reason{}
	for _, w := range s.Works {
		if w.Key == "" {
			continue
		}
		r, err := verdict(typeKey{w.Type, w.Key}, answers)
		if err != nil {
			return nil, err
		}
		if r != nil {
			out[RowKey{WorkKind(w.Type), w.SourceID}] = r
		}
	}
	for _, q := range s.Requests {
		if q.Key == "" {
			continue
		}
		k := typeKey{q.Type, q.Key}
		r, err := verdict(k, answers)
		if err != nil {
			return nil, err
		}
		if r == nil {
			tree, _ := answers[k].p.Tree()
			detail, _ := answers[k].p.Detail()
			if _, ok := in.cfg.Parts[q.Type].Picks(q.Entity, tree, detail); !ok {
				r = intake.Because(intake.NoPicks)
			}
		}
		if r != nil {
			out[RowKey{KindRequest, q.SourceID}] = r
		}
	}
	return out, nil
}

// keysOf is each record s names once: its Works' that may come over and
// its Requests'.
func keysOf(s Snapshot) []typeKey {
	var keys []typeKey
	seen := map[typeKey]bool{}
	want := func(k typeKey) {
		if k.key != "" && !seen[k] {
			seen[k] = true
			keys = append(keys, k)
		}
	}
	for _, w := range s.Works {
		want(typeKey{w.Type, w.Key})
	}
	for _, q := range s.Requests {
		want(typeKey{q.Type, q.Key})
	}
	return keys
}

func (in *Intake) prepareAll(ctx context.Context, run Run, keys []typeKey) map[typeKey]answer {
	var (
		mu      sync.Mutex
		wg      sync.WaitGroup
		done    int
		answers = map[typeKey]answer{}
	)
	in.setProgress(run.ID, &Progress{Total: len(keys)})
	in.publish(ctx, run)
	slots := make(chan struct{}, max(in.cfg.Parallel, 1))
	for _, k := range keys {
		slots <- struct{}{}
		wg.Go(func() {
			defer func() { <-slots }()
			p, err := in.cfg.Catalog.Prepare(ctx, k.t, k.key, works.ForPreview)
			mu.Lock()
			defer mu.Unlock()
			answers[k] = answer{p, err}
			done++
			in.setProgress(run.ID, &Progress{Done: done, Total: len(keys)})
			in.publish(ctx, run)
		})
	}
	wg.Wait()
	return answers
}

// verdict is k's no_record reason, nil for a record read, or an error
// that keeps the run fetching.
func verdict(k typeKey, answers map[typeKey]answer) (*intake.Reason, error) {
	err := answers[k].err
	switch {
	case err == nil:
		return nil, nil
	case errors.Is(err, works.ErrNotFound), errors.Is(err, works.ErrRefused), errors.Is(err, works.ErrInvalid), errors.Is(err, works.ErrNotOnSource):
		return intake.Because(intake.NoRecord, "type", string(k.t), "key", string(k.key)), nil
	case errors.Is(err, works.ErrUnavailable):
		return nil, &unavailableError{t: k.t, err: err}
	}
	return nil, err
}

// defaultFolders maps each v1 folder to the root the folder check on the
// file's Node names, by its marker or as the root it lies in, when that
// root is of the folder's type; to none otherwise.
func (in *Intake) defaultFolders(ctx context.Context, run Run, s Snapshot, all map[roots.ID]roots.Root) (map[intake.FolderID]*roots.ID, error) {
	var others []storing.Other
	for _, id := range slices.SortedFunc(maps.Keys(all), func(a, b roots.ID) int { return a.Compare(b.UUID) }) {
		if all[id].Node == run.Node {
			others = append(others, storing.Other{ID: id.UUID, Path: all[id].Path})
		}
	}
	out := map[intake.FolderID]*roots.ID{}
	for _, f := range s.Folders {
		out[f.ID] = nil
		c, err := in.cfg.Folders.Check(ctx, run.Node, f.Path, storing.PurposeRoot, others)
		if err != nil {
			if rpc.Lost(err) || errors.Is(err, context.Canceled) {
				return nil, err
			}
			continue
		}
		named := c.Marker
		if named.IsZero() && c.Refusal != nil && c.Refusal.Reason == storing.ReasonInsideRoot {
			named = c.Refusal.Root
		}
		if root, ok := all[roots.ID{UUID: named}]; ok && root.ContentType == f.Type {
			out[f.ID] = &root.ID
		}
	}
	return out, nil
}

// defaultProfiles maps each v1 quality profile to its type's default
// Profile.
func defaultProfiles(ctx context.Context, r storage.Reader[file], s Snapshot) (map[intake.ProfileID]targets.ProfileID, error) {
	all, err := targets.AllProfiles(ctx, r)
	if err != nil {
		return nil, err
	}
	out := map[intake.ProfileID]targets.ProfileID{}
	for _, p := range s.Profiles {
		for _, t := range all {
			if t.Default && t.ContentType == p.Type {
				out[p.ID] = t.ID
			}
		}
	}
	return out, nil
}

// defaultPeople takes each username that is an address as its email, and
// makes v1's first admin row the Admin who chose the file.
func defaultPeople(s Snapshot, run Run) map[intake.PersonID]Choice {
	out := map[intake.PersonID]Choice{}
	you := run.CreatedBy.IsZero()
	for _, pe := range s.People {
		if pe.Admin && !you {
			out[pe.ID], you = Choice{You: true}, true
			continue
		}
		if isAddress(pe.Username) {
			out[pe.ID] = Choice{Email: pe.Username}
		}
	}
	return out
}

func plexOf(s Snapshot) *PlexServer {
	for _, c := range s.Connections {
		if c.Owner == nil && c.Type == "plex" {
			if id, _ := c.Settings["serverId"].(string); id != "" {
				return &PlexServer{ID: id, Name: c.Name}
			}
		}
	}
	return nil
}
