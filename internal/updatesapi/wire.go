package updatesapi

import (
	"encoding/json"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/updates"
)

type view struct {
	Current   *string             `json:"current" doc:"This Node's version, such as 2.5.0; null for a development build"`
	Lead      api.OneOf[lead]     `json:"lead" doc:"The state the page leads with and its facts. The web client writes the sentence"`
	Actions   []string            `json:"actions" enum:"check,install,cancel,rollBack" nullable:"false" doc:"What the Admin may do now"`
	Candidate api.Nullable[found] `json:"candidate" doc:"The version an update would install; null when there is none"`
	WhatsNew  []release           `json:"whatsNew" nullable:"false" doc:"Every version after this one up to the candidate, newest first; with no candidate, the versions an update in the last day installed"`
	Nodes     []node              `json:"nodes" nullable:"false" doc:"This Node first, then every other"`
	Run       api.Nullable[run]   `json:"run" doc:"The update or rollback running now; null while none runs"`
	Rollback  api.OneOf[rollback] `json:"rollback" doc:"Whether Roll back is offered, and why not"`
	Details   details             `json:"details"`
}

type viewOutput struct{ Body view }

type found struct {
	Version   string    `json:"version" doc:"Such as 2.5.1"`
	Beta      bool      `json:"beta"`
	Published time.Time `json:"published" doc:"When GitHub published it"`
	Skipped   bool      `json:"skipped" doc:"Its start-up check failed here, or an Admin rolled back from it. Only Update now installs it"`
}

type release struct {
	Version   string      `json:"version"`
	Published time.Time   `json:"published"`
	Notes     []noteBlock `json:"notes" nullable:"false" doc:"Its release notes, in order"`
}

type noteBlock struct {
	Kind  api.Enum[blockKind] `json:"kind"`
	Level int                 `json:"level" minimum:"0" maximum:"3" doc:"A heading's level, 1 to 3; 0 for any other block"`
	Spans []noteSpan          `json:"spans" nullable:"false"`
}

type noteSpan struct {
	Kind api.Enum[spanKind] `json:"kind"`
	Text string             `json:"text"`
	Href string             `json:"href,omitempty" doc:"A link's https address"`
}

type node struct {
	ID      string             `json:"id" format:"uuid"`
	Name    string             `json:"name"`
	Version *string            `json:"version" doc:"Its version; null before it first connects"`
	Row     api.OneOf[nodeRow] `json:"row" doc:"Where its update stands"`
	OS      string             `json:"os,omitempty" doc:"Such as windows; left out before it first connects"`
	Arch    string             `json:"arch,omitempty" doc:"Such as amd64; left out before it first connects"`
	Install string             `json:"install,omitempty" enum:"dev,msi,zip,app,deb,rpm,appimage,tarball,docker" doc:"How it was installed; left out before it first connects"`
}

type run struct {
	From  string    `json:"from"`
	To    string    `json:"to"`
	Cause string    `json:"cause" enum:"window,now,rollback" doc:"window: the automatic install; now: Update now; rollback: Roll back"`
	Steps []runStep `json:"steps" nullable:"false" doc:"Each step reached so far, in order"`
}

type runStep struct {
	Step string    `json:"step" enum:"preflight,download,finishingJobs,restart,startupCheck,passed"`
	At   time.Time `json:"at" doc:"When the step started"`
}

type details struct {
	LastCheck   *time.Time `json:"lastCheck" doc:"When the last check that worked ran; null before one has"`
	CheckResult string     `json:"checkResult" enum:"ok,failing,limited" doc:"ok: the last check worked; failing: GitHub isn't responding; limited: GitHub is limiting requests from this network"`
	KeyID       *string    `json:"keyId" doc:"The key that verified this version's files; null when no update installed it"`
}

type job struct {
	Kind  string `json:"kind" enum:"search,import,move,transfer,conversion,subtitle-search,task,intake"`
	Label string `json:"label" doc:"Such as The Office S02E03"`
	Node  string `json:"node" doc:"The Node it runs on"`
}

