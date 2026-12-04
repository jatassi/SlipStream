package encode

import (
	"slices"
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
func DefaultSteps() Steps { panic("not built: EN") }

// Validate refuses a value outside the settings table's ranges, the same
// as targets_steps' CHECKs.
func (s Steps) Validate() error { panic("not built: EN") }

// Any reports a container other than keep, or a switch on.
func (s Steps) Any() bool { panic("not built: EN") }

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
func Commentary(_ string) bool { panic("not built: EN") }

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

func SourceOf(_ media.Record, _ int64) Source { panic("not built: EN") }
