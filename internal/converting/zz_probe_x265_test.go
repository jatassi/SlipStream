package converting

// Throwaway diagnostic probe for issue #867: libx265 encodes that hang
// forever on the windows-amd64 runner. It does not ship.

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/converting/clip"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/proctree"
)

type probeVariant struct {
	name string
	plan pipeline.Plan
	// own runs the step outside Real, mirroring realRun.start but with
	// cmd.Stdin left nil (the null device).
	own bool
}

type probeTally struct {
	ok, hung, failed int
	times            []time.Duration
}

func probeEnvInt(name string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

func probeEnvDur(name string, def time.Duration) time.Duration {
	if v, err := time.ParseDuration(os.Getenv(name)); err == nil && v > 0 {
		return v
	}
	return def
}

// probePlan builds the plan the holder builds for a 1080p-read clip of
// class c under settings s: holder.jobOf, then pipeline.Make.
func probePlan(t *testing.T, tl clip.Tools, c encode.Class, s encode.Settings, dir string) pipeline.Plan {
	t.Helper()
	made, err := clip.Make(t.Context(), tl, c, clip.Trial, filepath.Join(dir, "in"))
	if err != nil {
		t.Fatal(err)
	}
	in := filepath.Join(dir, "in", "s-f.mkv")
	if err := os.Rename(made, in); err != nil {
		t.Fatal(err)
	}
	rec, err := media.FFprobe{Path: tl.FFprobe}.Probe(t.Context(), in)
	if err != nil {
		t.Fatal(err)
	}
	rec.Width, rec.Height, rec.Bitrate = 1920, 1080, 0
	b, err := json.Marshal(rec)
	if err != nil {
		t.Fatal(err)
	}
	j := &cv1.Job{
		ConversionId: []byte("a"), Attempt: 1, Stage: cv1.Stage_STAGE_READY, Start: true,
		Input:  &cv1.Job_Scratch{Scratch: "in/s-f.mkv"},
		Output: &cv1.Job_ScratchOut{ScratchOut: "out/c-a-1.mkv"},
		Settings: &cv1.Settings{
			Codec: string(s.Codec), MaxHeight: uint32(s.MaxHeight), Kbps: uint32(s.Kbps), Depth: uint32(s.Depth), //nolint:gosec // probe
			Range: string(s.Range), KeepDv: s.KeepDV, Curve: string(s.Curve), Audio: string(s.Audio), Container: string(s.Container),
		},
		Source: &cv1.Source{Record: b}, Pipeline: &cv1.Pipeline{Path: string(encode.Processor)},
	}
	if err := os.MkdirAll(filepath.Join(dir, "out"), 0o750); err != nil {
		t.Fatal(err)
	}
	keep, original, err := keepOf(j)
	if err != nil {
		t.Fatal(err)
	}
	job, err := (&Holder{}).jobOf(j, in, filepath.Join(dir, "out", "c-a-1.mkv"), keep, original)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := pipeline.Make(job)
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Steps) != 1 || plan.Steps[0].Tool != pipeline.FFmpeg {
		t.Fatalf("the plan is not one ffmpeg step: %+v", plan.Steps)
	}
	return plan
}

// withArgs answers p with its one step's arguments changed by f.
func withArgs(p pipeline.Plan, f func([]string) []string) pipeline.Plan {
	p.Steps = slices.Clone(p.Steps)
	p.Steps[0].Args = f(slices.Clone(p.Steps[0].Args))
	return p
}

// beforeOutput inserts extra before the last argument, the output file.
func beforeOutput(extra ...string) func([]string) []string {
	return func(a []string) []string {
		return slices.Insert(a, len(a)-1, extra...)
	}
}

// x265Param adds kv to -x265-params, or adds the option before the output.
func x265Param(kv string) func([]string) []string {
	return func(a []string) []string {
		if i := slices.Index(a, "-x265-params"); i >= 0 && i+1 < len(a) {
			a[i+1] += ":" + kv
			return a
		}
		return beforeOutput("-x265-params", kv)(a)
	}
}

