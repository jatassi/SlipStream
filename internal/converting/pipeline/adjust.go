package pipeline

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"golang.org/x/text/language"
)

const dvUnconvertible = "dv_unconvertible"

type AdjustIn struct {
	In, Out, Work string
	Adjusted      encode.Adjusted
	Steps         encode.Steps
	Probe         Probe
}

// SourceFaultError is a source Adjust refuses before any run:
// dv_unconvertible.
type SourceFaultError struct{ Code string }

func (e *SourceFaultError) Error() string { return "the source can't be adjusted: " + e.Code }

func SourceFault(err error) (code string, ok bool) {
	var e *SourceFaultError
	if errors.As(err, &e) {
		return e.Code, true
	}
	return "", false
}

const (
	baseLayer = "bl.hevc"
	converted = "conv.hevc"
	remuxed   = "v.mkv"
)

// weights are each step's share of a plan, before a plan without a
// measure is scaled back to 1.
var weights = struct{ measure, main, dvMeasure, extract, convert, mux, dvMain float64 }{
	measure: 0.15, main: 0.85,
	dvMeasure: 0.05, extract: 0.20, convert: 0.10, mux: 0.30, dvMain: 0.35,
}

// Adjust is the plan that makes in.Adjusted from in.In: a loudness measure
// of the main track when a stereo track is added, the Profile 7 chain
// (extract, dovi_tool, mkvmerge) when it converts, and the main ffmpeg
// pass. It refuses a dual-track or variable frame rate Profile 7 source.
func Adjust(in AdjustIn) (Plan, error) {
	a, v := in.Adjusted, in.Probe.Video
	if a.ConvertDV && (v.DualLayer || !sameRate(v.FrameRate, v.AvgFrameRate)) {
		return Plan{}, &SourceFaultError{Code: dvUnconvertible}
	}
	var steps []Step
	stereo := slices.IndexFunc(a.Adds, func(d encode.Add) bool { return d.Kind == encode.AddStereo })
	if stereo >= 0 {
		w := weights.measure
		if a.ConvertDV {
			w = weights.dvMeasure
		}
		steps = append(steps, measure(in, a.Adds[stereo], w))
	}
	input, mainWeight := in.In, weights.main
	if a.ConvertDV {
		steps = append(steps, dolbyVision7(in)...)
		input, mainWeight = filepath.Join(in.Work, remuxed), weights.dvMain
	}
	steps = append(steps, mainPass(in, input, mainWeight))
	var sum float64
	for _, s := range steps {
		sum += s.Weight
	}
	for i := range steps {
		steps[i].Weight /= sum
	}
	return Plan{In: in.In, Out: in.Out, Work: in.Work, Steps: steps, Expect: expectOf(in)}, nil
}

func sameRate(a, b media.Rate) bool { return a.Num*b.Den == b.Num*a.Den }

var head = []string{"-hide_banner", "-nostats", "-progress", "pipe:1", "-protocol_whitelist", "file,pipe", "-y"}

func ffmpeg(weight float64, args ...string) Step {
	return Step{Tool: FFmpeg, Args: append(slices.Clone(head), args...), Weight: weight, Gauge: GaugeOutTime, Fills: -1}
}

func loudnorm(l encode.Loudness) string {
	return "loudnorm=I=" + number(l.LUFS) + ":TP=" + number(l.TruePeak) + ":LRA=" + number(l.Range)
}

func number(f float64) string { return strconv.FormatFloat(f, 'f', -1, 64) }

// measure reads the main track's loudness after the same downmix the
// stereo track gets, so its numbers describe the main pass's loudnorm
// input.
func measure(in AdjustIn, stereo encode.Add, weight float64) Step {
	s := ffmpeg(weight, "-i", in.In, "-map", audioOf(stereo.From),
		"-af", "aformat=channel_layouts=stereo,"+loudnorm(in.Steps.Loudness)+":print_format=json", "-f", "null", "-")
	s.Measures = true
	return s
}

