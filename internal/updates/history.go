package updates

import (
	"fmt"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/lifecycle"
)

// AvailableFacts is a version the check found, told once.
type AvailableFacts struct {
	Version   string    `json:"version"`
	Beta      bool      `json:"beta"`
	Published time.Time `json:"published"`
}

// InstalledFacts is the Controller on a new version. Run is empty for a
// version that started without a run, such as a Docker pull.
type InstalledFacts struct {
	From string    `json:"from"`
	To   string    `json:"to"`
	At   time.Time `json:"at"`
	Run  string    `json:"run"`
}

// FailedFacts is the Controller's own automatic rollback. Within and
// Attempts are the trial's limits when it ran, Folder and Short a full
// Backups folder.
type FailedFacts struct {
	From     string                   `json:"from"`
	To       string                   `json:"to"`
	Reason   lifecycle.RollbackReason `json:"reason"`
	TimedOut bool                     `json:"timedOut"`
	Within   time.Duration            `json:"within"`
	Attempts int                      `json:"attempts"`
	Folder   string                   `json:"folder,omitempty"`
	Short    int64                    `json:"short,omitempty"`
	At       time.Time                `json:"at"`
}

func (AvailableFacts) About() entry.About { return entry.About{} }
func (InstalledFacts) About() entry.About { return entry.About{} }
func (FailedFacts) About() entry.About    { return entry.About{} }

var updatesLink = entry.Link{Path: "/settings/updates"}

var (
	AvailableRow = entry.Row[AvailableFacts]{
		Spec:   entry.Spec{Kind: "update_available", Label: "Update available", Group: entry.Updates, BellByDefault: true},
		Render: renderAvailable,
	}
	InstalledRow = entry.Row[InstalledFacts]{
		Spec:   entry.Spec{Kind: "update_installed", Label: "Update installed", Group: entry.Updates, OnByDefault: true, BellByDefault: true},
		Render: renderInstalled,
	}
	FailedRow = entry.Row[FailedFacts]{
		Spec:   entry.Spec{Kind: "update_failed", Label: "Update failed", Group: entry.Updates, OnByDefault: true, BellByDefault: true},
		Render: renderFailed,
	}
)

// Entries is the kinds updates records.
func Entries() []entry.Entry { return []entry.Entry{AvailableRow, InstalledRow, FailedRow} }

func renderAvailable(f AvailableFacts, _ entry.Context) entry.Message {
	m := entry.Message{Title: f.Version + " is available", Link: updatesLink, Tone: entry.Info}
	if f.Beta {
		m.Lines = []string{"It's a beta version."}
	}
	return m
}

func renderInstalled(f InstalledFacts, c entry.Context) entry.Message {
	lines := []string{fmt.Sprintf("Updated from %s to %s at %s.", f.From, f.To, c.Clock(f.At))}
	if f.Run != "" {
		lines = append(lines, "If something's wrong, roll back in Settings > Updates, or run slipstream update rollback on the Controller.")
	}
	return entry.Message{Title: "Updated to " + f.To, Lines: lines, Link: updatesLink, Tone: entry.Good}
}

func renderFailed(f FailedFacts, _ entry.Context) entry.Message {
	return entry.Message{Title: "Couldn't update to " + f.To, Lines: []string{failedWords(f)}, Link: updatesLink, Tone: entry.Fail}
}

func failedWords(f FailedFacts) string {
	switch {
	case f.Reason == lifecycle.TrialFailed && f.TimedOut:
		return fmt.Sprintf("%s didn't finish starting within %s. SlipStream went back to %s.", f.To, durationWords(f.Within), f.From)
	case f.Reason == lifecycle.TrialFailed:
		return fmt.Sprintf("%s stopped %s while starting. SlipStream went back to %s.", f.To, timesWords(f.Attempts), f.From)
	case f.Reason == lifecycle.BackupFailed && f.Folder != "":
		return fmt.Sprintf("SlipStream couldn't take the Backup before updating to %s because the Backups folder is full. It went back to %s. Free %s in %s, and SlipStream tries again in the next Maintenance window.", f.To, f.From, backups.Size(f.Short), f.Folder)
	case f.Reason == lifecycle.BackupFailed:
		return fmt.Sprintf("SlipStream couldn't take the Backup before updating to %s, so it went back to %s. It tries again in the next Maintenance window.", f.To, f.From)
	default:
		return fmt.Sprintf("%s stopped before its start-up check began. SlipStream went back to %s and tries again in the next Maintenance window.", f.To, f.From)
	}
}

func durationWords(d time.Duration) string {
	unit, n := "minute", int(d/time.Minute)
	if d%time.Minute != 0 {
		unit, n = "second", int(d/time.Second)
	}
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

func timesWords(n int) string {
	switch n {
	case 1:
		return "once"
	case 2:
		return "twice"
	default:
		return fmt.Sprintf("%d times", n)
	}
}
