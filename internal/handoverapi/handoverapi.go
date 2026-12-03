// Package handoverapi makes another Node the Controller: the preview, the
// start, the running change's progress, Cancel and Abandon. S50 (Handover).
package handoverapi

import (
	"context"
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/role"
)

// Handover is what the routes read.
type Handover interface {
	Preview(ctx context.Context, target role.NodeID) (handover.Preview, error)
	Start(ctx context.Context, target role.NodeID, r handover.StartRequest) (string, error)
	Progress() (handover.Progress, bool)
	Cancel(ctx context.Context, by string) error
	Abandon(ctx context.Context, by, typed string) error
}

// Node is the running Node as the routes reach it: its change, false
// while it has none to run.
type Node interface {
	Handover() (Handover, bool)
}

var (
	Refused        = api.NewCarrying[refusal](http.StatusConflict, "handover_refused", "That Node can't become the Controller now", "refusal")
	Committed      = api.NewCode(http.StatusConflict, "handover_committed", "The change can't be canceled now, because it's committed")
	NotAbandonable = api.NewCode(http.StatusConflict, "handover_not_abandonable", "Making this Node the Controller isn't available now")
	TypedMismatch  = api.NewCode(http.StatusUnprocessableEntity, "typed_mismatch", "The text you typed doesn't match")
	NotRunning     = api.NewCode(http.StatusNotFound, "handover_not_running", "No Controller change is running")
	nodeNotFound   = api.NewCode(http.StatusNotFound, "node_not_found", "No Node has this id")
)

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type preview struct {
	Case            string   `json:"case" enum:"refused,asks,ready"`
	Refusal         *refusal `json:"refusal,omitempty" doc:"Why the Node can't become the Controller; set when case is refused"`
	Asks            []ask    `json:"asks" nullable:"false" doc:"The Workers the Admin must continue without, those that can't connect first, each by name"`
	Tells           tells    `json:"tells"`
	Details         details  `json:"details"`
	EstimateSeconds int64    `json:"estimateSeconds" doc:"About how long the Controller is paused"`
	Bytes           int64    `json:"bytes" doc:"The size of the library the target receives"`
	Self            string   `json:"self" doc:"The name of the Controller now"`
	Target          string   `json:"target" doc:"The name of the Node that becomes the Controller"`
}

type refusal struct {
	Reason        string `json:"reason" enum:"not_a_worker,offline,version,restoring,updating,wiping,changing,reconciling,superseded,space,unanswered"`
	Need          int64  `json:"need,omitempty" doc:"Bytes the target needs free; set when reason is space"`
	Free          int64  `json:"free,omitempty" doc:"Bytes free on the target; set when reason is space"`
	TargetVersion string `json:"targetVersion,omitempty" doc:"Set when reason is version"`
	SelfVersion   string `json:"selfVersion,omitempty" doc:"Set when reason is version"`
}

type ask struct {
	Kind   string `json:"kind" enum:"cantConnect,straggler" doc:"cantConnect is a Worker that can't connect to the target; straggler is a Worker that hasn't connected to its Controller since an earlier change"`
	NodeID string `json:"nodeId" format:"uuid"`
	Name   string `json:"name"`
}

type mailTell struct {
	Host string `json:"host"`
	Port int    `json:"port"`
}

type tells struct {
	Offline          []string  `json:"offline" nullable:"false" doc:"The names of the Workers that are offline"`
	Mail             *mailTell `json:"mail,omitempty" doc:"The mail server the target can't reach; absent when it can or none is set"`
	OnlyOnTarget     bool      `json:"onlyOnTarget" doc:"Every Backup destination is on the target"`
	Rollback         string    `json:"rollback,omitempty" doc:"The version Roll back offers now, which the change stops offering"`
	TimeZone         bool      `json:"timeZone" doc:"The two machines' clocks differ and no time zone is set, so the start needs one"`
	CertificateFiles string    `json:"certificateFiles,omitempty" doc:"The certificate file path the target can't open"`
}

type pairFact struct {
	A     string `json:"a" doc:"A Node's name"`
	B     string `json:"b" doc:"The other Node's name"`
	Count int    `json:"count"`
}

type details struct {
	TargetVersion                string     `json:"targetVersion"`
	TargetFree                   int64      `json:"targetFree" doc:"Bytes free on the target"`
	Need                         int64      `json:"need" doc:"Bytes the target needs free"`
	AllConnect                   bool       `json:"allConnect" doc:"Every live Worker can connect to the target"`
	MediaServers                 []string   `json:"mediaServers" nullable:"false" doc:"The Media Servers whose fallback address is tested again after the change"`
	NodeLinkTransfers            []pairFact `json:"nodeLinkTransfers" nullable:"false" doc:"The pairs of Nodes whose Transfers go through the Node link, neither of them the target"`
	HomeFolderBecomesDestination bool       `json:"homeFolderBecomesDestination" doc:"The Controller's Backups folder becomes a Backup destination"`
	PostersAgain                 bool       `json:"postersAgain" doc:"The target downloads posters and artwork again"`
	PagesThroughTarget           bool       `json:"pagesThroughTarget" doc:"The two machines share no network, so pages load through the target"`
	RelayHTTPSPauses             bool       `json:"relayHttpsPauses" doc:"HTTPS through the Relay Node pauses until the target has its certificate"`
}