func jobsOf(running []jobs.Job) []job {
	out := make([]job, len(running))
	for i, j := range running {
		out[i] = job{Kind: j.Kind, Label: j.Label, Node: j.Node}
	}
	return out
}

type lead struct{}

func (lead) Variants() (discriminator string, variants []any) {
	return "state", []any{
		developmentLead{}, updatingLead{}, rollingBackLead{}, rolledBackAutoLead{}, needsAdminLead{}, dockerControllerLead{},
		spaceShortLead{}, heldByReconcilingLead{}, heldByConversionLead{}, heldByWaitLead{}, dueTonightLead{}, skippedLead{}, onlyTellMeLead{},
		updatedTodayLead{}, checkFailingLead{}, upToDateLead{},
	}
}

type (
	developmentLead struct {
		State string `json:"state" enum:"development"`
	}
	updatingLead struct {
		State  string `json:"state" enum:"updating"`
		Node   string `json:"node" doc:"The Node updating now"`
		To     string `json:"to"`
		Others int    `json:"others" minimum:"0" doc:"How many other Nodes are already on the new version"`
	}
	rollingBackLead struct {
		State string `json:"state" enum:"rollingBack"`
		To    string `json:"to"`
	}
	rolledBackAutoLead struct {
		State  string `json:"state" enum:"rolledBackAuto"`
		Failed string `json:"failed" doc:"The version whose start-up check failed"`
		Back   string `json:"back" doc:"The version SlipStream went back to"`
	}
	needsAdminLead struct {
		State   string `json:"state" enum:"needsAdmin"`
		Node    string `json:"node" doc:"The Docker Node to update by hand"`
		Version string `json:"version"`
		Pull    string `json:"pull" doc:"The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"`
	}
	dockerControllerLead struct {
		State   string `json:"state" enum:"dockerController"`
		Version string `json:"version"`
		Pull    string `json:"pull" doc:"The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"`
	}
	spaceShortLead struct {
		State   string    `json:"state" enum:"spaceShort"`
		Version string    `json:"version"`
		Bytes   int64     `json:"bytes" minimum:"1" doc:"The space still needed"`
		Next    time.Time `json:"next" doc:"When the next try starts"`
	}
	heldByReconcilingLead struct {
		State   string `json:"state" enum:"heldByReconciling"`
		Version string `json:"version"`
	}
	heldByConversionLead struct {
		State   string    `json:"state" enum:"heldByConversion"`
		Version string    `json:"version"`
		Node    string    `json:"node" doc:"The Node a Conversion runs on"`
		Next    time.Time `json:"next" doc:"When the next try starts"`
	}
	heldByWaitLead struct {
		State       string    `json:"state" enum:"heldByWait"`
		Version     string    `json:"version"`
		InstallsAt  time.Time `json:"installsAt"`
		WaitSeconds int64     `json:"waitSeconds" minimum:"0" doc:"The wait after a version is published"`
	}
	dueTonightLead struct {
		State   string    `json:"state" enum:"dueTonight"`
		Version string    `json:"version"`
		At      time.Time `json:"at" doc:"When the install starts"`
	}
	skippedLead struct {
		State   string `json:"state" enum:"skipped"`
		Version string `json:"version" doc:"The version an Admin rolled back from, which installs only by Update now"`
	}
	onlyTellMeLead struct {
		State   string `json:"state" enum:"onlyTellMe"`
		Version string `json:"version"`
	}
	updatedTodayLead struct {
		State string    `json:"state" enum:"updatedToday"`
		To    string    `json:"to"`
		At    time.Time `json:"at"`
		Back  *string   `json:"back" doc:"The version Roll back returns to; null while it isn't offered"`
	}
	checkFailingLead struct {
		State   string    `json:"state" enum:"checkFailing"`
		Since   time.Time `json:"since" doc:"When the check last worked, or first failed"`
		Version string    `json:"version"`
		Nodes   int       `json:"nodes" minimum:"1"`
	}
	upToDateLead struct {
		State   string `json:"state" enum:"upToDate"`
		Version string `json:"version"`
		Nodes   int    `json:"nodes" minimum:"1"`
	}
)

