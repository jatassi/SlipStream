package targets_test

import (
	"context"
	"reflect"
	"testing"
	"testing/synctest"
	"time"

	conv "github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
)

func stereo() conv.Steps {
	return conv.Steps{
		Container: conv.StepsKeep, AddStereo: true, Loudness: conv.Loudness{LUFS: -24, TruePeak: -2, Range: 7},
		StereoKbps: 192, AC3Kbps: 640,
	}
}

func TestTheStepsVersionRisesForEachChoiceAndSinceHoldsUntilTheyTurnOff(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := t.Context()
		s := newShelf(t, 0)
		node := role.NodeID{UUID: storage.NewUUID()}
		if err := s.lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return nodestest.Insert(ctx, tx, node, "Attic")
		}); err != nil {
			t.Fatal(err)
		}
		mp4 := stereo()
		mp4.Container = conv.StepsMP4
		off := stereo()
		off.AddStereo = false
		created := time.Now()
		spec := madeSpec("Adjusted", nil)
		spec.Steps = new(stereo())
		target := must[targets.Target](t)(s.goals.CreateTarget(ctx, identity.Admin{}, spec))
		was := targets.Steps{Version: int(created.UnixMilli()), Since: created.UTC()}
		for _, c := range []struct {
			name  string
			steps conv.Steps
			runOn *role.NodeID
			want  func(was targets.Steps, now time.Time) *targets.Steps
		}{
			{"a choice changes", mp4, nil, func(was targets.Steps, _ time.Time) *targets.Steps {
				return &targets.Steps{Steps: mp4, Version: was.Version + 1, Since: was.Since}
			}},
			{"Run on changes", mp4, &node, func(was targets.Steps, _ time.Time) *targets.Steps {
				return &targets.Steps{Steps: mp4, RunOn: &node, Version: was.Version, Since: was.Since}
			}},
			{"every choice turns off", off, &node, func(targets.Steps, time.Time) *targets.Steps { return nil }},
			{"a choice turns on again", mp4, nil, func(_ targets.Steps, now time.Time) *targets.Steps {
				return &targets.Steps{Steps: mp4, Version: int(now.UnixMilli()), Since: now.UTC()}
			}},
		} {
			time.Sleep(time.Minute)
			want := c.want(was, time.Now())
			spec := madeSpec("Adjusted", nil)
			spec.Steps, spec.StepsRunOn = &c.steps, c.runOn
			if err := s.apply(t, targets.UpdateTarget{ID: target.ID, Spec: spec}); err != nil {
				t.Fatalf("%s: %v", c.name, err)
			}
			got := must[targets.Target](t)(s.goals.GetTarget(ctx, identity.Admin{}, target.ID)).Steps
			if !reflect.DeepEqual(got, want) {
				t.Errorf("%s: stored %+v, want %+v", c.name, got, want)
			}
			if got != nil {
				was = *got
			}
		}
	})
}

func TestStepsProblemsRefusesAnAddedTrackOnlyWhenANotFilterNamesIt(t *testing.T) {
	both := stereo()
	both.AddAC3 = true
	stereoField := targets.Problem{Code: targets.ProblemStepsAudioFiltered, Field: "steps.addStereo"}
	ac3Field := targets.Problem{Code: targets.ProblemStepsAudioFiltered, Field: "steps.addAc3"}
	for _, c := range []struct {
		name    string
		filters targets.Filters
		want    []targets.Problem
	}{
		{"no filters", targets.Filters{}, nil},
		{"Not AAC", targets.Filters{Audio: targets.Filter[release.AudioCodec]{Mode: targets.Not, Values: []release.AudioCodec{"AAC"}}}, []targets.Problem{stereoField}},
		{"Not DD", targets.Filters{Audio: targets.Filter[release.AudioCodec]{Mode: targets.Not, Values: []release.AudioCodec{"DD"}}}, []targets.Problem{ac3Field}},
		{"Not 2.0", targets.Filters{Channels: targets.Filter[release.Channels]{Mode: targets.Not, Values: []release.Channels{"2.0"}}}, []targets.Problem{stereoField}},
		{"Not 5.1 and 2.0", targets.Filters{Channels: targets.Filter[release.Channels]{Mode: targets.Not, Values: []release.Channels{"5.1", "2.0"}}}, []targets.Problem{stereoField, ac3Field}},
		{"Only TrueHD", targets.Filters{Audio: targets.Filter[release.AudioCodec]{Mode: targets.Only, Values: []release.AudioCodec{"TrueHD"}}}, nil},
		{"Only 7.1", targets.Filters{Channels: targets.Filter[release.Channels]{Mode: targets.Only, Values: []release.Channels{"7.1"}}}, nil},
	} {
		if got := targets.StepsProblems(targets.Target{Filters: c.filters}, both); !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: %+v, want %+v", c.name, got, c.want)
		}
	}
}
