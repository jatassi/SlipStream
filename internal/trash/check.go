package trash

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"

	"golang.org/x/text/cases"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/targets"
)

// Compare compares the library with s, the current snapshot or a newer
// one: the whole-thing cases first (a tracked format removed and one of
// its app and name added moves to the new id, a thing gone from s is
// Removed with one whole-thing Review, and a Removed thing back in s is
// tracked again), then every tracked field, and it adds or adopts each
// format a Target newly needs. Every waiting Review is rebuilt from Base,
// the live value and s. A naming change always waits. The Plan has a Step
// only for what changes.
func (t *Trash) Compare(ctx context.Context, s *Snapshot) (Plan, error) {
	p, _, err := t.compare(ctx, s)
	return p, err
}

// compare is Compare with the world it read.
func (t *Trash) compare(ctx context.Context, s *Snapshot) (Plan, world, error) {
	w, err := t.read(ctx)
	if err != nil {
		return Plan{}, world{}, err
	}
	p := newPlanner(w, s)
	if err := p.check(); err != nil {
		return Plan{}, world{}, err
	}
	return p.plan, w, nil
}

// planner builds a Plan over w against snap.
type planner struct {
	w    world
	snap *Snapshot
	plan Plan
	// ids are each app's tracked formats by trash_id, with the ones the
	// Plan adds or adopts.
	ids map[App]map[string]formats.ID
	// adding is the Step that adds or adopts each new format, by app and
	// trash_id, so every Target needing it applies with it.
	adding map[App]map[string]int
	// owned are the trash_ids an untracked format of each app holds in
	// its pasted document: the Admin's own, whose scores aren't tracked.
	// See own for the formats a Target needed that nothing tracks now.
	owned map[App]map[string]bool
	// removed are the trash_ids of each app's formats gone from snap.
	removed map[App]map[string]bool
	// moved are each app's tracked formats that moved to a new id, old to
	// new.
	moved map[App]map[string]string
}

func newPlanner(w world, snap *Snapshot) *planner {
	p := &planner{w: w, snap: snap, plan: Plan{Snapshot: snap}}
	p.ids, p.adding, p.owned, p.removed, p.moved = byApp[formats.ID](), byApp[int](), byApp[bool](), byApp[bool](), byApp[string]()
	tracked := map[formats.ID]bool{}
	for _, tr := range w.all {
		if tr.Key.Kind == FormatKind {
			p.ids[tr.Key.App][tr.Key.Upstream] = tr.Local.Format
			p.removed[tr.Key.App][tr.Key.Upstream] = tr.Removed
			tracked[tr.Local.Format] = true
		}
	}
	for _, f := range w.formats {
		if id := sourceID(f.Source); id != "" && !tracked[f.ID] && f.Dialect != formats.SlipStream {
			p.owned[App(f.Dialect)][id] = true
		}
	}
	return p
}

func byApp[T any]() map[App]map[string]T {
	return map[App]map[string]T{Radarr: {}, Sonarr: {}}
}

// sourceID is the trash_id of a pasted document, "" for none.
func sourceID(source []byte) string {
	var w struct {
		TrashID string `json:"trash_id"`
	}
	if json.Unmarshal(source, &w) != nil {
		return ""
	}
	return w.TrashID
}

func (p *planner) check() error {
	kinds := map[Kind][]Tracking{}
	for _, tr := range p.w.all {
		kinds[tr.Key.Kind] = append(kinds[tr.Key.Kind], tr)
	}
	for _, tr := range kinds[FormatKind] {
		if err := p.format(tr, nil); err != nil {
			return err
		}
	}
	for _, tr := range kinds[TargetKind] {
		if err := p.target(tr, nil); err != nil {
			return err
		}
	}
	for _, tr := range kinds[NamingKind] {
		if err := p.naming(tr, nil); err != nil {
			return err
		}
	}
	return nil
}

// fold changes a thing's Base and live values before its compare, as a
// review choice does: b and l are copies the compare then reads.
type fold func(b, l, t Fields)

func (p *planner) add(s Step) int {
	p.plan.Steps = append(p.plan.Steps, s)
	return len(p.plan.Steps) - 1
}

// removedStep is tr gone from the snapshot: Removed, with one whole-thing
// Review, and every other field as it was.
func (p *planner) removedStep(tr Tracking) {
	next := tr
	next.Removed = true
	m := merged{base: tr.Base, waiting: []Review{{Field: ""}}}
	if s, ok := stepOf(tr, p.w.reviews[tr.ID], next, m, p.snap.Commit, false); ok {
		p.add(s)
	}
}

