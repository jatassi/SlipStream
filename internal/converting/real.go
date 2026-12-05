package converting

import (
	"bufio"
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/internal/drivers"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/proctree"
)

type RealConfig struct {
	// Tools are the bundled programs. Their Environ is the Node's Env.Environ.
	Tools clip.Tools
	// FindMKVMerge finds an installed mkvmerge, "" for none. It is asked
	// again while Tools.MKVMerge is empty, so an install needs no restart.
	FindMKVMerge func() string
	Scratch      func() string
	// Override is the configured ffmpeg path, empty for the bundled one.
	Override func() string
	Media    media.Prober
	Timings  Timings
}

// Real is the production Converter and Proofs: the bundled ffmpeg,
// ffprobe, dovi_tool and mkvmerge (or the override ffmpeg path), under
// proctree, with Env.Environ minus every SLIPSTREAM_ variable.
func Real(cfg RealConfig) (Converter, Proofs) {
	cfg.Tools.Environ = environ(cfg.Tools.Environ)
	c := &realConverter{cfg: cfg, dovi: newBinaryDigest(), mkvmerge: newBinaryDigest(), installed: &installed{path: cfg.Tools.MKVMerge, find: cfg.FindMKVMerge}}
	return c, &realProofs{cfg: cfg, conv: c, digest: newBinaryDigest(), adapters: func(ctx context.Context) ([]drivers.Adapter, error) {
		return drivers.Local(c.ffmpeg(), cfg.Tools.Environ)(ctx)
	}}
}

type realConverter struct {
	cfg RealConfig
	// dovi and mkvmerge are the tools' digests the adjust signature signs.
	dovi, mkvmerge *binaryDigest
	installed      *installed
}

// tools are the Node's tools with mkvmerge as installed now.
func (c *realConverter) tools() clip.Tools {
	t := c.cfg.Tools
	t.MKVMerge = c.installed.get()
	return t
}

// installed is mkvmerge's path, looked up again by find while it is empty.
type installed struct {
	mu   sync.Mutex
	path string
	find func() string
}

func (i *installed) get() string {
	i.mu.Lock()
	defer i.mu.Unlock()
	if i.path == "" && i.find != nil {
		i.path = i.find()
	}
	return i.path
}

func (c *realConverter) ffmpeg() string { return cmp.Or(c.cfg.Override(), c.cfg.Tools.FFmpeg) }

// program is the file a tool runs: the override applies to ffmpeg alone.
func (c *realConverter) program(t pipeline.Tool) string {
	switch t {
	case pipeline.FFmpeg:
		return c.ffmpeg()
	case pipeline.DoviTool:
		return c.cfg.Tools.DoviTool
	case pipeline.MKVMerge:
		return c.installed.get()
	}
	panic("converting: no program for the tool " + string(t))
}

const tailSize = 2 << 10

// Start runs the plan's steps in order as one Run. Kill cancels the run's
// own context, so os/exec ends the current step's tree with proctree's
// cancel, which leaves a nonzero exit code on every OS, and no later step
// starts.
func (c *realConverter) Start(ctx context.Context, p pipeline.Plan) (Run, error) {
	ctx, cancel := context.WithCancel(ctx)
	p.Steps = slices.Clone(p.Steps)
	r := &realRun{c: c, plan: p, progress: make(chan Progress, 1), done: make(chan struct{}), kill: cancel}
	if p.Expect != nil {
		r.length = p.Expect.Length.Microseconds()
	}
	s, err := r.start(ctx, 0)
	if err != nil {
		cancel()
		return nil, err
	}
	go r.follow(ctx, s)
	return r, nil
}

type realRun struct {
	c        *realConverter
	plan     pipeline.Plan
	length   int64
	progress chan Progress
	kill     context.CancelFunc
	done     chan struct{}
	exit     Exit

	mu    sync.Mutex
	stdin io.WriteCloser
	tail  *tail
	// before is the out-time of the steps that finished.
	before float64
}

// step is one running step's process.
type step struct {
	cmd    *exec.Cmd
	stdout io.Reader
	end    func()
}

func (r *realRun) start(ctx context.Context, i int) (step, error) {
	s := r.plan.Steps[i]
	cmd := exec.CommandContext(ctx, r.c.program(s.Tool), s.Args...) //nolint:gosec // the Node's own tools on arguments pipeline made
	cmd.Env = r.c.cfg.Tools.Environ
	cmd.WaitDelay = r.c.cfg.Timings.KillGrace
	var stdin io.WriteCloser
	if s.Tool == pipeline.FFmpeg {
		var err error
		if stdin, err = cmd.StdinPipe(); err != nil {
			return step{}, fmt.Errorf("open %s's input: %w", s.Tool, err)
		}
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return step{}, fmt.Errorf("open %s's output: %w", s.Tool, err)
	}
	t := &tail{}
	cmd.Stderr = t
	r.mu.Lock()
	r.stdin, r.tail = stdin, t
	r.mu.Unlock()
	end, err := proctree.Start(cmd)
	if err != nil {
		return step{}, fmt.Errorf("start %s: %w", s.Tool, err)
	}
	return step{cmd: cmd, stdout: stdout, end: end}, nil
}

