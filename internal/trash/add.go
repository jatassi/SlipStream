package trash

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"golang.org/x/text/cases"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Adding is a quality profile to add as a Target.
type Adding struct {
	App            App
	QualityProfile string
	// Name is the Target's name, "" for the one Target.Name picks.
	Name string
	// Groups and Optional are the Custom Format groups picked and the
	// formats picked one at a time inside them, by trash_id.
	Groups, Optional []string
	// Profiles get the Target at the top, downloaded. Each is of a Content
	// Type that reads App's data.
	Profiles []targets.ProfileID
}

// Added is a Target an addition creates.
type Added struct {
	ID   targets.TargetID
	Name string
	// from is the name of the quality profile it was added from.
	from string
}

// TrackedError is a quality profile already added, as the Target Name.
type TrackedError struct {
	Target targets.TargetID
	Name   string
}

func (e *TrackedError) Error() string {
	return "the quality profile is already the Target " + e.Name
}

// ErrProfileApp is a Profile of a Content Type that doesn't read the app
// the quality profile was written for.
var ErrProfileApp = errors.New("the Profile's Content Type doesn't read that app's quality profiles")

// AddTarget adds a quality profile as a Target with the formats it needs,
// in one Guide whose Write also starts tracking them: each needed format
// a held one of its app whose pasted document has its trash_id, else one
// of its name, else a new one. A quality profile already added is a
// *TrackedError, and one the current snapshot lacks ErrNotInSnapshot.
func (t *Trash) AddTarget(ctx context.Context, by identity.Admin, a Adding, m files.Mode) (Added, files.Impact, error) {
	w, err := t.read(ctx)
	if err != nil {
		return Added{}, files.Impact{}, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return Added{}, files.Impact{}, err
	}
	for _, id := range a.Profiles {
		i := slices.IndexFunc(w.profiles, func(p targets.Profile) bool { return p.ID == id })
		if i < 0 {
			return Added{}, files.Impact{}, targets.ErrNoProfile
		}
		if app, ok := t.AppOf(w.profiles[i].ContentType); !ok || app != a.App {
			return Added{}, files.Impact{}, ErrProfileApp
		}
	}
	p := newPlanner(w, snap)
	added, err := p.addTarget(a, w.names())
	if err != nil {
		return Added{}, files.Impact{}, err
	}
	impact, err := t.Save(ctx, by, p.plan, t.recordingAdded(m, by, []Added{added}), nil)
	return added, impact, err
}

// recordingAdded is m recording, in its Write, each Target of added as
// added from TRaSH Guides by by.
func (t *Trash) recordingAdded(m files.Mode, by identity.Admin, added []Added) files.Mode {
	m.Also = func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, a := range added {
			if err := AddedRow.Record(ctx, tx, t.cfg.History, AddedFacts{Target: a.Name, QualityProfile: a.from, By: actorOf(by)}); err != nil {
				return err
			}
		}
		return nil
	}
	return m
}

func actorOf(by identity.Admin) entry.Actor {
	a, ok := by.Account()
	if !ok {
		return entry.Actor{APIKey: true}
	}
	return entry.Actor{Name: a.Profile().DisplayName}
}

func (w world) names() []string {
	out := make([]string, len(w.targets))
	for i, t := range w.targets {
		out[i] = t.Name
	}
	return out
}

// addTarget adds a's Target to the Plan, named among taken.
func (p *planner) addTarget(a Adding, taken []string) (Added, error) {
	g := p.snap.Guide(a.App)
	if g == nil {
		return Added{}, fmt.Errorf("TRaSH Guides has no app %q", a.App)
	}
	key := Key{App: a.App, Kind: TargetKind, Upstream: a.QualityProfile}
	if i := slices.IndexFunc(p.w.all, func(tr Tracking) bool { return tr.Key == key }); i >= 0 {
		target, _ := p.w.target(p.w.all[i].Local.Target)
		return Added{}, &TrackedError{Target: target.ID, Name: target.Name}
	}
	if _, ok := g.QualityProfiles[a.QualityProfile]; !ok {
		return Added{}, ErrNotInSnapshot
	}
	pick := g.Settled(a.QualityProfile, Pick{Groups: a.Groups, Optional: a.Optional})
	theirs, err := g.Target(a.QualityProfile, pick)
	if err != nil {
		return Added{}, err
	}
	ids := make([]string, len(theirs.Formats))
	for i, f := range theirs.Formats {
		ids[i] = f.TrashID
	}
	s, into, newly, err := p.needs(a.App, Step{}, ids, true)
	if err != nil {
		return Added{}, err
	}
	spec := theirs.Spec
	spec.Name = a.Name
	if spec.Name == "" {
		spec.Name = theirs.Name(taken)
	}
	spec.Scores.Formats = map[formats.ID]int{}
	for id, n := range theirs.Scores {
		spec.Scores.Formats[p.ids[a.App][id]] = n
	}
	added := Added{ID: targets.NewTargetID(), Name: spec.Name, from: theirs.QualityProfile.Name}
	s.Guide.CreateTargets = append(s.Guide.CreateTargets, targets.GuideTarget{ID: added.ID, Spec: spec})
	for _, profile := range a.Profiles {
		s.Guide.Enter = append(s.Guide.Enter, targets.Placement{Profile: profile, Target: added.ID})
	}
	tr := Tracking{ID: NewTrackingID(), Key: key, Local: Local{Target: added.ID}, Pick: &pick}
	s.Keys = append(s.Keys, key)
	s.applied = append(s.applied, row{tracking: withBase(tr, theirs.fields(), p.snap.Commit)})
	i := p.joinSteps(s, into)
	for _, id := range newly {
		p.adding[a.App][id] = i
	}
	return added, nil
}

