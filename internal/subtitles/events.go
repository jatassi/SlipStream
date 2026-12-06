package subtitles

import (
	"context"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// Changed names the Works and files whose subtitles read differently now,
// one per Write.
type Changed struct {
	WorkIDs []string `json:"workIds" nullable:"false"`
	FileIDs []string `json:"fileIds" nullable:"false"`
}

func changedOf(ws []works.WorkID, fs []files.ID) Changed {
	out := Changed{WorkIDs: make([]string, len(ws)), FileIDs: make([]string, len(fs))}
	for i, w := range ws {
		out.WorkIDs[i] = w.String()
	}
	for i, f := range fs {
		out.FileIDs[i] = f.String()
	}
	return out
}

// ProvidersChanged says a Subtitle Provider's row or the settings lead may
// read differently now.
type ProvidersChanged struct{}

// Attempted says a pick's or an upload's step or outcome moved.
type Attempted struct {
	AttemptID string `json:"attemptId" format:"uuid"`
	FileID    string `json:"fileId" format:"uuid"`
}

// ReportsChanged names the Works whose open subtitle reports moved stage,
// opened or closed.
type ReportsChanged struct {
	WorkIDs []string `json:"workIds" nullable:"false"`
}

// MyReportsChanged says a report this Account is on opened, gained a
// member or closed.
type MyReportsChanged struct {
	ContentType string `json:"contentType"`
	WorkKey     string `json:"workKey"`
	ItemKey     string `json:"itemKey"`
}

var (
	ChangedEvent          = live.AdminEvent[Changed]("subtitles.changed")
	ProvidersChangedEvent = live.AdminEvent[ProvidersChanged]("subtitles.providers-changed")
	AttemptEvent          = live.AdminEvent[Attempted]("subtitles.attempt")
	ReportsChangedEvent   = live.AdminEvent[ReportsChanged]("subtitles.reports-changed")
	MyReportsChangedEvent = live.AccountEvent[MyReportsChanged]("subtitles.my-reports-changed")
)

type Publisher[T any] interface {
	Publish(ctx context.Context, v T)
}

type AccountPublisher[T any] interface {
	Publish(ctx context.Context, account storage.UUID, v T)
}
