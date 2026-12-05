package encode

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
)

type StepsContainer string

const (
	StepsKeep StepsContainer = "keep"
	StepsMKV  StepsContainer = "mkv"
	StepsMP4  StepsContainer = "mp4"
)

// Steps is a Target's choices for its downloaded files.
type Steps struct {
	Container      StepsContainer
	DropLanguages  bool
	DropCommentary bool
	AddStereo      bool
	AddAC3         bool
	DV7To81        bool
	Loudness       Loudness
	StereoKbps     int
	AC3Kbps        int
}

type Loudness struct{ LUFS, TruePeak, Range float64 }

// DefaultSteps is keep, every switch off, -24 LUFS, -2 dB, 7 LU, 192 and
// 640 kbps.
func DefaultSteps() Steps {
	return Steps{Container: StepsKeep, Loudness: Loudness{LUFS: -24, TruePeak: -2, Range: 7}, StereoKbps: 192, AC3Kbps: 640}
}

// Validate refuses a value outside the settings table's ranges, the same
// as targets_steps' CHECKs.
func (s Steps) Validate() error {
	checks := []struct {
		field  string
		ok     bool
		reason string
	}{
		{"Container", slices.Contains([]StepsContainer{StepsKeep, StepsMKV, StepsMP4}, s.Container), fmt.Sprintf("%q isn't keep, mkv or mp4", s.Container)},
		{"Loudness.LUFS", s.Loudness.LUFS >= -70 && s.Loudness.LUFS <= -5, fmt.Sprintf("a loudness target of %g LUFS is outside -70 to -5 LUFS", s.Loudness.LUFS)},
		{"Loudness.TruePeak", s.Loudness.TruePeak >= -9 && s.Loudness.TruePeak <= 0, fmt.Sprintf("a true peak limit of %g dBTP is outside -9 to 0 dBTP", s.Loudness.TruePeak)},
		{"Loudness.Range", s.Loudness.Range >= 1 && s.Loudness.Range <= 50, fmt.Sprintf("a loudness range of %g LU is outside 1 to 50 LU", s.Loudness.Range)},
		{"StereoKbps", s.StereoKbps >= 96 && s.StereoKbps <= 320, fmt.Sprintf("a stereo bitrate of %d kbps is outside 96 to 320 kbps", s.StereoKbps)},
		{"AC3Kbps", s.AC3Kbps >= 192 && s.AC3Kbps <= 640, fmt.Sprintf("a Dolby Digital bitrate of %d kbps is outside 192 to 640 kbps", s.AC3Kbps)},
	}
	for _, c := range checks {
		if !c.ok {
			return &FieldError{Field: c.field, Reason: c.reason}
		}
	}
	return nil
}

// Any reports a container other than keep, or a switch on.
func (s Steps) Any() bool {
	return s.Container != StepsKeep || s.DropLanguages || s.DropCommentary || s.AddStereo || s.AddAC3 || s.DV7To81
}

// Keep is the languages a file keeps: in Only when Only is set, and not
// in Not. Untagged and the original language always stay. Both empty
// keeps every language. release.Original in a list names original; while
// original is unknown, a list naming it keeps every language (as
// targets.languages passes it).
type Keep struct{ Only, Not []release.Language }

func (k Keep) Keeps(l, original release.Language) bool {
	if l == "" || l == original {
		return true
	}
	if original == "" && (slices.Contains(k.Only, release.Original) || slices.Contains(k.Not, release.Original)) {
		return true
	}
	return (len(k.Only) == 0 || slices.Contains(k.Only, l)) && !slices.Contains(k.Not, l)
}

var CommentaryWords = []string{"commentary", "kommentar", "commentaire", "commento", "comentario"}

// Commentary reports whether a title names a commentary track in English,
// German, French, Italian or Spanish.
func Commentary(title string) bool {
	title = strings.ToLower(title)
	return slices.ContainsFunc(CommentaryWords, func(w string) bool { return strings.Contains(title, w) })
}

// Track is one audio track as an adjustment sees it.
type Track struct {
	// Index is within the source's audio.
	Index    int
	Codec    string
	Channels int
	Language release.Language
	Title    string
	Default  bool
	// Comment is Matroska's commentary flag, and Original its original
	// flag: both false from a stored record.
	Comment  bool
	Original bool
	// Added is SlipStream's own track: AddedTag, or StereoTitle or
	// AC3Title.
	Added bool
}

type Subtitle struct {
	Index    int
	Codec    string
	Language release.Language
	Picture  bool
}

// Source is what an adjustment reads: a deep probe on the Node, a stored
// record on the Controller.
type Source struct {
	// Container is ffprobe's format_name.
	Container   string
	Length      time.Duration
	Size        int64
	VideoCodec  string
	DolbyVision *media.DolbyVision
	Audio       []Track
	Subtitles   []Subtitle
	// Attachments is 0 from a stored record.
	Attachments int
}

// SourceOf reads a stored record, which holds no commentary or original
// flag, no tags and no attachments, so Added comes from the titles alone.
func SourceOf(r media.Record, size int64) Source {
	src := Source{Container: r.Container, Length: r.Duration, Size: size, VideoCodec: r.Codec, DolbyVision: r.DolbyVision}
	for i, a := range r.Audio {
		src.Audio = append(src.Audio, Track{
			Index: i, Codec: a.Codec, Channels: a.Channels, Language: a.Language, Title: a.Title, Default: a.Default,
			Added: a.Title == StereoTitle || a.Title == AC3Title,
		})
	}
	for i, t := range r.Subtitles {
		src.Subtitles = append(src.Subtitles, Subtitle{Index: i, Codec: t.Codec, Language: t.Language, Picture: t.Image})
	}
	return src
}
