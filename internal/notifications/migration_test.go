package notifications_test

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
)

const (
	nodeID    = "X'00000000000000000000000000000001'"
	accountID = "X'00000000000000000000000000000002'"
	connID    = "X'00000000000000000000000000000003'"
	scriptID  = "X'00000000000000000000000000000004'"
	memberID  = "X'00000000000000000000000000000005'"
	emailID   = "X'00000000000000000000000000000006'"
	ownedID   = "X'00000000000000000000000000000007'"
)

// valid is one row each table takes; each case changes one column of it.
var valid = map[string]map[string]string{
	"notifications_connection": {
		"id": scriptID, "name": "'Den script'", "provider": "'script'", "is_on": "1", "on_at": "0", "events": "'[]'",
		"warnings": "0", "posters": "1", "node_id": nodeID, "settings": "'{}'", "revision": "1", "created_at": "0",
	},
	"notifications_line": {
		"connection_id": connID, "state": "'failing'", "state_at": "0", "reason": `'{"code":"network"}'`, "attempts": "1",
		"next_at": "0", "revision": "1", "given_up": "0",
	},
	"notifications_pending":        {"event_id": "1", "kind": "'imported'", "at": "10", "due_at": "10", "items": "'[\"storage.d\"]'", "fold": "'request/a/1'"},
	"notifications_pending_reader": {"event_id": "2", "account_id": accountID},
	"notifications_worse":          {"event_id": "1", "key": "'storage.d'", "worse_id": "2"},
	"notifications_delivery": {
		"event_id": "1", "connection_id": connID, "kind": "'imported'", "at": "10", "state": "'given_up'", "attempts": "0", "items": "'[]'", "accepted": "'[]'",
		"ended_at": "0", "reason": `'{"code":"too_large"}'`, "response": "'too big'",
	},
	"notifications_shown":        {"event_id": "1", "kind": "'imported'", "at": "10", "shown_at": "0", "items": "'[]'"},
	"notifications_seen":         {"account_id": accountID, "seq": "0"},
	"notifications_member_shown": {"account_id": accountID, "event_id": "1", "kind": "'imported'", "at": "10", "shown_at": "0"},
	"notifications_member_seen":  {"account_id": accountID, "seq": "0"},
	"notifications_settings":     {"id": "1", "health_wait_seconds": "0", "give_up_seconds": "1", "warn_seconds": "1", "member_local": "1"},
	"notifications_bell":         {"id": "1", "choices": "'{}'", "warnings": "1"},
}

