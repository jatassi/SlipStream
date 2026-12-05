// Package simconv is the simulation's Converting seams: a runner whose
// every run succeeds and proofs for the processor alone.
package simconv

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"

	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
)

// Made is a world's prober: each file a run on any Node made, by its base
// name, and every other path from the prober it wraps. A file the wrapped
// prober doesn't know, such as a source's copy in a scratch folder, reads
// as the file it probed with the same first bytes.
type Made struct {
	base media.Prober
	mu   sync.Mutex
	of   map[string]media.Record
	// bytes is each probed file's record by its first bytes.
	bytes map[string]media.Record
}

func NewMade(base media.Prober) *Made {
	return &Made{base: base, of: map[string]media.Record{}, bytes: map[string]media.Record{}}
}

// headLen is how many first bytes tell two copies of a file apart from
// every other file the walk writes.
const headLen = 32

func (m *Made) Probe(ctx context.Context, path string) (media.Record, error) {
	m.mu.Lock()
	r, ok := m.of[filepath.Base(path)]
	m.mu.Unlock()
	if ok {
		return r, nil
	}
	head := headOf(path)
	r, err := m.base.Probe(ctx, path)
	m.mu.Lock()
	defer m.mu.Unlock()
	if err == nil && head != "" {
		m.bytes[head] = r
	}
	if copied, ok := m.bytes[head]; err != nil && head != "" && ok {
		return copied, nil
	}
	return r, err
}

// headOf is path's first bytes, "" when it has fewer or can't be read.
func headOf(path string) string {
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	b := make([]byte, headLen)
	_, err = io.ReadFull(f, b)
	if cerr := f.Close(); err != nil || cerr != nil {
		return ""
	}
	return string(b)
}

// Converting is node.Env.Converting over m: Succeeds registering what it
// makes with m, and ProcessorOnly.
func (m *Made) Converting(converting.RealConfig) (converting.Converter, converting.Proofs) {
	return Succeeds{Made: m}, ProcessorOnly{}
}

// Succeeds writes a placeholder of its own bytes at the plan's output,
// registers its record under the name the output is renamed to and under
// those bytes, so a copy reads as it, and exits 0 at once. An adjustment's
// record is the input's with the container, audio, subtitle count and
// Dolby Vision its Expect names. A made file's is the input's with the
// streams the first step's arguments map, and the codec, frame size, tone
// map and video bitrate they encode.
type Succeeds struct{ Made *Made }

func (s Succeeds) Start(ctx context.Context, p pipeline.Plan) (converting.Run, error) {
	out := p.Out
	src, err := s.Made.Probe(ctx, p.In)
	if err != nil {
		return nil, fmt.Errorf("probe the input: %w", err)
	}
	name := strings.TrimSuffix(filepath.Base(out), ".part")
	sum := sha256.Sum256([]byte(name))
	body := hex.EncodeToString(sum[:])
	if err := os.WriteFile(out, []byte(body), 0o600); err != nil {
		return nil, fmt.Errorf("write the output: %w", err)
	}
	r := made(src, p.Steps[0].Args)
	if p.Expect != nil {
		r = adjusted(src, *p.Expect)
	}
	s.Made.mu.Lock()
	s.Made.of[name], s.Made.bytes[body[:headLen]] = r, r
	s.Made.mu.Unlock()
	progress := make(chan converting.Progress)
	close(progress)
	return exited{progress}, nil
}

func made(src media.Record, args []string) media.Record {
	out := src
	out.Audio, out.Subtitles = nil, nil
	for i, a := range args {
		switch {
		case a == "-map" && strings.HasPrefix(args[i+1], "0:a:"):
			n, _ := strconv.Atoi(strings.TrimPrefix(args[i+1], "0:a:"))
			out.Audio = append(out.Audio, src.Audio[n])
		case a == "-map" && strings.HasPrefix(args[i+1], "0:s:"):
			n, _ := strconv.Atoi(strings.TrimPrefix(args[i+1], "0:s:"))
			out.Subtitles = append(out.Subtitles, src.Subtitles[n])
		case a == "-c:v" && args[i+1] != "copy":
			out.Codec = codecOf(args[i+1])
		case a == "-vf":
			filtered(&out, args[i+1])
		case a == "-b:v":
			kbps, _ := strconv.Atoi(strings.TrimSuffix(args[i+1], "k"))
			out.Bitrate = int64(kbps) * 1000
		}
	}
	return out
}

// formats are ffprobe's format_name for each container an adjustment
// writes.
var formats = map[encode.Container]string{encode.MKV: "matroska,webm", encode.MP4: "mov,mp4,m4a,3gp,3g2,mj2"}

