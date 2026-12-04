package trash_test

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/trash"
)

func bundled(t *testing.T) *trash.Snapshot {
	t.Helper()
	s, err := trash.Bundled()
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestOfferedGroupsAndOrder(t *testing.T) {
	s := bundled(t)
	want := map[trash.App][]string{
		trash.Radarr: {"Standard", "Anime", "French", "German"},
		trash.Sonarr: {"Standard", "Anime", "German"},
	}
	for _, app := range trash.Apps() {
		var groups []string
		for _, o := range s.Guide(app).Offered() {
			groups = append(groups, o.Group)
			if !slices.IsSortedFunc(o.QualityProfiles, func(a, b trash.QualityProfile) int { return strings.Compare(a.Name, b.Name) }) {
				t.Errorf("%s %s isn't sorted by name", app, o.Group)
			}
			for _, p := range o.QualityProfiles {
				if p.Private {
					t.Errorf("%s offers the private quality profile %s", app, p.Name)
				}
			}
		}
		if !slices.Equal(groups, want[app]) {
			t.Errorf("%s offers the groups %q, want %q", app, groups, want[app])
		}
	}
}

func TestRecommendedIsOfferedFromTheDefaultPublicGuide(t *testing.T) {
	s := bundled(t)
	for app, name := range map[trash.App]string{trash.Radarr: "HD Bluray + WEB", trash.Sonarr: "WEB-1080p"} {
		p, ok := offered(s.Guide(app))[trash.Recommended(app)]
		if !ok || p.Name != name || p.Group != 1 {
			t.Errorf("%s recommends %+v, want the offered group-1 %s", app, p, name)
		}
	}
}

func offered(g *trash.Guide) map[string]trash.QualityProfile {
	out := map[string]trash.QualityProfile{}
	for _, o := range g.Offered() {
		for _, p := range o.QualityProfiles {
			out[p.TrashID] = p
		}
	}
	return out
}

// TestQualitiesReadAsTheParserReadsThem holds spec step 2: every TRaSH
// quality reads as the SlipStream quality of its name, but these, and
// only Unknown reads as none.
func TestQualitiesReadAsTheParserReadsThem(t *testing.T) {
	differ := map[string]release.Quality{
		"WEBDL-480p": release.SDTV, "Bluray-480p": release.SDTV, "Bluray-576p": release.SDTV,
		"DVD-R": release.DVDQuality, "DVDSCR": release.DVDQuality, "REGIONAL": release.DVDQuality,
		"Raw-HD": release.HDTV1080p, "BR-DISK": release.Bluray1080p,
		"TELESYNC": release.CAM, "TELECINE": release.CAM, "WORKPRINT": release.CAM,
		"Bluray-1080p Remux": release.Remux1080p, "Bluray-2160p Remux": release.Remux2160p,
	}
	byName := map[string]release.Quality{}
	for _, q := range release.Qualities() {
		byName[q.Info().Name] = q
	}
	s := bundled(t)
	for _, app := range trash.Apps() {
		for _, name := range qualityNames(s.Guide(app)) {
			want, ok := differ[name]
			if !ok {
				want, ok = byName[name]
			}
			ok = ok && name != "Unknown"
			got, gotOK := trash.QualityOf(app, name)
			if got != want || gotOK != ok {
				t.Errorf("%s %s reads as %v, %t, want %v, %t", app, name, got, gotOK, want, ok)
			}
		}
	}
}

func qualityNames(g *trash.Guide) []string {
	var names []string
	for _, p := range g.QualityProfiles {
		for _, it := range p.Items {
			names = append(names, it.Qualities...)
		}
	}
	slices.Sort(names)
	return slices.Compact(names)
}

func TestHDBlurayWEB(t *testing.T) {
	g := bundled(t).Guide(trash.Radarr)
	id := trash.Recommended(trash.Radarr)
	got, err := g.Target(id, g.DefaultPick(id))
	if err != nil {
		t.Fatal(err)
	}
	s := got.Spec
	wantTiers := [][]release.Quality{{release.Bluray1080p}, {release.WEBRip1080p, release.WEBDL1080p}, {release.Bluray720p}}
	if !slices.EqualFunc(s.Tiers, wantTiers, slices.Equal) || s.Cutoff != release.Bluray1080p {
		t.Errorf("tiers %v cut off at %v, want %v cut off at Bluray-1080p", s.Tiers, s.Cutoff, wantTiers)
	}
	if s.Scores.Minimum != 0 || s.Scores.UpgradeUntil != 10000 || s.Scores.Increment != 1 || s.Propers != targets.DontPrefer {
		t.Errorf("scores %+v and propers %v, want 0, 10000, 1 and don't prefer", s.Scores, s.Propers)
	}
	if l := s.Filters.Language; l.Mode != targets.Only || !slices.Equal(l.Values, []release.Language{release.Original}) {
		t.Errorf("language filter %+v, want only the original language", l)
	}
	if size := s.Sizes[release.Bluray1080p]; size.Min != 50.8 || size.Max != nil {
		t.Errorf("Bluray-1080p size %+v, want 50.8 and no maximum", size)
	}
	if !slices.Equal(got.Unrefused, []trash.Unrefused{{Name: "BR-DISK", Quality: release.Bluray1080p}}) {
		t.Errorf("unrefused %+v, want BR-DISK as Bluray-1080p", got.Unrefused)
	}
	if !slices.Equal(got.LeftOut, []string{"Unknown"}) {
		t.Errorf("left out %q, want Unknown", got.LeftOut)
	}
	scores := map[string]int{}
	for _, f := range got.Formats {
		scores[f.Format.Name] = got.Scores[f.TrashID]
	}
	for name, want := range map[string]int{"HD Bluray Tier 01": 1800, "Repack3": 7, "BR-DISK": -10000, "x265 (HD)": -10000, "AMZN": 0} {
		if n, ok := scores[name]; !ok || n != want {
			t.Errorf("%s scores %d (needed %t), want %d", name, n, ok, want)
		}
	}
	for _, name := range []string{"x265 (no HDR/DV)", "No-RlsGroup", "IMAX"} {
		if _, ok := scores[name]; ok {
			t.Errorf("TRaSH Guides' default pick needs %s, which it doesn't tick", name)
		}
	}
}

func TestWEB1080p(t *testing.T) {
	g := bundled(t).Guide(trash.Sonarr)
	id := trash.Recommended(trash.Sonarr)
	got, err := g.Target(id, trash.Pick{})
	if err != nil {
		t.Fatal(err)
	}
	s := got.Spec
	if !slices.EqualFunc(s.Tiers, [][]release.Quality{{release.WEBRip1080p, release.WEBDL1080p}}, slices.Equal) {
		t.Errorf("tiers %v, want WEB 1080p alone", s.Tiers)
	}
	if s.Filters.Language.Mode != targets.Any {
		t.Errorf("language filter %+v, want none", s.Filters.Language)
	}
	if size := s.Sizes[release.WEBDL1080p]; size.Min != 15 || size.Max != nil {
		t.Errorf("WEBDL-1080p size %+v, want series.json's 15 and no maximum", size)
	}
	if len(got.Formats) != 7 || got.Scores["d0c516558625b04b363fa6c5c2c7cfd4"] != 1600 {
		t.Errorf("no groups picked needs %d formats with WEB Scene at %d, want the 7 formatItems with WEB Scene at 1600", len(got.Formats), got.Scores["d0c516558625b04b363fa6c5c2c7cfd4"])
	}
}

func TestNameTakesTheResolutionThenTheQualityProfilesName(t *testing.T) {
	g := bundled(t).Guide(trash.Sonarr)
	got, err := g.Target(trash.Recommended(trash.Sonarr), trash.Pick{})
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		taken []string
		want  string
	}{
		{nil, "1080p"},
		{[]string{"2160p"}, "1080p"},
		{[]string{"1080P"}, "WEB-1080p"},
		{[]string{"1080p", "web-1080p"}, "WEB-1080p 2"},
		{[]string{"1080p", "WEB-1080p", "WEB-1080p 2"}, "WEB-1080p 3"},
	} {
		if name := got.Name(c.taken); name != c.want {
			t.Errorf("Name(%q) = %q, want %q", c.taken, name, c.want)
		}
	}
}

