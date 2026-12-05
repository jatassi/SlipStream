package notifications_test

import (
	"log/slog"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/notificationstest"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

type grabbedFacts struct {
	Release string `json:"release"`
}

func (grabbedFacts) About() entry.About { return entry.About{} }

var (
	grabbedRow = entry.Row[grabbedFacts]{Spec: entry.Spec{Kind: "grabbed", Label: "Grabbed", Group: entry.Grabs}}
	failedRow  = entry.Row[grabbedFacts]{Spec: entry.Spec{Kind: "grab_failed", Label: "Grab failed", Group: entry.Grabs}}
	deletedRow = entry.Row[grabbedFacts]{Spec: entry.Spec{Kind: "works_deleted", Label: "Works deleted", Group: entry.Library}}
)

func TestTheEventsListHealthThenOwnersThenTest(t *testing.T) {
	cat := entry.NewCatalog()
	s := notifications.New(notifications.Config{Catalog: cat})
	h := history.New(history.Config{Catalog: cat, Outbox: s, Log: slog.New(slog.DiscardHandler)})
	h.Recorder("grabs", []entry.Entry{grabbedRow, failedRow})
	h.Recorder("library", []entry.Entry{deletedRow})
	var got []entry.Kind
	for _, spec := range s.Events() {
		got = append(got, spec.Kind)
	}
	if want := []entry.Kind{"new_health_item", "health_item_cleared", "grabbed", "grab_failed", "works_deleted", "test"}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
}

func TestTwoProvidersWithOneIDPanic(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Error("New didn't panic")
		}
	}()
	notifications.New(notifications.Config{Providers: []providers.Provider{{ID: "discord"}, {ID: "slack"}, {ID: "discord"}}})
}

func TestAFoldAgainstAWaitThatEndsBetweenTwoEntries(t *testing.T) {
	run(t, func(t *testing.T, w *world) {
		w.Connect("family")
		window := entry.Address{Wait: 15 * time.Minute, Fold: "request/1/window"}
		w.RecordTo(notificationstest.PingRow, window, ping("one"))
		w.Advance(5 * time.Minute)
		w.RecordTo(notificationstest.PingRow, window, ping("two"))
		w.Advance(10*time.Minute - time.Second)
		wantTitles(t, w, family)
		w.Advance(time.Second)
		wantTitles(t, w, family, pings("two")...)

		w.RecordTo(notificationstest.PingRow, window, ping("three"))
		w.Advance(15*time.Minute - time.Second)
		wantTitles(t, w, family, pings("two")...)
		w.Advance(time.Second)
		wantTitles(t, w, family, pings("two", "three")...)

		w.Stop()
		w.RecordTo(notificationstest.PingRow, window, ping("four"))
		w.Advance(20 * time.Minute)
		w.RecordTo(notificationstest.PingRow, window, ping("five"))
		w.Restart()
		wantTitles(t, w, family, pings("two", "three", "five")...)
	})
}

// hearing is run over a World whose catalog has a kind Members hear.
func hearing(t *testing.T, f func(t *testing.T, w *world)) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, notificationstest.Schemas()...)
		f(t, notificationstest.Over(t, lib, filepath.Join(t.TempDir(), secret.KeyFile), notifications.DefaultTimings(), notificationstest.Hearers))
	})
}

func TestNoPassReadsAnIdleMemberConnection(t *testing.T) {
	hearing(t, func(t *testing.T, w *world) {
		w.IdleMembers(20)
		w.Connect("family")
		sam := w.Member("sam@example.test")
		discord := notificationstest.URL("discord")
		w.ConnectMine(sam, "discord")
		toSam := entry.Address{Readers: []identity.AccountID{sam.Profile().ID}}
		w.Courier.Queue(discord, notificationstest.Reply{Status: http.StatusNotFound})
		w.RecordTo(notificationstest.HeardRow, toSam, ping("one"))
		w.Advance(notifications.GiveUp.Default + time.Hour)

		w.Courier.Queue(family, notificationstest.Reply{Status: http.StatusServiceUnavailable})
		w.Record(notificationstest.PingRow, ping("two"))
		w.RecordTo(notificationstest.HeardRow, toSam, ping("three"))
		w.Advance(time.Hour)
		wantTitles(t, w, family, pings("two", "two")...)
		if sent := len(w.Courier.Received(discord)); sent != 1 {
			t.Fatalf("Sam's paused connection was sent %d messages, want the one that paused it", sent)
		}
		if due := deliveries(t, w, "due"); due != 1 {
			t.Fatalf("%d deliveries are due, want Sam's newest", due)
		}
		if logs := w.Logs(); strings.Contains(logs, "run the notifications pass") {
			t.Fatalf("a pass failed: %s", logs)
		}
	})
}
