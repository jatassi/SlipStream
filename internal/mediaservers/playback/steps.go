package playback

import (
	"slices"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/targets"
)

// stepsFor is the first Target the played file met whose After download,
// with a choice now off, would fix every dimension that blocked p.
func stepsFor(in Input, p Play, dims []Blocked) (targets.Target, bool) {
	i := slices.IndexFunc(in.Targets, func(t targets.Target) bool { return p.Snapshot.Met(t.ID) && stepsFix(t.Steps, p.Snapshot.Facts, dims) })
	if i < 0 {
		return targets.Target{}, false
	}
	return in.Targets[i], true
}

// stepsFixes is, for each dimension a choice can fix, whether one that
// on has off fixes it for a file of f: an added track the audio codec, a
// stereo track the channels, MP4 the container, and Profile 7 to 8.1 a
// Dolby Vision Profile 7 file's video profile.
var stepsFixes = map[Dimension]func(on encode.Steps, f Facts) bool{
	AudioCodec:   func(on encode.Steps, _ Facts) bool { return !on.AddStereo || !on.AddAC3 },
	Channels:     func(on encode.Steps, _ Facts) bool { return !on.AddStereo },
	Container:    func(on encode.Steps, _ Facts) bool { return on.Container != encode.StepsMP4 },
	VideoProfile: func(on encode.Steps, f Facts) bool { return !on.DV7To81 && f.Video.DolbyVisionProfile == 7 },
}

// stepsFix is whether turning on a choice s has off fixes each of dims.
func stepsFix(s *targets.Steps, f Facts, dims []Blocked) bool {
	var on encode.Steps
	if s != nil {
		on = s.Steps
	}
	for _, d := range dims {
		if fixes, ok := stepsFixes[d.Dimension]; !ok || !fixes(on, f) {
			return false
		}
	}
	return len(dims) > 0
}

// AudioTranscodes is how many of ps transcoded for audio_codec or channels,
// judged as Compute judges them, of a file that met t.
func AudioTranscodes(ps []Play, t targets.TargetID) int {
	n := 0
	for _, pl := range playersOf(ps) {
		pr := prove(pl.plays)
		for _, p := range pl.plays {
			if p.Decision != link.DecisionTranscode || p.Snapshot == nil || !p.Snapshot.Met(t) {
				continue
			}
			if slices.ContainsFunc(blocking(p, pr), func(b Blocked) bool { return b.Dimension == AudioCodec || b.Dimension == Channels }) {
				n++
			}
		}
	}
	return n
}