type nodeRow struct{}

func (nodeRow) Variants() (discriminator string, variants []any) {
	return "state", []any{
		upToDateRow{}, availableRow{}, downloadingRow{}, finishingJobsRow{}, restartingRow{}, startupCheckRow{}, failedRow{}, manualRow{}, offlineRow{}, developmentRow{},
	}
}

type (
	upToDateRow struct {
		State string `json:"state" enum:"upToDate"`
	}
	availableRow struct {
		State   string `json:"state" enum:"available"`
		Version string `json:"version" doc:"The newer version Update now installs"`
	}
	downloadingRow struct {
		State   string `json:"state" enum:"downloading"`
		Version string `json:"version"`
		Percent int    `json:"percent" minimum:"0" maximum:"100"`
		ForNode bool   `json:"forNode" doc:"The Controller downloads this Node's files for it"`
	}
	finishingJobsRow struct {
		State string `json:"state" enum:"finishingJobs"`
		Jobs  []job  `json:"jobs" nullable:"false"`
	}
	restartingRow struct {
		State string `json:"state" enum:"restarting"`
	}
	startupCheckRow struct {
		State string `json:"state" enum:"startupCheck"`
	}
	failedRow struct {
		State   string                `json:"state" enum:"failed"`
		Failure api.Enum[failureWord] `json:"failure"`
		Version string                `json:"version" doc:"The version it couldn't update to. Retry tries again"`
	}
	manualRow struct {
		State string `json:"state" enum:"manual"`
		Pull  string `json:"pull" doc:"The image to pull, such as ghcr.io/jatassi/slipstream:2.5.1"`
	}
	offlineRow struct {
		State string `json:"state" enum:"offline"`
	}
	developmentRow struct {
		State string `json:"state" enum:"development"`
	}
)

func rowOf(r updates.Row) api.OneOf[nodeRow] {
	var out any
	switch r := r.(type) {
	case updates.UpToDate:
		out = upToDateRow{State: "upToDate"}
	case updates.Available:
		out = availableRow{State: "available", Version: r.Version.String()}
	case updates.Downloading:
		out = downloadingRow{State: "downloading", Version: r.Version.String(), Percent: r.Percent, ForNode: r.ForNode}
	case updates.FinishingJobs:
		out = finishingJobsRow{State: "finishingJobs", Jobs: jobsOf(r.Jobs)}
	case updates.Restarting:
		out = restartingRow{State: "restarting"}
	case updates.StartupCheck:
		out = startupCheckRow{State: "startupCheck"}
	case updates.Failed:
		out = failedRow{State: "failed", Failure: api.NewEnum[failureWord](failureWords[r.Failure]), Version: r.Version.String()}
	case updates.Manual:
		out = manualRow{State: "manual", Pull: r.Pull}
	case updates.Offline:
		out = offlineRow{State: "offline"}
	case updates.DevelopmentRow:
		out = developmentRow{State: "development"}
	}
	return api.NewOneOf[nodeRow](out)
}

var failureWords = [...]string{
	updates.NoSpace:        "noSpace",
	updates.DownloadFailed: "downloadFailed",
	updates.VerifyFailed:   "verifyFailed",
	updates.SwapFailed:     "swapFailed",
	updates.TrialFailed:    "trialFailed",
}

// failureWord is why a Node couldn't update.
type failureWord struct{}

func (failureWord) Values() []string { return failureWords[updates.NoSpace:] }

var rollbackReasons = [...]string{
	updates.NoPrevious:        "noPrevious",
	updates.BackupDeleted:     "backupDeleted",
	updates.FilesMissing:      "filesMissing",
	updates.OnDocker:          "docker",
	updates.OnDevelopment:     "development",
	updates.ControllerChanged: "controllerChanged",
}

