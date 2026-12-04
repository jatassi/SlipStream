package pipeline

import (
	"strings"

	"github.com/jatassi/slipstream/internal/encode"
)

// The fault codes Classify and Check give, keys of conversions' faults
// table.
const (
	encoderFault = "encoder"
	filterFault  = "filter"
	deviceFault  = "device"
	unreadable   = "unreadable"
	crash        = "crash"
	shortOutput  = "short_output"
	streams      = "streams"
	dvLost       = "dv_lost"
	diskFull     = "disk_full"
)

// classes are error lines by the fault they mean, in the order Classify
// tries them: a device that can't open also fails its encoder, and a
// filter chain that can't start leaves its encoder unopened. Only the
// disk's apply to every tool.
var classes = []struct {
	code  string
	lines []string
}{
	{diskFull, []string{"No space left on device", "There is not enough space on the disk"}},
	{unreadable, []string{"Error opening input", "Invalid data found when processing input", "moov atom not found"}},
	{deviceFault, []string{
		"Device creation failed", "No VA display found", "Cannot load libcuda",
		"Cannot load nvcuda.dll", "Could not dynamically load CUDA", "Error creating a MFX session", "No device available for decoder",
		"No capable devices found", "Failed to create Direct3D device",
	}},
	{filterFault, []string{"Error reinitializing filters", "Error initializing filter", "Error applying option", "No such filter", "Error configuring filter"}},
	{encoderFault, []string{"Error while opening encoder", "Could not open encoder", "Unknown encoder", "Encoder not found"}},
}

func classOf(tail string, tried int) string {
	for _, c := range classes[:tried] {
		for _, line := range c.lines {
			if strings.Contains(tail, line) {
				return c.code
			}
		}
	}
	return crash
}

// Classify is a step's exit: ok for 0 and for mkvmerge's 1 (warnings);
// dv_unconvertible for dovi_tool's nonzero unless it was killed; crash for
// mkvmerge's 2; ffmpeg's by its error lines. A full disk is disk_full for
// every tool.
func Classify(t Tool, code int, killed bool, tail string) (fault string, ok bool) {
	if code == 0 || t == MKVMerge && code == 1 {
		return "", true
	}
	if t == FFmpeg {
		return classOf(tail, len(classes)), false
	}
	if f := classOf(tail, 1); f == diskFull {
		return f, false
	}
	if t == DoviTool && !killed {
		return dvUnconvertible, false
	}
	return crash, false
}

var formats = map[encode.Container]string{encode.MKV: "matroska,webm", encode.MP4: "mov,mp4,m4a,3gp,3g2,mj2"}

// Check is "" or a fault code: short_output for a length outside
// e.Tolerance; streams for another container, audio track, subtitle count,
// video codec, frame rate or video packet count than e, or an added track
// marked default; dv_lost for a Dolby Vision record that isn't e's.
func Check(e Expect, out Probe, inPackets, outPackets int64) string {
	if d := out.Length - e.Length; d < -e.Tolerance || d > e.Tolerance {
		return shortOutput
	}
	if out.Container != formats[e.Container] || out.Video.Codec != e.VideoCodec || out.Video.FrameRate != e.FrameRate ||
		len(out.Subtitles) != e.Subtitles || e.Packets && inPackets != outPackets || len(out.Audio) != len(e.Audio) {
		return streams
	}
	for i, want := range e.Audio {
		got := out.Audio[i]
		if got.Codec != want.Codec || got.Channels != want.Channels || got.Language != want.Language || got.Title != want.Title ||
			want.Added && got.Default {
			return streams
		}
	}
	if e.DolbyVision != nil && (out.Video.DolbyVision == nil || *out.Video.DolbyVision != *e.DolbyVision) {
		return dvLost
	}
	return ""
}
