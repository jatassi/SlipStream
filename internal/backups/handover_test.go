package backups_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

func TestTakeHandoverShipsVerifiedIndex(t *testing.T) {
	for _, shipErr := range []error{nil, errors.New("nas stopped answering")} {
		takeAndShip(t, shipErr)
	}

	w := newWorld(t)
	w.free.Store(0)
	eng := w.engine("2.1.0")
	shipped := false
	_, err := eng.TakeHandover(t.Context(), w.lib, w.keys, func(context.Context, backups.Shipment) error { shipped = true; return nil })
	if !errors.As(err, new(*backups.TakeError)) || shipped || eng.Index().Read().Failure == nil {
		t.Fatalf("a Backup with no room = %v, shipped %v, want a TakeError, nothing shipped and the failure recorded", err, shipped)
	}
}

// takeAndShip takes the before-handover Backup with a ship func that
// answers shipErr.
func takeAndShip(t *testing.T, shipErr error) {
	t.Helper()
	w := newWorld(t)
	eng := w.engine("2.1.0")
	snap := filepath.Join(w.dir, backups.SnapshotFile)
	var shipped backups.Shipment
	var listed struct{ Backups []backups.Entry }
	var snapDuring error
	stored, err := eng.TakeHandover(t.Context(), w.lib, w.keys, func(_ context.Context, sh backups.Shipment) error {
		shipped = sh
		_, snapDuring = os.Stat(sh.Sources.LibraryDB)
		if err := json.Unmarshal(sh.Sources.Index, &listed); err != nil {
			t.Fatal(err)
		}
		return shipErr
	})
	if !errors.Is(err, shipErr) || errors.As(err, new(*backups.TakeError)) {
		t.Fatalf("TakeHandover with ship answering %v = %v, want the ship's error and no TakeError", shipErr, err)
	}
	if shipped.Sources.LibraryDB != snap || snapDuring != nil {
		t.Fatalf("ship saw the library at %s (%v), want the snapshot %s, present", shipped.Sources.LibraryDB, snapDuring, snap)
	}
	if len(listed.Backups) != 1 || listed.Backups[0].ID != stored.ID || listed.Backups[0].State != backups.Verified ||
		listed.Backups[0].Size != stored.Size || listed.Backups[0].Sum != stored.Sum || stored.Size == 0 {
		t.Fatalf("the shipped index lists %+v, want the stored Backup %s Verified with its size and sum", listed.Backups, stored.Name)
	}
	if shipped.Entry.ID != stored.ID || shipped.Manifest.Trigger != archive.BeforeHandover {
		t.Fatalf("the Shipment is of %s (%s), want the stored Backup taken before the handover", shipped.Entry.Name, shipped.Manifest.Trigger)
	}
	l := eng.Index().Read()
	if got, _ := l.Entry(stored.ID); got.State != backups.Verified || !got.Local || l.Failure != nil {
		t.Fatalf("after ship answered %v the index holds %+v with failure %+v, want the Backup Verified and no failure", shipErr, got, l.Failure)
	}
	if _, err := os.Stat(filepath.Join(w.folder, stored.Name.String())); err != nil {
		t.Fatalf("the stored Backup's file: %v", err)
	}
	if _, err := os.Stat(snap); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the snapshot after ship answered %v: %v, want it gone", shipErr, err)
	}
}