// leaveStarter takes the starter Target out of each replaced Profile and
// deletes it when no other Profile holds it, answering the Target names
// still taken.
func (w world) leaveStarter(replaced map[targets.ProfileID]bool) (g targets.Guide, taken []string) {
	taken = w.names()
	if w.starter == nil {
		return g, taken
	}
	kept := false
	for _, pr := range w.profiles {
		holds := slices.ContainsFunc(pr.Entries, func(e targets.Entry) bool { return e.Target == *w.starter })
		switch {
		case holds && replaced[pr.ID]:
			g.Leave = append(g.Leave, targets.Placement{Profile: pr.ID, Target: *w.starter})
		case holds:
			kept = true
		}
	}
	if starter, ok := w.target(*w.starter); ok && !kept && len(g.Leave) > 0 {
		g.DeleteTargets = []targets.TargetID{starter.ID}
		fold := cases.Fold()
		taken = slices.DeleteFunc(taken, func(n string) bool { return fold.String(n) == fold.String(starter.Name) })
	}
	return g, taken
}

// FirstRunRow is one kind of media in first-run setup: the quality
// profile its Target comes from, "" to keep SlipStream's starter Target,
// and the Target's name, "" for the one Target.Name picks.
type FirstRunRow struct {
	ContentType    works.TypeID
	QualityProfile string
	Name           string
}

// FirstRun saves first-run setup's TRaSH Guides step as one Guide: it
// takes the starter Target out of each default Profile a row replaces,
// deletes it if no Profile still holds it, adds each row's Target with
// TRaSH Guides' default groups to its type's default Profile, and sets
// TRaSH Guides' file names for names on every type a row names, unless
// names is nil. Then it runs the check, which applies anything newer than
// the snapshot it read.
func (t *Trash) FirstRun(ctx context.Context, by identity.Admin, rows []FirstRunRow, names *Variant, m files.Mode) ([]Added, files.Impact, error) {
	w, err := t.read(ctx)
	if err != nil {
		return nil, files.Impact{}, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return nil, files.Impact{}, err
	}
	p := newPlanner(w, snap)
	out, err := p.firstRun(t, rows, names)
	if err != nil {
		return nil, files.Impact{}, err
	}
	impact, err := t.Save(ctx, by, p.plan, t.recordingAdded(m, by, out), nil)
	if err != nil || m.Preview {
		return out, impact, err
	}
	t.cfg.Tasks.Soon(TaskID)
	return out, impact, nil
}

func (p *planner) firstRun(t *Trash, rows []FirstRunRow, names *Variant) ([]Added, error) {
	defaults := map[works.TypeID]targets.ProfileID{}
	for _, pr := range p.w.profiles {
		if pr.Default {
			defaults[pr.ContentType] = pr.ID
		}
	}
	replaced := map[targets.ProfileID]bool{}
	for _, r := range rows {
		if _, ok := t.AppOf(r.ContentType); !ok {
			return nil, ErrNoTRaSH
		}
		if r.QualityProfile != "" {
			replaced[defaults[r.ContentType]] = true
		}
	}
	lead, taken := p.w.leaveStarter(replaced)
	p.add(Step{Guide: lead})
	var out []Added
	for _, r := range rows {
		if r.QualityProfile == "" {
			continue
		}
		app, _ := t.AppOf(r.ContentType)
		pick := p.snap.Guide(app).DefaultPick(r.QualityProfile)
		a, err := p.addTarget(Adding{
			App: app, QualityProfile: r.QualityProfile, Name: r.Name, Groups: pick.Groups, Optional: pick.Optional,
			Profiles: []targets.ProfileID{defaults[r.ContentType]},
		}, taken)
		if err != nil {
			return nil, err
		}
		taken = append(taken, a.Name)
		out = append(out, a)
	}
	for _, r := range rows {
		if names == nil {
			break
		}
		if _, err := p.fileNames(t, r.ContentType, names); err != nil {
			return nil, err
		}
	}
	return out, nil
}