// TestSizesTakeTheirOwnRowElseTheWidest holds spec step 7: a quality takes
// the row of its own name, else the lowest minimum and highest maximum of
// the rows that read as it, a ceiling is no maximum, and a quality the
// file doesn't list keeps its floor.
func TestSizesTakeTheirOwnRowElseTheWidest(t *testing.T) {
	g := *bundled(t).Guide(trash.Sonarr)
	g.Sizes = map[string]trash.Sizes{"sizes": {TrashID: "sizes", Qualities: []trash.QualitySize{
		{Quality: "WEBDL-480p", Min: 2, Max: 20},
		{Quality: "Bluray-576p", Min: 1, Max: 10},
		{Quality: "DVD", Min: 3, Max: 30},
		{Quality: "WEBRip-720p", Min: 9, Max: 1000},
	}}}
	g.QualityProfiles = map[string]trash.QualityProfile{"test": {
		TrashID: "test", Name: "Test", Cutoff: "All", UpgradeAllowed: true, ScoreSet: "default", SizesID: "sizes",
		Items: []trash.QualityItem{{Name: "All", Allowed: true, Qualities: []string{"WEBRip-720p", "DVD", "WEBDL-480p", "WEBDL-720p"}}},
	}}
	got, err := g.Target("test", trash.Pick{})
	if err != nil {
		t.Fatal(err)
	}
	ptr := func(f float64) *float64 { return &f }
	want := map[release.Quality]targets.Size{
		release.SDTV:       {Min: 1, Max: ptr(20)},
		release.DVDQuality: {Min: 3, Max: ptr(30)},
		release.WEBRip720p: {Min: 9},
	}
	if len(got.Spec.Sizes) != len(want) {
		t.Errorf("sizes for %d qualities, want %d: WEBDL-720p keeps its floor", len(got.Spec.Sizes), len(want))
	}
	for q, w := range want {
		s, ok := got.Spec.Sizes[q]
		if !ok || s.Min != w.Min || (s.Max == nil) != (w.Max == nil) || s.Max != nil && *s.Max != *w.Max {
			t.Errorf("%s takes %+v, want %+v", q, s, w)
		}
	}
}

