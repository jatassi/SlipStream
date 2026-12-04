package converting

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/storing"
)

// toolEnv names the file a fake tool logs its arguments to; stallEnv makes
// its dovi_tool stop growing its output after the first write.
const (
	toolEnv  = "CONVERTING_TEST_TOOL"
	stallEnv = "CONVERTING_TEST_STALL"
)

// fakeTool stands in for ffmpeg, dovi_tool and mkvmerge, told apart by the
// arguments pipeline.Adjust gives each: ffmpeg reports five out-times over
// a 10 s source and a measure prints loudnorm's JSON; dovi_tool grows its
// output toward 1000 bytes; mkvmerge reports its percent and exits 1 with
// a warning.
func fakeTool(args []string) int {
	if f, err := os.OpenFile(os.Getenv(toolEnv), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		_, _ = fmt.Fprintln(f, strings.Join(args, " "))
		_ = f.Close()
	}
	after := func(flag string) string { return args[slices.Index(args, flag)+1] }
	tick := func() { time.Sleep(30 * time.Millisecond) }
	switch {
	case slices.Contains(args, "-progress"):
		for i := 1; i <= 5; i++ {
			fmt.Printf("out_time_us=%d\nspeed=2x\nprogress=continue\n", i*2_000_000)
			tick()
		}
		if out := args[len(args)-1]; out != "-" {
			return writeOut(out, 10)
		}
		fmt.Fprint(os.Stderr, `[Parsed_loudnorm_1 @ 0x1]
{
	"input_i" : "-32.25", "input_tp" : "-31.53", "input_lra" : "0.00", "input_thresh" : "-42.25",
	"target_offset" : "-0.05"
}`)
		return 0
	case args[0] == "-m":
		f, err := os.Create(after("-o"))
		if err != nil {
			return 3
		}
		defer func() { _ = f.Close() }()
		for range 5 {
			_, _ = f.Write(make([]byte, 200))
			if os.Getenv(stallEnv) != "" {
				time.Sleep(time.Hour)
			}
			tick()
		}
		return 0
	case args[0] == "--gui-mode":
		for _, pct := range []int{50, 100} {
			fmt.Printf("#GUI#progress %d%%\n", pct)
			tick()
		}
		fmt.Println("Warning: the track has no default duration")
		if code := writeOut(after("-o"), 10); code != 0 {
			return code
		}
		return 1
	}
	return 2
}

func writeOut(name string, n int) int {
	if err := os.WriteFile(name, make([]byte, n), 0o600); err != nil {
		return 3
	}
	return 0
}

type fakeProber struct {
	probes map[string]pipeline.Probe
}

func (f fakeProber) Probe(_ context.Context, path string) (pipeline.Probe, error) {
	p, ok := f.probes[path]
	if !ok {
		return pipeline.Probe{}, &media.UnreadableError{Line: "no such file"}
	}
	return p, nil
}

func (fakeProber) Packets(context.Context, string) (int64, error) { return 100, nil }

// recorder keeps every progress its runs report.
type recorder struct {
	Converter
	mu   sync.Mutex
	runs []*recorded
}

type recorded struct {
	Run
	out chan Progress
	mu  sync.Mutex
	got []Progress
}

func (c *recorder) Start(ctx context.Context, p pipeline.Plan) (Run, error) {
	r, err := c.Converter.Start(ctx, p)
	if err != nil {
		return nil, err
	}
	rec := &recorded{Run: r, out: make(chan Progress)}
	go func() {
		defer close(rec.out)
		for p := range r.Progress() {
			rec.mu.Lock()
			rec.got = append(rec.got, p)
			rec.mu.Unlock()
			rec.out <- p
		}
	}()
	c.mu.Lock()
	c.runs = append(c.runs, rec)
	c.mu.Unlock()
	return rec, nil
}

func (r *recorded) Progress() <-chan Progress { return r.out }

func (r *recorded) progress() []Progress {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.got)
}

var conversionID = []byte("0123456789abcdef")

const length = 10 * time.Second

var (
	rate24   = media.Rate{Num: 24000, Den: 1001}
	surround = encode.Track{Index: 0, Codec: "eac3", Channels: 6, Language: "en", Default: true}
	plain    = pipeline.Probe{
		Container: "matroska,webm", Length: length, Size: 5000,
		Video: pipeline.VideoProbe{Codec: "hevc", FrameRate: rate24, AvgFrameRate: rate24, Bytes: 1000},
		Audio: []encode.Track{surround},
	}
)

func withDV(p pipeline.Probe, dv media.DolbyVision) pipeline.Probe {
	p.Video.DolbyVision = &dv
	return p
}

