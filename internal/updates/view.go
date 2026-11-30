package updates

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// View is GET /updates: the lead and every fact the section shows, read
// once.
type View struct {
	Lead    LeadState
	Actions []LeadAction
	Self    Self
	// Candidate is the version Update now installs. KeyID is the key that
	// verified this version's files, empty when no update installed it.
	Candidate *Candidate
	KeyID     string
	WhatsNew  []WhatsNew
	Nodes     []NodeFacts
	Rows      []Row
	Run       *RunView
	// Back is the version Roll back returns to; Unavailable says why it
	// isn't offered while Back is nil.
	Back        *semver.Version
	Unavailable RollbackReason
	Check       FeedState
}

type WhatsNew struct {
	Version   semver.Version
	Published time.Time
	Notes     []Block
}

func (u *Updates) View(ctx context.Context) (View, error) {
	f, g, err := u.leadFacts(ctx)
	if err != nil {
		return View{}, err
	}
	v := View{Self: f.Self, Candidate: f.Candidate, Nodes: f.Nodes, Rows: f.Rows, Run: f.Run, Back: f.Back, Unavailable: g.unavailable, Check: f.Check}
	v.Lead, v.Actions = Lead(f)
	v.KeyID = string(g.rows[f.Self.Version.String()].KeyID)
	for _, k := range whatsNew(f, g.known, v.Lead) {
		v.WhatsNew = append(v.WhatsNew, WhatsNew{Version: k.Version, Published: k.Published, Notes: Notes(g.rows[k.Version.String()].Notes)})
	}
	return v, nil
}

// whatsNew is every version after this one up to the candidate, or, the
// day of an install, the versions it installed; newest first.
func whatsNew(f LeadFacts, known []Known, lead LeadState) []Known {
	if f.Candidate != nil {
		return f.Candidate.Notes
	}
	if _, ok := lead.(UpdatedToday); !ok {
		return nil
	}
	var out []Known
	for _, k := range known {
		if f.Latest.From.Less(k.Version) && !f.Latest.To.Less(k.Version) {
			out = append(out, k)
		}
	}
	slices.SortFunc(out, func(a, b Known) int { return b.Version.Compare(a.Version) })
	return out
}

type gathered struct {
	rows        map[string]db.UpdatesVersion
	known       []Known
	unavailable RollbackReason
}

func (u *Updates) leadFacts(ctx context.Context) (LeadFacts, gathered, error) {
	f := LeadFacts{Self: u.cfg.Self, Install: u.cfg.Install, Now: u.cfg.Clock()}
	g := gathered{rows: map[string]db.UpdatesVersion{}}
	run, err := u.runView()
	if err != nil {
		return f, g, err
	}
	f.Run = run
	if f.NextWindow, err = u.cfg.Tasks.Next(ctx, InstallTaskID); err != nil {
		return f, g, err
	}
	if err := u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return u.readFacts(ctx, r, &f, &g)
	}); err != nil {
		return f, g, err
	}
	for i, n := range f.Nodes {
		if n.Self && run != nil {
			f.Nodes[i].Run, f.Nodes[i].Want = run, run.To
		}
		f.Rows = append(f.Rows, RowOf(f.Nodes[i]))
	}
	src := u.offerSource()
	src.Fetch = nil
	offer, err := Offer(ctx, src)
	if err != nil {
		return f, g, err
	}
	if offer.Offered {
		f.Back = &offer.Version
	}
	g.unavailable = offer.Reason
	return f, g, nil
}