// TestTiersCutoffAndScoreSettings holds spec steps 3, 5 and 6: a quality a
// higher tier holds stays there, an item left with none adds no tier, a
// cutoff on such an item is the nearest tier above, no upgrades cut off at
// the bottom tier with upgrade-until at the minimum, and an increment of 0
// is 1.
func TestTiersCutoffAndScoreSettings(t *testing.T) {
	g := *bundled(t).Guide(trash.Radarr)
	g.QualityProfiles = map[string]trash.QualityProfile{"test": {
		TrashID: "test", Name: "Test", Cutoff: "Bluray-576p", UpgradeAllowed: true, ScoreSet: "default",
		MinFormatScore: 50, CutoffFormatScore: 1000, MinUpgradeFormatScore: 0,
		Items: []trash.QualityItem{
			{Name: "Bluray-720p", Allowed: true, Qualities: []string{"Bluray-720p"}},
			{Name: "SD", Allowed: true, Qualities: []string{"WEBDL-480p", "SDTV"}},
			{Name: "Bluray-576p", Allowed: true, Qualities: []string{"Bluray-576p"}},
			{Name: "DVD", Allowed: true, Qualities: []string{"DVD"}},
		},
	}}
	got, err := g.Target("test", trash.Pick{})
	if err != nil {
		t.Fatal(err)
	}
	wantTiers := [][]release.Quality{{release.Bluray720p}, {release.SDTV}, {release.DVDQuality}}
	if s := got.Spec; !slices.EqualFunc(s.Tiers, wantTiers, slices.Equal) || s.Cutoff != release.SDTV || s.Scores.UpgradeUntil != 1000 || s.Scores.Increment != 1 {
		t.Errorf("tiers %v cut off at %v, upgrade-until %d, increment %d, want %v cut off at SDTV, 1000 and 1", s.Tiers, s.Cutoff, s.Scores.UpgradeUntil, s.Scores.Increment, wantTiers)
	}
	qp := g.QualityProfiles["test"]
	qp.UpgradeAllowed = false
	g.QualityProfiles = map[string]trash.QualityProfile{"test": qp}
	if got, err = g.Target("test", trash.Pick{}); err != nil {
		t.Fatal(err)
	}
	if s := got.Spec; s.Cutoff != release.DVDQuality || s.Scores.UpgradeUntil != 50 {
		t.Errorf("no upgrades cut off at %v with upgrade-until %d, want DVD and 50", s.Cutoff, s.Scores.UpgradeUntil)
	}
}

