package subtitlesapi

import (
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
)

var (
	reportsOff      = api.NewCode(http.StatusConflict, "reports_off", "Subtitle reports are off")
	notReportable   = api.NewCode(http.StatusUnprocessableEntity, "not_reportable", "These subtitles can't be reported")
	alreadyReported = api.NewCode(http.StatusConflict, "already_reported", "You already reported these subtitles")
	reportLimit     = api.NewCarryingMembers[limitBody](http.StatusTooManyRequests, "report_limit", "You've used today's subtitle reports")
	memberWorkGone  = api.NewCode(http.StatusNotFound, "not_found", "Nothing in the library has this key")
	reportNotFound  = api.NewCode(http.StatusNotFound, "subtitle_report_not_found", "No subtitle report has this id")
	reportClosed    = api.NewCode(http.StatusConflict, "subtitle_report_closed", "This subtitle report is closed")
)

type limitBody struct {
	Limit  int64     `json:"limit" minimum:"1" doc:"The subtitle reports a Member may file each day"`
	Resets time.Time `json:"resets" doc:"When the day's count starts again"`
}
