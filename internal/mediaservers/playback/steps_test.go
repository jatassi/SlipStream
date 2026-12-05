package playback

import (
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// TestAudioTranscodesAgreeWithTheReportAndPointAtAfterDownload: the
// plays a Target's lead counts as audio transcodes are the ones the
// report groups by audio codec or channels, and a group a choice that is
// off would fix points at that Target's After download.
func TestAudioTranscodesAgreeWithTheReportAndPointAtAfterDownload(t *testing.T) {
	plain := targets.Target{ID: targets.TargetID{UUID: storage.NewUUID()}, Name: "2160p HDR"}
	on := encode.DefaultSteps()
	on.AddStereo, on.AddAC3 = true, true
	adjusting := targets.Target{ID: targets.TargetID{UUID: storage.NewUUID()}, Name: "1080p", Steps: &targets.Steps{Steps: on}}
	at := time.Date(2026, 11, 28, 22, 0, 0, 0, time.UTC)
	play := func(met targets.Target, codec release.AudioCodec, reason string) Play {
		return Play{
			ID: link.PlayID{UUID: storage.NewUUID()}, PlayerKey: "tv", Player: "Living room TV", Decision: link.DecisionTranscode,
			Streams: link.Streams{Video: link.StreamDirect, Audio: link.StreamTranscode}, Reasons: []string{reason},
			Snapshot: &Snapshot{
				Work: works.WorkID{UUID: storage.NewUUID()}, Item: works.ItemID{UUID: storage.NewUUID()}, Label: met.Name,
				Targets: []TargetRef{{ID: met.ID.String(), Name: met.Name}},
				Facts:   Facts{Container: "mkv", Video: Video{Codec: "hevc"}, Audio: &Audio{Codec: codec, Channels: 8, Language: "en"}},
			},
			Started: at, LastSeen: at,
		}
	}
	plays := []Play{
		play(plain, "truehd", "AudioCodecNotSupported"),
		play(plain, "truehd", "AudioChannelsNotSupported"),
		play(plain, "truehd", "VideoCodecNotSupported"),
		play(adjusting, "dts", "AudioCodecNotSupported"),
	}
	rep := Compute(Input{Kind: "jellyfin", Window: Window{Since: at.Add(-time.Hour), Keep: 30 * 24 * time.Hour}, Plays: plays, Targets: []targets.Target{plain, adjusting}})

	audio, steps := 0, map[string]bool{}
	for _, p := range rep.Players {
		for _, g := range p.Groups {
			if slices.ContainsFunc(g.Dimensions, func(b Blocked) bool { return b.Dimension == AudioCodec || b.Dimension == Channels }) {
				audio += g.Plays
			}
			for _, o := range g.Outcomes {
				if o.Kind == OutcomeSteps {
					steps[o.Target.ID] = true
				}
			}
		}
	}
	if got := AudioTranscodes(plays, plain.ID); got != 2 {
		t.Errorf("AudioTranscodes of %s = %d, want its two plays blocked by audio codec or channels", plain.Name, got)
	}
	if got := AudioTranscodes(plays, plain.ID) + AudioTranscodes(plays, adjusting.ID); got != audio {
		t.Errorf("AudioTranscodes over both Targets = %d, want the %d plays the report groups by audio codec or channels", got, audio)
	}
	if !steps[plain.ID.String()] || steps[adjusting.ID.String()] {
		t.Errorf("After download outcomes point at %v, want %s's alone: %s already adds both tracks", steps, plain.Name, adjusting.Name)
	}
}