// movedTo is the trash_id a tracked format moved to: a format of its app
// and Base name new in the snapshot, which nothing tracks. It is "" when
// none did.
func (p *planner) movedTo(tr Tracking) string {
	var name string
	if json.Unmarshal(tr.Base["name"], &name) != nil {
		return ""
	}
	g := p.snap.Guide(tr.Key.App)
	for _, id := range slices.Sorted(maps.Keys(g.Formats)) {
		_, tracked := p.ids[tr.Key.App][id]
		if g.Formats[id].Format.Name == name && !tracked && !slices.Contains(slices.Collect(maps.Values(p.moved[tr.Key.App])), id) {
			return id
		}
	}
	return ""
}

func (p *planner) format(tr Tracking, f fold) error {
	app, g := tr.Key.App, p.snap.Guide(tr.Key.App)
	stored, ok := p.w.format(tr.Local.Format)
	if !ok {
		return fmt.Errorf("tracked Custom Format %s isn't in the library", tr.Key.Upstream)
	}
	next := tr
	theirs, ok := g.Formats[tr.Key.Upstream]
	if !ok && f == nil {
		if id := p.movedTo(tr); id != "" {
			next.Key.Upstream, theirs, ok = id, g.Formats[id], true
			p.moved[app][tr.Key.Upstream] = id
			delete(p.ids[app], tr.Key.Upstream)
			p.ids[app][id] = tr.Local.Format
		}
	}
	if !ok {
		p.removed[app][tr.Key.Upstream] = true
		p.removedStep(tr)
		return nil
	}
	next.Removed = false
	p.removed[app][next.Key.Upstream] = false
	b, l, t := maps.Clone(tr.Base), FormatFields(stored.Format), FormatFields(theirs.Format)
	if f != nil {
		f(b, l, t)
	}
	m := compare(b, l, t, rules{kind: FormatKind, refused: p.nameTaken(stored.Format)})
	changed := !fieldsEqual(m.live, FormatFields(stored.Format))
	s, ok := stepOf(tr, p.w.reviews[tr.ID], next, m, p.snap.Commit, changed)
	if !ok {
		return nil
	}
	if changed {
		live, err := liveFormat(stored.Format, m.live, theirs.Format.Conditions)
		if err != nil {
			return fmt.Errorf("merge Custom Format %s: %w", stored.Name, err)
		}
		s.Guide.ReplaceFormats = []formats.Format{live}
	}
	p.add(s)
	return nil
}

// nameTaken refuses a new name that another format of f's app holds.
func (p *planner) nameTaken(f formats.Format) func(Field, json.RawMessage) string {
	fold := cases.Fold()
	return func(field Field, v json.RawMessage) string {
		var name string
		if field != "name" || json.Unmarshal(v, &name) != nil {
			return ""
		}
		for _, o := range p.w.formats {
			if o.ID != f.ID && o.Dialect == f.Dialect && fold.String(o.Name) == fold.String(name) {
				return fmt.Sprintf("Another Custom Format is named %s.", o.Name)
			}
		}
		return ""
	}
}

// own reports whether a Target's fields for the format with trash_id id
// are the Admin's own, never applied and never waiting: an untracked
// format of app holds id in its pasted document, or base needs id and
// nothing tracks it any more, since the Admin kept it as their own or
// deleted it.
func (p *planner) own(app App, base Fields, id string) bool {
	_, tracked := p.ids[app][id]
	return p.owned[app][id] || !tracked && base[Field("format:"+id)] != nil
}

// fieldFormat is the trash_id a Target's score: or format: field names.
func fieldFormat(f Field) (string, bool) {
	if id, ok := strings.CutPrefix(string(f), "score:"); ok {
		return id, true
	}
	return strings.CutPrefix(string(f), "format:")
}

// renamed is a Target's Base with its fields of each moved format under
// the new id.
func (p *planner) renamed(app App, base Fields) Fields {
	out := Fields{}
	for f, v := range base {
		if id, ok := fieldFormat(f); ok {
			if to, ok := p.moved[app][id]; ok {
				f = Field(strings.Replace(string(f), id, to, 1))
			}
		}
		out[f] = v
	}
	return out
}

// targetFields are a Target's fields with one format:<trash_id> field for
// each format it needs, so a format it needs is a value like any other:
// one the Admin deleted stays deleted, and a new one is added.
func targetFields(s targets.Spec, scores map[string]int, needs []string) Fields {
	out := TargetFields(s, scores)
	for _, id := range needs {
		out[Field("format:"+id)] = canonical(true)
	}
	return out
}

// liveTarget is a Target's live fields: each tracked format's score, and a
// format: field for each format of needs the library tracks.
func (p *planner) liveTarget(app App, t targets.Target, needs []string) Fields {
	byID := map[formats.ID]string{}
	for id, local := range p.ids[app] {
		byID[local] = id
	}
	scores := map[string]int{}
	for local, n := range t.Scores.Formats {
		if id, ok := byID[local]; ok {
			scores[id] = n
		}
	}
	var held []string
	for _, id := range needs {
		if _, ok := p.ids[app][id]; ok {
			held = append(held, id)
		}
	}
	return targetFields(t.Spec(), scores, held)
}

