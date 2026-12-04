package encode

import "github.com/jatassi/slipstream/internal/release"

type DropWhy string

const (
	DropLanguage   DropWhy = "language"
	DropCommentary DropWhy = "commentary"
	DropAdded      DropWhy = "added"
)

type Drop struct {
	Track int
	Why   DropWhy
}

type AddKind string

const (
	AddStereo AddKind = "stereo"
	AddAC3    AddKind = "ac3"
)

type Add struct {
	Kind AddKind
	// From is the main track's Index.
	From int
	// Channels is 2, or 6 for AC-3.
	Channels int
	// Downmix is a 7.1 main track made 5.1 explicitly.
	Downmix  bool
	Language release.Language
	// Title is StereoTitle or AC3Title.
	Title string
	Kbps  int
}

type Stay string

const (
	StayTrueHD           Stay = "truehd"
	StayDTS              Stay = "dts"
	StayPictureSubtitles Stay = "picture_subtitles"
	StayDolbyVision7     Stay = "dolby_vision_7"
	StayAttachments      Stay = "attachments"
)

// Adjusted is what adjusting one source makes.
type Adjusted struct {
	// Keep is the kept audio Indexes, in source order.
	Keep  []int
	Drops []Drop
	// Main is the main track's Index, -1 when no track is kept.
	Main int
	Adds []Add
	// Subtitles is the kept subtitle Indexes.
	Subtitles []int
	// Container is MKV or MP4, and Stays why MP4 was asked for and MKV
	// made.
	Container Container
	Stays     []Stay
	// ConvertDV is DV7To81 on and a Profile 7 source; pipeline.Adjust
	// refuses a dual-track one.
	ConvertDV bool
	// From is the source's format_name.
	From string
}

func Adjust(_ Steps, _ Source, _ Keep, _ release.Language) Adjusted { panic("not built: EN") }

// Changes is false when the output would equal the source.
func (a Adjusted) Changes(_ Source) bool { panic("not built: EN") }

func (a Adjusted) Did() Did { panic("not built: EN") }

// AdjustBytes is the source plus each added track's kbps times Length.
func (a Adjusted) AdjustBytes(_ Source, _ Steps) int64 { panic("not built: EN") }

// WorkBytes is 2 × src.Size when ConvertDV, else 0.
func (a Adjusted) WorkBytes(_ Source) int64 { panic("not built: EN") }

// StaysMKV is why a file stays MKV: empty unless MP4 was asked for, or
// keep was asked for an MP4 source.
func StaysMKV(_ Source, _ Steps) []Stay { panic("not built: EN") }

// SurroundOnlyLossless reports whether src's only tracks over two channels
// are TrueHD or DTS.
func SurroundOnlyLossless(_ Source) bool { panic("not built: EN") }

// Did is what an adjustment changed: the row's and the adjusted file's
// steps_did, the wire's Did.
type Did struct {
	Container         Container          `json:"container"`
	ContainerChanged  bool               `json:"containerChanged"`
	DroppedLanguages  []release.Language `json:"droppedLanguages"`
	DroppedCommentary int                `json:"droppedCommentary"`
	Added             []AddKind          `json:"added"`
	// DolbyVision is Profile 7 converted to 8.1.
	DolbyVision bool   `json:"dolbyVision"`
	Stays       []Stay `json:"stays"`
}

// StereoTitle, AC3Title and AddedTag mark the tracks an adjustment adds.
const (
	StereoTitle = "Stereo, added by SlipStream"
	AC3Title    = "5.1 Dolby Digital, added by SlipStream"
	AddedTag    = "SLIPSTREAM_ADDED"
)
