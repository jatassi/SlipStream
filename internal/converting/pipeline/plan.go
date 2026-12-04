package pipeline

import (
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
)

type Tool string

const (
	FFmpeg   Tool = "ffmpeg"
	DoviTool Tool = "dovi_tool"
	MKVMerge Tool = "mkvmerge"
)

// Gauge is how a step's progress is read.
type Gauge string

const (
	// GaugeOutTime is ffmpeg's -progress pipe:1.
	GaugeOutTime Gauge = "out_time"
	// GaugeGUI is mkvmerge's --gui-mode #GUI#progress.
	GaugeGUI Gauge = "gui"
	// GaugeGrowth is Grows' size over Toward.
	GaugeGrowth Gauge = "growth"
)

type Step struct {
	Tool Tool
	Args []string
	// Weight is the step's share of the plan's progress; a plan's weights
	// sum to 1.
	Weight float64
	Gauge  Gauge
	// Grows is the file that grows and Toward the bytes it grows toward,
	// for GaugeGrowth.
	Grows  string
	Toward int64
	// Measures is a step whose error output ends in loudnorm's JSON.
	Measures bool
	// Fills is the index in Args of the loudnorm filter a measure fills,
	// -1 for none.
	Fills int
	// Remove is the work files deleted once the step exits 0.
	Remove []string
}

// Plan is the programs that make one output, run in order as one run.
type Plan struct {
	// In, Out and Work are absolute: Out is the .part name and Work the
	// attempt's work folder.
	In, Out, Work string
	Steps         []Step
	// Expect is nil for a made file's plan.
	Expect *Expect
}

// Expect is what an adjustment's output has to probe as.
type Expect struct {
	Container encode.Container
	// Audio is in output order, with dispositions and titles.
	Audio      []encode.Track
	Subtitles  int
	VideoCodec string
	// Packets is whether to compare video packet counts.
	Packets     bool
	DolbyVision *media.DolbyVision
	FrameRate   media.Rate
	Length      time.Duration
}

// Probe is ffprobe's deep read: streams, dispositions, tags, attachments.
type Probe struct {
	Container   string
	Length      time.Duration
	Size        int64
	Video       VideoProbe
	Audio       []encode.Track
	Subtitles   []encode.Subtitle
	Attachments int
	Chapters    int
}

type VideoProbe struct {
	Codec string
	// FrameRate is r_frame_rate.
	FrameRate    media.Rate
	AvgFrameRate media.Rate
	DolbyVision  *media.DolbyVision
	// DualLayer is Profile 7 with its enhancement layer in a second track.
	DualLayer bool
	// Bytes is the video stream's size, for dovi_tool's growth gauge.
	Bytes int64
}

func ParseProbe(_ []byte) (Probe, error) { panic("not built: PL") }

func (p Probe) Source() encode.Source { panic("not built: PL") }

type AdjustIn struct {
	In, Out, Work string
	Adjusted      encode.Adjusted
	Steps         encode.Steps
	Probe         Probe
}

// SourceFaultError is a source Adjust refuses before any run:
// dv_unconvertible.
type SourceFaultError struct{ Code string }

func (e *SourceFaultError) Error() string { panic("not built: PL") }

func SourceFault(err error) (code string, ok bool) {
	var e *SourceFaultError
	if errors.As(err, &e) {
		return e.Code, true
	}
	return "", false
}

type Loudnorm struct{ InputI, InputTP, InputLRA, InputThresh, TargetOffset float64 }

func Adjust(_ AdjustIn) (Plan, error) { panic("not built: PL") }

// Fill is a step's arguments with its loudnorm filter's measured values.
func Fill(_ Step, _ Loudnorm) []string { panic("not built: PL") }

func ParseLoudness(_ string) (Loudnorm, error) { panic("not built: PL") }

// Classify is a step's exit: ok for 0 and for mkvmerge's 1;
// dv_unconvertible for dovi_tool's nonzero; crash for mkvmerge's 2;
// ffmpeg's to today's classifier.
func Classify(_ Tool, _ int, _ bool, _ string) (fault string, ok bool) {
	panic("not built: PL")
}

// Check is "" or a fault code: short_output, streams, dv_lost.
func Check(_ Expect, _ Probe, _, _ int64) string { panic("not built: PL") }
