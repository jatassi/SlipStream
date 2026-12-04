package clip_test

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
)

func tools(t *testing.T) clip.Tools {
	t.Helper()
	var out clip.Tools
	for _, p := range filepath.SplitList(os.Getenv("SLIPSTREAM_NATIVE_TOOLS")) {
		switch name := filepath.Base(p); name {
		case "ffmpeg", "ffmpeg.exe":
			out.FFmpeg = p
		case "ffprobe", "ffprobe.exe":
			out.FFprobe = p
		case "dovi_tool", "dovi_tool.exe":
			out.DoviTool = p
		}
	}
	if out.FFmpeg == "" || out.FFprobe == "" || out.DoviTool == "" {
		t.Fatal("SLIPSTREAM_NATIVE_TOOLS names no ffmpeg, ffprobe or dovi_tool: run the tests with go run ./cmd/release test")
	}
	mkvmerge, err := exec.LookPath("mkvmerge")
	if err != nil {
		t.Fatal("no mkvmerge on PATH: install MKVToolNix")
	}
	out.MKVMerge, out.Environ = mkvmerge, os.Environ()
	return out
}

// TestEveryClassMakesAClipThatProbesAsItsClass makes the HDR10 class
// without HDR10+, so an HDR10+ source proves on every OS, Windows
// included, whose bundled x265 can't write HDR10+.
func TestEveryClassMakesAClipThatProbesAsItsClass(t *testing.T) {
	tl := tools(t)
	dir := t.TempDir()
	for _, c := range []encode.Class{
		encode.ClassH264x8, encode.ClassHEVCx8, encode.ClassHEVCx10, encode.ClassAV1x8, encode.ClassAV1x10,
		encode.ClassHDR10, encode.ClassHLG, encode.ClassDV5, encode.ClassDV81, encode.ClassDecodeSDR, encode.ClassDecodeHDR10,
	} {
		t.Run(string(c), func(t *testing.T) {
			made, err := clip.Make(t.Context(), tl, c, clip.Trial, dir)
			if err != nil {
				t.Fatal(err)
			}
			got, err := media.FFprobe{Path: tl.FFprobe}.Probe(t.Context(), made)
			if err != nil {
				t.Fatal(err)
			}
			if class := encode.ClassOf(got); class != c {
				t.Errorf("the clip probes as %s: %+v", class, got)
			}
			if got.Width != 320 || got.Height != 180 || got.Duration.Round(time.Second) != 2*time.Second {
				t.Errorf("the clip is %dx%d for %s, want 320x180 for 2s", got.Width, got.Height, got.Duration)
			}
		})
	}
	recipesProbeAsDeclared(t, tl, dir)
}

type track struct {
	codec    string
	channels int
	language release.Language
	title    string
	dflt     bool
	comment  bool
}

// declared is what a recipe's clip holds, as the deep probe reads it.
type declared struct {
	video     string
	dv        int
	dualLayer bool
	seconds   time.Duration
	audio     []track
	subtitles []string
	fonts     int
}

func declaredOf(p pipeline.Probe) declared {
	d := declared{video: p.Video.Codec, dualLayer: p.Video.DualLayer, seconds: p.Length.Round(time.Second), fonts: p.Attachments}
	if p.Video.DolbyVision != nil {
		d.dv = p.Video.DolbyVision.Profile
	}
	for _, a := range p.Audio {
		d.audio = append(d.audio, track{a.Codec, a.Channels, a.Language, a.Title, a.Default, a.Comment})
	}
	for _, s := range p.Subtitles {
		d.subtitles = append(d.subtitles, s.Codec)
	}
	return d
}

// recipesProbeAsDeclared makes the step keys' clips and the real-tools
// tests' further clips, and deep-probes each for the video, tracks,
// subtitles and attachments its recipe names.
func recipesProbeAsDeclared(t *testing.T, tl clip.Tools, dir string) {
	surround := track{codec: "ac3", channels: 6, language: "en", dflt: true}
	two := 2 * time.Second
	for _, c := range []struct {
		name string
		want declared
	}{
		{"adjust", declared{
			video: "hevc", seconds: two,
			audio: []track{
				{codec: "truehd", channels: 6, language: "en", dflt: true},
				{codec: "ac3", channels: 6, language: "fr"},
				{codec: "aac", channels: 2, language: "de"},
				{codec: "flac", channels: 6},
				{codec: "aac", channels: 2, language: "en", comment: true},
				{codec: "aac", channels: 2, language: "en", title: "Commentary with the director"},
				{codec: "dts", channels: 6, language: "es"},
			},
			subtitles: []string{"hdmv_pgs_subtitle", "subrip"}, fonts: 1,
		}},
		{"dv7", declared{video: "hevc", dv: 7, seconds: two, audio: []track{surround}}},
		{"stereo", declared{video: "h264", seconds: two, audio: []track{{codec: "aac", channels: 2, language: "en", dflt: true}}}},
		{"loud_range", declared{video: "h264", seconds: 10 * time.Second, audio: []track{{codec: "flac", channels: 8, language: "en", dflt: true}}}},
		{"dv5", declared{video: "hevc", dv: 5, seconds: two, audio: []track{surround}}},
		{"dv81", declared{video: "hevc", dv: 8, seconds: two, audio: []track{surround}}},
	} {
		t.Run(c.name, func(t *testing.T) {
			made, err := makeClip(t, tl, dir, c.name)
			if err != nil {
				t.Fatal(err)
			}
			p, err := converting.FFprobe{Path: tl.FFprobe, Environ: tl.Environ}.Probe(t.Context(), made)
			if err != nil {
				t.Fatal(err)
			}
			if got := declaredOf(p); fmt.Sprint(got) != fmt.Sprint(c.want) {
				t.Errorf("the clip holds %+v, want %+v", got, c.want)
			}
		})
	}
}

// makeClip makes the step keys' clips by class and the others by recipe.
func makeClip(t *testing.T, tl clip.Tools, dir, name string) (string, error) {
	if c := encode.Class(name); c == clip.Adjust || c == clip.DV7 {
		return clip.Make(t.Context(), tl, c, clip.Trial, dir)
	}
	return clip.Real(t.Context(), tl, dir, clip.Recipe(name))
}