// dolbyVision7 is S45 (Remux and added audio on downloads) decision 13's
// measured chain: the base layer extracted, converted to Profile 8.1 with
// the enhancement layer discarded, then muxed by mkvmerge with every other
// track and the chapters of the source at the source's frame rate.
func dolbyVision7(in AdjustIn) []Step {
	bl, conv, mux := filepath.Join(in.Work, baseLayer), filepath.Join(in.Work, converted), filepath.Join(in.Work, remuxed)
	r := in.Probe.Video.FrameRate
	return []Step{
		ffmpeg(weights.extract, "-i", in.In, "-map", "0:V:0", "-c:v", "copy", "-bsf:v", "hevc_mp4toannexb", "-f", "hevc", bl),
		{
			Tool: DoviTool, Args: []string{"-m", "2", "convert", "--discard", bl, "-o", conv}, Weight: weights.convert,
			Gauge: GaugeGrowth, Grows: conv, Toward: in.Probe.Video.Bytes, Fills: -1, Remove: []string{bl},
		},
		{
			Tool: MKVMerge, Weight: weights.mux, Gauge: GaugeGUI, Fills: -1, Remove: []string{conv},
			Args: []string{"--gui-mode", "-o", mux, "--default-duration", fmt.Sprintf("0:%d/%dp", r.Num, r.Den), conv, "-D", in.In},
		},
	}
}

func audioOf(i int) string { return "0:a:" + strconv.Itoa(i) }

// mainPass copies the video, the kept audio and subtitles, the chapters
// and the metadata, and encodes each added track from the main track with
// its dispositions cleared, its title and language, and in MKV the
// AddedTag. MP4 keeps a track's title only as its handler name, so every
// titled track's title is written there.
func mainPass(in AdjustIn, input string, weight float64) Step {
	a := in.Adjusted
	mkv := a.Container == encode.MKV
	args := append([]string{"-i", input}, maps(a)...)
	args = append(args, "-map_chapters", "0", "-map_metadata", "0", "-c", "copy")
	title := "title="
	if !mkv {
		title = "handler_name="
		for i, k := range a.Keep {
			if t := in.Probe.Audio[k].Title; t != "" {
				args = append(args, "-metadata:s:a:"+strconv.Itoa(i), title+t)
			}
		}
	}
	fills := -1
	for j, d := range a.Adds {
		n := strconv.Itoa(len(a.Keep) + j)
		if d.Kind == encode.AddStereo {
			fills = len(head) + len(args) + 1
		}
		args = append(args, added(in, d, n, title)...)
	}
	s := ffmpeg(weight, append(append(args, muxer(in)...), in.Out)...)
	s.Fills = fills
	return s
}

func maps(a encode.Adjusted) []string {
	args := []string{"-map", "0:V:0"}
	for _, k := range a.Keep {
		args = append(args, "-map", audioOf(k))
	}
	for _, d := range a.Adds {
		args = append(args, "-map", audioOf(d.From))
	}
	for _, s := range a.Subtitles {
		args = append(args, "-map", "0:s:"+strconv.Itoa(s))
	}
	if a.Container == encode.MKV {
		args = append(args, "-map", "0:t?")
	}
	return args
}

// added is output audio track n's encode. A stereo track's filter is its
// second argument, the hole Fill fills.
func added(in AdjustIn, d encode.Add, n, title string) []string {
	var args []string
	switch d.Kind {
	case encode.AddStereo:
		args = []string{"-filter:a:" + n, "aformat=channel_layouts=stereo," + loudnorm(in.Steps.Loudness) + ",aresample=48000", "-c:a:" + n, "aac"}
	case encode.AddAC3:
		if d.Downmix {
			args = []string{"-filter:a:" + n, "aformat=channel_layouts=5.1"}
		}
		args = append(args, "-c:a:"+n, "ac3")
	}
	args = append(args, "-b:a:"+n, strconv.Itoa(d.Kbps)+"k", "-disposition:a:"+n, "0", "-metadata:s:a:"+n, title+d.Title)
	if code := iso639(d.Language); code != "" {
		args = append(args, "-metadata:s:a:"+n, "language="+code)
	}
	if in.Adjusted.Container == encode.MKV {
		args = append(args, "-metadata:s:a:"+n, encode.AddedTag+"=1")
	}
	return args
}

