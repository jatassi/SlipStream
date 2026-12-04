package targets_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// save reads what c touches and applies it in one Write, as files.Change
// does.
func (s *shelf) save(t *testing.T, c targets.Change) (targets.Touched, error) {
	t.Helper()
	var got targets.Touched
	err := s.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		var err error
		if got, err = s.goals.Touches(ctx, tx, c); err != nil {
			return err
		}
		known, err := s.goals.CutsIn(ctx, tx)
		if err != nil {
			return err
		}
		return targets.Apply(ctx, tx, known, c)
	})
	return got, err
}

// starter is the starter Target and the default Profile holding it.
func (s *shelf) starter(t *testing.T) (targets.Target, targets.Profile) {
	t.Helper()
	ts := must[[]targets.Target](t)(s.goals.ListTargets(t.Context(), identity.Admin{}))
	ps := must[[]targets.Profile](t)(s.goals.ListProfiles(t.Context(), identity.Admin{}))
	i := slices.IndexFunc(ps, func(p targets.Profile) bool { return p.Default })
	return ts[0], ps[i]
}

func TestAGuideSwapsTheStarterForATargetOfItsNameScoringTheFormatsItAdds(t *testing.T) {
	ctx := t.Context()
	s := newShelf(t, 2)
	starter, profile := s.starter(t)
	hdr := titled("HDR", `\bHDR\b`)
	hdr.Dialect, hdr.Source = formats.Radarr, []byte(`{"trash_id":"hdr"}`)
	id := targets.NewTargetID()
	spec := scoring(map[formats.ID]int{hdr.ID: 50})
	spec.Name = starter.Name

	touched, err := s.save(t, targets.Guide{
		Leave: []targets.Placement{{Profile: profile.ID, Target: starter.ID}}, DeleteTargets: []targets.TargetID{starter.ID},
		AddFormats: []formats.Format{hdr}, CreateTargets: []targets.GuideTarget{{ID: id, Spec: spec}}, Enter: []targets.Placement{{Profile: profile.ID, Target: id}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if want := slices.SortedFunc(slices.Values(s.works), func(a, b works.WorkID) int { return a.Compare(b.UUID) }); !reflect.DeepEqual(touched.Works, want) || touched.Narrow != nil {
		t.Fatalf("the swap touches %v narrowed %t, want every Work of the default Profile unnarrowed", touched.Works, touched.Narrow != nil)
	}
	ts := must[[]targets.Target](t)(s.goals.ListTargets(ctx, identity.Admin{}))
	if len(ts) != 1 || ts[0].ID != id || ts[0].Name != starter.Name || !reflect.DeepEqual(ts[0].Scores.Formats, map[formats.ID]int{hdr.ID: 50}) {
		t.Fatalf("the Targets are %+v, want only the new %s scoring HDR 50", ts, starter.Name)
	}
	if _, p := s.starter(t); !reflect.DeepEqual(p.Entries, []targets.Entry{{Target: id, Sourcing: targets.Download}}) {
		t.Fatalf("the default Profile holds %+v, want the new Target alone", p.Entries)
	}
	if got := s.format(t, hdr.ID); got.Dialect != formats.Radarr || string(got.Source) != `{"trash_id":"hdr"}` {
		t.Fatalf("HDR is %s from %q, want Radarr's from its document", got.Dialect, got.Source)
	}
}

func TestAGuideNarrowsToTheFilesWhoseScoresMoveUnlessItChangesMoreThanScores(t *testing.T) {
	s := newShelf(t, 2)
	starter, profile := s.starter(t)
	hdr, dv := titled("HDR", `\bHDR\b`), titled("DV", `\bDV\b`)
	if err := s.apply(t, targets.AddFormats{Dialect: formats.SlipStream, Add: []formats.Format{hdr, dv}}); err != nil {
		t.Fatal(err)
	}
	rescored := func(scores map[formats.ID]int) targets.Spec {
		spec := starter.Spec()
		spec.Scores.Formats = scores
		return spec
	}
	if err := s.apply(t, targets.UpdateTarget{ID: starter.ID, Spec: rescored(map[formats.ID]int{hdr.ID: 10})}); err != nil {
		t.Fatal(err)
	}
	every := slices.SortedFunc(slices.Values(s.works), func(a, b works.WorkID) int { return a.Compare(b.UUID) })
	added := titled("Remux", `\bRemux\b`)
	added.Dialect = formats.SlipStream
	webOnly := starter.Spec()
	webOnly.Tiers, webOnly.Cutoff, webOnly.Sizes = [][]release.Quality{{release.WEBDL1080p}}, release.WEBDL1080p, nil
	created := targets.NewTargetID()

	for _, c := range []struct {
		name   string
		guide  targets.Guide
		works  []works.WorkID
		narrow bool
	}{
		{"creating a Target no Profile holds", targets.Guide{CreateTargets: []targets.GuideTarget{{ID: created, Spec: scoring(nil)}}}, nil, false},
		{"moving a score", targets.Guide{UpdateTargets: []targets.GuideTarget{{ID: starter.ID, Spec: rescored(map[formats.ID]int{hdr.ID: 20})}}}, every, true},
		{"editing a scored format and scoring a new one", targets.Guide{
			ReplaceFormats: []formats.Format{titled("HDR", `\bHDR10\b`)}, AddFormats: []formats.Format{added},
			UpdateTargets: []targets.GuideTarget{{ID: starter.ID, Spec: rescored(map[formats.ID]int{hdr.ID: 10, added.ID: 5})}},
		}, every, true},
		{"changing a Target's qualities", targets.Guide{UpdateTargets: []targets.GuideTarget{{ID: starter.ID, Spec: webOnly}}}, every, false},
		{"putting a new Target in a Profile", targets.Guide{
			CreateTargets: []targets.GuideTarget{{ID: created, Spec: scoring(nil)}}, Enter: []targets.Placement{{Profile: profile.ID, Target: created}},
		}, every, false},
	} {
		c.guide.ReplaceFormats = slices.Clone(c.guide.ReplaceFormats)
		for i := range c.guide.ReplaceFormats {
			c.guide.ReplaceFormats[i].ID = hdr.ID
		}
		var got targets.Touched
		err := s.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
			var err error
			got, err = s.goals.Touches(ctx, r, c.guide)
			return err
		})
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if !reflect.DeepEqual(got.Works, c.works) || (got.Narrow != nil) != c.narrow {
			t.Errorf("%s touches %v narrowed %t, want %v narrowed %t", c.name, got.Works, got.Narrow != nil, c.works, c.narrow)
		}
	}
}

func TestAGuideNamesTheFormatOrTargetThatRefusedIt(t *testing.T) {
	ctx := t.Context()
	s := newShelf(t, 0)
	hdr, dv := titled("HDR", `\bHDR\b`), titled("DV", `\bDV\b`)
	if err := s.apply(t, targets.AddFormats{Dialect: formats.Radarr, Add: []formats.Format{hdr, dv}}); err != nil {
		t.Fatal(err)
	}
	src := must[targets.Target](t)(s.goals.CreateTarget(ctx, identity.Admin{}, madeSpec("Source", nil)))
	made := must[targets.Target](t)(s.goals.CreateTarget(ctx, identity.Admin{}, madeSpec("Made", ptr(settings()))))
	p := must[targets.Profile](t)(s.goals.CreateProfile(ctx, identity.Admin{}, targets.ProfileSpec{Name: "Made", ContentType: "cinema", Editions: targets.AnyCut(), Entries: []targets.Entry{
		{Target: src.ID, Sourcing: targets.Download}, {Target: made.ID, Sourcing: targets.Derive, From: &src.ID},
	}}))
	tight := madeSpec("Made", nil)
	tight.Sizes = map[release.Quality]targets.Size{release.Bluray2160p: {Max: ptr(1.0)}, release.Bluray1080p: {Max: ptr(1.0)}}
	renamed := titled("HDR", `\bDV\b`)
	renamed.ID = dv.ID
	created := targets.NewTargetID()

	for _, c := range []struct {
		name   string
		guide  targets.Guide
		format formats.ID
		target targets.TargetID
		is     func(error) bool
	}{
		{"a format taking another of its app's names", targets.Guide{ReplaceFormats: []formats.Format{renamed}}, dv.ID, targets.TargetID{},
			func(err error) bool { return errors.Is(err, targets.ErrFormatNameTaken) }},
		{"sizes the Target's Conversion settings fall outside", targets.Guide{UpdateTargets: []targets.GuideTarget{{ID: made.ID, Spec: tight}}}, formats.ID{}, made.ID,
			func(err error) bool { _, ok := errors.AsType[*targets.ConversionRefusedError](err); return ok }},
		{"taking out a Target a made row is made from", targets.Guide{Leave: []targets.Placement{{Profile: p.ID, Target: src.ID}}}, formats.ID{}, src.ID,
			func(err error) bool { _, ok := errors.AsType[*targets.SourceInUseError](err); return ok }},
		{"deleting a Target a Profile holds", targets.Guide{DeleteTargets: []targets.TargetID{src.ID}}, formats.ID{}, src.ID,
			func(err error) bool { _, ok := errors.AsType[*targets.InUseError](err); return ok }},
		{"creating a Target of a taken name", targets.Guide{CreateTargets: []targets.GuideTarget{{ID: created, Spec: madeSpec("source", nil)}}}, formats.ID{}, created,
			func(err error) bool { _, ok := errors.AsType[*targets.TargetNameTakenError](err); return ok }},
	} {
		_, err := s.save(t, c.guide)
		refused, ok := errors.AsType[*targets.GuideError](err)
		if !ok || refused.Format != c.format || refused.Target != c.target || !c.is(refused.Err) {
			t.Errorf("%s = %v, want a *GuideError naming the one that refused", c.name, err)
		}
	}
	if got := must[targets.Target](t)(s.goals.GetTarget(ctx, identity.Admin{}, made.ID)); got.Conversion == nil {
		t.Fatal("a refused Guide dropped Made's Conversion settings")
	}
}
