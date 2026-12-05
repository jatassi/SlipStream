package encode

import (
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/release"
)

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

	dropped []release.Language
}

// Adjust decides what adjusting src makes. SlipStream's own tracks are
// always dropped, so adjusting an adjusted file adds the same tracks again.
func Adjust(s Steps, src Source, k Keep, original release.Language) Adjusted {
	a := Adjusted{Main: -1, From: src.Container}
	var kept []Track
	for _, t := range src.Audio {
		switch {
		case t.Added:
			a.Drops = append(a.Drops, Drop{Track: t.Index, Why: DropAdded})
		case s.DropLanguages && !k.Keeps(t.Language, original):
			a.Drops = append(a.Drops, Drop{Track: t.Index, Why: DropLanguage})
			if !slices.Contains(a.dropped, t.Language) {
				a.dropped = append(a.dropped, t.Language)
			}
		case s.DropCommentary && (t.Comment || Commentary(t.Title)):
			a.Drops = append(a.Drops, Drop{Track: t.Index, Why: DropCommentary})
		default:
			a.Keep = append(a.Keep, t.Index)
			kept = append(kept, t)
		}
	}
	main := mainOf(kept, original)
	if main >= 0 {
		a.Main = kept[main].Index
		a.Adds = adds(s, kept, kept[main])
	}
	for _, t := range src.Subtitles {
		a.Subtitles = append(a.Subtitles, t.Index)
	}
	a.Stays = stays(src, kept, s)
	a.Container = containerFor(src, s, a.Stays)
	a.ConvertDV = s.DV7To81 && profile7(src)
	return a
}

// mainOf is the index into kept of the track marked default in the
// original language, else the first in it, else the first kept track.
func mainOf(kept []Track, original release.Language) int {
	inOriginal := func(t Track) bool { return original != "" && t.Language == original }
	if i := slices.IndexFunc(kept, func(t Track) bool { return inOriginal(t) && t.Default }); i >= 0 {
		return i
	}
	if i := slices.IndexFunc(kept, inOriginal); i >= 0 {
		return i
	}
	if len(kept) == 0 {
		return -1
	}
	return 0
}

func adds(s Steps, kept []Track, main Track) []Add {
	var out []Add
	if s.AddStereo {
		out = append(out, Add{Kind: AddStereo, From: main.Index, Channels: 2, Language: main.Language, Title: StereoTitle, Kbps: s.StereoKbps})
	}
	dolby := slices.ContainsFunc(kept, func(t Track) bool {
		return t.Language == main.Language && t.Channels > 2 && (t.Codec == "ac3" || t.Codec == "eac3")
	})
	if s.AddAC3 && main.Channels > 2 && !dolby {
		out = append(out, Add{
			Kind: AddAC3, From: main.Index, Channels: 6, Downmix: main.Channels > 6,
			Language: main.Language, Title: AC3Title, Kbps: s.AC3Kbps,
		})
	}
	return out
}

func profile7(src Source) bool { return src.DolbyVision != nil && src.DolbyVision.Profile == 7 }

// containerOf reads an ffprobe format_name, "" for neither MKV nor MP4.
func containerOf(format string) Container {
	names := strings.Split(format, ",")
	switch {
	case slices.Contains(names, "matroska"):
		return MKV
	case slices.Contains(names, "mp4"):
		return MP4
	}
	return ""
}

func containerFor(src Source, s Steps, stays []Stay) Container {
	if len(stays) == 0 && (s.Container == StepsMP4 || s.Container == StepsKeep && containerOf(src.Container) == MP4) {
		return MP4
	}
	return MKV
}

// Changes is false when the output would equal the source.
func (a Adjusted) Changes(src Source) bool {
	return len(a.Drops) > 0 || len(a.Adds) > 0 || a.ConvertDV || a.Container != containerOf(src.Container)
}

func (a Adjusted) Did() Did {
	d := Did{
		Container: a.Container, ContainerChanged: a.Container != containerOf(a.From),
		DroppedLanguages: append([]release.Language{}, a.dropped...), Added: []AddKind{},
		DolbyVision: a.ConvertDV, Stays: append([]Stay{}, a.Stays...),
	}
	for _, x := range a.Drops {
		if x.Why == DropCommentary {
			d.DroppedCommentary++
		}
	}
	for _, x := range a.Adds {
		d.Added = append(d.Added, x.Kind)
	}
	return d
}

// AdjustBytes is the source plus each added track's kbps times Length.
func (a Adjusted) AdjustBytes(src Source, _ Steps) int64 {
	bytes := src.Size
	for _, x := range a.Adds {
		bytes += int64(x.Kbps) * 1000 / 8 * int64(src.Length/time.Second)
	}
	return bytes
}

// WorkBytes is 2 × src.Size when ConvertDV, else 0.
func (a Adjusted) WorkBytes(src Source) int64 {
	if a.ConvertDV {
		return 2 * src.Size
	}
	return 0
}

// StaysMKV is why a file stays MKV: empty unless MP4 was asked for, or
// keep was asked for an MP4 source. With no keep list it reads every
// track but commentary s drops, so it can name a track a language drop
// would remove.
func StaysMKV(src Source, s Steps) []Stay {
	var kept []Track
	for _, t := range src.Audio {
		if !s.DropCommentary || !t.Comment && !Commentary(t.Title) {
			kept = append(kept, t)
		}
	}
	return stays(src, kept, s)
}

func stays(src Source, kept []Track, s Steps) []Stay {
	if s.Container != StepsMP4 && (s.Container != StepsKeep || containerOf(src.Container) != MP4) {
		return nil
	}
	codec := func(c string) func(Track) bool { return func(t Track) bool { return t.Codec == c } }
	var out []Stay
	for _, r := range []struct {
		stay Stay
		ok   bool
	}{
		{StayTrueHD, slices.ContainsFunc(kept, codec("truehd"))},
		{StayDTS, slices.ContainsFunc(kept, codec("dts"))},
		{StayPictureSubtitles, slices.ContainsFunc(src.Subtitles, func(t Subtitle) bool { return t.Picture })},
		{StayDolbyVision7, profile7(src) && !s.DV7To81},
		{StayAttachments, src.Attachments > 0},
	} {
		if r.ok {
			out = append(out, r.stay)
		}
	}
	return out
}

// SurroundOnlyLossless reports whether src's only tracks over two channels
// are TrueHD or DTS.
func SurroundOnlyLossless(src Source) bool {
	surround := false
	for _, t := range src.Audio {
		if t.Channels <= 2 {
			continue
		}
		if t.Codec != "truehd" && t.Codec != "dts" {
			return false
		}
		surround = true
	}
	return surround
}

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
