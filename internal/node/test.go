package node

import (
	"context"
	"io"
	"net/http"
	"time"

	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/node/internal/logs"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/works"
)

// Test is what the simulation tier adds to a Node: test-only Roles, such
// as roletest's Probe, beside the binary's own, and a view of each half as
// it starts. A process leaves Env.Test zero, so production links no test
// Role.
type Test struct {
	// Library is library sets beside the binary's own.
	Library []storage.Schema[storage.Library]
	// SeedLibrary may write a library.db at path that schemas have already
	// migrated, before a Node opens the library there, so a test need not
	// migrate every fresh data dir again. It never writes library.key.
	SeedLibrary func(path string, schemas []storage.Schema[storage.Library]) error
	// Served is control halves the Controller serves beside the binary's
	// own, and Always the Roles every Node holds beyond its nodes_role rows.
	Served []role.Served
	Always []role.Name
	// Held is the holder halves this Node runs beside the binary's own,
	// given its local.db, each time a half starts.
	Held func(local *storage.DB[storage.Local]) []role.Held
	// Tasks is Scheduled tasks the Controller runs after the binary's own,
	// given the Controller half before it runs.
	Tasks func(Half) []tasks.Task
	// Started sees each half once it runs.
	Started func(Half)
	// Lockstep wraps the handler the link serves lockstep requests with.
	Lockstep func(http.Handler) http.Handler
	// Transfers sees into what this Node sends in a Transfer.
	Transfers transfers.Hooks
	// BeforeStep sees each Grab step on the Controller before it runs.
	BeforeStep func(context.Context, grabs.Stage)
	// BeforeScanStep sees each phase of a root's Library scan unit before
	// it runs.
	BeforeScanStep func(context.Context, roots.ID, imports.Phase)
	// BeforeImport sees each Import file's probe, place and landing on the
	// Controller before it runs.
	BeforeImport func(context.Context, imports.Step)
	// BeforeMoveStep sees each step of a Move's unit on the Controller
	// before it lands, as moves.Config's BeforeStep does.
	BeforeMoveStep func(context.Context, moves.Step)
	// BeforeRestoreStage sees each step of a restore's finish at start
	// before it runs. An error stops the start there, as a crash would.
	BeforeRestoreStage func(RestoreStep) error
	// BeforeUpdateStep sees each record write and each file primitive of
	// an update or its rollback before it runs. An error stops there, as
	// a crash would.
	BeforeUpdateStep func(updates.UpdateStep) error
	// BeforeWipeStep sees each step of a Wipe and join's finish at start:
	// each file's name before it goes, WipeFinish and WipeJoin. An error
	// stops the start there, as a crash would.
	BeforeWipeStep func(step string) error
	// BeforeHandoverStep sees each S50 (Handover) step before it runs: a
	// resume's file step, a runner's record write or effect. An error
	// stops there, as a crash would.
	BeforeHandoverStep func(handover.Step) error
	// BeforeRequestsPass runs before each Requests pass's read on the
	// Controller. An error fails that pass, as a failed read would.
	BeforeRequestsPass func() error
	// BroughtIn stands in for the Intake's read of which Requests it
	// brought in.
	BroughtIn requests.BroughtInFunc
	// BeforeIntakeBatch sees each batch of an Intake run's kind before its
	// Write. An error stops the run there, as a crash would.
	BeforeIntakeBatch func(ctx context.Context, kind string) error
	// OpenIn stands in for the Media Servers' Open in on the Controller,
	// in the Work a Member reads and the email Ready to watch sends.
	OpenIn func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]mediaservers.OpenIn, error)
	// Today stands in for the Node's clock where it decides which Items
	// are out and which years a search names, for a synctest bubble, whose
	// time starts in 2000.
	Today func() time.Time
}

// Half is a started half as a test reaches it. Library, Controls and
// Cluster are the Controller's, nil on a Worker.
type Half struct {
	Link     *link.Link
	Dispatch *rpc.Dispatch
	Local    *storage.DB[storage.Local]
	Library  *storage.DB[storage.Library]
	Controls *role.Controls
	Cluster  *rpc.Cluster
	// Clients is the Controller's record of every Node's built-in client.
	Clients *downloadclients.Clients
	// Imports is the Controller's Library scan and Pending imports.
	Imports *imports.Imports
	// Transfers is the Controller's Transfers.
	Transfers *transfers.Transfers
	// Moves is the Controller's S48 (Moves).
	Moves *moves.Moves
	// Conversions is the Controller's S44 (Conversion).
	Conversions *conversions.Conversions
	// Requests is the Controller's S40 (Requests and approval).
	Requests *requests.Requests
	// Notifications is the Controller's notifications.
	Notifications *notifications.Service
	// Hub carries the Node's live events.
	Hub *live.Hub
	// Updating is the Node's own update hold.
	Updating *jobs.UpdateHold
	// Handover is the half's S50 (Handover) service.
	Handover *handover.Service
}

func (t Test) held(local *storage.DB[storage.Local]) []role.Held {
	if t.Held == nil {
		return nil
	}
	return t.Held(local)
}

func (t Test) seedLibrary(path string, schemas []storage.Schema[storage.Library]) error {
	if t.SeedLibrary == nil {
		return nil
	}
	return t.SeedLibrary(path, schemas)
}

func (t Test) tasks(h Half) []tasks.Task {
	if t.Tasks == nil {
		return nil
	}
	return t.Tasks(h)
}

func (t Test) lockstep(h http.Handler) http.Handler {
	if t.Lockstep == nil {
		return h
	}
	return t.Lockstep(h)
}

func (t Test) beforeRestoreStage(s RestoreStep) error {
	if t.BeforeRestoreStage == nil {
		return nil
	}
	return t.BeforeRestoreStage(s)
}

func (t Test) beforeUpdateStep(s updates.UpdateStep) error {
	if t.BeforeUpdateStep == nil {
		return nil
	}
	return t.BeforeUpdateStep(s)
}

func (t Test) beforeWipeStep(step string) error {
	if t.BeforeWipeStep == nil {
		return nil
	}
	return t.BeforeWipeStep(step)
}

func (t Test) beforeHandoverStep(s handover.Step) error {
	if t.BeforeHandoverStep == nil {
		return nil
	}
	return t.BeforeHandoverStep(s)
}

func (t Test) started(h Half) {
	if t.Started != nil {
		t.Started(h)
	}
}

// OpenFileLog opens the log in dir as one file that never rotates, mirrored
// to stderr, for an Env inside a testing/synctest bubble.
func OpenFileLog(dir string, stderr io.Writer, s logs.Settings) (*logs.Log, error) {
	return logs.OpenFile(dir, stderr, s)
}
