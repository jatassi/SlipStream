package subtitlesapi

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles"
)

type closeSubtitleReportBody struct {
	Note string `json:"note,omitempty" maxLength:"200" doc:"What the report's Members read with the news it closed"`
}

type closeReportInput struct {
	ReportID string `path:"reportId" format:"uuid"`
	Body     closeSubtitleReportBody
}

func (h handlers) closeReport(ctx context.Context, by identity.Admin, in *closeReportInput) (*struct{}, error) {
	u, err := storage.ParseUUID(in.ReportID)
	if err != nil {
		return nil, reportNotFound
	}
	err = open(h.o).CloseReport(ctx, by, subtitles.ReportID{UUID: u}, in.Body.Note)
	switch {
	case errors.Is(err, subtitles.ErrReportNotFound):
		return nil, reportNotFound
	case errors.Is(err, subtitles.ErrReportClosed):
		return nil, reportClosed
	}
	return nil, err
}