func neededIn(fss ...Fields) []string {
	var out []string
	for _, fs := range fss {
		for f := range fs {
			if id, ok := strings.CutPrefix(string(f), "format:"); ok {
				out = append(out, id)
			}
		}
	}
	slices.Sort(out)
	return slices.Compact(out)
}

func (p *planner) target(tr Tracking, f fold) error {
	app, g := tr.Key.App, p.snap.Guide(tr.Key.App)
	live, ok := p.w.target(tr.Local.Target)
	if !ok {
		return fmt.Errorf("tracked Target %s isn't in the library", tr.Key.Upstream)
	}
	if _, ok := g.QualityProfiles[tr.Key.Upstream]; !ok {
		p.removedStep(tr)
		return nil
	}
	pick := g.Settled(tr.Key.Upstream, *tr.Pick)
	theirs, err := g.Target(tr.Key.Upstream, pick)
	if err != nil {
		return fmt.Errorf("translate Target %s: %w", live.Name, err)
	}
	next := tr
	next.Removed, next.Pick = false, &pick
	base, t := p.renamed(app, tr.Base), theirs.fields()
	b := maps.Clone(base)
	was := p.liveTarget(app, live, neededIn(b, t))
	l := maps.Clone(was)
	frozen := func(field Field) bool {
		id, ok := fieldFormat(field)
		return ok && (p.own(app, base, id) || p.removed[app][id])
	}
	if f != nil {
		f(b, l, t)
		for field := range union(b, l, base, was) {
			if frozen(field) {
				set(b, field, base[field])
				set(l, field, was[field])
			}
		}
	}
	m := compare(b, l, t, rules{kind: TargetKind, frozen: frozen})
	changed := !fieldsEqual(m.live, was)
	s, ok := stepOf(tr, p.w.reviews[tr.ID], next, m, p.snap.Commit, changed)
	if !ok {
		return nil
	}
	s, into, newly, err := p.needs(app, s, neededIn(m.live), false)
	if err != nil {
		return err
	}
	if changed {
		spec, err := liveSpec(live.Spec(), m.live, p.ids[app])
		if err != nil {
			return fmt.Errorf("merge Target %s: %w", live.Name, err)
		}
		s.Guide.UpdateTargets = []targets.GuideTarget{{ID: live.ID, Spec: spec}}
	}
	i := p.joinSteps(s, into)
	for _, id := range newly {
		p.adding[app][id] = i
	}
	return nil
}

// needs folds into s a Step for each format of ids the library doesn't
// hold yet, through need. It answers s, the Steps already adding the
// others, and the trash_ids s adds.
func (p *planner) needs(app App, s Step, ids []string, bySource bool) (out Step, into []int, newly []string, err error) {
	for _, id := range ids {
		if _, held := p.ids[app][id]; held {
			if i, ok := p.adding[app][id]; ok && !slices.Contains(into, i) {
				into = append(into, i)
			}
			continue
		}
		fs, err := p.need(app, p.snap.Guide(app).Formats[id], bySource)
		if err != nil {
			return Step{}, nil, nil, err
		}
		s = s.with(fs)
		newly = append(newly, id)
	}
	return s, into, newly, nil
}

// joinSteps adds s to the Plan, folded into the Steps of into, which add
// formats s needs, so they apply or hold together. It answers s's index.
func (p *planner) joinSteps(s Step, into []int) int {
	if len(into) == 0 {
		return p.add(s)
	}
	slices.Sort(into)
	first := into[0]
	p.plan.Steps[first] = p.plan.Steps[first].with(s)
	for k := len(into) - 1; k > 0; k-- {
		gone := into[k]
		p.plan.Steps[first] = p.plan.Steps[first].with(p.plan.Steps[gone])
		p.plan.Steps = slices.Delete(p.plan.Steps, gone, gone+1)
		for _, adding := range p.adding {
			for id, i := range adding {
				switch {
				case i == gone:
					adding[id] = first
				case i > gone:
					adding[id] = i - 1
				}
			}
		}
	}
	return first
}

// fields are t's fields with one format: field per format it needs.
func (t Target) fields() Fields {
	needs := make([]string, len(t.Formats))
	for i, f := range t.Formats {
		needs[i] = f.TrashID
	}
	return targetFields(t.Spec, t.Scores, needs)
}