// follow runs each step to its end, waits for it and ends its tree, so
// nothing it started outlives it, then starts the next. A step that fails
// ends the run with its exit; a measure's loudness fills the steps after
// it, and a passing step's Remove names are deleted.
func (r *realRun) follow(ctx context.Context, s step) {
	defer func() {
		r.kill()
		close(r.progress)
		close(r.done)
	}()
	steps := r.plan.Steps
	for i := 0; ; i++ {
		r.gauge(ctx, steps[i], s.stdout)
		_ = s.cmd.Wait()
		s.end()
		code, tail := s.cmd.ProcessState.ExitCode(), r.Tail()
		if _, ok := pipeline.Classify(steps[i].Tool, code, ctx.Err() != nil, tail); !ok {
			r.exit = Exit{Code: code, Tail: tail, Step: i}
			return
		}
		if steps[i].Measures && !fill(steps[i+1:], tail) {
			r.exit = Exit{Code: 1, Tail: tail, Step: i}
			return
		}
		for _, name := range steps[i].Remove {
			_ = os.Remove(name)
		}
		if i == len(steps)-1 {
			r.exit = Exit{Tail: tail, Step: i}
			return
		}
		r.mu.Lock()
		r.before += steps[i].Weight * float64(r.length)
		r.mu.Unlock()
		next, err := r.start(ctx, i+1)
		if err != nil {
			r.exit = Exit{Code: -1, Step: i + 1}
			return
		}
		s = next
	}
}

// fill fills the later steps' loudnorm filters from a measure's error
// output, false when it holds no level a filter can take.
func fill(later []pipeline.Step, tail string) bool {
	l, err := pipeline.ParseLoudness(tail)
	if err != nil {
		return false
	}
	for k := range later {
		if later[k].Fills >= 0 {
			later[k].Args = pipeline.Fill(later[k], l)
		}
	}
	return true
}

// gauge reports the step's progress until it closes its output, as the
// plan's out-time: the finished steps' share of the length and this
// step's weight times its own share.
func (r *realRun) gauge(ctx context.Context, s pipeline.Step, stdout io.Reader) {
	if s.Gauge == pipeline.GaugeGrowth {
		stop := make(chan struct{})
		defer close(stop)
		go r.grow(ctx, s, stop)
	}
	lines := bufio.NewScanner(stdout)
	var p Progress
	for lines.Scan() {
		if at, ok := r.read(s.Gauge, lines.Text(), &p); ok {
			r.latest(s, at, p.Speed)
		}
	}
}

// read takes one line of a step's output into p, and answers the step's
// out-time when the line completes a report: ffmpeg's progress line, or
// mkvmerge's percent of the length.
func (r *realRun) read(g pipeline.Gauge, line string, p *Progress) (float64, bool) {
	switch g {
	case pipeline.GaugeOutTime:
		key, value, _ := strings.Cut(line, "=")
		switch key {
		case "out_time_us":
			if us, err := strconv.ParseInt(value, 10, 64); err == nil {
				p.OutTimeUs = us
			}
		case "speed":
			if x, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(value), "x"), 64); err == nil {
				p.Speed = x
			}
		case "progress":
			return float64(p.OutTimeUs), true
		}
	case pipeline.GaugeGUI:
		pct, ok := strings.CutPrefix(line, "#GUI#progress ")
		if !ok {
			return 0, false
		}
		if x, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(pct), "%"), 64); err == nil {
			return x / 100 * float64(r.length), true
		}
	case pipeline.GaugeGrowth:
	}
	return 0, false
}

// grow polls the growing file's size every Timings.Progress until stop.
func (r *realRun) grow(ctx context.Context, s pipeline.Step, stop <-chan struct{}) {
	tick := time.NewTicker(r.c.cfg.Timings.Progress)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-stop:
			return
		case <-tick.C:
			if info, err := os.Stat(s.Grows); err == nil && s.Toward > 0 {
				r.latest(s, float64(info.Size())/float64(s.Toward)*float64(r.length), 0)
			}
		}
	}
}

// latest replaces any progress the reader hasn't taken with the step's
// out-time at, weighted and held within its share, so a reader that stops
// reading never holds a step up. A made file's plan has no length: its one
// step's out-time is the run's.
func (r *realRun) latest(s pipeline.Step, at, speed float64) {
	share := s.Weight * max(at, 0)
	if r.length > 0 {
		share = min(share, s.Weight*float64(r.length))
	}
	r.mu.Lock()
	p := Progress{OutTimeUs: int64(r.before + share), Speed: speed}
	r.mu.Unlock()
	select {
	case r.progress <- p:
	default:
		select {
		case <-r.progress:
		default:
		}
		r.progress <- p
	}
}

func (r *realRun) Progress() <-chan Progress { return r.progress }

func (r *realRun) Pause() error { return r.key("p") }

func (r *realRun) Resume() error { return r.key("u") }

func (r *realRun) key(k string) error {
	r.mu.Lock()
	stdin := r.stdin
	r.mu.Unlock()
	if stdin == nil {
		return fmt.Errorf("write %q: the running step isn't ffmpeg", k)
	}
	if _, err := io.WriteString(stdin, k); err != nil {
		return fmt.Errorf("write %q to ffmpeg: %w", k, err)
	}
	return nil
}

func (r *realRun) Kill() { r.kill() }

func (r *realRun) Wait() Exit {
	<-r.done
	return r.exit
}

func (r *realRun) Tail() string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.tail.String()
}

// tail is the last tailSize bytes written to it.
type tail struct {
	mu  sync.Mutex
	buf []byte
}

func (t *tail) Write(b []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.buf = append(t.buf, b...)
	if over := len(t.buf) - tailSize; over > 0 {
		t.buf = append(t.buf[:0], t.buf[over:]...)
	}
	return len(b), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.buf)
}
