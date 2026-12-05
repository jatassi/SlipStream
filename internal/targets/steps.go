package targets

import (
	"context"
	"errors"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets/internal/db"
)

// Steps is a Target's choices for its downloaded files, as stored.
type Steps struct {
	encode.Steps
	RunOn *role.NodeID
	// Version is Unix milliseconds at create, +1 on any change but RunOn.
	Version int
	// Since is when the choices were turned on, kept across changes.
	Since time.Time
}

// stepsOf checks a Spec's choices and lays them out, nil when every
// choice is off.
func stepsOf(s Spec) (*Steps, error) {
	if s.Steps == nil {
		return nil, nil
	}
	if err := s.Steps.Validate(); err != nil {
		return nil, err
	}
	if !s.Steps.Any() {
		return nil, nil
	}
	if problems := StepsProblems(Target{Filters: s.Filters}, *s.Steps); problems != nil {
		return nil, &ConversionRefusedError{Problems: problems}
	}
	return &Steps{Steps: *s.Steps, RunOn: s.StepsRunOn}, nil
}

// StepsProblems is each track s adds that t's filters refuse. A Not
// filter naming the track's codec or layout refuses it; an Only filter
// never does, since it passes a file with any listed value.
func StepsProblems(t Target, s encode.Steps) []Problem {
	var out []Problem
	if s.AddStereo && (refuses(t.Filters.Audio, "AAC") || refuses(t.Filters.Channels, "2.0")) {
		out = append(out, Problem{Code: ProblemStepsAudioFiltered, Field: "steps.addStereo"})
	}
	if s.AddAC3 && (refuses(t.Filters.Audio, "DD") || refuses(t.Filters.Channels, "5.1")) {
		out = append(out, Problem{Code: ProblemStepsAudioFiltered, Field: "steps.addAc3"})
	}
	return out
}

func refuses[V ~string](f Filter[V], v V) bool { return f.Mode == Not && slices.Contains(f.Values, v) }

// KeepOf is the languages t's language filter keeps.
func KeepOf(t Target) encode.Keep {
	switch t.Filters.Language.Mode {
	case Only:
		return encode.Keep{Only: t.Filters.Language.Values}
	case Not:
		return encode.Keep{Not: t.Filters.Language.Values}
	case Any:
	}
	return encode.Keep{}
}

func readSteps(ctx context.Context, q *db.Queries) (map[TargetID]*Steps, error) {
	rows, err := q.ListSteps(ctx)
	if err != nil {
		return nil, err
	}
	out := make(map[TargetID]*Steps, len(rows))
	for _, row := range rows {
		out[row.TargetID] = storedSteps(row)
	}
	return out, nil
}

func storedSteps(row db.TargetsStep) *Steps {
	s := &Steps{
		Steps: encode.Steps{
			Container: encode.StepsContainer(row.Container), DropLanguages: row.DropLanguages, DropCommentary: row.DropCommentary,
			AddStereo: row.AddStereo, AddAC3: row.AddAc3, DV7To81: row.Dv7To81,
			Loudness:   encode.Loudness{LUFS: row.LoudnessLufs, TruePeak: row.TruePeakDb, Range: row.LoudnessRange},
			StereoKbps: int(row.StereoKbps), AC3Kbps: int(row.Ac3Kbps),
		},
		Version: int(row.Version),
		Since:   row.Since.Time(),
	}
	if !row.RunOnNodeID.IsZero() {
		s.RunOn = &row.RunOnNodeID
	}
	return s
}

// writeSteps stores s as Target id's choices and sets s's version and
// since to what it stored, or deletes them when s is nil. Choices turned on start at the time in milliseconds and since now;
// a change to any choice but RunOn takes the next version and keeps
// since.
func writeSteps(ctx context.Context, q *db.Queries, id TargetID, s *Steps) error {
	if s == nil {
		return q.DeleteSteps(ctx, id)
	}
	now := storage.Now()
	version, since := now.Time().UnixMilli(), now
	switch was, err := q.GetSteps(ctx, id); {
	case errors.Is(err, storage.ErrNoRows):
	case err != nil:
		return err
	default:
		version, since = was.Version, was.Since
		if storedSteps(was).Steps != s.Steps {
			version++
		}
	}
	s.Version, s.Since = int(version), since.Time()
	var runOn role.NodeID
	if s.RunOn != nil {
		runOn = *s.RunOn
	}
	return q.PutSteps(ctx, db.PutStepsParams{
		TargetID: id, Version: version, Since: since, Container: string(s.Container), DropLanguages: s.DropLanguages,
		DropCommentary: s.DropCommentary, AddStereo: s.AddStereo, AddAc3: s.AddAC3, Dv7To81: s.DV7To81, LoudnessLufs: s.Loudness.LUFS,
		TruePeakDb: s.Loudness.TruePeak, LoudnessRange: s.Loudness.Range, StereoKbps: int64(s.StereoKbps), Ac3Kbps: int64(s.AC3Kbps),
		RunOnNodeID: runOn,
	})
}
