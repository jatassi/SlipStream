package pipeline_test

import (
	"math"
	"math/rand/v2"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
)

type adjustGen struct{ r *rand.Rand }

func (g adjustGen) pick(n int) int { return g.r.IntN(n) }

func (g adjustGen) subset(n int) []int {
	var out []int
	for i := range n {
		if g.r.IntN(2) == 0 {
			out = append(out, i)
		}
	}
	return out
}

func (g adjustGen) in() pipeline.AdjustIn {
	languages := []release.Language{"", "en", "fr", "de", "ja"}
	codecs := []string{"truehd", "dts", "ac3", "eac3", "aac", "flac"}
	p := pipeline.Probe{
		Container: "matroska,webm", Length: time.Duration(1+g.pick(7200)) * time.Second, Size: int64(1 + g.pick(1<<30)),
		Video: pipeline.VideoProbe{
			Codec: []string{"hevc", "h264"}[g.pick(2)], FrameRate: media.Rate{Num: 24000, Den: 1001}, AvgFrameRate: media.Rate{Num: 24000, Den: 1001},
			Bytes: int64(1 + g.pick(1<<30)),
		},
	}
	if g.pick(4) == 0 {
		p.Video.AvgFrameRate = media.Rate{Num: 2997, Den: 125}
	}
	if p.Video.Codec == "hevc" && g.pick(2) == 0 {
		p.Video.DolbyVision = &media.DolbyVision{Profile: []int{5, 7, 8}[g.pick(3)], Level: 1 + g.pick(13), Compatibility: []int{0, 1, 6}[g.pick(3)]}
		p.Video.DualLayer = p.Video.DolbyVision.Profile == 7 && g.pick(4) == 0
	}
	for i := range 1 + g.pick(5) {
		p.Audio = append(p.Audio, encode.Track{
			Index: i, Codec: codecs[g.pick(len(codecs))], Channels: []int{2, 6, 8}[g.pick(3)], Language: languages[g.pick(len(languages))],
			Default: i == 0, Title: []string{"", "Commentary", "Main"}[g.pick(3)],
		})
	}
	for i := range g.pick(4) {
		p.Subtitles = append(p.Subtitles, encode.Subtitle{Index: i, Codec: "subrip", Language: languages[g.pick(len(languages))]})
	}
	a := encode.Adjusted{
		Keep: g.subset(len(p.Audio)), Main: -1, Subtitles: g.subset(len(p.Subtitles)),
		Container: []encode.Container{encode.MKV, encode.MP4}[g.pick(2)], From: p.Container,
		ConvertDV: p.Video.DolbyVision != nil && p.Video.DolbyVision.Profile == 7 && g.pick(2) == 0,
	}
	if len(a.Keep) > 0 {
		a.Main = a.Keep[g.pick(len(a.Keep))]
		main := p.Audio[a.Main]
		if g.pick(2) == 0 {
			a.Adds = append(a.Adds, encode.Add{Kind: encode.AddStereo, From: a.Main, Channels: 2, Language: main.Language, Title: encode.StereoTitle, Kbps: 192})
		}
		if main.Channels > 2 && g.pick(2) == 0 {
			a.Adds = append(a.Adds, encode.Add{
				Kind: encode.AddAC3, From: a.Main, Channels: 6, Downmix: main.Channels == 8, Language: main.Language, Title: encode.AC3Title, Kbps: 640,
			})
		}
	}
	s := encode.Steps{
		Container: encode.StepsContainer(a.Container), Loudness: encode.Loudness{LUFS: -24, TruePeak: -2, Range: 7}, StereoKbps: 192, AC3Kbps: 640,
		AddStereo: slices.ContainsFunc(a.Adds, func(d encode.Add) bool { return d.Kind == encode.AddStereo }),
	}
	return pipeline.AdjustIn{In: "/lib/src.mkv", Out: "/root/.slipstream/holding/c-4-1.part", Work: "/scratch/work/c-4-1", Adjusted: a, Steps: s, Probe: p}
}

