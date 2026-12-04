package converting

import (
	"context"

	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Converter is node.Env.Converter: how this Node runs a plan's programs.
type Converter interface {
	Start(ctx context.Context, p pipeline.Plan) (Run, error)
}

// Prober is the bundled ffprobe's deep read and its video packet count.
type Prober interface {
	Probe(ctx context.Context, path string) (pipeline.Probe, error)
	Packets(ctx context.Context, path string) (int64, error)
}

// SeedReader resolves a Job's seed on this Node, through the resolvers
// transfers' sender uses for source.Torrent and source.Path.
type SeedReader interface {
	// Path is false when this Node holds none.
	Path(ctx context.Context, s *cv1.Seed) (string, bool, error)
}

// Run is one plan's process trees, one step at a time.
type Run interface {
	// Progress is closed at exit.
	Progress() <-chan Progress
	// Pause writes "p".
	Pause() error
	// Resume writes "u".
	Resume() error
	// Kill ends the whole tree.
	Kill()
	Wait() Exit
	// Tail is the last 2 KiB of the running step's error output so far.
	Tail() string
}

type Progress struct {
	OutTimeUs int64
	Speed     float64
}

// Exit is a run's exit code and the last 2 KiB of its error output, from
// the step that ended it: the plan's last when every step passed.
type Exit struct {
	Code int
	Tail string
	Step int
}

// Proofs is node.Env.Proofs: the Node's signature, its test runs and the
// ffmpeg-runs probe.
type Proofs interface {
	// Signature runs no encode.
	Signature(ctx context.Context) (Signature, []Device, error)
	// Test walks pipeline.For(GOOS, k.Shape).
	Test(ctx context.Context, k encode.Key) (Proved, error)
	// Runs is the ffmpeg-runs probe from its cache: Fits when the base test
	// passed on the processor and a hardware row opened an encoder, Weak
	// no_gpu when only the processor passed, Fails ffmpeg_fails when
	// neither, Weak ffmpeg_testing before the first answer.
	Runs() (role.Fit, role.ProbeReason)
	// Warm runs the base test now and whenever the signature changes, and
	// calls changed after each answer so the Node reports its probes again.
	Warm(ctx context.Context, changed func()) error
	// AdjustSignature is SHA-256 over Signature, dovi_tool's digest and
	// mkvmerge's digest or "none".
	AdjustSignature(ctx context.Context) (Signature, error)
}

// MKVMergeMissing is an adjust_dv7 test run's error on a Node without
// mkvmerge.
const MKVMergeMissing = "mkvmerge_missing"

// Signature is SHA-256 over ffmpeg -version and each adapter's driver
// version, in hex.
type Signature string

// Device is a video adapter as the Node's drivers report it.
type Device struct {
	Name, Vendor, Driver string
}

type Proved struct {
	Passed   bool
	Pipeline encode.Pipeline
	Device   string
	// Speed is a real-time factor, scaled to 1080p.
	Speed float64
	// Rate is a step key's bytes of source per second.
	Rate      float64
	Pauses    bool
	Signature Signature
	// Tries are each row tried, with its error, for Details.
	Tries []Try
}

type Try struct {
	Pipeline encode.Pipeline
	Err      string
}