// rollbackReason is why Roll back isn't offered.
type rollbackReason struct{}

func (rollbackReason) Values() []string { return rollbackReasons[updates.NoPrevious:] }

type rollback struct{}

func (rollback) Variants() (discriminator string, variants []any) {
	return "state", []any{offered{}, unavailable{}}
}

type (
	offered struct {
		State   string `json:"state" enum:"offered"`
		Version string `json:"version" doc:"The version Roll back returns to"`
	}
	unavailable struct {
		State  string                   `json:"state" enum:"unavailable"`
		Reason api.Enum[rollbackReason] `json:"reason"`
	}
)

var blockKinds = [...]string{updates.Heading: "heading", updates.Paragraph: "paragraph", updates.Item: "item"}

type blockKind struct{}

func (blockKind) Values() []string { return blockKinds[:] }

var spanKinds = [...]string{updates.Text: "text", updates.Code: "code", updates.Link: "link"}

type spanKind struct{}

func (spanKind) Values() []string { return spanKinds[:] }

type preview struct {
	Version       string         `json:"version" doc:"The version Update now installs"`
	Stops         []job          `json:"stops" nullable:"false" doc:"The jobs running now, which finish or stop before the restart"`
	Streams       []stream       `json:"streams" nullable:"false" doc:"Each restarting Node that streams play through"`
	DockerWorkers []dockerWorker `json:"dockerWorkers" nullable:"false" doc:"Each Docker Worker to update by hand"`
}

type stream struct {
	Node    string `json:"node" doc:"The Node's name"`
	Playing int    `json:"playing" minimum:"1" doc:"How many streams play through it now"`
}

type previewOutput struct{ Body preview }

type installInput struct {
	Body struct {
		Version string `json:"version" minLength:"1" maxLength:"64" doc:"The version the preview showed, such as 2.5.1"`
	}
}

type nodeInput struct {
	Node string `path:"node" format:"uuid"`
}

type rollbackPreview struct {
	Version       string         `json:"version" doc:"The version Roll back returns to"`
	Backup        backup         `json:"backup" doc:"The Backup it restores"`
	Lost          lost           `json:"lost" doc:"The Grabs and Imports since the Backup, which the rollback undoes"`
	DockerWorkers []dockerWorker `json:"dockerWorkers" nullable:"false" doc:"Each Docker Worker to go back by hand"`
}

type backup struct {
	Name    string    `json:"name" doc:"The Backup's file name"`
	TakenAt time.Time `json:"takenAt"`
}

type lost struct {
	Grabs   int `json:"grabs" minimum:"0"`
	Imports int `json:"imports" minimum:"0"`
}

type dockerWorker struct {
	Name string `json:"name"`
	Pull string `json:"pull" doc:"The image to pull, such as ghcr.io/jatassi/slipstream:2.5.0"`
}

func dockerWorkersOf(ws []updates.DockerWorker) []dockerWorker {
	out := make([]dockerWorker, len(ws))
	for i, w := range ws {
		out[i] = dockerWorker{Name: w.Name, Pull: w.Pull}
	}
	return out
}

type rollbackPreviewOutput struct{ Body rollbackPreview }

type rollBackInput struct {
	Body struct {
		Version string `json:"version" minLength:"1" maxLength:"64" doc:"The version the preview showed, such as 2.5.0"`
		Typed   string `json:"typed" maxLength:"64" doc:"The version as the Admin typed it to confirm"`
	}
}

type updateSettings struct {
	Settings []api.OneOf[settingapi.Field] `json:"settings" nullable:"false" doc:"Whether SlipStream installs updates itself, which versions it installs and how long it waits after one is published"`
}

type settingsOutput struct{ Body updateSettings }

type settingsInput struct {
	Body struct {
		Values map[string]json.RawMessage `json:"values" doc:"Each setting's new value by key, all or none; null resets one to its default"`
	}
}
