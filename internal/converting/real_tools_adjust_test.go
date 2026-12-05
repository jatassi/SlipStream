package converting

import (
	"bytes"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/proctree"
	"github.com/jatassi/slipstream/internal/release"
)

// adjustTools are the bundled tools and the installed mkvmerge.
func adjustTools(t *testing.T) clip.Tools {
	t.Helper()
	tl := nativeTools(t)
	mkvmerge, err := exec.LookPath("mkvmerge")
	if err != nil {
		t.Fatal("no mkvmerge on PATH: install MKVToolNix")
	}
	tl.MKVMerge = mkvmerge
	return tl
}

func adjustProofs(t *testing.T, tl clip.Tools, scratch string) *realProofs {
	t.Helper()
	_, proofs := Real(RealConfig{
		Tools: tl, Scratch: func() string { return scratch }, Override: func() string { return "" },
		Media: media.FFprobe{Path: tl.FFprobe}, Timings: DefaultTimings(),
	})
	p, ok := proofs.(*realProofs)
	if !ok {
		t.Fatalf("Real's Proofs is %T", proofs)
	}
	return p
}

// TestAnAdjustTestRunProvesEachStepKey runs each step key's test run with
// the real tools, and adjust_dv7's on a Node without mkvmerge, which fails
// before it runs. Every run leaves its clips folder empty.
func TestAnAdjustTestRunProvesEachStepKey(t *testing.T) {
	tl := adjustTools(t)
	without := tl
	without.MKVMerge = ""
	for _, c := range []struct {
		name  string
		tools clip.Tools
		step  encode.Step
		err   string
	}{
		{"adjust", tl, encode.StepAdjust, ""},
		{"adjust without mkvmerge", without, encode.StepAdjust, ""},
		{"adjust_dv7", tl, encode.StepAdjustDV7, ""},
		{"adjust_dv7 without mkvmerge", without, encode.StepAdjustDV7, MKVMergeMissing},
	} {
		t.Run(c.name, func(t *testing.T) {
			scratch := t.TempDir()
			p := adjustProofs(t, c.tools, scratch)
			proved, err := p.Test(t.Context(), encode.Key{Step: c.step, Class: encode.ClassAny})
			if err != nil {
				t.Fatal(err)
			}
			checkStepProof(t, p, proved, c.err)
			if left, _ := os.ReadDir(filepath.Join(scratch, clipsDir)); len(left) > 0 {
				t.Errorf("the clips folder keeps %d entries", len(left))
			}
		})
	}
}