// output is the file a step writes, "-" for a measure's null output.
func output(s pipeline.Step) string {
	if s.Tool == pipeline.FFmpeg {
		return s.Args[len(s.Args)-1]
	}
	return s.Args[slices.Index(s.Args, "-o")+1]
}

// FuzzAdjust checks Adjust's plans over generated sources and adjustments.
func FuzzAdjust(f *testing.F) {
	for seed := range uint64(500) {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, seed uint64) {
		in := adjustGen{r: rand.New(rand.NewPCG(seed, 1))}.in() //nolint:gosec // seeded on purpose so each seed replays
		a, v := in.Adjusted, in.Probe.Video
		p, err := pipeline.Adjust(in)
		refuses := a.ConvertDV && (v.DualLayer || v.FrameRate != v.AvgFrameRate)
		if code, ok := pipeline.SourceFault(err); refuses != ok || ok && code != "dv_unconvertible" {
			t.Fatalf("refuses %v, Adjust's error %v", refuses, err)
		}
		if refuses {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		stereo := slices.ContainsFunc(a.Adds, func(d encode.Add) bool { return d.Kind == encode.AddStereo })
		checkSteps(t, in, p, stereo)
		checkMain(t, in, p.Steps[len(p.Steps)-1], stereo)
		checkExpect(t, in, *p.Expect)
	})
}

// checkSteps holds the plan's shape: its tools in order, weights summing
// to 1, no video encode, and each written file read later or removed only
// once written.
func checkSteps(t *testing.T, in pipeline.AdjustIn, p pipeline.Plan, stereo bool) {
	t.Helper()
	want := []pipeline.Tool{pipeline.FFmpeg}
	if in.Adjusted.ConvertDV {
		want = []pipeline.Tool{pipeline.FFmpeg, pipeline.DoviTool, pipeline.MKVMerge, pipeline.FFmpeg}
	}
	if stereo {
		want = append([]pipeline.Tool{pipeline.FFmpeg}, want...)
	}
	var sum float64
	for i, s := range p.Steps {
		if i >= len(want) || s.Tool != want[i] || s.Weight <= 0 {
			t.Fatalf("step %d is %s weighing %v, want the tools %v", i, s.Tool, s.Weight, want)
		}
		sum += s.Weight
		if c := values(s.Args, "-c:v"); slices.ContainsFunc(c, func(v string) bool { return v != "copy" }) || slices.Contains(s.Args, "-vf") {
			t.Fatalf("step %d encodes video: %v", i, s.Args)
		}
		if s.Measures != (stereo && i == 0) {
			t.Fatalf("step %d measures %v", i, s.Measures)
		}
	}
	if len(p.Steps) != len(want) || math.Abs(sum-1) > 1e-9 {
		t.Fatalf("%d steps weighing %v, want %d weighing 1", len(p.Steps), sum, len(want))
	}
	checkFiles(t, in, p)
}

// checkFiles holds that each step's output is a later step's input or
// Out, the last step's is Out, and a step removes only files written
// before it.
func checkFiles(t *testing.T, in pipeline.AdjustIn, p pipeline.Plan) {
	t.Helper()
	written := map[string]bool{}
	for i, s := range p.Steps {
		for _, r := range s.Remove {
			if !written[r] {
				t.Fatalf("step %d removes %s, which no earlier step wrote", i, r)
			}
		}
		out := output(s)
		written[out] = true
		later := slices.ContainsFunc(p.Steps[i+1:], func(n pipeline.Step) bool { return slices.Contains(n.Args, out) })
		if s.Measures != (out == "-") || !s.Measures && out != in.Out && !later || i == len(p.Steps)-1 && out != in.Out {
			t.Fatalf("step %d writes %s, which no later step reads", i, out)
		}
	}
}