func TestZZProbeX265Hang(t *testing.T) {
	tl := nativeTools(t)
	n := probeEnvInt("PROBE_X265_N", 15)
	timeout := probeEnvDur("PROBE_X265_TIMEOUT", 90*time.Second)
	budget := probeEnvDur("PROBE_X265_BUDGET", 20*time.Minute)

	hdr10 := probePlan(t, tl, encode.ClassHDR10, settingsOf(encode.HEVC, encode.Bit10, encode.HDR10, false, encode.P480), filepath.Join(t.TempDir(), "hdr10"))
	dv81 := probePlan(t, tl, encode.ClassDV81, settingsOf(encode.HEVC, encode.Bit10, encode.SourceRange, true, encode.P480), filepath.Join(t.TempDir(), "dv81"))
	t.Logf("PROBE ffmpeg: %s", tl.FFmpeg)
	t.Logf("PROBE HDR10->HEVC10 command: %s %s", tl.FFmpeg, strings.Join(hdr10.Steps[0].Args, " "))
	t.Logf("PROBE DV8.1 kept command: %s %s", tl.FFmpeg, strings.Join(dv81.Steps[0].Args, " "))
	fmt.Printf("PROBE HDR10->HEVC10 command: %s %s\n", tl.FFmpeg, strings.Join(hdr10.Steps[0].Args, " "))

	variants := []probeVariant{
		{name: "a-product-hdr10", plan: hdr10},
		{name: "a-product-dv81", plan: dv81},
		{name: "b-frame-threads=1", plan: withArgs(hdr10, x265Param("frame-threads=1"))},
		{name: "b-pools=1", plan: withArgs(hdr10, x265Param("pools=1"))},
		{name: "b-pools=none", plan: withArgs(hdr10, x265Param("pools=none"))},
		{name: "b-threads=1", plan: withArgs(hdr10, beforeOutput("-threads", "1"))},
		{name: "c-nostdin", plan: withArgs(hdr10, func(a []string) []string { return slices.Insert(a, 1, "-nostdin") })},
		{name: "c-stdin-null", plan: hdr10, own: true},
	}
	for _, v := range variants[2:] {
		t.Logf("PROBE %s args: %s", v.name, strings.Join(v.plan.Steps[0].Args, " "))
	}

	conv, _ := Real(RealConfig{Tools: tl, Override: func() string { return "" }, Timings: DefaultTimings()})
	env := environ(tl.Environ)
	tallies := make([]probeTally, len(variants))
	start := time.Now()
	ran := 0
iterations:
	for i := range n {
		for k, v := range variants {
			if time.Since(start) > budget {
				t.Logf("PROBE budget %v spent after %d full iterations", budget, i)
				break iterations
			}
			var (
				res     string
				elapsed time.Duration
				tailStr string
			)
			if v.own {
				res, elapsed, tailStr = probeOwn(t, tl, env, v, i, timeout)
			} else {
				res, elapsed, tailStr = probeReal(t, tl, conv, v, i, timeout)
			}
			tally := &tallies[k]
			switch res {
			case "ok":
				tally.ok++
				tally.times = append(tally.times, elapsed)
			case "hung":
				tally.hung++
			default:
				tally.failed++
				t.Logf("PROBE FAIL variant=%s iter=%d elapsed=%v %s\n%s", v.name, i, elapsed, res, lastLines(tailStr, 40))
			}
		}
		ran = i + 1
	}

	var tbl strings.Builder
	fmt.Fprintf(&tbl, "PROBE x265 hang table (%s/%s, %d iterations, timeout %v, %v total)\n", runtime.GOOS, runtime.GOARCH, ran, timeout, time.Since(start).Round(time.Second))
	fmt.Fprintf(&tbl, "| variant | hangs/total | failed | ok min/median/max |\n|---|---|---|---|\n")
	for k, v := range variants {
		tl := tallies[k]
		total := tl.ok + tl.hung + tl.failed
		times := "-"
		if len(tl.times) > 0 {
			slices.Sort(tl.times)
			times = fmt.Sprintf("%v / %v / %v", tl.times[0].Round(10*time.Millisecond), tl.times[len(tl.times)/2].Round(10*time.Millisecond), tl.times[len(tl.times)-1].Round(10*time.Millisecond))
		}
		fmt.Fprintf(&tbl, "| %s | %d/%d | %d | %s |\n", v.name, tl.hung, total, tl.failed, times)
	}
	t.Log("\n" + tbl.String())
	fmt.Print(tbl.String())
	if p := os.Getenv("GITHUB_STEP_SUMMARY"); p != "" {
		if f, err := os.OpenFile(p, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600); err == nil {
			_, _ = f.WriteString("\n" + tbl.String())
			_ = f.Close()
		}
	}
	if tallies[0].hung+tallies[1].hung > 0 {
		t.Fatalf("PROBE: variant (a) hung: hdr10 %d, dv81 %d", tallies[0].hung, tallies[1].hung)
	}
	for k, v := range variants {
		if tallies[k].hung > 0 {
			t.Errorf("PROBE: variant %s hung %d times", v.name, tallies[k].hung)
		}
	}
}

