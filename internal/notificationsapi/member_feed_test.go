package notificationsapi_test

import (
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/notificationstest"
	"github.com/jatassi/slipstream/internal/notificationsapi"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

// serveHearing is serve over a World whose catalog has a kind Members
// hear.
func serveHearing(t *testing.T) served {
	t.Helper()
	lib := storagetest.Library(t, notificationstest.Schemas()...)
	w := notificationstest.Over(t, lib, filepath.Join(t.TempDir(), secret.KeyFile), notifications.DefaultTimings(), notificationstest.Hearers)
	return served{ownertest.ServeOver(t, w.Lib, w.Identity, func(r *api.Router) { notificationsapi.Routes(r, notes{w}) }), w}
}

type myFeed struct {
	Rows []struct {
		Seq    int64     `json:"seq"`
		At     time.Time `json:"at"`
		Event  string    `json:"event"`
		Title  string    `json:"title"`
		Unread bool      `json:"unread"`
	} `json:"rows"`
	Unread int `json:"unread"`
}

func (s served) myFeed(t *testing.T, session string) myFeed {
	t.Helper()
	code, got := s.CallAs(t, http.MethodGet, "/api/v1/account/notifications?limit=100", "", session)
	if code != http.StatusOK {
		t.Fatalf("listMyNotifications = %d %s", code, got)
	}
	var f myFeed
	if err := json.Unmarshal([]byte(got), &f); err != nil {
		t.Fatal(err)
	}
	return f
}

func TestAMemberReadsOnlyTheirRows(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := serveHearing(t)
		sam := identitytest.Member(t, s.w.Lib, "sam@example.test")
		lin := s.w.Member("lin@example.test")
		noor := identitytest.Member(t, s.w.Lib, "noor@example.test")
		s.w.ConnectMine(lin, "Lin's", func(d *notifications.MyDraft) { d.On = false })
		s.w.RecordTo(notificationstest.HeardRow, entry.Address{Readers: []identity.AccountID{sam, lin.Profile().ID}}, notificationstest.Ping{Name: "one"})
		s.w.Record(notificationstest.PingRow, notificationstest.Ping{Name: "two"})
		for _, c := range []struct {
			name   string
			member identity.AccountID
			want   []string
		}{
			{"Sam", sam, []string{"You heard one"}},
			{"Lin, every connection off", lin.Profile().ID, []string{"You heard one"}},
			{"Noor", noor, nil},
		} {
			f := s.myFeed(t, identitytest.Session(t, s.w.Lib, c.member))
			var got []string
			for _, r := range f.Rows {
				got = append(got, r.Title)
			}
			if !slices.Equal(got, c.want) || f.Unread != len(c.want) {
				t.Errorf("%s's list is %q with %d unread, want %q all unread", c.name, got, f.Unread, c.want)
			}
		}
	})
}

func TestANoticeThatWaitedReadsAsNewestWhenItArrives(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := serveHearing(t)
		sam := identitytest.Member(t, s.w.Lib, "sam@example.test")
		toSam := entry.Address{Readers: []identity.AccountID{sam}}
		waited := toSam
		waited.Wait = 10 * time.Minute
		s.w.RecordTo(notificationstest.HeardRow, waited, notificationstest.Ping{Name: "waited"})
		s.w.Advance(time.Minute)
		s.w.RecordTo(notificationstest.HeardRow, toSam, notificationstest.Ping{Name: "at once"})
		s.w.Advance(10 * time.Minute)
		f := s.myFeed(t, identitytest.Session(t, s.w.Lib, sam))
		if len(f.Rows) != 2 || f.Rows[0].Title != "You heard waited" || !f.Rows[0].At.After(f.Rows[1].At) {
			t.Fatalf("Sam's list is %+v, want the notice that waited first and timed after the other", f.Rows)
		}
	})
}

// wantMark is f read at mark: the rows above it unread and counted.
func wantMark(t *testing.T, f myFeed, mark int64) {
	t.Helper()
	unread := 0
	for _, r := range f.Rows {
		if r.Unread != (r.Seq > mark) {
			t.Fatalf("row %d unread = %t at mark %d", r.Seq, r.Unread, mark)
		}
		if r.Unread {
			unread++
		}
	}
	if f.Unread != unread {
		t.Fatalf("unread = %d, want %d above mark %d", f.Unread, unread, mark)
	}
}

func TestTheReadMark(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s := serveHearing(t)
		sam := identitytest.Member(t, s.w.Lib, "sam@example.test")
		lin := identitytest.Member(t, s.w.Lib, "lin@example.test")
		for i := range 8 {
			readers := []identity.AccountID{sam}
			if i%3 == 0 {
				readers = []identity.AccountID{lin}
			}
			s.w.RecordTo(notificationstest.HeardRow, entry.Address{Readers: readers}, notificationstest.Ping{Name: strconv.Itoa(i)})
		}
		tabs := []string{identitytest.Session(t, s.w.Lib, sam), identitytest.Session(t, s.w.Lib, sam)}
		var seqs []int64
		for _, r := range s.myFeed(t, tabs[0]).Rows {
			seqs = append(seqs, r.Seq)
		}
		told := len(s.w.MyChanged())
		rng := rand.New(rand.NewPCG(1, 2)) //nolint:gosec // seeded on purpose so the property replays
		var mark int64
		for step := range 40 {
			tab := rng.IntN(len(tabs))
			through := rng.Int64N(seqs[0] + 3)
			code, got := s.CallAs(t, http.MethodPost, "/api/v1/account/notifications/seen", fmt.Sprintf(`{"through":%d}`, through), tabs[tab])
			if code != http.StatusNoContent {
				t.Fatalf("markMyNotificationsSeen = %d %s", code, got)
			}
			synctest.Wait()
			mark = max(mark, min(through, seqs[0]))
			wantMark(t, s.myFeed(t, tabs[1-tab]), mark)
			changes := s.w.MyChanged()
			if len(changes) != told+1 || changes[told] != (notificationstest.MyChange{Account: sam.UUID, MyChanged: notifications.MyChanged{Feed: true}}) {
				t.Fatalf("step %d: after a mark notifications.my-changed was %+v, want one feed change to Sam", step, changes[told:])
			}
			told++
		}
	})
}
