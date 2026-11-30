package updatesapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

func getUpdates(n Owner) func(context.Context, identity.Admin, *struct{}) (*viewOutput, error) {
	return func(ctx context.Context, _ identity.Admin, _ *struct{}) (*viewOutput, error) {
		u, ok := n.Updates()
		if !ok {
			panic("updatesapi: an operation ran on a Node that is no Controller")
		}
		v, err := u.View(ctx)
		if err != nil {
			return nil, err
		}
		return &viewOutput{Body: viewOf(v)}, nil
	}
}

func viewOf(v updates.View) view {
	out := view{
		Lead:     leadOf(v.Lead),
		Actions:  make([]string, len(v.Actions)),
		WhatsNew: make([]release, len(v.WhatsNew)),
		Nodes:    make([]node, len(v.Nodes)),
		Rollback: rollbackOf(v),
		Details:  details{CheckResult: "ok"},
	}
	if !v.Self.Development() {
		out.Current = new(v.Self.Version.String())
	}
	for i, a := range v.Actions {
		out.Actions[i] = actionWords[a]
	}
	if c := v.Candidate; c != nil {
		out.Candidate = api.Some(found{Version: c.Version.String(), Beta: c.Channel == manifest.Beta, Published: c.Published, Skipped: c.Skipped})
	}
	if v.KeyID != "" {
		out.Details.KeyID = &v.KeyID
	}
	for i, w := range v.WhatsNew {
		out.WhatsNew[i] = release{Version: w.Version.String(), Published: w.Published, Notes: notesOf(w.Notes)}
	}
	for i, f := range v.Nodes {
		out.Nodes[i] = nodeOf(f, v.Rows[i])
	}
	if r := v.Run; r != nil {
		steps := make([]runStep, len(r.Steps))
		for i, s := range r.Steps {
			steps[i] = runStep{Step: stepWords[s.Step], At: s.At}
		}
		out.Run = api.Some(run{From: r.From.String(), To: r.To.String(), Cause: string(r.Cause), Steps: steps})
	}
	if !v.Check.LastOK.IsZero() {
		out.Details.LastCheck = &v.Check.LastOK
	}
	switch {
	case v.Check.Limited:
		out.Details.CheckResult = "limited"
	case v.Check.Failing:
		out.Details.CheckResult = "failing"
	}
	return out
}

var actionWords = [...]string{updates.CheckNow: "check", updates.UpdateNow: "install", updates.CancelUpdate: "cancel", updates.RollBackNow: "rollBack"}

var stepWords = [...]string{
	updates.StepPreflight: "preflight", updates.StepDownload: "download", updates.StepFinishingJobs: "finishingJobs",
	updates.StepRestart: "restart", updates.StepStartupCheck: "startupCheck", updates.StepPassed: "passed",
}

func nodeOf(f updates.NodeFacts, r updates.Row) node {
	out := node{ID: f.ID.String(), Name: f.Name, Row: rowOf(r)}
	if b := f.Build; b != nil {
		if v, ok := semver.Release(b.Version); ok {
			out.Version = new(v.String())
		}
		out.OS, out.Arch, out.Install = b.Platform.OS, b.Platform.Arch, b.Platform.Kind.String()
	}
	return out
}

func rollbackOf(v updates.View) api.OneOf[rollback] {
	if v.Back != nil {
		return api.NewOneOf[rollback](offered{State: "offered", Version: v.Back.String()})
	}
	return api.NewOneOf[rollback](unavailable{State: "unavailable", Reason: api.NewEnum[rollbackReason](rollbackReasons[v.Unavailable])})
}

func notesOf(blocks []updates.Block) []noteBlock {
	out := make([]noteBlock, len(blocks))
	for i, b := range blocks {
		spans := make([]noteSpan, len(b.Spans))
		for j, s := range b.Spans {
			spans[j] = noteSpan{Kind: api.NewEnum[spanKind](spanKinds[s.Kind]), Text: s.Text, Href: s.Href}
		}
		out[i] = noteBlock{Kind: api.NewEnum[blockKind](blockKinds[b.Kind]), Level: b.Level, Spans: spans}
	}
	return out
}

func leadOf(s updates.LeadState) api.OneOf[lead] {
	var out any
	switch s := s.(type) {
	case updates.Development:
		out = developmentLead{State: "development"}
	case updates.Updating:
		out = updatingLead{State: "updating", Node: s.Node, To: s.To.String(), Others: s.Others}
	case updates.RollingBack:
		out = rollingBackLead{State: "rollingBack", To: s.To.String()}
	case updates.RolledBackAuto:
		out = rolledBackAutoLead{State: "rolledBackAuto", Failed: s.Failed.String(), Back: s.Back.String()}
	case updates.NeedsAdmin:
		out = needsAdminLead{State: "needsAdmin", Node: s.Node, Version: s.Version.String(), Pull: s.Pull}
	case updates.DockerController:
		out = dockerControllerLead{State: "dockerController", Version: s.Version.String(), Pull: s.Pull}
	case updates.SpaceShort:
		out = spaceShortLead{State: "spaceShort", Version: s.Version.String(), Bytes: s.Bytes, Next: s.Next}
	case updates.HeldByReconciling:
		out = heldByReconcilingLead{State: "heldByReconciling", Version: s.Version.String()}
	case updates.HeldByConversion:
		out = heldByConversionLead{State: "heldByConversion", Version: s.Version.String(), Node: string(s.Node), Next: s.Next}
	case updates.HeldByWait:
		out = heldByWaitLead{State: "heldByWait", Version: s.Version.String(), InstallsAt: s.InstallsAt, WaitSeconds: int64(s.Wait.Seconds())}
	case updates.DueTonight:
		out = dueTonightLead{State: "dueTonight", Version: s.Version.String(), At: s.At}
	case updates.Skipped:
		out = skippedLead{State: "skipped", Version: s.Version.String()}
	case updates.OnlyTellMe:
		out = onlyTellMeLead{State: "onlyTellMe", Version: s.Version.String()}
	case updates.UpdatedToday:
		l := updatedTodayLead{State: "updatedToday", To: s.To.String(), At: s.At}
		if s.Back != nil {
			l.Back = new(s.Back.String())
		}
		out = l
	case updates.CheckFailing:
		out = checkFailingLead{State: "checkFailing", Since: s.Since, Version: s.Version.String(), Nodes: s.Nodes}
	case updates.AllUpToDate:
		out = upToDateLead{State: "upToDate", Version: s.Version.String(), Nodes: s.Nodes}
	}
	return api.NewOneOf[lead](out)
}