func TestStageStreamRefuses(t *testing.T) {
	w := newWorld(t)
	timings := backups.DefaultTimings()
	params := archive.Params{ScryptLog: 10, ZstdWindow: timings.ZstdWindow}
	pass, other := archive.NewPassphrase(bytes.NewReader(bytes.Repeat([]byte{1}, 64))), archive.NewPassphrase(bytes.NewReader(bytes.Repeat([]byte{2}, 64)))
	foreignKey, err := os.ReadFile(filepath.Join(newWorld(t).dir, secret.KeyFile))
	if err != nil {
		t.Fatal(err)
	}
	var whole, foreign bytes.Buffer
	if _, err := w.engine("2.1.0").TakeHandover(t.Context(), w.lib, w.keys, func(_ context.Context, sh backups.Shipment) error {
		if _, err := archive.Write(&whole, sh.Manifest, sh.Sources, pass, params); err != nil {
			return err
		}
		s := sh.Sources
		s.LibraryKey = foreignKey
		_, err := archive.Write(&foreign, sh.Manifest, s, pass, params)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		name    string
		stream  []byte
		pass    archive.Passphrase
		schemas []storage.Schema[storage.Library]
		ok      bool
	}{
		{"a whole stream", whole.Bytes(), pass, schemas, true},
		{"the wrong passphrase", whole.Bytes(), other, schemas, false},
		{"a truncated stream", whole.Bytes()[:whole.Len()/2], pass, schemas, false},
		{"a library.key that doesn't open library.db", foreign.Bytes(), pass, schemas, false},
		{"a schema too new", whole.Bytes(), pass, schemas[:len(schemas)-1], false},
	} {
		dir := t.TempDir()
		_, err := backups.StageStream(t.Context(), bytes.NewReader(c.stream), c.pass, backups.StageConfig{
			Dir: dir, Schemas: c.schemas, Limits: archive.Limits{Library: 1 << 30, ZstdWindow: timings.ZstdWindow, ZstdMemory: timings.ZstdMemory},
		})
		staged, globErr := filepath.Glob(filepath.Join(dir, "*"+lifecycle.Restored))
		if globErr != nil {
			t.Fatal(globErr)
		}
		if c.ok && (err != nil || len(staged) != 4) || !c.ok && (err == nil || len(staged) != 0) {
			t.Errorf("%s: StageStream = %v and left %v, want ok %v with every .restore file only then", c.name, err, staged, c.ok)
		}
	}
}

func TestTheSummaryFindsTheControllerByKeyWithItsAddressAndCopies(t *testing.T) {
	w := newWorld(t)
	vpsKey := make([]byte, 32)
	vpsKey[0] = 2
	w.controllerKey = vpsKey
	eng := w.engine("2.1.0")
	if err := w.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, "UPDATE identity_settings SET address = 'https://slipstream.example.com' WHERE id = 1")
		return err
	}); err != nil {
		t.Fatal(err)
	}
	if err := eng.Index().Update(func(l *backups.Ledger) error {
		l.Destinations = append(l.Destinations, backups.Destination{ID: backups.DestinationOf("on-home"), Node: w.home, Folder: "/srv/backups", AddedAt: time.Now()})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	taken, err := eng.TakeOffline(t.Context(), w.lib, w.keys, archive.Manual)
	if err != nil {
		t.Fatal(err)
	}
	vault, err := eng.Vault(w.keys)
	if err != nil {
		t.Fatal(err)
	}
	pass, _ := vault.Passphrase(taken.Generation)
	s := &backups.Stager{Engine: eng, Keys: w.keys}
	st, err := s.Stage(t.Context(), filepath.Join(w.folder, taken.Name.String()), pass, false, lifecycle.ByRestore)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Discard() })
	if st.Summary.Controller != "vps" || len(st.Summary.Nodes) != 2 || st.Summary.Nodes[0].Name != "vps" {
		t.Fatalf("the Summary is %+v, want the Controller vps by its key, listed first, though home has the lower id", st.Summary)
	}
	if st.Summary.Address != "slipstream.example.com" || !slices.Equal(st.Summary.CopiesOn, []string{"home"}) {
		t.Errorf("the Summary reads address %q and copies on %v, want slipstream.example.com and home", st.Summary.Address, st.Summary.CopiesOn)
	}
}