// checkMain holds the main pass's audio: the kept tracks then each added
// one mapped once, and each added track's disposition, title, language
// and tag.
func checkMain(t *testing.T, in pipeline.AdjustIn, main pipeline.Step, stereo bool) {
	t.Helper()
	a := in.Adjusted
	var mapped, want []string
	for _, m := range values(main.Args, "-map") {
		if strings.HasPrefix(m, "0:a:") {
			mapped = append(mapped, m)
		}
	}
	for _, k := range a.Keep {
		want = append(want, "0:a:"+strconv.Itoa(k))
	}
	for _, d := range a.Adds {
		want = append(want, "0:a:"+strconv.Itoa(d.From))
	}
	if !slices.Equal(mapped, want) {
		t.Fatalf("maps audio %v, want %v", mapped, want)
	}
	title := "title="
	if a.Container == encode.MP4 {
		title = "handler_name="
	}
	for j, d := range a.Adds {
		n := strconv.Itoa(len(a.Keep) + j)
		meta := values(main.Args, "-metadata:s:a:"+n)
		if !slices.Equal(values(main.Args, "-disposition:a:"+n), []string{"0"}) || !slices.Contains(meta, title+d.Title) ||
			d.Language != "" && !slices.ContainsFunc(meta, func(m string) bool { return strings.HasPrefix(m, "language=") }) ||
			slices.Contains(meta, encode.AddedTag+"=1") != (a.Container == encode.MKV) {
			t.Fatalf("added track %s: %v", n, main.Args)
		}
	}
	if (main.Fills >= 0) != stereo || stereo && !strings.Contains(main.Args[main.Fills], "loudnorm=") {
		t.Fatalf("main pass fills %d with stereo %v", main.Fills, stereo)
	}
}

// checkExpect holds that Expect names the mapped tracks in output order.
func checkExpect(t *testing.T, in pipeline.AdjustIn, e pipeline.Expect) {
	t.Helper()
	a := in.Adjusted
	if len(e.Audio) != len(a.Keep)+len(a.Adds) || e.Subtitles != len(a.Subtitles) || e.Container != a.Container || e.Packets != a.ConvertDV {
		t.Fatalf("expects %+v of %+v", e, a)
	}
	for i, k := range a.Keep {
		if src := in.Probe.Audio[k]; e.Audio[i].Codec != src.Codec || e.Audio[i].Title != src.Title || e.Audio[i].Added {
			t.Fatalf("expects kept track %d as %+v, source %+v", i, e.Audio[i], src)
		}
	}
	for j, d := range a.Adds {
		if got := e.Audio[len(a.Keep)+j]; !got.Added || got.Title != d.Title || got.Channels != d.Channels || got.Default {
			t.Fatalf("expects added track %+v from %+v", got, d)
		}
	}
}