func withStereo(p pipeline.Probe) pipeline.Probe {
	p.Audio = append(slices.Clone(p.Audio), encode.Track{Index: 1, Codec: "aac", Channels: 2, Language: "en", Title: encode.StereoTitle, Added: true})
	return p
}

type adjustWorld struct {
	t       *testing.T
	scratch string
	log     string
	conv    *recorder
	rh      *fakeHolder
	name    string
	results []string
}

// newAdjustWorld runs a holder over the Real converter with fake tools,
// reading src as the job's source and answering out as its output's probe.
func newAdjustWorld(t *testing.T, stall time.Duration, stalls bool, src, out pipeline.Probe) *adjustWorld {
	scratch := filepath.Join(t.TempDir(), "converting")
	disk, err := storing.NewOSDisk(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	id, err := storage.UUIDFromBytes(conversionID)
	if err != nil {
		t.Fatal(err)
	}
	w := &adjustWorld{
		t: t, scratch: scratch, log: filepath.Join(t.TempDir(), "args"), name: "c-" + id.String() + "-1",
		rh: &fakeHolder{intents: make(chan role.Snapshot[*cv1.Intent])},
	}
	env := append(os.Environ(), toolEnv+"="+w.log)
	if stalls {
		env = append(env, stallEnv+"=1")
	}
	timings := DefaultTimings()
	timings.Stall, timings.Progress = stall, 20*time.Millisecond
	conv, _ := Real(RealConfig{
		Tools:    clip.Tools{FFmpeg: os.Args[0], DoviTool: os.Args[0], MKVMerge: os.Args[0], Environ: env},
		Override: func() string { return "" }, Timings: timings,
	})
	w.conv = &recorder{Converter: conv}
	h := Hold(HolderConfig{
		Converter: w.conv, Proofs: fakeProofs{},
		Probe:   fakeProber{probes: map[string]pipeline.Probe{filepath.Join(scratch, "in", "s.mkv"): src, filepath.Join(scratch, "out", w.name): out}},
		Scratch: func() string { return scratch }, Override: func() string { return "" },
		Disk: disk, DB: storagetest.Local(t), Timings: timings, Log: slog.New(slog.DiscardHandler),
	})
	ctx, cancel := context.WithCancel(t.Context())
	done := make(chan struct{})
	go func() {
		defer close(done)
		_ = h.Run(ctx, w.rh)
	}()
	t.Cleanup(func() {
		cancel()
		<-done
	})
	return w
}

func (w *adjustWorld) intent(steps *cv1.Steps) {
	var jobs []*cv1.Job
	if steps != nil {
		jobs = append(jobs, &cv1.Job{
			ConversionId: conversionID, Attempt: 1, Stage: cv1.Stage_STAGE_READY, Start: true,
			Input: &cv1.Job_Scratch{Scratch: "in/s.mkv"}, Output: &cv1.Job_ScratchOut{ScratchOut: "out/" + w.name},
			Steps: steps, OriginalLanguage: "en", Pipeline: &cv1.Pipeline{Path: string(encode.CopyPath)},
		})
	}
	in := &cv1.Intent{Jobs: jobs, AtOnce: 1, Keep: []string{"in/s.mkv", "out/" + w.name, "work/" + w.name}}
	w.rh.intents <- role.Snapshot[*cv1.Intent]{Intent: in, Standing: role.Live}
}

// await waits for the holder to report want first.
func (w *adjustWorld) await(want string) {
	w.t.Helper()
	const within = 10 * time.Second
	want = string(conversionID) + "/1 " + want
	for deadline := time.Now().Add(within); ; time.Sleep(20 * time.Millisecond) {
		w.results = append(w.results, w.rh.take()...)
		if len(w.results) > 0 {
			if w.results[0] != want {
				w.t.Fatalf("results = %q, want %s first", w.results, want)
			}
			w.results = w.results[1:]
			return
		}
		if time.Now().After(deadline) {
			w.t.Fatalf("no result within %v, want %s", within, want)
		}
	}
}

// ran is each tool run's arguments, in order.
func (w *adjustWorld) ran() []string {
	b, err := os.ReadFile(w.log)
	if err != nil && !os.IsNotExist(err) {
		w.t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func (w *adjustWorld) run() *recorded {
	w.conv.mu.Lock()
	defer w.conv.mu.Unlock()
	return w.conv.runs[0]
}

func stepsOn(s encode.Steps) *cv1.Steps {
	return &cv1.Steps{
		Container: string(s.Container), AddStereo: s.AddStereo, Dv7To_81: s.DV7To81,
		LoudnessLufs: s.Loudness.LUFS, TruePeakDb: s.Loudness.TruePeak, LoudnessRange: s.Loudness.Range,
		StereoKbps: uint32(s.StereoKbps), Ac3Kbps: uint32(s.AC3Kbps), //nolint:gosec // the defaults
	}
}

var (
	stereoSteps, dv7Steps = func() (stereo, dv7 encode.Steps) {
		stereo, dv7 = encode.DefaultSteps(), encode.DefaultSteps()
		stereo.AddStereo, dv7.DV7To81 = true, true
		return stereo, dv7
	}()
	profile7  = withDV(plain, media.DolbyVision{Profile: 7, Level: 6, Compatibility: 6})
	profile81 = withDV(plain, media.DolbyVision{Profile: 8, Level: 6, Compatibility: 1})
)

// TestAPlanRunsAsOneRun runs adjustments' plans through the holder and the
// Real converter, over fake tools: the stereo plan's measure and main
// pass, and the Profile 7 chain's extract, dovi_tool, mkvmerge and main
// pass.
func TestAPlanRunsAsOneRun(t *testing.T) {
	for _, c := range []struct {
		name string
		run  func(t *testing.T)
	}{
		{"the measure fills the main pass and progress only grows", measureFillsTheMainPass},
		{"mkvmerge's warning passes and each step's work files go", mkvmergeWarns},
		{"a step that stops growing stalls", aStepStopsGrowing},
		{"a dropped job ends the plan", aDroppedJobEndsThePlan},
	} {
		t.Run(c.name, c.run)
	}
}

func measureFillsTheMainPass(t *testing.T) {
	w := newAdjustWorld(t, time.Minute, false, plain, withStereo(plain))
	w.intent(stepsOn(stereoSteps))
	w.await("started")
	w.await("exited 10")
	ran := w.ran()
	if len(ran) != 2 || !strings.Contains(ran[1], "measured_I=-32.25") {
		t.Errorf("ran %q, want the measure then a main pass filled with its loudness", ran)
	}
	var last int64
	for _, p := range w.run().progress() {
		if p.OutTimeUs < last {
			t.Fatalf("progress went from %d to %d", last, p.OutTimeUs)
		}
		last = p.OutTimeUs
	}
	if last != length.Microseconds() {
		t.Errorf("the last progress is %d µs, want the length %d", last, length.Microseconds())
	}
	if did := w.rh.dids[0]; !slices.Equal(did.GetAdded(), []string{string(encode.AddStereo)}) {
		t.Errorf("did = %v, want the stereo track added", did)
	}
}

func mkvmergeWarns(t *testing.T) {
	w := newAdjustWorld(t, time.Minute, false, profile7, profile81)
	w.intent(stepsOn(dv7Steps))
	w.await("started")
	w.await("exited 10")
	if ran := w.ran(); len(ran) != 4 {
		t.Errorf("ran %q, want the extract, dovi_tool, mkvmerge and the main pass", ran)
	}
	entries, err := os.ReadDir(filepath.Join(w.scratch, "work", w.name))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != "v.mkv" {
			t.Errorf("the work folder still holds %s", e.Name())
		}
	}
	if !w.rh.dids[0].GetDolbyVision() {
		t.Errorf("did = %v, want Profile 7 converted", w.rh.dids[0])
	}
}

func aStepStopsGrowing(t *testing.T) {
	w := newAdjustWorld(t, time.Second, true, profile7, profile81)
	w.intent(stepsOn(dv7Steps))
	w.await("started")
	w.await("fault stalled")
}

func aDroppedJobEndsThePlan(t *testing.T) {
	w := newAdjustWorld(t, time.Minute, true, profile7, profile81)
	w.intent(stepsOn(dv7Steps))
	w.await("started")
	for deadline := time.Now().Add(10 * time.Second); len(w.ran()) < 2; time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("dovi_tool never ran: %q", w.ran())
		}
	}
	w.intent(nil)
	done := make(chan Exit, 1)
	go func() { done <- w.run().Wait() }()
	select {
	case e := <-done:
		if e.Code == 0 {
			t.Error("the killed plan exited 0")
		}
	case <-time.After(DefaultTimings().KillGrace + 5*time.Second):
		t.Fatal("the killed plan is still running")
	}
	if ran := w.ran(); len(ran) != 2 {
		t.Errorf("ran %q, want nothing after dovi_tool", ran)
	}
	if got := w.rh.take(); len(got) > 0 {
		t.Errorf("results = %q, want none for a dropped job", got)
	}
}