func muxer(in AdjustIn) []string {
	if in.Adjusted.Container == encode.MKV {
		return []string{"-f", "matroska"}
	}
	var args []string
	if len(in.Adjusted.Subtitles) > 0 {
		args = append(args, "-c:s", "mov_text")
	}
	args = append(args, "-f", "mp4", "-movflags", "+faststart")
	switch {
	case expectedDV(in) != nil:
		args = append(args, "-tag:v", "dvh1", "-strict", "unofficial")
	case in.Probe.Video.Codec == "hevc":
		args = append(args, "-tag:v", "hvc1")
	}
	return args
}

// iso639 is l's three-letter code, which both muxers read.
func iso639(l release.Language) string {
	if l == "" {
		return ""
	}
	return language.MustParseBase(string(l)).ISO3()
}

// expectedDV is the Dolby Vision record the output carries: Profile 8.1
// at the source's level when the chain converts, else the source's own.
func expectedDV(in AdjustIn) *media.DolbyVision {
	dv := in.Probe.Video.DolbyVision
	if in.Adjusted.ConvertDV {
		return &media.DolbyVision{Profile: 8, Level: dv.Level, Compatibility: 1}
	}
	return dv
}

func expectOf(in AdjustIn) *Expect {
	a, p := in.Adjusted, in.Probe
	var audio []encode.Track
	for _, k := range a.Keep {
		t := p.Audio[k]
		t.Index = len(audio)
		audio = append(audio, t)
	}
	for _, d := range a.Adds {
		codec := "aac"
		if d.Kind == encode.AddAC3 {
			codec = "ac3"
		}
		audio = append(audio, encode.Track{
			Index: len(audio), Codec: codec, Channels: d.Channels, Language: d.Language, Title: d.Title, Added: true,
		})
	}
	return &Expect{
		Container: a.Container, Audio: audio, Subtitles: len(a.Subtitles), VideoCodec: p.Video.Codec,
		Packets: a.ConvertDV, DolbyVision: expectedDV(in), FrameRate: p.Video.FrameRate, Length: p.Length,
	}
}

// Fill is a step's arguments with its loudnorm filter's measured values.
func Fill(s Step, l Loudnorm) []string {
	args := slices.Clone(s.Args)
	measured := fmt.Sprintf(":measured_I=%.2f:measured_TP=%.2f:measured_LRA=%.2f:measured_thresh=%.2f:offset=%.2f:linear=true",
		l.InputI, l.InputTP, l.InputLRA, l.InputThresh, l.TargetOffset)
	filters := strings.Split(args[s.Fills], ",")
	for i, f := range filters {
		if strings.HasPrefix(f, "loudnorm=") {
			filters[i] = f + measured
		}
	}
	args[s.Fills] = strings.Join(filters, ",")
	return args
}

type Loudnorm struct{ InputI, InputTP, InputLRA, InputThresh, TargetOffset float64 }

// ParseLoudness reads the JSON loudnorm prints last in a measure's error
// output. A silent track measures -inf, which no second pass can take.
func ParseLoudness(tail string) (Loudnorm, error) {
	start, end := strings.LastIndex(tail, "{"), strings.LastIndex(tail, "}")
	if start < 0 || end < start {
		return Loudnorm{}, errors.New("the measure printed no loudness")
	}
	var raw struct {
		InputI       string `json:"input_i"`
		InputTP      string `json:"input_tp"`
		InputLRA     string `json:"input_lra"`
		InputThresh  string `json:"input_thresh"`
		TargetOffset string `json:"target_offset"`
	}
	if err := json.Unmarshal([]byte(tail[start:end+1]), &raw); err != nil {
		return Loudnorm{}, fmt.Errorf("read the measured loudness: %w", err)
	}
	var l Loudnorm
	for _, f := range []struct {
		to   *float64
		from string
	}{{&l.InputI, raw.InputI}, {&l.InputTP, raw.InputTP}, {&l.InputLRA, raw.InputLRA}, {&l.InputThresh, raw.InputThresh}, {&l.TargetOffset, raw.TargetOffset}} {
		v, err := strconv.ParseFloat(f.from, 64)
		if err != nil {
			return Loudnorm{}, fmt.Errorf("read the measured loudness %q: %w", f.from, err)
		}
		if math.IsInf(v, 0) || math.IsNaN(v) {
			return Loudnorm{}, fmt.Errorf("the measured loudness %q isn't a level", f.from)
		}
		*f.to = v
	}
	return l, nil
}