type previewOutput struct{ Body preview }

type startInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		ContinueWithout []string `json:"continueWithout" nullable:"false" maxItems:"31" doc:"The ids of the Workers the Admin continues without"`
		TimeZone        *string  `json:"timeZone,omitempty" maxLength:"64" doc:"The time zone's name, such as Europe/London; empty keeps the Controller's clock. Required when the preview's tells.timeZone is true"`
	}
}

type started struct {
	ID string `json:"id" doc:"The change's id"`
}

type startedOutput struct{ Body started }

type abandon struct {
	Since   time.Time `json:"since" doc:"When this machine last heard from the other"`
	Offered bool      `json:"offered" doc:"The Admin may finish the change without the other machine"`
}

type progress struct {
	ID          string    `json:"id"`
	Side        string    `json:"side" enum:"sender,receiver" doc:"sender is the Controller giving the library, receiver the Node taking it"`
	Stage       string    `json:"stage" enum:"pausing,freezing,shipping,committed,stepping-down,aborted,abandoned,receiving,staged,swapping,swapped,going,swapping-back"`
	Peer        string    `json:"peer" doc:"The other machine's name"`
	Sent        int64     `json:"sent,omitempty" doc:"Bytes copied; Admins only, while shipping"`
	Total       int64     `json:"total,omitempty" doc:"Bytes to copy; Admins only, while shipping"`
	Rate        float64   `json:"rate,omitempty" doc:"Bytes a second; Admins only, while shipping"`
	LeftSeconds int64     `json:"leftSeconds,omitempty" doc:"About how long the copy takes still; Admins only, while shipping"`
	Until       time.Time `json:"until" doc:"When the pause should end"`
	Abandon     abandon   `json:"abandon"`
	Reason      string    `json:"reason,omitempty" enum:"canceled,stalled,backup_failed,receiver_refused,receiver_restarted,staging_failed,crashed,abandoned" doc:"Why the change didn't finish; set at aborted and abandoned"`
}

type progressOutput struct{ Body progress }

type abandonInput struct {
	Body struct {
		Typed string `json:"typed" maxLength:"128" doc:"The other machine's name and \" is off\", as the Admin typed it"`
	}
}

// Routes registers the five operations. Each one answers not_built_yet
// until the lane that builds it gives it a body.
func Routes(r *api.Router, _ Node) {
	o := r.Owner("handover", api.Confirmed)
	api.Register(o, api.Admin, api.Op{
		ID:      "getHandoverPreview",
		Method:  http.MethodGet,
		Path:    "/nodes/{id}/handover/preview",
		Summary: "Check whether a Worker can become the Controller, and what changes if it does",
		Status:  http.StatusOK,
		Errors:  []*api.Code{nodeNotFound},
	}, func(context.Context, identity.Admin, *idInput) (*previewOutput, error) {
		return nil, api.NotBuiltYet
	})
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:      "startHandover",
		Method:  http.MethodPost,
		Path:    "/nodes/{id}/handover",
		Summary: "Make a Worker the Controller. The Controller pauses and restarts to copy the library to it",
		Status:  http.StatusAccepted,
		Errors:  []*api.Code{api.LifecycleBusy, Refused.Code, nodeNotFound},
	}, func(context.Context, identity.Admin, *startInput) (*startedOutput, error) {
		return nil, api.NotBuiltYet
	})
	api.Register(o, api.Confirmed, api.Op{
		ID:          "getHandover",
		Method:      http.MethodGet,
		Path:        "/handover",
		Summary:     "Get the progress of the Controller change running on this Node. A Member gets its stage and when the pause should end",
		Status:      http.StatusOK,
		Errors:      []*api.Code{NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Account, *struct{}) (*progressOutput, error) {
		return nil, api.NotBuiltYet
	})
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:          "cancelHandover",
		Method:      http.MethodPost,
		Path:        "/handover/cancel",
		Summary:     "Cancel the Controller change before it commits. The Controller restarts as it was",
		Status:      http.StatusAccepted,
		Errors:      []*api.Code{Committed, NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Admin, *struct{}) (*struct{}, error) {
		return nil, api.NotBuiltYet
	})
	api.Register(o, api.ReconfirmedSession, api.Op{
		ID:          "abandonHandover",
		Method:      http.MethodPost,
		Path:        "/handover/abandon",
		Summary:     "Finish the Controller change without the other machine, once it hasn't been heard from for the wait. This machine restarts as the Controller",
		Status:      http.StatusAccepted,
		Errors:      []*api.Code{NotAbandonable, TypedMismatch, NotRunning},
		WhileMoving: true,
	}, func(context.Context, identity.Admin, *abandonInput) (*struct{}, error) {
		return nil, api.NotBuiltYet
	})
}