// checkStepProof checks a step key's proof: signed with the adjust
// signature, one copy try that failed with fault, and passed on copy with
// a speed when fault is empty.
func checkStepProof(t *testing.T, p *realProofs, proved Proved, fault string) {
	t.Helper()
	sig, err := p.AdjustSignature(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if proved.Signature != sig {
		t.Errorf("the proof's signature is %q, want the adjust signature %q", proved.Signature, sig)
	}
	if len(proved.Tries) != 1 || proved.Tries[0].Pipeline != encode.PipelineCopy || proved.Tries[0].Err != fault {
		t.Fatalf("tries = %+v, want one copy try with error %q", proved.Tries, fault)
	}
	passed := fault == ""
	if proved.Passed != passed || passed != (proved.Pipeline == encode.PipelineCopy) || passed != (proved.Speed > 0) {
		t.Errorf("passed %t on %+v at %g times real time, want passed %t on copy with a speed", proved.Passed, proved.Pipeline, proved.Speed, passed)
	}
}

type adjustedTrack struct {
	codec    string
	channels int
	language release.Language
	title    string
	dflt     bool
	comment  bool
	// tagged is SLIPSTREAM_ADDED=1, which only MKV holds.
	tagged bool
}

var (
	stereoAdded = adjustedTrack{codec: "aac", channels: 2, language: "en", title: encode.StereoTitle, tagged: true}
	ac3Added    = adjustedTrack{codec: "ac3", channels: 6, language: "en", title: encode.AC3Title, tagged: true}
	ac3English  = adjustedTrack{codec: "ac3", channels: 6, language: "en", dflt: true}
)

func untagged(t adjustedTrack) adjustedTrack {
	t.tagged = false
	return t
}

// TestTheAdjustPlanMakesWhatTheChoicesAsk runs choice sets over the clips
// with the real tools, as a job plans and runs them, and probes what each
// makes. The expected tracks follow S45 (Remux and added audio on
// downloads)'s rules: English kept with untagged audio, the main track
// the default one in the original language, both added tracks from it
// with no disposition, no Dolby Digital beside an English AC-3 track or
// from a stereo one, and MKV kept for TrueHD, DTS, picture subtitles,
// attachments and an unconverted Profile 7.
func TestTheAdjustPlanMakesWhatTheChoicesAsk(t *testing.T) {
	tl := adjustTools(t)
	conv, _ := Real(RealConfig{Tools: tl, Override: func() string { return "" }, Timings: DefaultTimings()})
	w := toolsWorld{tl: tl, conv: conv, probe: FFprobe{Path: tl.FFprobe, Environ: tl.Environ}, clips: t.TempDir()}
	every := func(s *encode.Steps) {
		s.Container, s.DropLanguages, s.DropCommentary, s.AddStereo, s.AddAC3, s.DV7To81 = encode.StepsMP4, true, true, true, true, true
	}
	for _, c := range []struct {
		name  string
		class encode.Class
		real  clip.Recipe
		steps func(*encode.Steps)
		mp4   bool
		audio []adjustedTrack
		// subtitles and fonts are the output's; dv is its Dolby Vision
		// profile, 0 for none, and packets whether the video's packets
		// are counted equal.
		subtitles, fonts, dv int
		packets              bool
		// loud is that the source's loudness range is wider than the
		// target's, so loudnorm runs dynamically, and the stereo track
		// still measures within 1 LU of the target.
		loud bool
	}{
		{
			name: "every choice keeps an MKV with TrueHD, PGS and a font", class: clip.Adjust, steps: every,
			audio: []adjustedTrack{
				{codec: "truehd", channels: 6, language: "en", dflt: true},
				{codec: "flac", channels: 6},
				stereoAdded,
				ac3Added,
			},
			subtitles: 2, fonts: 1,
		},
		{
			name: "a stereo track alone keeps every track and disposition", class: clip.Adjust,
			steps: func(s *encode.Steps) { s.AddStereo = true },
			audio: []adjustedTrack{
				{codec: "truehd", channels: 6, language: "en", dflt: true},
				{codec: "ac3", channels: 6, language: "fr"},
				{codec: "aac", channels: 2, language: "de"},
				{codec: "flac", channels: 6},
				{codec: "aac", channels: 2, language: "en", comment: true},
				{codec: "aac", channels: 2, language: "en", title: "Commentary with the director"},
				{codec: "dts", channels: 6, language: "es"},
				stereoAdded,
			},
			subtitles: 2, fonts: 1,
		},
		{
			name: "a stereo-only file gets a stereo track and no Dolby Digital in MP4", real: clip.Stereo, steps: every, mp4: true,
			audio: []adjustedTrack{{codec: "aac", channels: 2, language: "en", dflt: true}, untagged(stereoAdded)},
		},
		{
			name: "a 7.1 main track with a wide loudness range", real: clip.LoudRange,
			steps: func(s *encode.Steps) { s.AddStereo, s.AddAC3 = true, true },
			audio: []adjustedTrack{{codec: "flac", channels: 8, language: "en", dflt: true}, stereoAdded, ac3Added},
			loud:  true,
		},
		{
			name: "Profile 8.1 keeps its record in MP4", real: clip.DV81, steps: every, mp4: true,
			audio: []adjustedTrack{ac3English, untagged(stereoAdded)}, dv: 8,
		},
		{
			name: "Profile 5 keeps its record in MP4", real: clip.DV5, steps: every, mp4: true,
			audio: []adjustedTrack{ac3English, untagged(stereoAdded)}, dv: 5,
		},
		{
			name: "Profile 7 converts to 8.1 in MP4", class: clip.DV7, steps: every, mp4: true,
			audio: []adjustedTrack{ac3English, untagged(stereoAdded)}, dv: 8, packets: true,
		},
		{
			name: "Profile 7 unconverted stays MKV", class: clip.DV7,
			steps: func(s *encode.Steps) { s.Container, s.AddStereo = encode.StepsMP4, true },
			audio: []adjustedTrack{ac3English, stereoAdded}, dv: 7,
		},
	} {
		t.Run(c.name, func(t *testing.T) {
			made := w.made(t, c.class, c.real, filepath.Join(w.clips, c.name))
			steps := encode.DefaultSteps()
			c.steps(&steps)
			src, plan, out := w.adjust(t, made, steps)
			wantContainer := "matroska"
			if c.mp4 {
				wantContainer = "mp4"
			}
			if !strings.Contains(out.Container, wantContainer) {
				t.Errorf("the output is %s, want %s", out.Container, wantContainer)
			}
			w.checkAudio(t, plan.Out, out, c.audio)
			if len(out.Subtitles) != c.subtitles || out.Attachments != c.fonts {
				t.Errorf("the output has %d subtitles and %d attachments, want %d and %d", len(out.Subtitles), out.Attachments, c.subtitles, c.fonts)
			}
			checkDolbyVision(t, src.Video.DolbyVision, out.Video.DolbyVision, c.dv)
			if c.packets {
				w.checkPackets(t, plan)
			}
			if c.loud {
				w.checkLoudness(t, plan, steps.Loudness)
			}
		})
	}
}

type toolsWorld struct {
	tl    clip.Tools
	conv  Converter
	probe FFprobe
	clips string
}

// made makes class's clip, or recipe's when it is set, in dir.
func (w toolsWorld) made(t *testing.T, class encode.Class, recipe clip.Recipe, dir string) string {
	t.Helper()
	var made string
	var err error
	if recipe != "" {
		made, err = clip.Real(t.Context(), w.tl, dir, recipe)
	} else {
		made, err = clip.Make(t.Context(), w.tl, class, clip.Trial, dir)
	}
	if err != nil {
		t.Fatal(err)
	}
	return made
}

// adjust plans steps over made as a job does, with English kept and
// original, runs the plan, and deep-probes the source and the output.
func (w toolsWorld) adjust(t *testing.T, made string, steps encode.Steps) (src pipeline.Probe, plan pipeline.Plan, out pipeline.Probe) {
	t.Helper()
	src, err := w.probe.Probe(t.Context(), made)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	plan, err = pipeline.Adjust(pipeline.AdjustIn{
		In: made, Out: filepath.Join(dir, "adjusted"), Work: dir,
		Adjusted: encode.Adjust(steps, src.Source(), encode.Keep{Only: []release.Language{"en"}}, "en"), Steps: steps, Probe: src,
	})
	if err != nil {
		t.Fatal(err)
	}
	run, err := w.conv.Start(t.Context(), plan)
	if err != nil {
		t.Fatal(err)
	}
	for range run.Progress() {
	}
	if e := run.Wait(); e.Code != 0 {
		t.Fatalf("step %d exited %d: %s", e.Step, e.Code, e.Tail)
	}
	if out, err = w.probe.Probe(t.Context(), plan.Out); err != nil {
		t.Fatal(err)
	}
	return src, plan, out
}

func (w toolsWorld) checkAudio(t *testing.T, path string, out pipeline.Probe, want []adjustedTrack) {
	t.Helper()
	tags := addedTags(t, w.tl, path)
	var audio []adjustedTrack
	for i, a := range out.Audio {
		audio = append(audio, adjustedTrack{a.Codec, a.Channels, a.Language, a.Title, a.Default, a.Comment, tags[i]})
	}
	if !slices.Equal(audio, want) {
		t.Errorf("the audio is\n%+v\nwant\n%+v", audio, want)
	}
}

func (w toolsWorld) checkPackets(t *testing.T, plan pipeline.Plan) {
	t.Helper()
	in, err := w.probe.Packets(t.Context(), plan.In)
	if err != nil {
		t.Fatal(err)
	}
	if n, err := w.probe.Packets(t.Context(), plan.Out); err != nil || n != in {
		t.Errorf("the output has %d video packets (%v), want the source's %d", n, err, in)
	}
}

// checkLoudness checks that the source's loudness range is wider than the
// target's, so loudnorm can't stay linear and runs dynamically, and that
// the stereo track, the output's second, still measures within 1 LU of the
// target.
func (w toolsWorld) checkLoudness(t *testing.T, plan pipeline.Plan, l encode.Loudness) {
	t.Helper()
	if main := measured(t, w.tl, plan.In, 0); main.InputLRA <= l.Range {
		t.Errorf("the source's loudness range is %g LU, want wider than the target's %g LU", main.InputLRA, l.Range)
	}
	if stereo := measured(t, w.tl, plan.Out, 1); math.Abs(stereo.InputI-l.LUFS) > 1 {
		t.Errorf("the stereo track measures %g LUFS, want within 1 LU of %g", stereo.InputI, l.LUFS)
	}
}

// checkDolbyVision checks out's record: none for profile 0, the source's
// level at Profile 8 compatibility 1 for a converted Profile 7, else the
// source's own.
func checkDolbyVision(t *testing.T, src, out *media.DolbyVision, profile int) {
	t.Helper()
	switch {
	case profile == 0:
		if out != nil {
			t.Errorf("the output has a Dolby Vision record %+v, want none", *out)
		}
	case out == nil:
		t.Errorf("the output has no Dolby Vision record, want profile %d", profile)
	case src.Profile == 7 && profile == 8:
		if want := (media.DolbyVision{Profile: 8, Level: src.Level, Compatibility: 1}); *out != want {
			t.Errorf("the output's Dolby Vision record is %+v, want %+v", *out, want)
		}
	case *out != *src:
		t.Errorf("the output's Dolby Vision record is %+v, want the source's %+v", *out, *src)
	}
}

// addedTags is whether each audio track of path has SLIPSTREAM_ADDED=1.
func addedTags(t *testing.T, tl clip.Tools, path string) []bool {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), tl.FFprobe, "-v", "error", "-select_streams", "a",
		"-show_entries", "stream_tags="+encode.AddedTag, "-of", "csv=p=0", path)
	out, err := proctree.Output(cmd)
	if err != nil {
		t.Fatal(err)
	}
	var tags []bool
	for line := range strings.Lines(string(out)) {
		tags = append(tags, strings.TrimSpace(line) == "1")
	}
	return tags
}

// measured is loudnorm's reading of audio track i of path after a stereo
// downmix, as the plan's measure reads the main track.
func measured(t *testing.T, tl clip.Tools, path string, i int) pipeline.Loudnorm {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), tl.FFmpeg, "-hide_banner", "-nostats", "-i", path, "-map", "0:a:"+strconv.Itoa(i),
		"-af", "aformat=channel_layouts=stereo,loudnorm=print_format=json", "-f", "null", "-")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := proctree.Run(cmd); err != nil {
		t.Fatalf("measure %s: %v: %s", path, err, stderr.String())
	}
	l, err := pipeline.ParseLoudness(stderr.String())
	if err != nil {
		t.Fatal(err)
	}
	return l
}
