package converting

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/internal/drivers"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/proctree"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/setting"
)

type realProofs struct {
	cfg      RealConfig
	conv     *realConverter
	adapters drivers.Reader
	probe    probe
	digest   *binaryDigest
	// last is the signature Signature last read, which AdjustSignature
	// signs without reading the adapters again.
	mu   sync.Mutex
	last Signature
}

func (p *realProofs) Signature(ctx context.Context) (Signature, []Device, error) {
	sig, devices, err := readSignature(ctx, p.digest, p.conv.ffmpeg(), p.adapters)
	if err == nil {
		p.mu.Lock()
		p.last = sig
		p.mu.Unlock()
	}
	return sig, devices, err
}

// trialSource is the size a test run's clip stands for. Out never scales
// up, so a clip read at its own size would copy its video and prove no
// encoder; read as this, it re-encodes to the 852x480 of trialHeight.
var trialSource = struct{ W, H int }{1920, 1080}

const (
	trialHeight = encode.P480
	trialKbps   = 2000
	// pauseSettle is how long after p a paused run's progress has to stop,
	// and pauseHeld how long it then stays still.
	pauseSettle = 1500 * time.Millisecond
	pauseHeld   = time.Second
)

func (p *realProofs) Test(ctx context.Context, k encode.Key) (Proved, error) {
	proved, _, err := p.test(ctx, k)
	return proved, err
}