func readTestdata(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", "adjust", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

// TestDolbyVision7Golden pins the Profile 7 chain to MP4 with a stereo
// track, usage 9 of the design.
func TestDolbyVision7Golden(t *testing.T) {
	in := pipeline.AdjustIn{
		In: "/lib/Westworld.mkv", Out: "/root/holding/c-9-1.part", Work: "/scratch/work/c-9-1",
		Steps: encode.Steps{Container: encode.StepsMP4, AddStereo: true, DV7To81: true, Loudness: encode.Loudness{LUFS: -24, TruePeak: -2, Range: 7}, StereoKbps: 192},
		Probe: pipeline.Probe{
			Container: "matroska,webm", Length: 3600 * time.Second, Size: 18_800_000_000,
			Video: pipeline.VideoProbe{
				Codec: "hevc", FrameRate: media.Rate{Num: 24000, Den: 1001}, AvgFrameRate: media.Rate{Num: 24000, Den: 1001},
				DolbyVision: &media.DolbyVision{Profile: 7, Level: 6, Compatibility: 6}, Bytes: 16_000_000_000,
			},
			Audio:     []encode.Track{{Index: 0, Codec: "eac3", Channels: 6, Language: "en", Default: true}},
			Subtitles: []encode.Subtitle{{Index: 0, Codec: "subrip", Language: "en"}},
		},
		Adjusted: encode.Adjusted{
			Keep: []int{0}, Main: 0, Subtitles: []int{0}, Container: encode.MP4, ConvertDV: true, From: "matroska,webm",
			Adds: []encode.Add{{Kind: encode.AddStereo, From: 0, Channels: 2, Language: "en", Title: encode.StereoTitle, Kbps: 192}},
		},
	}
	p, err := pipeline.Adjust(in)
	if err != nil {
		t.Fatal(err)
	}
	var b strings.Builder
	for _, s := range p.Steps {
		b.WriteString("# " + string(s.Tool) + " weight " + strconv.FormatFloat(s.Weight, 'f', 2, 64))
		if len(s.Remove) > 0 {
			b.WriteString(" removes " + filepath.ToSlash(strings.Join(s.Remove, " ")))
		}
		b.WriteString("\n" + filepath.ToSlash(quote(s.Args)) + "\n\n")
	}
	path := filepath.Join("testdata", "adjust", "dv7-mp4.golden")
	if *update {
		if err := os.WriteFile(path, []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := string(readTestdata(t, "dv7-mp4.golden")); got != b.String() {
		t.Errorf("%s is stale; run go test ./internal/converting/pipeline -update\n%s", path, b.String())
	}
	if dv := p.Expect.DolbyVision; *dv != (media.DolbyVision{Profile: 8, Level: 6, Compatibility: 1}) || !p.Expect.Packets {
		t.Errorf("expects %+v, packets %v", dv, p.Expect.Packets)
	}
}

func TestParseProbe(t *testing.T) {
	dualLayer := `{"format": {"format_name": "matroska,webm", "duration": "10.0", "size": "1000"}, "streams": [
		{"codec_type": "video", "codec_name": "hevc", "r_frame_rate": "24000/1001", "avg_frame_rate": "24000/1001",
		 "side_data_list": [{"side_data_type": "DOVI configuration record", "dv_profile": 7, "dv_level": 6, "dv_bl_signal_compatibility_id": 6}]},
		{"codec_type": "video", "codec_name": "hevc", "r_frame_rate": "24000/1001", "avg_frame_rate": "24000/1001"}]}`
	cases := []struct {
		name string
		json []byte
		want pipeline.Probe
	}{
		{"multitrack", readTestdata(t, "multitrack.probe.json"), pipeline.Probe{
			Container: "matroska,webm", Length: 2023 * time.Millisecond, Size: 299791, Attachments: 1, Chapters: 2,
			Video: pipeline.VideoProbe{Codec: "h264", FrameRate: media.Rate{Num: 24000, Den: 1001}, AvgFrameRate: media.Rate{Num: 24000, Den: 1001}, Bytes: 299791},
			Audio: []encode.Track{
				{Index: 0, Codec: "ac3", Channels: 6, Language: "en", Default: true},
				{Index: 1, Codec: "aac", Channels: 1, Language: "fr", Title: "Commentaire du réalisateur", Comment: true},
				{Index: 2, Codec: "aac", Channels: 1, Language: "en", Title: encode.StereoTitle, Added: true},
			},
			Subtitles: []encode.Subtitle{{Index: 0, Codec: "subrip", Language: "en"}},
		}},
		{"dv8", readTestdata(t, "dv8.probe.json"), pipeline.Probe{
			Container: "matroska,webm", Length: time.Second, Size: 33825,
			Video: pipeline.VideoProbe{
				Codec: "hevc", FrameRate: media.Rate{Num: 24, Den: 1}, AvgFrameRate: media.Rate{Num: 24, Den: 1},
				DolbyVision: &media.DolbyVision{Profile: 8, Level: 1, Compatibility: 1}, Bytes: 33825,
			},
		}},
		{"dual layer", []byte(dualLayer), pipeline.Probe{
			Container: "matroska,webm", Length: 10 * time.Second, Size: 1000,
			Video: pipeline.VideoProbe{
				Codec: "hevc", FrameRate: media.Rate{Num: 24000, Den: 1001}, AvgFrameRate: media.Rate{Num: 24000, Den: 1001},
				DolbyVision: &media.DolbyVision{Profile: 7, Level: 6, Compatibility: 6}, DualLayer: true, Bytes: 1000,
			},
		}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := pipeline.ParseProbe(c.json)
			if err != nil {
				t.Fatal(err)
			}
			if !probesEqual(got, c.want) {
				t.Errorf("got %+v\nwant %+v", got, c.want)
			}
			if src := got.Source(); src.Attachments != c.want.Attachments || len(src.Audio) != len(c.want.Audio) || src.VideoCodec != c.want.Video.Codec {
				t.Errorf("Source %+v", src)
			}
		})
	}
	if _, err := pipeline.ParseProbe([]byte(`{"format": {}, "streams": [{"codec_type": "audio"}]}`)); err == nil {
		t.Error("a probe with no video parsed")
	}
}

func probesEqual(a, b pipeline.Probe) bool {
	dv := func(d *media.DolbyVision) media.DolbyVision {
		if d == nil {
			return media.DolbyVision{Profile: -1}
		}
		return *d
	}
	av, bv := a.Video, b.Video
	av.DolbyVision, bv.DolbyVision = nil, nil
	a.Video, b.Video = av, bv
	return dv(a.Video.DolbyVision) == dv(b.Video.DolbyVision) && slices.Equal(a.Audio, b.Audio) && slices.Equal(a.Subtitles, b.Subtitles) &&
		a.Container == b.Container && a.Length == b.Length && a.Size == b.Size && a.Video == b.Video &&
		a.Attachments == b.Attachments && a.Chapters == b.Chapters
}

func TestLoudness(t *testing.T) {
	l, err := pipeline.ParseLoudness(string(readTestdata(t, "loudnorm.txt")))
	if err != nil {
		t.Fatal(err)
	}
	if l != (pipeline.Loudnorm{InputI: -32.25, InputTP: -31.53, InputLRA: 0, InputThresh: -42.25, TargetOffset: -0.05}) {
		t.Fatalf("parsed %+v", l)
	}
	step := pipeline.Step{Args: []string{"-filter:a:1", "aformat=channel_layouts=stereo,loudnorm=I=-24:TP=-2:LRA=7,aresample=48000"}, Fills: 1}
	want := "aformat=channel_layouts=stereo,loudnorm=I=-24:TP=-2:LRA=7:measured_I=-32.25:measured_TP=-31.53:measured_LRA=0.00:" +
		"measured_thresh=-42.25:offset=-0.05:linear=true,aresample=48000"
	if got := pipeline.Fill(step, l); got[1] != want || step.Args[1] == want {
		t.Fatalf("filled %q", got[1])
	}
	for _, tail := range []string{"no json here", `{"input_i" : "-inf", "input_tp" : "-inf", "input_lra" : "0.00", "input_thresh" : "-70.00", "target_offset" : "0.00"}`} {
		if _, err := pipeline.ParseLoudness(tail); err == nil {
			t.Errorf("parsed %q", tail)
		}
	}
}

func TestCheck(t *testing.T) {
	expect := pipeline.Expect{
		Container: encode.MKV, VideoCodec: "hevc", Subtitles: 1, Packets: true, Length: time.Hour, Tolerance: time.Second,
		FrameRate: media.Rate{Num: 24000, Den: 1001}, DolbyVision: &media.DolbyVision{Profile: 8, Level: 6, Compatibility: 1},
		Audio: []encode.Track{
			{Index: 0, Codec: "truehd", Channels: 8, Language: "en", Default: true},
			{Index: 1, Codec: "aac", Channels: 2, Language: "en", Title: encode.StereoTitle, Added: true},
		},
	}
	out := func(edit func(p *pipeline.Probe)) pipeline.Probe {
		p := pipeline.Probe{
			Container: "matroska,webm", Length: time.Hour + 500*time.Millisecond, Subtitles: []encode.Subtitle{{Codec: "subrip"}},
			Video: pipeline.VideoProbe{Codec: "hevc", FrameRate: expect.FrameRate, DolbyVision: &media.DolbyVision{Profile: 8, Level: 6, Compatibility: 1}},
			Audio: slices.Clone(expect.Audio),
		}
		edit(&p)
		return p
	}
	cases := []struct {
		name    string
		out     pipeline.Probe
		packets int64
		want    string
	}{
		{"as expected", out(func(*pipeline.Probe) {}), 100, ""},
		{"short", out(func(p *pipeline.Probe) { p.Length = time.Hour - 2*time.Second }), 100, "short_output"},
		{"another container", out(func(p *pipeline.Probe) { p.Container = "mov,mp4,m4a,3gp,3g2,mj2" }), 100, "streams"},
		{"a missing track", out(func(p *pipeline.Probe) { p.Audio = p.Audio[:1] }), 100, "streams"},
		{"another codec", out(func(p *pipeline.Probe) { p.Audio[1].Codec = "ac3" }), 100, "streams"},
		{"an added track default", out(func(p *pipeline.Probe) { p.Audio[1].Default = true }), 100, "streams"},
		{"a lost subtitle", out(func(p *pipeline.Probe) { p.Subtitles = nil }), 100, "streams"},
		{"another frame rate", out(func(p *pipeline.Probe) { p.Video.FrameRate = media.Rate{Num: 24, Den: 1} }), 100, "streams"},
		{"a lost packet", out(func(*pipeline.Probe) {}), 99, "streams"},
		{"no Dolby Vision", out(func(p *pipeline.Probe) { p.Video.DolbyVision = nil }), 100, "dv_lost"},
		{"another profile", out(func(p *pipeline.Probe) { p.Video.DolbyVision.Profile = 7 }), 100, "dv_lost"},
	}
	for _, c := range cases {
		if got := pipeline.Check(expect, c.out, 100, c.packets); got != c.want {
			t.Errorf("%s: %q, want %q", c.name, got, c.want)
		}
	}
}

func TestClassify(t *testing.T) {
	cases := []struct {
		tool   pipeline.Tool
		code   int
		killed bool
		tail   string
		fault  string
		ok     bool
	}{
		{pipeline.FFmpeg, 0, false, "", "", true},
		{pipeline.FFmpeg, 1, false, "Unknown encoder 'x'", "encoder", false},
		{pipeline.FFmpeg, 1, false, "Error opening input files", "unreadable", false},
		{pipeline.FFmpeg, 1, false, "segfault", "crash", false},
		{pipeline.FFmpeg, 1, false, "No space left on device", "disk_full", false},
		{pipeline.MKVMerge, 1, false, "Warning: something", "", true},
		{pipeline.MKVMerge, 2, false, "Error: something", "crash", false},
		{pipeline.MKVMerge, 2, false, "No space left on device", "disk_full", false},
		{pipeline.DoviTool, 0, false, "", "", true},
		{pipeline.DoviTool, 1, false, "Error: invalid RPU", "dv_unconvertible", false},
		{pipeline.DoviTool, -1, true, "", "crash", false},
		{pipeline.DoviTool, 1, false, "There is not enough space on the disk", "disk_full", false},
	}
	for _, c := range cases {
		if fault, ok := pipeline.Classify(c.tool, c.code, c.killed, c.tail); fault != c.fault || ok != c.ok {
			t.Errorf("%s exit %d killed %v: %q %v, want %q %v", c.tool, c.code, c.killed, fault, ok, c.fault, c.ok)
		}
	}
}