// need is the Step that starts tracking theirs, a format a Target newly
// needs: a held format of its app whose pasted document has its trash_id
// when bySource, else one of its name, else a new one. A format matched by
// trash_id takes its Base from its pasted document and compares against
// the snapshot, so only real edits read "Changed here". One matched by
// name takes Base from the snapshot.
func (p *planner) need(app App, theirs Format, bySource bool) (Step, error) {
	fold := cases.Fold()
	var match *targets.StoredFormat
	for i, f := range p.w.formats {
		if f.Dialect != app.Dialect() || slices.Contains(slices.Collect(maps.Values(p.ids[app])), f.ID) {
			continue
		}
		if bySource && sourceID(f.Source) == theirs.TrashID {
			match = &p.w.formats[i]
			break
		}
		if match == nil && fold.String(f.Name) == fold.String(theirs.Format.Name) {
			match = &p.w.formats[i]
		}
	}
	tr := Tracking{ID: NewTrackingID(), Key: Key{App: app, Kind: FormatKind, Upstream: theirs.TrashID}}
	t := FormatFields(theirs.Format)
	var s Step
	switch {
	case match == nil:
		added := theirs.Format
		added.ID = targets.NewFormatID()
		tr.Local.Format = added.ID
		s = Step{Keys: []Key{tr.Key}, Guide: targets.Guide{AddFormats: []formats.Format{added}}}
		s.applied = []row{{tracking: withBase(tr, t, p.snap.Commit)}}
	case bySource && sourceID(match.Source) == theirs.TrashID:
		tr.Local.Format = match.ID
		pasted, err := formats.Paste(match.Source)
		if err != nil {
			return Step{}, fmt.Errorf("read Custom Format %s's pasted document: %w", match.Name, err)
		}
		l := FormatFields(match.Format)
		m := compare(FormatFields(pasted[0]), l, t, rules{kind: FormatKind, refused: p.nameTaken(match.Format)})
		s, _ = stepOf(Tracking{}, nil, tr, m, p.snap.Commit, true)
		if !fieldsEqual(m.live, l) {
			live, err := liveFormat(match.Format, m.live, theirs.Format.Conditions)
			if err != nil {
				return Step{}, fmt.Errorf("merge Custom Format %s: %w", match.Name, err)
			}
			s.Guide.ReplaceFormats = []formats.Format{live}
		}
	default:
		tr.Local.Format = match.ID
		s = Step{Keys: []Key{tr.Key}, applied: []row{{tracking: withBase(tr, t, p.snap.Commit)}}}
	}
	s.held = nil
	p.ids[app][theirs.TrashID] = tr.Local.Format
	return s, nil
}

func withBase(tr Tracking, base Fields, commit string) Tracking {
	tr.Base, tr.Commit = base, commit
	return tr
}

// namingTheirs is the template TRaSH Guides' naming key sets for naming
// field field, as SlipStream's: a folder through naming.FolderFromTRaSH,
// and a file through naming.FromTRaSH, a movie file with its variant's
// folder. It is false for a key the snapshot lacks.
func namingTheirs(g *Guide, key, field string) (template string, ok bool, err error) {
	text, ok := g.Naming[key]
	if !ok {
		return "", false, nil
	}
	if !strings.HasPrefix(field, "file.") {
		return naming.FolderFromTRaSH(text), true, nil
	}
	var folder string
	if section, variant, _ := strings.Cut(key, "."); section == "file" {
		if variant == "standard" {
			variant = "default"
		}
		folder = g.Naming["folder."+variant]
	}
	_, file, err := naming.FromTRaSH(g.App.Dialect(), folder, text)
	return file, true, err
}

func templateFields(text string, ok bool) Fields {
	if !ok {
		return Fields{}
	}
	return Fields{"template": canonical(text)}
}

func (p *planner) naming(tr Tracking, f fold) error {
	theirs, ok, err := namingTheirs(p.snap.Guide(tr.Key.App), tr.Key.Upstream, tr.Local.Naming.Field)
	if err != nil {
		return fmt.Errorf("TRaSH Guides' naming %s: %w", tr.Key.Upstream, err)
	}
	if !ok {
		p.removedStep(tr)
		return nil
	}
	next := tr
	next.Removed = false
	key := tr.Local.Naming
	text, has := p.w.templates[key.ContentType][key.Field]
	was := templateFields(text, has)
	b, l, t := maps.Clone(tr.Base), maps.Clone(was), templateFields(theirs, true)
	if f != nil {
		f(b, l, t)
	}
	m := compare(b, l, t, rules{kind: NamingKind})
	changed := !fieldsEqual(m.live, was)
	s, ok := stepOf(tr, p.w.reviews[tr.ID], next, m, p.snap.Commit, changed)
	if !ok {
		return nil
	}
	if changed {
		s.names = []namingSave{{contentType: key.ContentType, patch: patchOf(key, m.live["template"])}}
	}
	p.add(s)
	return nil
}
