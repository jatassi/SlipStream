package subtitlesapi

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/works"
)

type memberWorkInput struct {
	ContentType string `path:"contentType" maxLength:"64"`
	Key         string `path:"key" maxLength:"200"`
}

type memberSubtitleLanguage struct {
	Language string `json:"language" doc:"Its language code, such as en or pt-BR"`
	Forced   bool   `json:"forced"`
	Reported bool   `json:"reported" doc:"You are on an open report of it"`
}

type memberSubtitleItem struct {
	Key       string                   `json:"key"`
	Languages []memberSubtitleLanguage `json:"languages" nullable:"false" doc:"The languages a file of it wants, in Profile order"`
}

type memberSubtitles struct {
	Items  []memberSubtitleItem    `json:"items" nullable:"false" doc:"Its Playable Items"`
	Left   api.Nullable[int64]     `json:"left" doc:"Your subtitle reports left today; null for an Admin"`
	Resets api.Nullable[time.Time] `json:"resets" doc:"When your count of today's reports starts again; null for an Admin"`
	Off    bool                    `json:"off" doc:"Subtitle reports are off"`
}

type memberSubtitlesOutput struct{ Body memberSubtitles }

type subtitleReportBody struct {
	ContentType string `json:"contentType" maxLength:"64"`
	WorkKey     string `json:"workKey" maxLength:"200"`
	ItemKey     string `json:"itemKey" maxLength:"200"`
	Language    string `json:"language" maxLength:"64" doc:"Its language code, such as en or pt-BR"`
	Forced      bool   `json:"forced"`
	Problem     string `json:"problem" enum:"out_of_sync,wrong_language,wrong_item,bad_text,missing"`
	Note        string `json:"note,omitempty" maxLength:"200"`
}

type reportInput struct{ Body subtitleReportBody }

type memberItemOutput struct{ Body memberSubtitleItem }

func memberItemOf(it subtitles.MemberItem) memberSubtitleItem {
	out := memberSubtitleItem{Key: string(it.Key), Languages: make([]memberSubtitleLanguage, len(it.Languages))}
	for i, l := range it.Languages {
		out.Languages[i] = memberSubtitleLanguage{Language: l.Want.Language.String(), Forced: l.Want.Forced, Reported: l.Reported}
	}
	return out
}

func memberAnswer(err error) error {
	if limit, ok := errors.AsType[*subtitles.LimitError](err); ok {
		return reportLimit.With(limitBody{Limit: limit.Limit, Resets: limit.Resets})
	}
	switch {
	case errors.Is(err, subtitles.ErrReportsOff):
		return reportsOff
	case errors.Is(err, subtitles.ErrNotReportable):
		return notReportable
	case errors.Is(err, subtitles.ErrAlreadyReported):
		return alreadyReported
	case errors.Is(err, subtitles.ErrWorkNotFound):
		return memberWorkGone
	}
	return err
}

func (h handlers) memberSubtitles(ctx context.Context, by identity.Account, in *memberWorkInput) (*memberSubtitlesOutput, error) {
	key, err := works.ParseKey(in.Key)
	if err != nil {
		return nil, memberWorkGone
	}
	w, err := open(h.o).MemberSubtitles(ctx, by, works.TypeID(in.ContentType), key)
	if err != nil {
		return nil, memberAnswer(err)
	}
	out := memberSubtitles{Items: make([]memberSubtitleItem, len(w.Items)), Off: w.Off}
	for i, it := range w.Items {
		out.Items[i] = memberItemOf(it)
	}
	if w.Left != nil {
		out.Left = api.Some(*w.Left)
	}
	if w.Resets != nil {
		out.Resets = api.Some(*w.Resets)
	}
	return &memberSubtitlesOutput{Body: out}, nil
}

func (h handlers) report(ctx context.Context, by identity.Account, in *reportInput) (*memberItemOutput, error) {
	b := in.Body
	work, err := works.ParseKey(b.WorkKey)
	if err != nil {
		return nil, memberWorkGone
	}
	item, err := works.ParseKey(b.ItemKey)
	if err != nil {
		return nil, notReportable
	}
	want, err := subtitles.ParseWant(b.Language)
	if err != nil || want.Forced {
		return nil, notReportable
	}
	want.Forced = b.Forced
	problem, err := subtitles.ParseProblem(b.Problem)
	if err != nil {
		return nil, api.Invalid
	}
	it, err := open(h.o).Report(ctx, by, subtitles.ReportAsk{
		Type: works.TypeID(b.ContentType), Work: work, Item: item, Want: want, Problem: problem, Note: b.Note,
	})
	if err != nil {
		return nil, memberAnswer(err)
	}
	return &memberItemOutput{Body: memberItemOf(it)}, nil
}