func TestHandoverIndex(t *testing.T) {
	home, nas, other := role.NodeID{UUID: storage.NewUUID()}, role.NodeID{UUID: storage.NewUUID()}, role.NodeID{UUID: storage.NewUUID()}
	at := time.Date(2026, 12, 1, 4, 0, 0, 0, time.UTC)
	dest := backups.DestinationOf("handover-1")
	h := backups.HandoverHome{Node: home, Folder: "/srv/backups", Dest: dest, At: at}
	homeDest := backups.Destination{ID: dest, Node: home, Folder: "/srv/backups", AddedAt: at}
	onHome := backups.Copy{Destination: dest, State: backups.Copied, CopiedAt: at}
	const nasFolder = `D:\SlipStream\backups`
	onNas := backups.Destination{ID: backups.DestinationID{1}, Node: nas, Folder: "D:/SlipStream/backups/", AddedAt: at}
	nasElsewhere := backups.Destination{ID: backups.DestinationID{2}, Node: nas, Folder: "/elsewhere", AddedAt: at}
	onOther := backups.Destination{ID: backups.DestinationID{3}, Node: other, Folder: "D:/SlipStream/backups", AddedAt: at}
	copied := func(d backups.Destination) backups.Copy {
		return backups.Copy{Destination: d.ID, State: backups.Copied, CopiedAt: at.Add(-time.Hour)}
	}
	entry := func(n byte, state backups.EntryState, local bool, copies ...backups.Copy) backups.Entry {
		return backups.Entry{ID: archive.ID{n}, State: state, Local: local, Copies: copies}
	}
	for _, c := range []struct {
		name     string
		in, want backups.Ledger
	}{
		{
			name: "no destinations",
			in:   backups.Ledger{Backups: []backups.Entry{entry(1, backups.Verified, true), entry(2, backups.Failed, false)}},
			want: backups.Ledger{Destinations: []backups.Destination{homeDest}, Backups: []backups.Entry{entry(1, backups.Verified, false, onHome), entry(2, backups.Failed, false)}},
		},
		{
			name: `one on nas's folder written with \`,
			in: backups.Ledger{Destinations: []backups.Destination{onNas, nasElsewhere}, Backups: []backups.Entry{
				entry(1, backups.Verified, true, copied(onNas)),
				entry(2, backups.Verified, false, backups.Copy{Destination: onNas.ID, State: backups.Copying}, copied(nasElsewhere)),
			}},
			want: backups.Ledger{Destinations: []backups.Destination{nasElsewhere, homeDest}, Backups: []backups.Entry{
				entry(1, backups.Verified, true, onHome),
				entry(2, backups.Verified, false, copied(nasElsewhere)),
			}},
		},
		{
			name: "one on another Node",
			in:   backups.Ledger{Destinations: []backups.Destination{onOther}, Backups: []backups.Entry{entry(1, backups.Verified, true, copied(onOther))}},
			want: backups.Ledger{Destinations: []backups.Destination{onOther, homeDest}, Backups: []backups.Entry{entry(1, backups.Verified, false, copied(onOther), onHome)}},
		},
		{
			name: "a Backup with a pull",
			in: backups.Ledger{Destinations: []backups.Destination{onNas, onOther}, Backups: []backups.Entry{
				func() backups.Entry {
					e := entry(1, backups.Verified, false, copied(onNas))
					e.Pull = &backups.Pull{From: onNas.ID, State: backups.Copying}
					return e
				}(),
				func() backups.Entry {
					e := entry(2, backups.Verified, false, copied(onOther))
					e.Pull = &backups.Pull{From: onOther.ID, State: backups.Copying}
					return e
				}(),
			}},
			want: backups.Ledger{Destinations: []backups.Destination{onOther, homeDest}, Backups: []backups.Entry{
				entry(1, backups.Verified, true),
				func() backups.Entry {
					e := entry(2, backups.Verified, false, copied(onOther))
					e.Pull = &backups.Pull{From: onOther.ID, State: backups.Copying}
					return e
				}(),
			}},
		},
		{
			name: "a Deleting entry",
			in:   backups.Ledger{Backups: []backups.Entry{entry(1, backups.Deleting, true)}},
			want: backups.Ledger{Destinations: []backups.Destination{homeDest}, Backups: []backups.Entry{entry(1, backups.Deleting, false, onHome)}},
		},
	} {
		once := backups.HandoverIndex(c.in, h, nas, nasFolder)
		if got, want := asJSON(t, once), asJSON(t, c.want); got != want {
			t.Errorf("%s: HandoverIndex =\n%s\nwant\n%s", c.name, got, want)
		}
		if again := asJSON(t, backups.HandoverIndex(once, h, nas, nasFolder)); again != asJSON(t, once) {
			t.Errorf("%s: a second HandoverIndex changed the index:\n%s", c.name, again)
		}
	}
}

func asJSON(t *testing.T, l backups.Ledger) string {
	t.Helper()
	b, err := json.MarshalIndent(l, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