// test is Test, and whether a hardware row opened its encoder.
func (p *realProofs) test(ctx context.Context, k encode.Key) (Proved, bool, error) {
	if k.Step != "" {
		proved, err := p.testStep(ctx, k.Step)
		return proved, false, err
	}
	sig, devices, err := p.Signature(ctx)
	if err != nil {
		return Proved{}, false, err
	}
	dir, err := p.runFolder(k.Shape.String() + "-" + string(k.Class))
	if err != nil {
		return Proved{}, false, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	made, err := clip.Make(ctx, p.cfg.Tools, k.Class, clip.Trial, dir)
	if err != nil {
		return Proved{}, false, err
	}
	src, err := p.cfg.Media.Probe(ctx, made)
	if err != nil {
		return Proved{}, false, fmt.Errorf("probe the %s clip: %w", k.Class, err)
	}
	src.Width, src.Height, src.Bitrate = trialSource.W, trialSource.H, 0
	s := encode.Settings{
		Codec: k.Shape.Codec, MaxHeight: trialHeight, Kbps: trialKbps, Depth: k.Shape.Depth, Range: k.Shape.Range,
		KeepDV: k.Shape.KeepDV, Curve: k.Shape.Curve, Audio: encode.CopyAudio, Container: encode.MKV,
	}
	proved, opened := Proved{Signature: sig}, false
	for _, row := range pipeline.For(runtime.GOOS, k.Shape) {
		hardware := row.Pipeline.Path != encode.Processor
		candidates := devicesOf(row.Pipeline, devices)
		if len(candidates) == 0 {
			proved.Tries = append(proved.Tries, Try{Pipeline: row.Pipeline, Err: "This Node has no graphics card this pipeline can use."})
			continue
		}
		for i, device := range candidates {
			job := pipeline.Job{
				Input: made, Output: filepath.Join(dir, fmt.Sprintf("%s-%d.mkv", row.Name, i)), OS: runtime.GOOS,
				Settings: s, Source: src, Pipeline: row.Pipeline, Device: device,
			}
			t := p.try(ctx, job)
			opened = opened || (hardware && t.opened)
			proved.Tries = append(proved.Tries, Try{Pipeline: row.Pipeline, Err: t.err})
			if t.err != "" {
				continue
			}
			w, h := encode.Out(src, s)
			proved.Passed, proved.Pipeline, proved.Device = true, row.Pipeline, device
			proved.Speed = t.speed * float64(w*h) / float64(trialSource.W*trialSource.H)
			job.Output = filepath.Join(dir, fmt.Sprintf("%s-%d-pause.mkv", row.Name, i))
			proved.Pauses = p.pauses(ctx, job)
			return proved, opened, nil
		}
	}
	return proved, opened, nil
}

// runFolder makes a test run's own folder under the scratch folder's
// clips.
func (p *realProofs) runFolder(name string) (string, error) {
	clips := filepath.Join(p.cfg.Scratch(), clipsDir)
	if err := os.MkdirAll(clips, 0o750); err != nil {
		return "", fmt.Errorf("create the clips folder: %w", err)
	}
	dir, err := os.MkdirTemp(clips, name+"-")
	if err != nil {
		return "", fmt.Errorf("create the test run's folder: %w", err)
	}
	return dir, nil
}

// stepRuns are each step key's clip and choices: every choice on over
// the clip with every kind of track, and Profile 7 conversion alone over
// the Profile 7 clip.
var stepRuns = map[encode.Step]struct {
	clip  encode.Class
	steps func(*encode.Steps)
}{
	encode.StepAdjust: {clip.Adjust, func(s *encode.Steps) {
		s.Container, s.DropLanguages, s.DropCommentary, s.AddStereo, s.AddAC3, s.DV7To81 = encode.StepsMP4, true, true, true, true, true
	}},
	encode.StepAdjustDV7: {clip.DV7, func(s *encode.Steps) { s.DV7To81 = true }},
}

// trialOriginal is the original language a step key's test run keeps.
const trialOriginal release.Language = "en"

// testStep adjusts the step's clip as a job would, checks the output
// against the plan's Expect, and records the source's bytes per second.
// With no mkvmerge, adjust_dv7 fails before it runs.
func (p *realProofs) testStep(ctx context.Context, step encode.Step) (Proved, error) {
	sig, err := p.AdjustSignature(ctx)
	if err != nil {
		return Proved{}, err
	}
	proved := Proved{Signature: sig}
	if step == encode.StepAdjustDV7 && p.conv.installed.get() == "" {
		proved.Tries = []Try{{Pipeline: encode.PipelineCopy, Err: MKVMergeMissing}}
		return proved, nil
	}
	dir, err := p.runFolder(string(step))
	if err != nil {
		return Proved{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	run := stepRuns[step]
	made, err := clip.Make(ctx, p.conv.tools(), run.clip, clip.Trial, dir)
	if err != nil {
		return Proved{}, err
	}
	probe := FFprobe{Path: p.cfg.Tools.FFprobe, Environ: p.cfg.Tools.Environ}
	src, err := probe.Probe(ctx, made)
	if err != nil {
		return Proved{}, fmt.Errorf("probe the %s clip: %w", run.clip, err)
	}
	steps := encode.DefaultSteps()
	run.steps(&steps)
	keep := encode.Keep{Only: []release.Language{trialOriginal}}
	plan, err := pipeline.Adjust(pipeline.AdjustIn{
		In: made, Out: filepath.Join(dir, "adjusted"), Work: dir,
		Adjusted: encode.Adjust(steps, src.Source(), keep, trialOriginal), Steps: steps, Probe: src,
	})
	if err != nil {
		return Proved{}, fmt.Errorf("plan the %s test run: %w", step, err)
	}
	plan.Expect.Tolerance = p.cfg.Timings.LengthTolerance.Of(plan.Expect.Length)
	start := time.Now()
	fault := p.adjust(ctx, probe, plan)
	proved.Tries = []Try{{Pipeline: encode.PipelineCopy, Err: fault}}
	if fault == "" {
		proved.Passed, proved.Pipeline = true, encode.PipelineCopy
		proved.Rate = float64(src.Size) / time.Since(start).Seconds()
	}
	return proved, nil
}

// adjust runs plan inside Timings.Trial and is why its output isn't what
// the plan expects, empty when it is.
func (p *realProofs) adjust(ctx context.Context, probe FFprobe, plan pipeline.Plan) string {
	ctx, cancel := context.WithTimeout(ctx, p.cfg.Timings.Trial)
	defer cancel()
	run, err := p.conv.Start(ctx, plan)
	if err != nil {
		return fmt.Sprintf("%s didn't start.", plan.Steps[0].Tool)
	}
	for range run.Progress() {
	}
	e := run.Wait()
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		return fmt.Sprintf("It took longer than the test run's limit of %s.", setting.Words(p.cfg.Timings.Trial))
	case e.Code != 0:
		return fmt.Sprintf("%s exited with code %d. %s", plan.Steps[e.Step].Tool, e.Code, lastLine(e.Tail))
	}
	out, err := probe.Probe(ctx, plan.Out)
	if err != nil {
		return "ffprobe can't read its output."
	}
	var in, made int64
	if plan.Expect.Packets {
		if in, err = probe.Packets(ctx, plan.In); err != nil {
			return "ffprobe can't count the source's packets."
		}
		if made, err = probe.Packets(ctx, plan.Out); err != nil {
			return "ffprobe can't count its output's packets."
		}
	}
	if code := pipeline.Check(*plan.Expect, out, in, made); code != "" {
		return fmt.Sprintf("Its output fails the %s check.", code)
	}
	return ""
}

// devicesOf is each adapter a pipeline can open, as its row's Init names
// it: a render node's path for VA-API and Linux Quick Sync, an NVIDIA
// GPU's index for CUDA, and one empty device for Windows Quick Sync,
// VideoToolbox and the processor.
func devicesOf(p encode.Pipeline, devices []Device) []string {
	if p.Path == encode.Processor {
		return []string{""}
	}
	var out []string
	vendor := func(d Device, name string) bool { return strings.Contains(strings.ToLower(d.Vendor), name) }
	gpus := 0
	for _, d := range devices {
		switch p.API {
		case encode.CUDA:
			if vendor(d, "nvidia") {
				out = append(out, strconv.Itoa(gpus))
				gpus++
			}
		case encode.VAAPI, encode.QSV:
			switch {
			case runtime.GOOS == "windows" && p.API == encode.QSV && vendor(d, "intel"):
				return []string{""}
			case strings.HasPrefix(d.Name, "renderD") && (p.API == encode.VAAPI || vendor(d, "intel")):
				out = append(out, "/dev/dri/"+d.Name)
			}
		case encode.VideoToolbox:
			if vendor(d, "apple") {
				return []string{""}
			}
		}
	}
	return out
}

type tried struct {
	// opened is whether the run got as far as encoding a frame.
	opened bool
	speed  float64
	// err is empty when the run exited 0 inside Timings.Trial with an
	// output that has the settings' codec, depth and range in limited
	// range.
	err string
}

func (p *realProofs) try(ctx context.Context, job pipeline.Job) tried {
	plan, err := pipeline.Make(job)
	if err != nil {
		return tried{err: "SlipStream can't build this pipeline's arguments."}
	}
	ctx, cancel := context.WithTimeout(ctx, p.cfg.Timings.Trial)
	defer cancel()
	run, err := p.conv.Start(ctx, plan)
	if err != nil {
		return tried{err: "ffmpeg didn't start."}
	}
	var last Progress
	for pr := range run.Progress() {
		last = pr
	}
	e := run.Wait()
	t := tried{opened: last.OutTimeUs > 0 || e.Code == 0, speed: last.Speed}
	switch {
	case errors.Is(ctx.Err(), context.DeadlineExceeded):
		t.err = fmt.Sprintf("It took longer than the test run's limit of %s.", setting.Words(p.cfg.Timings.Trial))
	case e.Code != 0:
		t.err = fmt.Sprintf("ffmpeg exited with code %d. %s", e.Code, lastLine(e.Tail))
	default:
		t.err = p.check(ctx, job)
	}
	return t
}

// check is why job's output isn't what its settings make, empty when it
// is.
func (p *realProofs) check(ctx context.Context, job pipeline.Job) string {
	out, err := p.cfg.Media.Probe(ctx, job.Output)
	if err != nil {
		return "ffprobe can't read its output."
	}
	s := job.Settings
	switch {
	case encode.Codec(out.Codec) != s.Codec:
		return fmt.Sprintf("Its output is %s, not %s.", out.Codec, s.Codec)
	case out.BitDepth != int(s.Depth):
		return fmt.Sprintf("Its output is %d-bit, not %d-bit.", out.BitDepth, s.Depth)
	case !ranged(job.Source, s, out):
		return fmt.Sprintf("Its output's dynamic range is %s.", hdrWords(out.HDR))
	}
	cmd := exec.CommandContext(ctx, p.cfg.Tools.FFprobe, "-v", "error", "-select_streams", "v:0", //nolint:gosec // the bundled ffprobe on a test run's output
		"-show_entries", "stream=color_range", "-of", "default=nw=1:nk=1", job.Output)
	cmd.Env = p.cfg.Tools.Environ
	colorRange, err := proctree.Output(cmd)
	if err != nil {
		return "ffprobe can't read its output."
	}
	switch string(bytes.TrimSpace(colorRange)) {
	case "tv":
	case "pc":
		return "Its output is in full range, not limited range."
	default:
		return "Its output doesn't mark its color range as limited."
	}
	return ""
}

// ranged is whether out has the dynamic range s writes from src.
func ranged(src media.Record, s encode.Settings, out media.Record) bool {
	has := func(h release.HDR) bool { return slices.Contains(out.HDR, h) }
	srcHLG := slices.Contains(src.HDR, "HLG") && !slices.Contains(src.HDR, "HDR10")
	switch {
	case s.Range == encode.SDR:
		return slices.Equal(out.HDR, []release.HDR{"SDR"})
	case s.KeepDV && src.DolbyVision != nil && src.DolbyVision.Profile != 7:
		return out.DolbyVision != nil
	case s.Range == encode.SourceRange && srcHLG:
		return has("HLG")
	}
	return has("HDR10")
}

func lastLine(tail string) string {
	lines := strings.Split(strings.TrimSpace(tail), "\n")
	return strings.TrimSpace(lines[len(lines)-1])
}

// pauses runs job at its clip's own pace, writes p at once, and reports
// whether progress then stayed still for pauseHeld and, after u, the run
// exited 0.
func (p *realProofs) pauses(ctx context.Context, job pipeline.Job) bool {
	plan, err := pipeline.Make(job)
	if err != nil {
		return false
	}
	args := plan.Steps[0].Args
	plan.Steps[0].Args = slices.Insert(args, slices.Index(args, "-i"), "-re")
	ctx, cancel := context.WithTimeout(ctx, p.cfg.Timings.Trial)
	defer cancel()
	run, err := p.conv.Start(ctx, plan)
	if err != nil {
		return false
	}
	defer run.Kill()
	if run.Pause() != nil {
		return false
	}
	var last Progress
	follow := func(d time.Duration) bool {
		wait := time.NewTimer(d)
		defer wait.Stop()
		for {
			select {
			case pr, ok := <-run.Progress():
				if !ok {
					return false
				}
				last = pr
			case <-wait.C:
				return true
			}
		}
	}
	if !follow(pauseSettle) {
		return false
	}
	still := last.OutTimeUs
	if !follow(pauseHeld) || last.OutTimeUs != still || run.Resume() != nil {
		return false
	}
	for pr := range run.Progress() {
		last = pr
	}
	return run.Wait().Code == 0 && last.OutTimeUs > still
}

// hdrWords is a probed dynamic range as a person reads it: "HDR10 and
// Dolby Vision", or "unknown" when ffprobe reported none.
func hdrWords(hdr []release.HDR) string {
	if len(hdr) == 0 {
		return "unknown"
	}
	names := make([]string, len(hdr))
	for i, h := range hdr {
		names[i] = h.Words()
	}
	return strings.Join(names, " and ")
}
