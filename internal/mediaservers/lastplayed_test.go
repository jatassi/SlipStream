package mediaservers_test

import (
	"context"
	"errors"
	"log/slog"
	"strconv"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/identity/identitytest"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/mediaservers/mstest"
	msv1 "github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
)

const samPlexID, samJellyfinID = "4815162342", "c0ffee"

// played is a play a capture report starts: by user on server, of the
// file at index file, ago before now.
type played struct {
	server, user string
	file         int
	ago          time.Duration
}

// TestLastPlayedMatchesTheLinkedUser starts each row's plays through
// Apply, as the reaching Node reports them, and asks which of the first
// two files the Account played last. Sam is linked to Plex by his plex.tv
// id and to Den's Jellyfin by his user there; Alex has no link.
func TestLastPlayedMatchesTheLinkedUser(t *testing.T) {
	for _, row := range []struct {
		name  string
		plays []played
		who   string
		want  int
	}{
		{"a Plex play by the plex.tv id", []played{{"plex", samPlexID, 0, time.Hour}}, "sam", 0},
		{"a Jellyfin play by the user on that server", []played{{"den", samJellyfinID, 1, time.Hour}}, "sam", 1},
		{"the same user id on another Jellyfin", []played{{"attic", samJellyfinID, 1, time.Hour}}, "sam", -1},
		{"the newer of two plays, the Jellyfin one", []played{{"plex", samPlexID, 0, 2 * time.Hour}, {"den", samJellyfinID, 1, time.Hour}}, "sam", 1},
		{"the newer of two plays, the Plex one", []played{{"den", samJellyfinID, 1, 2 * time.Hour}, {"plex", samPlexID, 0, time.Hour}}, "sam", 0},
		{"a play with no user id", []played{{"plex", "", 0, time.Hour}}, "sam", -1},
		{"an Account with no link", []played{{"plex", samPlexID, 0, time.Hour}}, "alex", -1},
		{"a file outside the set", []played{{"plex", samPlexID, 2, time.Hour}}, "sam", -1},
	} {
		t.Run(row.name, func(t *testing.T) {
			w := newPlayWorld(t)
			for _, p := range row.plays {
				w.start(t, p)
			}
			got, ok := w.lastPlayed(t, w.accounts[row.who])
			switch {
			case row.want < 0 && ok:
				t.Errorf("LastPlayed = %s, want none", got)
			case row.want >= 0 && (!ok || got != w.files[row.want]):
				t.Errorf("LastPlayed = %s %v, want file %d %s", got, ok, row.want, w.files[row.want])
			}
		})
	}
}