func TestTheSchemaRefusesEveryRowItsChecksForbid(t *testing.T) {
	ctx := t.Context()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), history.Schema(), notifications.Schema())
	exec(t, lib,
		"INSERT INTO nodes_node (id, public_key, name, paired_at) VALUES ("+nodeID+", randomblob(32), 'Den', 0)",
		"INSERT INTO identity_account (id, email, display_name, admin, pin_hash, created_at) VALUES ("+accountID+", 'sam@example.com', 'Sam', 1, '', 0), ("+memberID+", 'lin@example.com', 'Lin', 0, '', 0)",
		"INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, settings, revision, created_at) VALUES ("+connID+", 'Family', 'discord', 1, 0, '[]', 0, 1, '{}', 1, 0)",
		"INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, settings, revision, created_at, owner_id) VALUES "+
			"("+emailID+", 'Email', 'email', 1, 0, '[]', 0, 0, '{}', 1, 0, "+accountID+"), ("+ownedID+", 'Email', 'discord', 1, 0, '[]', 0, 0, '{}', 1, 0, "+accountID+")",
		"INSERT INTO history_event (kind, at, subject) VALUES ('imported', 10, '{}'), ('imported', 20, '{}')",
		"INSERT INTO notifications_pending (event_id, kind, at, due_at, fold) VALUES (2, 'imported', 20, 20, 'request/a/2')",
	)
	for table, row := range valid {
		if err := tryRow(ctx, lib, table, row); err != nil {
			t.Fatalf("the valid %s row is refused: %v", table, err)
		}
	}

	linsDiscord := map[string]string{"provider": "'discord'", "node_id": "", "posters": "0", "owner_id": memberID}
	for _, c := range []struct {
		name, table string
		set         map[string]string
		refusal     string
	}{
		{"an empty connection name", "notifications_connection", map[string]string{"name": "''"}, "CHECK"},
		{"a 101-character connection name", "notifications_connection", map[string]string{"name": "'" + strings.Repeat("a", 101) + "'"}, "CHECK"},
		{"is_on other than 0 or 1", "notifications_connection", map[string]string{"is_on": "2"}, "CHECK"},
		{"events that aren't an array", "notifications_connection", map[string]string{"events": "'{}'"}, "CHECK"},
		{"warnings other than 0 or 1", "notifications_connection", map[string]string{"warnings": "2"}, "CHECK"},
		{"posters other than 0 or 1", "notifications_connection", map[string]string{"posters": "2"}, "CHECK"},
		{"settings that aren't an object", "notifications_connection", map[string]string{"settings": "'[]'"}, "CHECK"},
		{"a connection revision below 1", "notifications_connection", map[string]string{"revision": "0"}, "CHECK"},
		{"a script with no Node", "notifications_connection", map[string]string{"node_id": "NULL"}, "CHECK"},
		{"a Node on a provider other than script", "notifications_connection", map[string]string{"provider": "'discord'"}, "CHECK"},

		{"a line state outside the four", "notifications_line", map[string]string{"state": "'sent'"}, "CHECK"},
		{"a line reason that isn't an object", "notifications_line", map[string]string{"reason": "'[]'"}, "CHECK"},
		{"negative line attempts", "notifications_line", map[string]string{"attempts": "-1"}, "CHECK"},
		{"a line revision below 1", "notifications_line", map[string]string{"revision": "0"}, "CHECK"},
		{"a negative given-up count", "notifications_line", map[string]string{"given_up": "-1"}, "CHECK"},
		{"an ok line with a reason", "notifications_line", map[string]string{"state": "'ok'", "attempts": "0"}, "CHECK"},
		{"a paused line without a reason", "notifications_line", map[string]string{"state": "'paused'", "attempts": "0", "reason": "NULL"}, "CHECK"},
		{"a waiting line with attempts", "notifications_line", map[string]string{"state": "'waiting'"}, "CHECK"},

		{"a pending row with no kind", "notifications_pending", map[string]string{"kind": "''"}, "CHECK"},
		{"a pending row due before it happened", "notifications_pending", map[string]string{"due_at": "9"}, "CHECK"},
		{"pending items that aren't an array", "notifications_pending", map[string]string{"items": "'{}'"}, "CHECK"},

		{"a Worse from an earlier entry", "notifications_worse", map[string]string{"event_id": "2", "worse_id": "1"}, "CHECK"},

		{"a delivery state stored as sent", "notifications_delivery", map[string]string{"state": "'sent'"}, "CHECK"},
		{"negative delivery attempts", "notifications_delivery", map[string]string{"attempts": "-1"}, "CHECK"},
		{"delivery items that aren't an array", "notifications_delivery", map[string]string{"items": "'{}'"}, "CHECK"},
		{"accepted that isn't an array", "notifications_delivery", map[string]string{"accepted": "'{}'"}, "CHECK"},
		{"a delivery reason that isn't an object", "notifications_delivery", map[string]string{"reason": "'[]'"}, "CHECK"},
		{"a given_up delivery without a reason", "notifications_delivery", map[string]string{"reason": "NULL"}, "CHECK"},
		{"a given_up delivery that never ended", "notifications_delivery", map[string]string{"ended_at": "NULL"}, "CHECK"},
		{"a due delivery that ended", "notifications_delivery", map[string]string{"state": "'due'", "reason": "NULL", "response": "NULL"}, "CHECK"},
		{"a due delivery with a reason", "notifications_delivery", map[string]string{"state": "'due'", "ended_at": "NULL", "response": "NULL"}, "CHECK"},
		{"a due delivery with a response", "notifications_delivery", map[string]string{"state": "'due'", "ended_at": "NULL", "reason": "NULL"}, "CHECK"},

		{"shown items that aren't an array", "notifications_shown", map[string]string{"items": "'{}'"}, "CHECK"},
		{"a negative seen cursor", "notifications_seen", map[string]string{"seq": "-1"}, "CHECK"},

		{"a second settings row", "notifications_settings", map[string]string{"id": "2"}, "CHECK"},
		{"a negative Health wait", "notifications_settings", map[string]string{"health_wait_seconds": "-1"}, "CHECK"},
		{"a zero give-up time", "notifications_settings", map[string]string{"give_up_seconds": "0"}, "CHECK"},
		{"a zero warn time", "notifications_settings", map[string]string{"warn_seconds": "0"}, "CHECK"},

		{"a second bell row", "notifications_bell", map[string]string{"id": "2"}, "CHECK"},
		{"bell choices that aren't an object", "notifications_bell", map[string]string{"choices": "'[]'"}, "CHECK"},
		{"bell warnings other than 0 or 1", "notifications_bell", map[string]string{"warnings": "2"}, "CHECK"},

		{"an owned script", "notifications_connection", map[string]string{"owner_id": memberID}, "CHECK"},
		{"warnings on an owned connection", "notifications_connection", with(linsDiscord, map[string]string{"warnings": "1"}), "CHECK"},
		{"an owned Email with settings", "notifications_connection", with(linsDiscord, map[string]string{"provider": "'email'", "settings": `'{"to":"lin@example.com"}'`}), "CHECK"},
		{"a second built-in Email", "notifications_connection", with(linsDiscord, map[string]string{"provider": "'email'", "owner_id": accountID}), "UNIQUE"},
		{"a Member's two connections with one name", "notifications_connection", with(linsDiscord, map[string]string{"name": "'Email'", "owner_id": accountID}), "UNIQUE"},
		{"two Admin connections with one name", "notifications_connection", map[string]string{"name": "'Family'"}, "UNIQUE"},
		{"two Members' Discord connections named Email", "notifications_connection", with(linsDiscord, map[string]string{"name": "'Email'"}), ""},
		{"an Admin's and a Member's connections with one name", "notifications_connection", with(linsDiscord, map[string]string{"name": "'Family'"}), ""},

		{"an empty fold", "notifications_pending", map[string]string{"fold": "''"}, "CHECK"},
		{"two pending rows with one fold", "notifications_pending", map[string]string{"fold": "'request/a/2'"}, "UNIQUE"},
	} {
		err := tryRow(ctx, lib, c.table, with(valid[c.table], c.set))
		switch {
		case c.refusal == "" && err != nil:
			t.Errorf("%s: refused: %v", c.name, err)
		case c.refusal != "" && (err == nil || !strings.Contains(err.Error(), c.refusal+" constraint failed")):
			t.Errorf("%s: err = %v, want a %s refusal", c.name, err, c.refusal)
		}
	}
}