func adjusted(src media.Record, e pipeline.Expect) media.Record {
	out := src
	out.Container, out.Subtitles, out.Audio = formats[e.Container], src.Subtitles[:e.Subtitles], nil
	for _, t := range e.Audio {
		out.Audio = append(out.Audio, media.Audio{Codec: t.Codec, Channels: t.Channels, Language: t.Language, Title: t.Title, Default: t.Default})
	}
	if e.DolbyVision != nil {
		out.DolbyVision = e.DolbyVision
	}
	return out
}

// Deep is a world's converting.Prober: Media's record of a file read as
// ffprobe's deep read, at the file's size, with one video packet.
type Deep struct{ Media media.Prober }

func (d Deep) Probe(ctx context.Context, path string) (pipeline.Probe, error) {
	r, err := d.Media.Probe(ctx, path)
	if err != nil {
		return pipeline.Probe{}, err
	}
	info, err := os.Stat(path)
	if err != nil {
		return pipeline.Probe{}, fmt.Errorf("read the file's size: %w", err)
	}
	src := encode.SourceOf(r, info.Size())
	return pipeline.Probe{
		Container: r.Container, Length: r.Duration, Size: info.Size(), Audio: src.Audio, Subtitles: src.Subtitles,
		Video: pipeline.VideoProbe{Codec: r.Codec, FrameRate: r.FrameRate, AvgFrameRate: r.FrameRate, DolbyVision: r.DolbyVision},
	}, nil
}

func (Deep) Packets(context.Context, string) (int64, error) { return 1, nil }

// filtered applies a -vf chain's scale and tone map to out.
func filtered(out *media.Record, chain string) {
	if m := scaled.FindStringSubmatch(chain); m != nil {
		out.Width, _ = strconv.Atoi(m[1])
		out.Height, _ = strconv.Atoi(m[2])
	}
	switch {
	case strings.Contains(chain, ":t=bt709:"):
		out.HDR, out.DolbyVision, out.BitDepth = []release.HDR{"SDR"}, nil, 8
	case strings.Contains(chain, ":t=smpte2084:"):
		out.HDR, out.DolbyVision = []release.HDR{"HDR10"}, nil
	}
}

var scaled = regexp.MustCompile(`scale=w=(\d+):h=(\d+)`)

// codecOf is the codec an ffmpeg encoder writes, as ffprobe names it.
func codecOf(encoder string) string {
	for _, c := range []encode.Codec{encode.H264, encode.HEVC, encode.AV1} {
		if strings.Contains(encoder, string(c)) {
			return string(c)
		}
	}
	return map[string]string{"libx264": "h264", "libx265": "hevc", "libsvtav1": "av1"}[encoder]
}

type exited struct{ progress chan converting.Progress }

func (e exited) Progress() <-chan converting.Progress { return e.progress }
func (exited) Pause() error                           { return nil }
func (exited) Resume() error                          { return nil }
func (exited) Kill()                                  {}
func (exited) Wait() converting.Exit                  { return converting.Exit{} }
func (exited) Tail() string                           { return "" }

// ProcessorOnly passes every test run on the processor, at real time, and
// every step key's as a stream copy, and finds no graphics card.
type ProcessorOnly struct{}

// Signature is the one every simulated Node has, and AdjustSignature its
// step keys' one.
var (
	Signature       = converting.Signature(strings.Repeat("5", 64))
	AdjustSignature = converting.Signature(strings.Repeat("a", 64))
)

// Stepped is a step key's passed test run.
func Stepped() converting.Proved {
	return converting.Proved{Passed: true, Pipeline: encode.PipelineCopy, Signature: AdjustSignature}
}

func (ProcessorOnly) Signature(context.Context) (converting.Signature, []converting.Device, error) {
	return Signature, nil, nil
}

func (ProcessorOnly) Test(_ context.Context, k encode.Key) (converting.Proved, error) {
	if k.Step != "" {
		return Stepped(), nil
	}
	return converting.Proved{
		Passed: true, Pipeline: encode.Pipeline{Path: encode.Processor}, Speed: 1, Pauses: true, Signature: Signature,
	}, nil
}

func (ProcessorOnly) Runs() (role.Fit, role.ProbeReason) { return role.Weak, role.NoGPU }

func (ProcessorOnly) Warm(context.Context, func()) error { return nil }

func (ProcessorOnly) AdjustSignature(context.Context) (converting.Signature, error) {
	return AdjustSignature, nil
}
