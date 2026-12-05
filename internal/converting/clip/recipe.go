package clip

import (
	"context"
	"fmt"
	"slices"
	"strconv"

	"github.com/jatassi/slipstream/internal/encode"
)

const (
	// Adjust is the adjust test run's clip: HEVC with the tracks every
	// choice reads.
	Adjust encode.Class = "adjust"
	// DV7 is single-track Dolby Vision Profile 7 MEL, the adjust_dv7 test
	// run's clip.
	DV7 encode.Class = "dv7"
)

// Recipe is one of the real-tools tests' further clips.
type Recipe string

const (
	// Stereo has one English stereo track.
	Stereo Recipe = "stereo"
	// LoudRange is ten seconds whose English 7.1 track is quiet for five
	// seconds, then loud: a loudness range wider than any target's.
	LoudRange Recipe = "loud_range"
	DV5       Recipe = "dv5"
	DV81      Recipe = "dv81"
)

// Real makes r's clip in dir and answers its path, <dir>/<r>.mkv.
func Real(ctx context.Context, t Tools, dir string, r Recipe) (string, error) {
	stem := string(r)
	var rc recipe
	switch r {
	case Stereo:
		rc = recipe{video: VideoOf(encode.ClassH264x8, Trial, stem), seconds: Trial.Seconds, audio: []audio{{codec: "aac", layout: "stereo", language: "eng", disposition: "default"}}}
	case LoudRange:
		rc = recipe{
			video: VideoOf(encode.ClassH264x8, Size{Trial.W, Trial.H, 10}, stem), seconds: 10,
			audio: []audio{{codec: "flac", layout: "7.1", language: "eng", disposition: "default", loud: true}},
		}
	case DV5:
		rc = recipe{video: VideoOf(encode.ClassDV5, Trial, stem), seconds: Trial.Seconds, audio: []audio{surround("eng", "default")}}
	case DV81:
		rc = recipe{video: VideoOf(encode.ClassDV81, Trial, stem), seconds: Trial.Seconds, audio: []audio{surround("eng", "default")}}
	}
	return build(ctx, t, rc, dir, stem)
}

// recipe is a clip: its video, then its audio, a PGS and an SRT subtitle
// when subtitles is set, and an attached font when font is.
type recipe struct {
	video     Video
	seconds   int
	audio     []audio
	subtitles bool
	font      bool
}

// audio is one track: a tone, or with loud one at -20 dBFS for half the
// clip and -3 dBFS for the rest. language is ISO 639-2, empty for
// untagged; disposition is ffmpeg's, 0 for none.
type audio struct {
	codec, layout, language, title, disposition string
	loud                                        bool
}

func surround(language, disposition string) audio {
	return audio{codec: "ac3", layout: "5.1(side)", language: language, disposition: disposition}
}

// adjustClip is S45 (Remux and added audio on downloads)'s source with
// every kind of track. ffmpeg's TrueHD encoder writes at most 5.1.
func adjustClip(s Size, stem string) recipe {
	return recipe{
		video:   VideoOf(encode.ClassHEVCx8, s, stem),
		seconds: s.Seconds,
		audio: []audio{
			{codec: "truehd", layout: "5.1(side)", language: "eng", disposition: "default"},
			surround("fre", "0"),
			{codec: "aac", layout: "stereo", language: "ger", disposition: "0"},
			{codec: "flac", layout: "5.1", disposition: "0"},
			{codec: "aac", layout: "stereo", language: "eng", disposition: "comment"},
			{codec: "aac", layout: "stereo", language: "eng", title: "Commentary with the director", disposition: "0"},
			{codec: "dca", layout: "5.1(side)", language: "spa", disposition: "0"},
		},
		subtitles: true,
		font:      true,
	}
}

// mux is the files r writes beside its video's, and the ffmpeg arguments
// but the output that mux them all.
func (r recipe) mux(stem string) (files []File, args []string) {
	files = slices.Clone(r.video.Files)
	args = append([]string{"-v", "error", "-y"}, r.video.Input...)
	maps := []string{"-map", "0:v"}
	var tracks []string
	for i, a := range r.audio {
		args = append(args, "-f", "lavfi", "-i", a.source(i, r.seconds))
		maps = append(maps, "-map", strconv.Itoa(i+1))
		n := strconv.Itoa(i)
		tracks = append(tracks, "-filter:a:"+n, "aformat=sample_rates=48000:channel_layouts="+a.layout, "-c:a:"+n, a.codec, "-disposition:a:"+n, a.disposition)
		if a.language != "" {
			tracks = append(tracks, "-metadata:s:a:"+n, "language="+a.language)
		}
		if a.title != "" {
			tracks = append(tracks, "-metadata:s:a:"+n, "title="+a.title)
		}
	}
	if len(r.audio) > 0 {
		tracks = append(tracks, "-strict", "experimental")
	}
	if r.subtitles {
		pgs, srt := stem+".sup", stem+".srt"
		files = append(files, File{Name: pgs, Text: string(pgsOf(Trial))}, File{Name: srt, Text: "1\n00:00:00,000 --> 00:00:01,000\nSubtitle\n"})
		inputs := len(r.audio) + 1
		args = append(args, "-i", pgs, "-i", srt)
		maps = append(maps, "-map", strconv.Itoa(inputs), "-map", strconv.Itoa(inputs+1))
		tracks = append(tracks, "-c:s:0", "copy", "-metadata:s:s:0", "language=eng", "-c:s:1", "srt", "-metadata:s:s:1", "language=fre")
	}
	if r.font {
		font := stem + ".ttf"
		files = append(files, File{Name: font, Text: "font"})
		tracks = append(tracks, "-attach", font, "-metadata:s:t", "mimetype=application/x-truetype-font")
	}
	return files, slices.Concat(args, maps, r.video.Codec, tracks, bitexact)
}

// source is lavfi's tone for track i: a frequency of its own, so no two
// tracks are alike.
func (a audio) source(i, seconds int) string {
	tone := fmt.Sprintf("sin(2*PI*%d*t)", 220*(i+1))
	if a.loud {
		tone = fmt.Sprintf("if(lt(t,%d),0.1,0.7)*%s", seconds/2, tone)
	}
	return fmt.Sprintf("aevalsrc=exprs='%s':s=48000:d=%d", tone, seconds)
}
