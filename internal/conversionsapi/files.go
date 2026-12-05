package conversionsapi

import (
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/encode"
)

// Did is what adjusting a downloaded file changed. It is exported for the
// Work page's file list.
type Did struct {
	Container         string   `json:"container" enum:"mkv,mp4"`
	ContainerChanged  bool     `json:"containerChanged"`
	DroppedLanguages  []string `json:"droppedLanguages" nullable:"false" doc:"The ISO 639 codes of the audio languages it dropped"`
	DroppedCommentary int      `json:"droppedCommentary" minimum:"0" doc:"The commentary tracks it dropped"`
	Added             []string `json:"added" nullable:"false" enum:"stereo,ac3"`
	DolbyVision       bool     `json:"dolbyVision" doc:"It converted Dolby Vision Profile 7 to Profile 8.1"`
	Stays             []string `json:"stays" nullable:"false" enum:"truehd,dts,picture_subtitles,dolby_vision_7,attachments" doc:"Why it stayed MKV when MP4 was chosen"`
}

func DidOf(d encode.Did) Did {
	out := Did{
		Container: string(d.Container), ContainerChanged: d.ContainerChanged, DroppedLanguages: []string{}, DroppedCommentary: d.DroppedCommentary,
		Added: []string{}, DolbyVision: d.DolbyVision, Stays: []string{},
	}
	for _, l := range d.DroppedLanguages {
		out.DroppedLanguages = append(out.DroppedLanguages, string(l))
	}
	for _, a := range d.Added {
		out.Added = append(out.Added, string(a))
	}
	for _, s := range d.Stays {
		out.Stays = append(out.Stays, string(s))
	}
	return out
}

// FileAdjust is a downloaded file's adjustment. It is exported for the
// Work page's file list.
type FileAdjust struct {
	ConversionID *string                     `json:"conversionId" format:"uuid" doc:"null for not_adjusted and older"`
	State        string                      `json:"state" enum:"waiting,adjusting,failed,canceled,not_adjusted,older" doc:"older: adjusted by the Target's older choices"`
	Place        *int                        `json:"place" minimum:"1" doc:"For waiting: its place in line, from 1; null otherwise"`
	NodeID       *string                     `json:"nodeId" format:"uuid" doc:"The Node it runs or is forecast to run on; null with none"`
	Start        *time.Time                  `json:"start" doc:"For waiting: when it is forecast to start; null with no forecast"`
	Percent      *float64                    `json:"percent" minimum:"0" maximum:"100" doc:"For adjusting: how far it is; null otherwise"`
	Failure      api.Nullable[adjustFailure] `json:"failure" doc:"For failed: why; null otherwise"`
}

type adjustFailure struct {
	Words string `json:"words" doc:"What failed, where, and for a source fault what to change"`
}

func FileAdjustOf(s conversions.FileState) FileAdjust {
	out := FileAdjust{State: string(s.State), Start: s.Start, Percent: s.Percent}
	if !s.ID.IsZero() {
		out.ConversionID = new(s.ID.String())
	}
	if s.Place > 0 {
		out.Place = &s.Place
	}
	if s.Node != nil {
		out.NodeID = new(s.Node.String())
	}
	if s.Failure != nil {
		out.Failure = api.Some(adjustFailure{Words: s.Failure.Words})
	}
	return out
}