// TestPlayedSeedsAPlayLastPlayedMatches seeds, for each kind, a play with
// the Account's link the way a world test with no Media Server fake does,
// then a second play on the same server: the newer file is the last
// played.
func TestPlayedSeedsAPlayLastPlayedMatches(t *testing.T) {
	for _, kind := range []string{"plex", "jellyfin", "emby"} {
		t.Run(kind, func(t *testing.T) {
			w := newPlayWorld(t)
			sam, now := w.accounts["sam"], time.Now()
			for i, ago := range []time.Duration{2 * time.Hour, time.Hour} {
				err := w.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
					return mstest.Played(ctx, tx, mstest.PlayedRow{Server: "Seeded", Kind: kind, Account: sam, UserID: "90210", File: w.files[i], At: now.Add(-ago)})
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			got, ok := w.lastPlayed(t, sam)
			if !ok || got != w.files[1] {
				t.Errorf("LastPlayed = %s %v, want %s", got, ok, w.files[1])
			}
		})
	}
}

// playWorld is a Node reaching Plex and two Jellyfin servers, each
// indexing the same three files.
type playWorld struct {
	lib      library
	ms       *mediaservers.MediaServers
	node     role.NodeID
	servers  map[string]link.ServerID
	files    []files.ID
	accounts map[string]identity.AccountID
}

func newPlayWorld(t *testing.T) playWorld {
	t.Helper()
	f := fixture{lib: open(t), node: storage.NewUUID(), root: storage.NewUUID(), server: storage.NewUUID()}
	seedServer(t, f)
	w := playWorld{
		lib: f.lib, node: role.NodeID{UUID: f.node},
		servers: map[string]link.ServerID{"den": {UUID: f.server}, "attic": {UUID: storage.NewUUID()}, "plex": {UUID: storage.NewUUID()}},
		files:   []files.ID{{UUID: storage.NewUUID()}, {UUID: storage.NewUUID()}, {UUID: storage.NewUUID()}},
		accounts: map[string]identity.AccountID{
			"sam": identitytest.Member(t, f.lib, "sam@example.test"), "alex": identitytest.Member(t, f.lib, "alex@example.test"),
		},
	}
	must(t, f.lib, `INSERT INTO mediaservers_server (id, kind, name, address, identity, version, monitor_delay_ms,
		reaching_node_id, device_id, secrets_sealed, created_at, updated_at)
		VALUES (?, 'jellyfin', 'Attic Jellyfin', 'http://attic:8096', 'a7c1', '12.2.0', 60000, ?, 'd2', x'00', 1, 1)`, w.servers["attic"], f.node)
	must(t, f.lib, `INSERT INTO mediaservers_server (id, kind, name, address, identity, version, reaching_node_id, secrets_sealed,
		created_at, updated_at) VALUES (?, 'plex', 'Living room', 'http://living-room:32400', 'p1', '1.43.5', ?, x'00', 1, 1)`,
		w.servers["plex"], f.node)
	for _, s := range w.servers {
		for i, file := range w.files {
			must(t, f.lib, `INSERT INTO mediaservers_item (server_id, path_key, server_path, library_key, file_id, item_key, top_key, seen_at)
				VALUES (?, ?, ?, 'a', ?, 'i', 'i', 1)`, s, pathOf(i), pathOf(i), file)
		}
	}
	must(t, f.lib, `INSERT INTO mediaservers_member_plex (account_id, client_identifier, plex_id, plex_uuid, username, email, signed_in_at)
		VALUES (?, 'sam-device', ?, 'sam-uuid', 'sam', 'sam@example.test', 1)`, w.accounts["sam"], samPlexID)
	must(t, f.lib, `INSERT INTO mediaservers_member_access (id, server_id, way, account_id, member_name, state, changed_at, offered_at,
		server_user_id, username) VALUES (?, ?, 'users', ?, 'Sam', 'active', 1, 1, ?, 'sam')`,
		storage.NewUUID(), w.servers["den"], w.accounts["sam"], samJellyfinID)
	w.ms = mediaservers.New(mediaservers.Config{
		Library: f.lib, Log: slog.New(slog.DiscardHandler), Timings: link.DefaultTimings(), Played: noSnapshot,
	})
	return w
}

func (w playWorld) lastPlayed(t *testing.T, who identity.AccountID) (files.ID, bool) {
	t.Helper()
	var got files.ID
	var ok bool
	err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		got, ok, err = w.ms.LastPlayed(ctx, r, who, w.files[:2])
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got, ok
}

func pathOf(i int) string { return "/media/movies/" + strconv.Itoa(i) + ".mkv" }

func noSnapshot(context.Context, storage.Reader[storage.Library], files.ID) (mediaservers.PlayedFile, error) {
	return mediaservers.PlayedFile{}, errors.New("no snapshot in this test")
}

// start applies the PlayStarted the reaching Node sends for p.
func (w playWorld) start(t *testing.T, p played) {
	t.Helper()
	at := time.Now().Add(-p.ago)
	r := &msv1.Report{ServerId: w.servers[p.server].Bytes(), Report: &msv1.Report_PlayStarted{PlayStarted: &msv1.PlayStarted{Session: &msv1.Session{
		PlayId: storage.NewUUID().Bytes(), SessionKey: "s", ServerPath: pathOf(p.file), UserId: p.user,
		Streams:       &msv1.Streams{Video: string(link.StreamDirect), Audio: string(link.StreamDirect), Subtitles: string(link.SubtitlesNone)},
		StartedUnixMs: at.UnixMilli(), SeenUnixMs: at.UnixMilli(),
	}}}}
	err := w.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		return w.ms.Apply(ctx, tx, w.node, r)
	})
	if err != nil {
		t.Fatal(err)
	}
}