func TestPickMustFitTheQualityProfile(t *testing.T) {
	g := bundled(t).Guide(trash.Radarr)
	id := trash.Recommended(trash.Radarr)
	var unwanted, other trash.Group
	for _, gr := range g.Groups {
		switch {
		case gr.Name == "[Unwanted] Unwanted Formats":
			unwanted = gr
		case !slices.Contains(gr.Include, id):
			other = gr
		}
	}
	var optional string
	for _, f := range unwanted.Formats {
		if !f.Required {
			optional = f.TrashID
		}
	}
	var pickErr *trash.PickError
	if _, err := g.Target(id, trash.Pick{Groups: []string{other.TrashID}}); !errors.As(err, &pickErr) {
		t.Errorf("a group that doesn't include the quality profile: %v, want a *PickError", err)
	}
	if _, err := g.Target(id, trash.Pick{Optional: []string{optional}}); !errors.As(err, &pickErr) {
		t.Errorf("an optional format of an unpicked group: %v, want a *PickError", err)
	}
	if _, err := g.Target(id, trash.Pick{Groups: []string{unwanted.TrashID}, Optional: []string{optional}}); err != nil {
		t.Errorf("an optional format of a picked group: %v", err)
	}
	if _, err := g.Target("0123456789abcdef0123456789abcdef", trash.Pick{}); !errors.Is(err, trash.ErrNotInSnapshot) {
		t.Errorf("a quality profile the snapshot lacks: %v, want ErrNotInSnapshot", err)
	}
}

// TestEveryOfferedQualityProfileBecomesATarget is invariant 3: at the pin,
// every offered quality profile with every group and choice picked becomes
// a Target targets.NewTarget accepts and reads back with the same fields,
// every reference resolves, and each needed format passes formats.Check.
func TestEveryOfferedQualityProfileBecomesATarget(t *testing.T) {
	s := bundled(t)
	for _, app := range trash.Apps() {
		g := s.Guide(app)
		checkGroupReferences(t, app, g)
		profiles := offered(g)
		if len(profiles) == 0 {
			t.Fatalf("%s offers no quality profile", app)
		}
		for id, p := range profiles {
			t.Run(string(app)+"/"+p.Name, func(t *testing.T) { checkTarget(t, g, id) })
		}
	}
}

func checkGroupReferences(t *testing.T, app trash.App, g *trash.Guide) {
	t.Helper()
	for _, gr := range g.Groups {
		for _, f := range gr.Formats {
			if _, ok := g.Formats[f.TrashID]; !ok {
				t.Errorf("%s group %s names the format %s, which isn't in the snapshot", app, gr.Name, f.TrashID)
			}
		}
		for _, id := range gr.Include {
			if _, ok := g.QualityProfiles[id]; !ok {
				t.Errorf("%s group %s includes the quality profile %s, which isn't in the snapshot", app, gr.Name, id)
			}
		}
	}
}

func checkTarget(t *testing.T, g *trash.Guide, id string) {
	t.Helper()
	for _, f := range g.QualityProfiles[id].FormatItems {
		if _, ok := g.Formats[f]; !ok {
			t.Errorf("formatItems names %s, which isn't in the snapshot", f)
		}
	}
	got, err := g.Target(id, everything(g, id))
	if err != nil {
		t.Fatal(err)
	}
	target, err := targets.NewTarget(got.Spec)
	if err != nil {
		t.Fatalf("NewTarget refuses it: %v", err)
	}
	if back := trash.TargetFields(target.Spec(), got.Scores); !equalFields(back, got.Fields()) {
		t.Errorf("read back, its fields are\n%s\nwant\n%s", fieldsText(back), fieldsText(got.Fields()))
	}
	for _, f := range got.Formats {
		if err := formats.Check(f.Format, formats.Timings{}); err != nil {
			t.Errorf("format %s: %v", f.Format.Name, err)
		}
	}
}

func everything(g *trash.Guide, id string) trash.Pick {
	var p trash.Pick
	for _, gr := range g.GroupsFor(id) {
		p.Groups = append(p.Groups, gr.TrashID)
		for _, f := range gr.Formats {
			if !f.Required {
				p.Optional = append(p.Optional, f.TrashID)
			}
		}
	}
	return p
}

func equalFields(a, b trash.Fields) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if !bytes.Equal(v, b[k]) {
			return false
		}
	}
	return true
}

func fieldsText(f trash.Fields) string {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(f)) {
		b.WriteString(string(k) + ": " + string(f[k]) + "\n")
	}
	return b.String()
}

