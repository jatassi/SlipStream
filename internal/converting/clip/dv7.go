package clip

import (
	_ "embed"
	"slices"
	"strconv"
)

// melRPU is one Profile 7 MEL RPU, dovi_tool's test asset (dovi/VENDORED.md).
//
//go:embed dovi/mel.rpu
var melRPU string

// dv7Video is an HDR10 base layer with melRPU injected into every frame,
// muxed by mkvmerge, which writes the Profile 7 configuration record
// from the RPU. ffmpeg's muxers and libx265 write none for Profile 7.
func dv7Video(s Size, stem string) Video {
	base, rpu, injected, muxed := stem+"-base.hevc", stem+".rpu", stem+"-rpu.hevc", stem+"-video.mkv"
	return Video{
		Files: []File{{Name: rpu, Text: melRPU}},
		Before: []Step{
			{FFmpeg, slices.Concat(
				[]string{"-v", "error", "-y"}, testsrc(s),
				hevc(pq+",format=yuv420p10le", x265+":hdr10=1:repeat-headers=1:"+masterDisplay),
				[]string{"-fflags", "+bitexact", "-flags:v", "+bitexact", "-f", "hevc", base},
			)},
			{DoviTool, []string{"inject-rpu", "-i", base, "--rpu-in", rpu, "-o", injected}},
			{MKVMerge, []string{"--quiet", "-o", muxed, "--default-duration", "0:" + strconv.Itoa(FPS) + "p", injected}},
		},
		Input: []string{"-i", muxed},
		Codec: []string{"-c:v", "copy"},
	}
}
