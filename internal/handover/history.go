package handover

import (
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

// Changed is nas the Controller: By made To the Controller in place of
// From.
type Changed struct {
	By   string `json:"by"`
	From string `json:"from"`
	To   string `json:"to"`
}

// Failed is a change that ended with From still the Controller. By is the
// Admin who canceled or abandoned it, else "".
type Failed struct {
	From    string           `json:"from"`
	To      string           `json:"to"`
	By      string           `json:"by,omitempty"`
	Reason  lifecycle.Reason `json:"reason"`
	Refusal string           `json:"refusal,omitempty"`
}

func (Changed) About() entry.About { return entry.About{} }
func (Failed) About() entry.About  { return entry.About{} }

// ChangedRow is recorded by nas's first control start, and FailedRow by
// home's first Controller start after the change ended.
var (
	ChangedRow = entry.Row[Changed]{
		Spec:   entry.Spec{Kind: "controller_changed", Label: "Controller changed", Group: entry.Backups, OnByDefault: true, BellByDefault: true},
		Render: renderChanged,
	}
	FailedRow = entry.Row[Failed]{
		Spec:   entry.Spec{Kind: "controller_change_failed", Label: "Controller change didn't finish", Group: entry.Backups, OnByDefault: true, BellByDefault: true},
		Render: renderFailed,
	}
)

// Entries is the kinds handover records.
func Entries() []entry.Entry { return []entry.Entry{ChangedRow, FailedRow} }

// FailedOf is the facts of op's ended change on home, named from.
func FailedOf(op *lifecycle.Handover, from string) Failed {
	return Failed{From: from, To: op.Peer.Name, By: op.Send.EndedBy, Reason: op.Send.Reason, Refusal: op.Send.Refusal}
}

func renderChanged(f Changed, _ entry.Context) entry.Message {
	return entry.Message{
		Title: "Controller changed",
		Lines: []string{f.By + " made " + f.To + " the Controller. " + f.From + " is now a Worker and keeps its Roles."},
		Link:  entry.Link{Path: "/settings/backups"},
		Tone:  entry.Good,
	}
}

func renderFailed(f Failed, _ entry.Context) entry.Message {
	tone := entry.Fail
	if f.Reason == lifecycle.ReasonCanceled || f.Reason == lifecycle.ReasonAbandoned {
		tone = entry.Info
	}
	return entry.Message{
		Title: "Controller change didn't finish",
		Lines: []string{f.To + " didn't become the Controller because " + causes[f.Reason](f) + ". " + f.From + " is still the Controller."},
		Tone:  tone,
	}
}

var causes = map[lifecycle.Reason]func(f Failed) string{
	lifecycle.ReasonCanceled:          func(f Failed) string { return f.By + " canceled the change" },
	lifecycle.ReasonStalled:           func(f Failed) string { return "copying the library to " + f.To + " stopped" },
	lifecycle.ReasonBackupFailed:      func(Failed) string { return "the Backup before the change failed" },
	lifecycle.ReasonReceiverRefused:   func(f Failed) string { return refusalCauses[f.Refusal](f.To) },
	lifecycle.ReasonReceiverRestarted: func(f Failed) string { return f.To + " restarted while it received the library" },
	lifecycle.ReasonStagingFailed:     func(f Failed) string { return "the library " + f.To + " received didn't pass its checks" },
	lifecycle.ReasonCrashed:           func(f Failed) string { return f.From + " restarted before " + f.To + " had the library" },
	lifecycle.ReasonAbandoned:         func(f Failed) string { return f.By + " made " + f.From + " the Controller again" },
}

var refusalCauses = map[string]func(to string) string{
	"space":   func(to string) string { return to + " ran out of space" },
	"busy":    func(to string) string { return to + " was restoring a Backup or updating" },
	"version": func(to string) string { return to + " runs another version of SlipStream" },
}