func TestFormatFields(t *testing.T) {
	f := formats.Format{
		Name: "HDR", IncludeWhenRenaming: true,
		Conditions: []formats.Condition{
			{Name: "HDR10", Kind: formats.ReleaseTitle, Fields: json.RawMessage(`{"value": "\\bHDR10\\b"}`)},
			{Name: "HDR10", Kind: formats.ReleaseTitle, Negate: true, Fields: json.RawMessage(`{"value":"x<y"}`)},
		},
	}
	got := trash.FormatFields(f)
	want := trash.Fields{
		"name":                json.RawMessage(`"HDR"`),
		"includeWhenRenaming": json.RawMessage(`true`),
		"condition:HDR10":     json.RawMessage(`{"kind":"ReleaseTitleSpecification","negate":false,"required":false,"fields":{"value":"\\bHDR10\\b"}}`),
		"condition:HDR10#2":   json.RawMessage(`{"kind":"ReleaseTitleSpecification","negate":true,"required":false,"fields":{"value":"x<y"}}`),
	}
	if !equalFields(got, want) {
		t.Errorf("fields\n%s\nwant\n%s", fieldsText(got), fieldsText(want))
	}
}

func TestTargetFields(t *testing.T) {
	maxSize := 40.0
	s := targets.Spec{
		Tiers:  [][]release.Quality{{release.WEBRip1080p, release.WEBDL1080p}, {release.HDTV720p}},
		Cutoff: release.WEBDL1080p,
		Sizes:  map[release.Quality]targets.Size{release.WEBDL1080p: {Min: 10, Max: &maxSize}},
		Scores: targets.Scores{Minimum: -5, UpgradeUntil: 100, Increment: 2},
	}
	got := trash.TargetFields(s, map[string]int{"aa": 10, "bb": 0})
	want := trash.Fields{
		"qualities":             json.RawMessage(`[["webrip-1080p","webdl-1080p"],["hdtv-720p"]]`),
		"cutoff":                json.RawMessage(`"webrip-1080p"`),
		"minimum":               json.RawMessage(`-5`),
		"upgradeUntil":          json.RawMessage(`100`),
		"increment":             json.RawMessage(`2`),
		"score:aa":              json.RawMessage(`10`),
		"size:webrip-1080p.min": json.RawMessage(`12.5`),
		"size:webdl-1080p.min":  json.RawMessage(`10`),
		"size:webdl-1080p.max":  json.RawMessage(`40`),
		"size:hdtv-720p.min":    json.RawMessage(`17.1`),
	}
	if !equalFields(got, want) {
		t.Errorf("fields\n%s\nwant\n%s", fieldsText(got), fieldsText(want))
	}
	s.Filters.Language = targets.Filter[release.Language]{Mode: targets.Only, Values: []release.Language{"fr"}}
	if l := string(trash.TargetFields(s, nil)["language"]); l != `{"mode":"only","values":["fr"]}` {
		t.Errorf("language field %s, want only French", l)
	}
}

func TestNamingSectionsHaveAField(t *testing.T) {
	s := bundled(t)
	for _, app := range trash.Apps() {
		for key := range s.Guide(app).Naming {
			if _, ok := trash.NamingField(app, key); !ok {
				t.Errorf("%s naming template %s has no naming field", app, key)
			}
		}
	}
}

// TestReadTheStoreLayout reads the bundle from the folder layout the
// snapshot store keeps.
func TestReadTheStoreLayout(t *testing.T) {
	dir := t.TempDir()
	b, err := os.ReadFile(filepath.Join("bundle", "snapshot.tar.gz"))
	if err != nil {
		t.Fatal(err)
	}
	zr, err := gzip.NewReader(bytes.NewReader(b))
	if err != nil {
		t.Fatal(err)
	}
	tr := tar.NewReader(zr)
	for {
		h, err := tr.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(tr)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.Join(dir, filepath.FromSlash(h.Name))
		if err := os.MkdirAll(filepath.Dir(name), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	want := bundled(t)
	got, err := trash.Read(os.DirFS(dir), want.Commit)
	if err != nil {
		t.Fatal(err)
	}
	for _, app := range trash.Apps() {
		if got.Commit != want.Commit || !got.Date.Equal(want.Date) || len(got.Guide(app).Formats) != len(want.Guide(app).Formats) {
			t.Errorf("%s from the store layout: %s at %v with %d formats, want %s at %v with %d", app, got.Commit, got.Date, len(got.Guide(app).Formats), want.Commit, want.Date, len(want.Guide(app).Formats))
		}
	}
	if _, err := trash.Read(os.DirFS(dir), strings.Repeat("0", 40)); err == nil {
		t.Error("read a commit the store lacks")
	}
}