// probeReal runs the plan through the product's Real converter.
func probeReal(t *testing.T, tl clip.Tools, conv Converter, v probeVariant, i int, timeout time.Duration) (string, time.Duration, string) {
	t.Helper()
	began := time.Now()
	run, err := conv.Start(t.Context(), v.plan)
	if err != nil {
		return "start: " + err.Error(), 0, ""
	}
	go func() {
		for range run.Progress() { //nolint:revive // drain
		}
	}()
	done := make(chan Exit, 1)
	go func() { done <- run.Wait() }()
	select {
	case e := <-done:
		if e.Code != 0 {
			return fmt.Sprintf("exit %d", e.Code), time.Since(began), e.Tail
		}
		return "ok", time.Since(began), e.Tail
	case <-time.After(timeout):
	}
	elapsed := time.Since(began)
	t.Logf("PROBE HANG variant=%s iter=%d elapsed=%v\n--- last 40 stderr lines ---\n%s", v.name, i, elapsed.Round(time.Millisecond), lastLines(run.Tail(), 40))
	probeDump(t, tl, nil)
	run.Kill()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Logf("PROBE variant=%s iter=%d still running 60s after Kill", v.name, i)
	}
	return "hung", elapsed, ""
}

// probeOwn mirrors realRun.start (env, WaitDelay, stdout pipe read line
// by line, stderr tail, proctree) but leaves stdin nil.
func probeOwn(t *testing.T, tl clip.Tools, env []string, v probeVariant, i int, timeout time.Duration) (string, time.Duration, string) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cmd := exec.CommandContext(ctx, tl.FFmpeg, v.plan.Steps[0].Args...) //nolint:gosec // probe
	cmd.Env = env
	cmd.WaitDelay = DefaultTimings().KillGrace
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "pipe: " + err.Error(), 0, ""
	}
	tb := &tail{}
	cmd.Stderr = tb
	began := time.Now()
	end, err := proctree.Start(cmd)
	if err != nil {
		return "start: " + err.Error(), 0, ""
	}
	defer end()
	done := make(chan error, 1)
	go func() {
		s := bufio.NewScanner(stdout)
		for s.Scan() { //nolint:revive // drain
		}
		_, _ = io.Copy(io.Discard, stdout)
		done <- cmd.Wait()
	}()
	select {
	case err := <-done:
		if err != nil {
			return "exit: " + err.Error(), time.Since(began), tb.String()
		}
		return "ok", time.Since(began), tb.String()
	case <-time.After(timeout):
	}
	elapsed := time.Since(began)
	t.Logf("PROBE HANG variant=%s iter=%d elapsed=%v pid=%d\n--- last 40 stderr lines ---\n%s", v.name, i, elapsed.Round(time.Millisecond), cmd.Process.Pid, lastLines(tb.String(), 40))
	probeDump(t, tl, []int{cmd.Process.Pid})
	cancel()
	select {
	case <-done:
	case <-time.After(60 * time.Second):
		t.Logf("PROBE variant=%s iter=%d still running 60s after cancel", v.name, i)
	}
	return "hung", elapsed, ""
}

func lastLines(s string, n int) string {
	lines := strings.Split(strings.TrimRight(strings.ReplaceAll(s, "\r", "\n"), "\n"), "\n")
	if len(lines) > n {
		lines = lines[len(lines)-n:]
	}
	return strings.Join(lines, "\n")
}