// with is row changed by set, where an empty value drops the column.
func with(row, set map[string]string) map[string]string {
	out := maps.Clone(row)
	for k, v := range set {
		if v == "" {
			delete(out, k)
		} else {
			out[k] = v
		}
	}
	return out
}

var errRolledBack = errors.New("rolled back")

// tryRow writes row into table in a Write it then rolls back, replacing a
// singleton row's values where the table holds one.
func tryRow(ctx context.Context, lib *storage.DB[storage.Library], table string, row map[string]string) error {
	cols := slices.Sorted(maps.Keys(row))
	vals := make([]string, len(cols))
	for i, c := range cols {
		vals[i] = row[c]
	}
	verb := "INSERT"
	if table == "notifications_settings" || table == "notifications_bell" {
		verb = "REPLACE"
	}
	stmt := verb + " INTO " + table + " (" + strings.Join(cols, ", ") + ") VALUES (" + strings.Join(vals, ", ") + ")"
	err := lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if _, err := tx.ExecContext(ctx, stmt); err != nil {
			return err
		}
		return errRolledBack
	})
	if errors.Is(err, errRolledBack) {
		return nil
	}
	return err
}

func exec(t *testing.T, lib *storage.DB[storage.Library], stmts ...string) {
	t.Helper()
	err := lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		for _, s := range stmts {
			if _, err := tx.ExecContext(ctx, s); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSubtitleReportKindsJoinTheConnectionsThatShouldHearThem(t *testing.T) {
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), storage.LibraryFile)
	open := func(s storage.Schema[storage.Library]) *storage.DB[storage.Library] {
		t.Helper()
		lib, err := storage.OpenLibrary(ctx, path, []storage.Schema[storage.Library]{secret.Schema(), identity.Schema(), nodes.Schema(), history.Schema(), s},
			func(context.Context, *storage.Unmigrated, storage.Plan) error { return nil }, storage.DefaultTimings(), slog.New(slog.DiscardHandler))
		if err != nil {
			t.Fatal(err)
		}
		return lib
	}
	const (
		linID  = "X'00000000000000000000000000000011'"
		noorID = "X'00000000000000000000000000000012'"
	)
	cases := []struct {
		who, name, owner, provider, events, want string
	}{
		{"an Admin connection", "Admin Discord", "NULL", "'discord'", `["imported"]`, `["imported","subtitle_report_needs_you"]`},
		{"an Admin connection holding needs you", "Admin Slack", "NULL", "'slack'", `["subtitle_report_needs_you","imported"]`, `["subtitle_report_needs_you","imported"]`},
		{"a Member connection hearing request_ready", "Lin Discord", linID, "'discord'", `["request_ready"]`, `["request_ready","subtitle_report_resolved"]`},
		{"a Member connection not hearing request_ready", "Lin Slack", linID, "'slack'", `["request_available"]`, `["request_available"]`},
		{"a Member connection holding resolved", "Lin Pushover", linID, "'pushover'", `["subtitle_report_resolved","request_ready"]`, `["subtitle_report_resolved","request_ready"]`},
		{"a built-in Email hearing request_ready", "Email", linID, "'email'", `["request_ready","request_denied"]`, `["request_ready","request_denied","subtitle_report_resolved"]`},
		{"a built-in Email not hearing request_ready", "Email", noorID, "'email'", `[]`, `[]`},
	}
	before := open(notifications.Schema().Through(3))
	stmts := []string{"INSERT INTO identity_account (id, email, display_name, admin, pin_hash, created_at) VALUES (" +
		linID + ", 'lin@example.com', 'Lin', 0, '', 0), (" + noorID + ", 'noor@example.com', 'Noor', 0, '', 0)"}
	for i, c := range cases {
		stmts = append(stmts, fmt.Sprintf("INSERT INTO notifications_connection (id, name, provider, is_on, on_at, events, warnings, posters, settings, revision, created_at, owner_id) "+
			"VALUES (randomblob(16), '%s', %s, %d, %d, '%s', 0, 1, '{}', %d, %d, %s)", c.name, c.provider, i%2, i, c.events, i+1, 100+i, c.owner))
	}
	exec(t, before, stmts...)
	_, was := connections(t, before)
	if err := before.Close(); err != nil {
		t.Fatal(err)
	}

	lib := open(notifications.Schema())
	t.Cleanup(func() { _ = lib.Close() })
	events, now := connections(t, lib)
	for i, c := range cases {
		if events[i] != c.want {
			t.Errorf("%s hears %s, want %s", c.who, events[i], c.want)
		}
		if now[i] != was[i] {
			t.Errorf("%s changed beyond its events: %s, was %s", c.who, now[i], was[i])
		}
	}
}

// connections is each connection's events and its other columns, in the
// order they were created.
func connections(t *testing.T, lib *storage.DB[storage.Library]) (events, rest []string) {
	t.Helper()
	err := lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var others string
		if err := r.QueryRowContext(ctx, `SELECT group_concat('quote(' || name || ')', ' || '' '' || ')
			FROM pragma_table_info('notifications_connection') WHERE name <> 'events'`).Scan(&others); err != nil {
			return fmt.Errorf("list the connection columns: %w", err)
		}
		rows, err := r.QueryContext(ctx, `SELECT events, `+others+` FROM notifications_connection ORDER BY created_at`)
		if err != nil {
			return err
		}
		for rows.Next() {
			var e, o string
			if err := rows.Scan(&e, &o); err != nil {
				return errors.Join(err, rows.Close())
			}
			events, rest = append(events, e), append(rest, o)
		}
		return errors.Join(rows.Err(), rows.Close())
	})
	if err != nil {
		t.Fatal(err)
	}
	return events, rest
}
