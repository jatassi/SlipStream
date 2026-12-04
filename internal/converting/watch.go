package converting

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/release"
)

const partSuffix = ".part"

// watch follows one run to its end. A run whose output time doesn't
// advance for Timings.Stall is killed and reported stalled; a paused run
// never stalls.
func (h *Holder) watch(ctx context.Context, rh holderOf, j *cv1.Job, r *running) {
	stall := time.NewTimer(h.cfg.Timings.Stall)
	defer stall.Stop()
	for {
		select {
		case p, ok := <-r.run.Progress():
			if !ok {
				e := r.run.Wait()
				if !h.end(r) {
					return
				}
				h.report(ctx, rh, j, h.exited(ctx, r, e))
				return
			}
			if h.advanced(r, p) {
				stall.Reset(h.cfg.Timings.Stall)
			}
		case <-r.wake:
			if h.isPaused(r) {
				stall.Stop()
			} else {
				stall.Reset(h.cfg.Timings.Stall)
			}
		case <-stall.C:
			if !h.end(r) {
				return
			}
			r.run.Kill()
			e := r.run.Wait()
			h.report(ctx, rh, j, fault(Stalled, e.Tail))
			return
		}
	}
}

// advanced records p as r's progress, and whether it moved the output time
// past any earlier progress while r isn't paused.
func (h *Holder) advanced(r *running, p Progress) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	moved := p.OutTimeUs > r.progress.OutTimeUs && !r.paused
	r.progress = p
	return moved
}

func (h *Holder) isPaused(r *running) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return r.paused
}

// end marks r ended, false when the holder already killed it, which
// reports nothing.
func (h *Holder) end(r *running) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.killed {
		return false
	}
	r.ended = true
	return true
}

// exited is the result of a run that exited by itself, its exit
// classified by the tool of the step that ended it. An exit 0 renames the
// .part output into place and probes it: a fast fail for a made file,
// which the root-side check doesn't trust, and an adjustment's whole check.
func (h *Holder) exited(ctx context.Context, r *running, e Exit) *cv1.Result {
	if e.Code != 0 {
		code, _ := pipeline.Classify(r.plan.Steps[e.Step].Tool, e.Code, false, e.Tail)
		if code == DiskFull {
			return &cv1.Result{Result: &cv1.Result_DiskFull{DiskFull: &cv1.DiskFull{}}}
		}
		return fault(code, e.Tail)
	}
	if err := h.cfg.Disk.Rename(ctx, r.output+partSuffix, r.output); err != nil {
		h.cfg.Log.Warn("rename a Conversion's output into place", "err", err.Error())
		return fault(Crash, e.Tail)
	}
	check := h.checkMade
	if r.plan.Expect != nil {
		check = h.checkAdjusted
	}
	if code := check(ctx, r); code != "" {
		return fault(code, e.Tail)
	}
	info, err := h.cfg.Disk.Stat(ctx, r.output)
	if err != nil {
		h.cfg.Log.Warn("read a Conversion's output size", "err", err.Error())
		return fault(Crash, e.Tail)
	}
	return &cv1.Result{Result: &cv1.Result_Exited{Exited: &cv1.Exited{Bytes: info.Size(), Did: r.did}}}
}

func (h *Holder) checkMade(ctx context.Context, r *running) string {
	out, err := h.cfg.Media.Probe(ctx, r.output)
	if err != nil {
		return Streams
	}
	return mismatch(r.job.Source, r.job.Settings, r.job.Keep, r.job.Original, out, h.cfg.Timings.LengthTolerance)
}

// checkAdjusted deep-probes the output, counts the input's and output's
// video packets when the plan expects them equal, and checks it against
// the plan's Expect.
func (h *Holder) checkAdjusted(ctx context.Context, r *running) string {
	out, err := h.cfg.Probe.Probe(ctx, r.output)
	if err != nil {
		return Streams
	}
	var in, made int64
	if r.plan.Expect.Packets {
		if in, err = h.cfg.Probe.Packets(ctx, r.plan.In); err != nil {
			return Streams
		}
		if made, err = h.cfg.Probe.Packets(ctx, r.output); err != nil {
			return Streams
		}
	}
	return pipeline.Check(*r.plan.Expect, out, in, made)
}

// mismatch is short_output when out's length is outside tolerance of
// src's, streams when out lacks the video codec or the audio and subtitle
// tracks s promises, and empty when out matches.
func mismatch(src media.Record, s encode.Settings, keep encode.Keep, original release.Language, out media.Record, tol Tolerance) string {
	if d := out.Duration - src.Duration; d < -tol.Of(src.Duration) || d > tol.Of(src.Duration) {
		return ShortOutput
	}
	sel := encode.Tracks(src, s, keep, original)
	audio := len(sel.Audio)
	if audio > 0 && s.Audio == encode.AC3AndStereoAAC {
		audio = 2
	}
	codec := encode.Codec(src.Codec)
	if !encode.CopiesVideo(src, s) {
		codec = s.Codec
	}
	if encode.Codec(out.Codec) != codec || len(out.Audio) != audio || len(out.Subtitles) != len(sel.Subtitles) {
		return Streams
	}
	return ""
}