func probeCmd(t *testing.T, within time.Duration, name string, args ...string) string {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), within)
	defer cancel()
	out, err := exec.CommandContext(ctx, name, args...).CombinedOutput() //nolint:gosec // probe
	if err != nil {
		return fmt.Sprintf("%s\n(%s: %v)", out, name, err)
	}
	return string(out)
}

// probeDump logs what the hung ffmpeg's threads are doing: on Windows
// each thread's state, wait reason and CPU time twice five seconds apart,
// and a cdb stack of every thread when the runner has the Windows SDK
// debuggers; on Linux each thread's state and kernel wait channel.
func probeDump(t *testing.T, tl clip.Tools, pids []int) {
	t.Helper()
	name := strings.TrimSuffix(filepath.Base(tl.FFmpeg), ".exe")
	switch runtime.GOOS {
	case "windows":
		if len(pids) == 0 {
			for _, f := range strings.Fields(probeCmd(t, 30*time.Second, "powershell", "-NoProfile", "-Command", "(Get-Process -Name "+name+" -ErrorAction SilentlyContinue).Id")) {
				if p, err := strconv.Atoi(f); err == nil {
					pids = append(pids, p)
				}
			}
		}
		t.Logf("PROBE ffmpeg pids: %v", pids)
		ps := "Get-Process -Name " + name + " -ErrorAction SilentlyContinue | ForEach-Object { 'pid ' + $_.Id + ' cpu ' + $_.TotalProcessorTime + ' threads ' + $_.Threads.Count + ' ws ' + $_.WorkingSet64; $_.Threads | Select-Object Id,ThreadState,WaitReason,PriorityLevel,TotalProcessorTime,UserProcessorTime | Format-Table -AutoSize | Out-String -Width 250 }"
		t.Logf("PROBE threads (1/2):\n%s", probeCmd(t, 60*time.Second, "powershell", "-NoProfile", "-Command", ps))
		time.Sleep(5 * time.Second)
		t.Logf("PROBE threads (2/2, +5s):\n%s", probeCmd(t, 60*time.Second, "powershell", "-NoProfile", "-Command", ps))
		t.Logf("PROBE load:\n%s", probeCmd(t, 60*time.Second, "powershell", "-NoProfile", "-Command",
			"Get-CimInstance Win32_Processor | Select-Object LoadPercentage,NumberOfCores,NumberOfLogicalProcessors | Format-List | Out-String; Get-Process | Sort-Object CPU -Descending | Select-Object -First 8 Name,Id,CPU | Format-Table -AutoSize | Out-String"))
		cdb := ""
		for _, pat := range []string{
			`C:\Program Files (x86)\Windows Kits\10\Debuggers\x64\cdb.exe`,
			`C:\Program Files\Windows Kits\10\Debuggers\x64\cdb.exe`,
			`C:\Program Files (x86)\Windows Kits\*\Debuggers\x64\cdb.exe`,
		} {
			if m, _ := filepath.Glob(pat); len(m) > 0 {
				cdb = m[0]
				break
			}
		}
		if cdb == "" {
			if p, err := exec.LookPath("cdb.exe"); err == nil {
				cdb = p
			}
		}
		if cdb == "" {
			t.Log("PROBE no cdb.exe on this runner: no stack dump")
			return
		}
		for _, pid := range pids {
			t.Logf("PROBE cdb stacks pid %d (%s):\n%s", pid, cdb, probeCmd(t, 3*time.Minute, cdb, "-pv", "-p", strconv.Itoa(pid), "-c", "!runaway 7; ~*kn 40; qd"))
		}
	case "linux":
		if len(pids) == 0 {
			for _, f := range strings.Fields(probeCmd(t, 10*time.Second, "pgrep", "-x", name)) {
				if p, err := strconv.Atoi(f); err == nil {
					pids = append(pids, p)
				}
			}
		}
		for _, pid := range pids {
			t.Logf("PROBE threads pid %d:\n%s", pid, probeCmd(t, 10*time.Second, "ps", "-L", "-o", "tid,stat,wchan:32,time", "-p", strconv.Itoa(pid)))
		}
	default:
		for _, pid := range pids {
			t.Logf("PROBE threads pid %d:\n%s", pid, probeCmd(t, 10*time.Second, "ps", "-M", "-p", strconv.Itoa(pid)))
		}
	}
}
