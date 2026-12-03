package tasks_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/tasks"
)

func failing(id tasks.TaskID, name, category string, broken *atomic.Bool) tasks.Task {
	t := tidy(nil)
	t.ID, t.Name, t.Health = id, name, category
	t.Run = func(context.Context, tasks.Unit, *tasks.Progress) error {
		if broken.Load() {
			return errors.New("database is locked")
		}
		return nil
	}
	return t
}

func answer(t *testing.T, s *tasks.Scheduler, category health.ID) []string {
	t.Helper()
	a, err := s.HealthSource(category).Answer(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, it := range a.Items {
		var facts []string
		for _, f := range it.Detail {
			facts = append(facts, f.Label)
		}
		out = append(out, fmt.Sprintf("%s|%s|%s|%s|%s %s|%s", it.Key, it.Level, it.Subject, it.Text, it.Action.Kind(), it.Action.Task(), strings.Join(facts, ",")))
	}
	for _, u := range a.Unsure {
		out = append(out, fmt.Sprintf("unsure %s|%s|%s", u.Key, u.Subject, u.Text))
	}
	return out
}

func TestHealthSourceRaisesAFailedTaskInItsCategory(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, tasks.Schema())
		var broken atomic.Bool
		broken.Store(true)
		s := open(t, lib, failing("tidy", "Tidy", "", &broken), failing("backup", "Backup", "backups", &broken))
		clock(t, s)
		for _, id := range []tasks.TaskID{"tidy", "backup"} {
			if _, err := s.RunNow(t.Context(), id, admin); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		failedAt := "00:00"
		want := []string{"tidy|warn|Tidy|Tidy failed at " + failedAt + ": database is locked. Run it again once the cause is fixed.|run tidy|Failed at,Cause"}
		if got := answer(t, s, health.ScheduledTasksID); !equal(got, want) {
			t.Fatalf("scheduled tasks = %q, want %q", got, want)
		}
		want = []string{"backup|warn|Backup|Backup failed at " + failedAt + ": database is locked. Run it again once the cause is fixed.|run backup|Failed at,Cause"}
		if got := answer(t, s, "backups"); !equal(got, want) {
			t.Fatalf("backups = %q, want %q", got, want)
		}

		broken.Store(false)
		if _, err := s.RunNow(t.Context(), "tidy", admin); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		if got := answer(t, s, health.ScheduledTasksID); len(got) != 0 {
			t.Fatalf("scheduled tasks after a success = %q, want none", got)
		}
	})
}

func TestHealthSourceIsUnsureOfATaskWaitingForItsNode(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, tasks.Schema())
		var broken atomic.Bool
		broken.Store(true)
		far := failing("tidy", "Tidy", "", &broken)
		far.Units = func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "s", Label: "S", Place: tasks.TiedTo(seedbox)}}, nil
		}
		r := &links{link: nodes.Up}
		s := openOn(t, lib, r, newHub(t), far)
		clock(t, s)
		if _, err := s.RunNow(t.Context(), "tidy", admin); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		r.set(nodes.Down)
		want := []string{"unsure tidy|Tidy|Tidy is waiting for seedbox. It runs again once seedbox is back online."}
		if got := answer(t, s, health.ScheduledTasksID); !equal(got, want) {
			t.Fatalf("scheduled tasks = %q, want %q", got, want)
		}
	})
}

type unheard struct{}

func (unheard) Publish(context.Context, health.Changed) {}

// TestHealthRaisesAPartialUnitTheInstantItIsOverdue stops the clock after
// a partial run, so nothing is published while seedbox's unit goes
// without success for tasks.partialWarnIntervals intervals.
func TestHealthRaisesAPartialUnitTheInstantItIsOverdue(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		lib := storagetest.Library(t, tasks.Schema(), health.Schema())
		far := tidy(nil)
		far.Units = func(context.Context, storage.Reader[storage.Library]) ([]tasks.Unit, error) {
			return []tasks.Unit{{Key: "a", Label: "A", Place: tasks.OnController()}, {Key: "s", Label: "S", Place: tasks.TiedTo(seedbox)}}, nil
		}
		far.Run = func(context.Context, tasks.Unit, *tasks.Progress) error { return nil }
		r := &links{link: nodes.Up}
		hub := newHub(t)
		s := openOn(t, lib, r, hub, far)
		stop := clock(t, s)
		runNow := func() {
			t.Helper()
			if _, err := s.RunNow(t.Context(), "tidy", admin); err != nil {
				t.Fatal(err)
			}
			synctest.Wait()
		}
		runNow()
		overdue := time.Now().Add(3 * 8 * time.Hour)
		r.set(nodes.Down)
		time.Sleep(time.Hour)
		runNow()
		stop()

		h, err := health.Open(t.Context(), health.Config{
			Library: lib, Hub: hub, Changed: unheard{},
			Categories: []health.Category{
				{About: health.About{ID: health.LibraryID, Label: "Library", Phrase: "the library"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.NodesID, Label: "Nodes", Phrase: "Nodes"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.DownloadClientsID, Label: "Download Clients", Phrase: "download clients"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.MediaServersID, Label: "Media Servers", Phrase: "Media Servers"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.RemoteAccessID, Label: "Remote access", Phrase: "remote access"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.SeedingID, Label: "Seeding", Phrase: "torrents that still need seeding"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.IndexersID, Label: "Indexers", Phrase: "Indexers"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.SubtitlesID, Label: "Subtitles", Phrase: "subtitles"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: tasks.HealthAbout, Source: s.HealthSource(health.ScheduledTasksID)},
				{About: health.About{ID: health.BackupsID, Label: "Backups", Phrase: "Backups"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.UpdatesID, Label: "Updates", Phrase: "updates"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
				{About: health.About{ID: health.NotificationsID, Label: "Notifications", Phrase: "notification connections"}, Source: health.Source{Answer: func(context.Context) (health.Answer, error) { return health.Answer{}, nil }}},
			},
			Zone: func() *time.Location { return time.UTC }, Timings: health.DefaultTimings(), Log: slog.New(slog.DiscardHandler),
		})
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		go func() { _ = h.Run(ctx) }()
		shown := func() []health.Shown {
			t.Helper()
			r, err := h.Report(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			for _, c := range r.Categories {
				if c.ID == health.ScheduledTasksID {
					return c.Items
				}
			}
			t.Fatal("Health has no Scheduled tasks category")
			return nil
		}
		time.Sleep(time.Until(overdue) - time.Second)
		synctest.Wait()
		if got := shown(); len(got) != 0 {
			t.Fatalf("a second before S is overdue Health shows %+v, want nothing", got)
		}
		time.Sleep(time.Second)
		synctest.Wait()
		got := shown()
		if len(got) != 1 || !got[0].Since.Equal(overdue) || got[0].Text != "Tidy hasn't succeeded for S since Jan 1 00:00. Run it now to retry S." {
			t.Fatalf("once S is overdue Health shows %+v, want its warning since %v", got, overdue)
		}
	})
}
