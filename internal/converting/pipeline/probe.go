package pipeline

import (
	"encoding/json"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
)

type probeStream struct {
	CodecType   string            `json:"codec_type"`
	CodecName   string            `json:"codec_name"`
	Channels    int               `json:"channels"`
	FrameRate   string            `json:"r_frame_rate"`
	AvgRate     string            `json:"avg_frame_rate"`
	Bitrate     string            `json:"bit_rate"`
	Disposition map[string]int    `json:"disposition"`
	Tags        map[string]string `json:"tags"`
	SideData    []struct {
		Type          string `json:"side_data_type"`
		Profile       int    `json:"dv_profile"`
		Level         int    `json:"dv_level"`
		Compatibility int    `json:"dv_bl_signal_compatibility_id"`
	} `json:"side_data_list"`
}

type probeOutput struct {
	Format struct {
		FormatName string `json:"format_name"`
		Duration   string `json:"duration"`
		Size       string `json:"size"`
	} `json:"format"`
	Streams  []probeStream     `json:"streams"`
	Chapters []json.RawMessage `json:"chapters"`
}

// pictureSubtitles are the bitmap subtitle codecs, which MP4 can't hold.
var pictureSubtitles = []string{"hdmv_pgs_subtitle", "dvd_subtitle", "dvb_subtitle", "xsub"}

// ParseProbe reads ffprobe's -show_format -show_streams -show_chapters
// JSON. The video is the first video stream that isn't cover art; a
// Profile 7 source with a second one carries its enhancement layer there.
func ParseProbe(ffprobeJSON []byte) (Probe, error) {
	var doc probeOutput
	if err := json.Unmarshal(ffprobeJSON, &doc); err != nil {
		return Probe{}, fmt.Errorf("read ffprobe's streams: %w", err)
	}
	p := Probe{Container: doc.Format.FormatName, Chapters: len(doc.Chapters)}
	var err error
	if p.Length, err = seconds(doc.Format.Duration); err != nil {
		return Probe{}, err
	}
	if p.Size, err = integer(doc.Format.Size); err != nil {
		return Probe{}, err
	}
	videos := 0
	for _, s := range doc.Streams {
		switch {
		case s.CodecType == "video" && s.Disposition["attached_pic"] == 0:
			videos++
			if videos == 1 {
				if p.Video, err = videoProbeOf(s, p.Length, p.Size); err != nil {
					return Probe{}, err
				}
			}
		case s.CodecType == "audio":
			title := titleOf(s.Tags)
			p.Audio = append(p.Audio, encode.Track{
				Index: len(p.Audio), Codec: s.CodecName, Channels: s.Channels, Language: languageOf(s.Tags), Title: title,
				Default: s.Disposition["default"] == 1, Comment: s.Disposition["comment"] == 1, Original: s.Disposition["original"] == 1,
				Added: tag(s.Tags, encode.AddedTag) == "1" || title == encode.StereoTitle || title == encode.AC3Title,
			})
		case s.CodecType == "subtitle":
			p.Subtitles = append(p.Subtitles, encode.Subtitle{
				Index: len(p.Subtitles), Codec: s.CodecName, Language: languageOf(s.Tags), Picture: slices.Contains(pictureSubtitles, s.CodecName),
			})
		case s.CodecType == "attachment":
			p.Attachments++
		}
	}
	if videos == 0 {
		return Probe{}, &media.UnreadableError{Line: "no video stream"}
	}
	p.Video.DualLayer = p.Video.DolbyVision != nil && p.Video.DolbyVision.Profile == 7 && videos > 1
	return p, nil
}

// videoProbeOf reads a video stream. Its size is mkvmerge's statistics tag,
// else its bit rate over the file's length, else the whole file's size.
func videoProbeOf(s probeStream, length time.Duration, size int64) (VideoProbe, error) {
	v := VideoProbe{Codec: s.CodecName}
	var err error
	if v.FrameRate, err = rate(s.FrameRate); err != nil {
		return VideoProbe{}, err
	}
	if v.AvgFrameRate, err = rate(s.AvgRate); err != nil {
		return VideoProbe{}, err
	}
	for _, d := range s.SideData {
		if d.Type == "DOVI configuration record" {
			v.DolbyVision = &media.DolbyVision{Profile: d.Profile, Level: d.Level, Compatibility: d.Compatibility}
		}
	}
	bitrate, err := integer(s.Bitrate)
	if err != nil {
		return VideoProbe{}, err
	}
	switch {
	case tag(s.Tags, "NUMBER_OF_BYTES") != "":
		v.Bytes, err = integer(tag(s.Tags, "NUMBER_OF_BYTES"))
	case bitrate > 0:
		v.Bytes = int64(float64(bitrate) / 8 * length.Seconds())
	default:
		v.Bytes = size
	}
	return v, err
}

// tag is a stream tag by name in any case, with or without a language
// suffix as mkvmerge writes its statistics: NUMBER_OF_BYTES-eng.
func tag(tags map[string]string, name string) string {
	for k, v := range tags {
		base, _, _ := strings.Cut(k, "-")
		if strings.EqualFold(base, name) {
			return v
		}
	}
	return ""
}

// ffmpegHandlers are the handler names ffmpeg's MP4 muxer writes for a
// track with none of its own.
var ffmpegHandlers = []string{"SoundHandler", "VideoHandler", "SubtitleHandler"}

// titleOf is a stream's title, which MP4 holds as its handler name.
func titleOf(tags map[string]string) string {
	if t := tag(tags, "title"); t != "" {
		return t
	}
	if h := tag(tags, "handler_name"); !slices.Contains(ffmpegHandlers, h) {
		return h
	}
	return ""
}

func languageOf(tags map[string]string) release.Language {
	l, err := release.ParseLanguage(tag(tags, "language"))
	if err != nil || l == release.Original {
		return ""
	}
	return l
}

func seconds(s string) (time.Duration, error) {
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0, fmt.Errorf("read ffprobe's duration %q: %w", s, err)
	}
	return time.Duration(f * float64(time.Second)).Round(time.Millisecond), nil
}

func integer(s string) (int64, error) {
	if s == "" {
		return 0, nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read ffprobe's number %q: %w", s, err)
	}
	return n, nil
}

func rate(s string) (media.Rate, error) {
	var r media.Rate
	if s == "" {
		return r, nil
	}
	if _, err := fmt.Sscanf(s, "%d/%d", &r.Num, &r.Den); err != nil {
		return media.Rate{}, fmt.Errorf("read ffprobe's frame rate %q: %w", s, err)
	}
	return r, nil
}

// Source is the probe as an adjustment reads it.
func (p Probe) Source() encode.Source {
	return encode.Source{
		Container: p.Container, Length: p.Length, Size: p.Size, VideoCodec: p.Video.Codec, DolbyVision: p.Video.DolbyVision,
		Audio: p.Audio, Subtitles: p.Subtitles, Attachments: p.Attachments,
	}
}