// readFacts is the lead's facts library.db holds, and each Node's facts.
func (u *Updates) readFacts(ctx context.Context, r storage.Reader[storage.Library], f *LeadFacts, g *gathered) error {
	q := db.New(r)
	row, err := storedSettings(ctx, r)
	if err != nil {
		return err
	}
	f.Settings = settingsOf(row)
	if c, ok, err := u.candidateIn(ctx, r, Admin); err != nil {
		return err
	} else if ok {
		f.Candidate = &c
	}
	versions, err := q.Versions(ctx)
	if err != nil {
		return err
	}
	for _, row := range versions {
		g.rows[row.Version] = row
		g.known = append(g.known, knownOf(row))
	}
	if f.Latest, err = latest(ctx, q); err != nil {
		return err
	}
	s, err := q.State(ctx)
	if err != nil && !errors.Is(err, storage.ErrNoRows) {
		return err
	}
	f.Check, f.Space = u.feedOf(s), shortfallOf(s)
	if f.Reconciling, err = u.cfg.Reconciling(ctx, r); err != nil {
		return err
	}
	if f.Converting, err = u.cfg.Converting(ctx, r); err != nil {
		return err
	}
	every, err := u.cfg.Tasks.EveryIn(ctx, r, InstallTaskID)
	if err != nil {
		return err
	}
	f.WindowDays = windowDays(every)
	f.Nodes, err = u.Nodes(ctx, r)
	return err
}

// runView is the run the loop owns, or, once a new process resumed it,
// its record's stages.
func (u *Updates) runView() (*RunView, error) {
	u.mu.Lock()
	if a := u.run; a != nil {
		r := &RunView{From: a.From, To: a.To, Cause: a.Cause, Steps: slices.Clone(a.steps), Jobs: slices.Clone(a.jobs)}
		u.mu.Unlock()
		return r, nil
	}
	u.mu.Unlock()
	op, _, err := u.cfg.Dir.Read()
	if err != nil {
		return nil, err
	}
	rec, ok := op.(*lifecycle.Update)
	if !ok {
		return nil, nil
	}
	r := &RunView{From: semver.MustParse(rec.From), To: semver.MustParse(rec.To), Cause: rec.Cause}
	for _, s := range []struct {
		stage lifecycle.UpdateStage
		step  RunStep
	}{
		{lifecycle.Quiescing, StepFinishingJobs}, {lifecycle.Swapping, StepRestart}, {lifecycle.Trial, StepStartupCheck},
	} {
		if at, ok := rec.At[s.stage]; ok {
			r.Steps = append(r.Steps, Stepped{Step: s.step, At: at})
		}
	}
	return r, nil
}

func knownOf(row db.UpdatesVersion) Known {
	k := Known{
		Version: semver.MustParse(row.Version), Channel: manifest.Channel(row.Channel), Published: row.PublishedAt.Time(),
		Skipped: !row.SkippedAt.IsZero(), Pulled: !row.PulledAt.IsZero(),
	}
	if !row.HeldAt.IsZero() {
		held := row.HeldAt.Time()
		k.HeldAt = &held
	}
	return k
}

func latest(ctx context.Context, q *db.Queries) (*RunRow, error) {
	row, err := q.ViewLatestRun(ctx)
	if errors.Is(err, storage.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	r := &RunRow{From: semver.MustParse(row.FromVersion), To: semver.MustParse(row.ToVersion), Cause: lifecycle.UpdateCause(row.Cause), Ended: row.EndedAt.Time()}
	if row.Reason != nil {
		r.Reason = lifecycle.RollbackReason(*row.Reason)
	}
	return r, nil
}

func (u *Updates) feedOf(s db.UpdatesState) FeedState {
	return FeedState{
		LastOK: s.LastOkAt.Time(), FailingSince: s.FailingSince.Time(),
		Failing: s.Failures >= int64(u.cfg.Timings.CheckFailures), Limited: s.LimitedUntil.Time().After(u.cfg.Clock()),
	}
}

func shortfallOf(s db.UpdatesState) *Shortfall {
	if s.SpaceVersion == nil {
		return nil
	}
	return &Shortfall{Version: semver.MustParse(*s.SpaceVersion), Bytes: *s.SpaceShort, Folder: *s.SpaceFolder, At: s.SpaceAt.Time()}
}

func windowDays(every *int64) int {
	if every == nil {
		return int(InstallDays.Default / (24 * time.Hour))
	}
	return int(time.Duration(*every) * time.Second / (24 * time.Hour))
}
