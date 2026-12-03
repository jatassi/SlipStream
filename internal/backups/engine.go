package backups

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

// SnapshotFile is where a Backup's snapshot of library.db is written, in
// the data dir, and deleted once the archive is checked.
const SnapshotFile = "library.snapshot.db"

const partSuffix = ".part"

// recheckLimit bounds library.db when recover checks a Backup again. The
// check writes nothing, so free space doesn't bound it.
const recheckLimit = 1 << 40

// EngineConfig is what every Backup needs, known before library.db opens.
type EngineConfig struct {
	// Dir is the data dir, which holds library.key, backup.key and the
	// snapshot.
	Dir string
	// Folder is the Backups folder, resolved.
	Folder  string
	Index   *Index
	Schemas []storage.Schema[storage.Library]
	// ControllerKey is this Node's public key, which the manifest records.
	ControllerKey []byte
	Version       string
	Timings       Timings
	// Free is how many bytes the volume holding path has free.
	Free  func(ctx context.Context, path string) (int64, error)
	Clock func() time.Time
	// Rand draws Backup ids, passphrases and fence secrets. Nil is
	// crypto/rand.
	Rand io.Reader
	Log  *slog.Logger
}

// Engine takes one Backup at a time, since scrypt alone needs about
// 256 MiB. The hook and the service share one Engine through the Node.
type Engine struct {
	cfg EngineConfig
	// mu holds one Backup, Recover or Delete at a time.
	mu sync.Mutex
	// vmu guards vault alone, so a fence check or Resume never waits for
	// a Backup, which itself waits on the library writer.
	vmu   sync.Mutex
	vault *Vault
}

func NewEngine(cfg EngineConfig) *Engine {
	if cfg.Rand == nil {
		cfg.Rand = rand.Reader
	}
	return &Engine{cfg: cfg}
}

func (e *Engine) Index() *Index { return e.cfg.Index }

// Vault opens backup.key with keys once. Every later call answers the
// same Vault, so the file has one writer.
func (e *Engine) Vault(keys *secret.Keys) (*Vault, error) {
	e.vmu.Lock()
	defer e.vmu.Unlock()
	if e.vault == nil {
		v, err := OpenVault(filepath.Join(e.cfg.Dir, VaultFile), keys, e.cfg.Timings.WindowsRetry)
		if err != nil {
			return nil, err
		}
		e.vault = v
	}
	return e.vault, nil
}

// opened is the Vault Vault opened, nil before it.
func (e *Engine) opened() *Vault {
	e.vmu.Lock()
	defer e.vmu.Unlock()
	return e.vault
}

// source is the library.db a Backup snapshots: *storage.DB[Library] once
// it is open, *storage.Unmigrated in the hook.
type source interface {
	Estimate(ctx context.Context) (int64, error)
	Snapshot(ctx context.Context, dst string) error
}

// request is one Backup to take.
type request struct {
	Trigger          archive.Trigger
	By               string
	WhileReconciling bool
	// Retention prunes once the Backup passes; nil prunes nothing, as in
	// the hook, which can't read stored settings yet.
	Retention *Retention
	// ship, when set, is called once the Backup is listed Verified and
	// before its snapshot goes.
	ship func(context.Context, Shipment)
}

// SpaceError is a volume with less free space than the Backup needs.
type SpaceError struct {
	Folder string `json:"folder"`
	Need   int64  `json:"need"`
	Free   int64  `json:"free"`
}

func (e *SpaceError) Error() string {
	return fmt.Sprintf("%s has %s free, and the Backup needs about %s", e.Folder, Size(e.Free), Size(e.Need))
}

// take is every Backup:
//
//  1. refuse when the data dir's or the Backups folder's volume has less
//     free than the snapshot's estimate;
//  2. list the Backup as Taking, before any file exists;
//  3. snapshot library.db into the data dir and inspect the snapshot;
//  4. write <name>.part with O_EXCL, sync and close it;
//  5. read the .part back, whose sums must equal Write's;
//  6. rename it and sync the folder;
//  7. mark it Verified, then prune;
//  8. delete the snapshot.
//
// A failure after step 2 marks the entry Failed and deletes what it wrote.
//
// Each Backup that fails, unless its context ended, is the index's
// Failure, which the next Backup that passes clears.
func (e *Engine) take(ctx context.Context, src source, req request) (Entry, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	entry, err := e.taking(ctx, src, req)
	if err != nil && ctx.Err() != nil {
		return entry, err
	}
	now := e.cfg.Clock().UTC()
	if rerr := e.cfg.Index.Update(func(l *Ledger) error {
		switch {
		case err == nil:
			l.Failure = nil
		case l.Failure == nil:
			l.Failure = &Failure{Since: now, At: now}
		default:
			l.Failure.At = now
		}
		if l.Failure != nil {
			space, _ := errors.AsType[*SpaceError](err)
			l.Failure.Space = space
		}
		return nil
	}); rerr != nil {
		return entry, errors.Join(err, rerr)
	}
	return entry, err
}

func (e *Engine) taking(ctx context.Context, src source, req request) (Entry, error) {
	if e.opened() == nil {
		panic("backups: a Backup taken before the Vault opened")
	}
	if err := e.recover(); err != nil {
		return Entry{}, err
	}
	need, err := src.Estimate(ctx)
	if err != nil {
		return Entry{}, err
	}
	if err := os.MkdirAll(e.cfg.Folder, 0o700); err != nil {
		return Entry{}, fmt.Errorf("make the Backups folder: %w", err)
	}
	for _, dir := range []string{e.cfg.Dir, e.cfg.Folder} {
		free, err := e.cfg.Free(ctx, dir)
		if err != nil {
			return Entry{}, fmt.Errorf("read the free space of %s: %w", dir, err)
		}
		if free < need {
			return Entry{}, &SpaceError{Folder: dir, Need: need, Free: free}
		}
	}
	gen, pass, err := e.opened().Current(e.cfg.Rand)
	if err != nil {
		return Entry{}, err
	}
	m := archive.Manifest{Version: e.cfg.Version, TakenAt: e.cfg.Clock().UTC().Truncate(time.Second), Trigger: req.Trigger, ControllerKey: e.cfg.ControllerKey, Generation: uint32(gen)}
	if _, err := io.ReadFull(e.cfg.Rand, m.BackupID[:]); err != nil {
		return Entry{}, fmt.Errorf("draw a Backup id: %w", err)
	}
	entry := Entry{ID: m.BackupID, Name: archive.NameOf(m), TakenAt: m.TakenAt, Trigger: m.Trigger, Version: m.Version, Generation: gen, WhileReconciling: req.WhileReconciling, State: Taking, By: req.By}
	if err := e.cfg.Index.Update(func(l *Ledger) error { l.set(entry); return nil }); err != nil {
		return Entry{}, err
	}
	sh, err := e.write(ctx, src, m, entry, pass)
	if err != nil {
		e.fail(entry, err)
		return Entry{}, err
	}
	done := sh.Entry
	if err := e.cfg.Index.Update(func(l *Ledger) error { l.passed(done, req); return nil }); err != nil {
		return Entry{}, err
	}
	if req.ship != nil {
		if sh.Sources.Index, err = e.cfg.Index.Bytes(); err != nil {
			return Entry{}, err
		}
		req.ship(ctx, sh)
	}
	if err := e.remove(sh.Sources.LibraryDB); err != nil {
		return Entry{}, err
	}
	if err := e.deleteMarked(); err != nil {
		return Entry{}, err
	}
	return done, e.dropUnused()
}

// passed lists done as it passed its check and marks what it lets go
// Deleting: what retention prunes and, once done is of the passphrase
// DeleteBefore names or a later one, every Backup of an earlier one.
func (l *Ledger) passed(done Entry, req request) {
	l.set(done)
	if req.Retention != nil {
		for _, id := range Prune(*l, *req.Retention) {
			pruned, _ := l.Entry(id)
			pruned.State = Deleting
			l.set(pruned)
		}
	}
	if l.DeleteBefore != 0 && done.Generation >= l.DeleteBefore {
		l.deleteBefore(l.DeleteBefore)
		l.DeleteBefore = 0
	}
}

// deleteBefore marks every Backup of a passphrase generation before gen
// Deleting.
func (l *Ledger) deleteBefore(gen Generation) {
	for _, older := range l.Backups {
		if older.Generation < gen && older.State != Taking {
			older.State = Deleting
			l.set(older)
		}
	}
}

// dropUnused drops each passphrase generation no listed Backup uses.
func (e *Engine) dropUnused() error {
	l := e.cfg.Index.Read()
	return e.opened().Drop(func(g Generation) bool {
		return slices.ContainsFunc(l.Backups, func(entry Entry) bool { return entry.Generation == g })
	})
}

// write is steps 3 to 6 of take. It leaves the snapshot.
func (e *Engine) write(ctx context.Context, src source, m archive.Manifest, entry Entry, pass archive.Passphrase) (Shipment, error) {
	snap := filepath.Join(e.cfg.Dir, SnapshotFile)
	if err := e.remove(snap); err != nil {
		return Shipment{}, err
	}
	if err := src.Snapshot(ctx, snap); err != nil {
		return Shipment{}, err
	}
	inspected, err := storage.Inspect(ctx, snap, e.cfg.Schemas)
	if err != nil {
		return Shipment{}, fmt.Errorf("check the snapshot: %w", err)
	}
	m.Schemas = inspected.Versions
	sources, err := e.sources(snap)
	if err != nil {
		return Shipment{}, err
	}
	if err := ctx.Err(); err != nil {
		return Shipment{}, fmt.Errorf("write the Backup: %w", err)
	}
	part := e.path(entry.Name) + partSuffix
	sums, err := writePart(part, m, sources, pass, e.cfg.Timings.params())
	if err != nil {
		return Shipment{}, err
	}
	info, err := os.Stat(snap)
	if err != nil {
		return Shipment{}, fmt.Errorf("check the snapshot: %w", err)
	}
	if err := ctx.Err(); err != nil {
		return Shipment{}, fmt.Errorf("check the Backup: %w", err)
	}
	opened, err := checkFile(part, pass, e.cfg.Timings.limits(info.Size()))
	if err != nil {
		return Shipment{}, err
	}
	if opened.Sums() != sums {
		return Shipment{}, errors.New("the Backup read back differs from what was written")
	}
	if err := atomicfile.Rename(part, e.path(entry.Name), e.cfg.Timings.WindowsRetry); err != nil {
		return Shipment{}, fmt.Errorf("name the Backup: %w", err)
	}
	if err := atomicfile.SyncDir(e.cfg.Folder); err != nil {
		return Shipment{}, fmt.Errorf("sync the Backups folder: %w", err)
	}
	entry.Schemas, entry.Size, entry.Sum = m.Schemas, sums.Size, sums.Ciphertext
	entry.State, entry.VerifiedAt, entry.Local = Verified, e.cfg.Clock().UTC(), true
	return Shipment{Manifest: m, Sources: sources, Entry: entry}, nil
}

func (e *Engine) sources(snap string) (archive.Sources, error) {
	libraryKey, err := os.ReadFile(filepath.Join(e.cfg.Dir, secret.KeyFile))
	if err != nil {
		return archive.Sources{}, fmt.Errorf("read %s: %w", secret.KeyFile, err)
	}
	backupKey, err := e.opened().Bytes()
	if err != nil {
		return archive.Sources{}, err
	}
	index, err := e.cfg.Index.Bytes()
	if err != nil {
		return archive.Sources{}, err
	}
	return archive.Sources{LibraryDB: snap, LibraryKey: libraryKey, BackupKey: backupKey, Index: index}, nil
}

func writePart(part string, m archive.Manifest, s archive.Sources, pass archive.Passphrase, p archive.Params) (_ archive.Sums, err error) {
	f, err := os.OpenFile(part, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600) //nolint:gosec // part is a Backup name in the Backups folder
	if err != nil {
		return archive.Sums{}, fmt.Errorf("create the Backup: %w", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("write the Backup: %w", cerr))
		}
	}()
	sums, err := archive.Write(f, m, s, pass, p)
	if err != nil {
		return archive.Sums{}, err
	}
	if err := f.Sync(); err != nil {
		return archive.Sums{}, fmt.Errorf("write the Backup: %w", err)
	}
	return sums, nil
}

func checkFile(path string, pass archive.Passphrase, l archive.Limits) (archive.Opened, error) {
	f, err := os.Open(path) //nolint:gosec // path is a Backup name in the Backups folder
	if err != nil {
		return archive.Opened{}, fmt.Errorf("read the Backup back: %w", err)
	}
	defer func() { _ = f.Close() }()
	opened, err := archive.Check(f, pass, l)
	if err != nil {
		return archive.Opened{}, fmt.Errorf("read the Backup back: %w", err)
	}
	return opened, nil
}

// fail marks entry Failed with cause and deletes the files it left. The
// Backup failed already, so a failure here goes to the log alone.
func (e *Engine) fail(entry Entry, cause error) {
	entry.State, entry.Cause = Failed, cause.Error()
	err := errors.Join(
		e.remove(e.path(entry.Name)+partSuffix),
		e.remove(filepath.Join(e.cfg.Dir, SnapshotFile)),
		e.cfg.Index.Update(func(l *Ledger) error { l.set(entry); return nil }),
	)
	if err != nil {
		e.cfg.Log.Error("record a failed Backup", "backup", entry.Name, "err", err)
	}
}

// Recover finishes what a stopped start or run left, at each start and
// each run:
//
//   - Failed, from an earlier run, or Deleting: delete its file, drop it;
//   - Taking with its file: check it again, then Verified or Failed;
//   - Taking with only its .part, or neither: delete the .part, drop it;
//   - a .part no entry names, and the snapshot: delete.
//
// A file in the folder that no entry names is never listed.
func (e *Engine) Recover() error {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.recover()
}

func (e *Engine) recover() error {
	if err := e.cfg.Index.Update(func(l *Ledger) error {
		for _, entry := range l.Backups {
			if entry.State == Failed {
				entry.State = Deleting
				l.set(entry)
			}
		}
		return nil
	}); err != nil {
		return err
	}
	if err := e.deleteMarked(); err != nil {
		return err
	}
	for _, entry := range e.cfg.Index.Read().Backups {
		if entry.State != Taking {
			continue
		}
		if err := e.recheck(entry); err != nil {
			return err
		}
	}
	return e.leftovers()
}

func (e *Engine) recheck(entry Entry) error {
	final := e.path(entry.Name)
	_, statErr := os.Stat(final)
	switch {
	case errors.Is(statErr, fs.ErrNotExist):
		if err := e.remove(final + partSuffix); err != nil {
			return err
		}
		return e.cfg.Index.Update(func(l *Ledger) error { l.drop(entry.ID); return nil })
	case statErr != nil:
		return fmt.Errorf("check a Backup: %w", statErr)
	}
	pass, ok := e.opened().Passphrase(entry.Generation)
	checked := entry
	switch opened, err := checkFile(final, pass, e.cfg.Timings.limits(recheckLimit)); {
	case !ok:
		checked.State, checked.Cause = Failed, "backup.key has no passphrase of its generation"
	case err != nil:
		checked.State, checked.Cause = Failed, err.Error()
	default:
		m := opened.Manifest()
		checked.Schemas, checked.Size, checked.Sum = m.Schemas, opened.Sums().Size, opened.Sums().Ciphertext
		checked.State, checked.VerifiedAt, checked.Local = Verified, e.cfg.Clock().UTC(), true
	}
	return e.cfg.Index.Update(func(l *Ledger) error { l.set(checked); return nil })
}

// deleteMarked deletes the file of each Deleting entry and drops it. One
// with copies stays, no longer Local, until its destinations delete them.
func (e *Engine) deleteMarked() error {
	for _, entry := range e.cfg.Index.Read().Backups {
		if entry.State != Deleting || !entry.Local && len(entry.Copies) > 0 {
			continue
		}
		if err := e.remove(e.path(entry.Name)); err != nil {
			return err
		}
		if err := e.cfg.Index.Update(func(l *Ledger) error {
			now, ok := l.Entry(entry.ID)
			switch {
			case !ok:
			case len(now.Copies) == 0:
				l.drop(entry.ID)
			default:
				now.Local = false
				l.set(now)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) leftovers() error {
	if err := e.remove(filepath.Join(e.cfg.Dir, SnapshotFile)); err != nil {
		return err
	}
	names, err := os.ReadDir(e.cfg.Folder)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("list the Backups folder: %w", err)
	}
	for _, d := range names {
		name, ok := strings.CutSuffix(d.Name(), partSuffix)
		if !ok {
			continue
		}
		if _, err := archive.ParseName(name); err != nil {
			continue
		}
		if err := e.remove(filepath.Join(e.cfg.Folder, d.Name())); err != nil {
			return err
		}
	}
	return nil
}

func (e *Engine) path(n archive.Name) string { return filepath.Join(e.cfg.Folder, n.String()) }

func (e *Engine) remove(path string) error {
	if err := atomicfile.Remove(path, e.cfg.Timings.WindowsRetry); err != nil {
		return fmt.Errorf("delete %s: %w", filepath.Base(path), err)
	}
	return nil
}

var sizeUnits = [...]string{"bytes", "KB", "MB", "GB", "TB"}

// Size writes bytes as the web's bytes() does: 1024 to a unit, one
// decimal under 10.
func Size(n int64) string {
	if n == 1 {
		return "1 byte"
	}
	v, unit := float64(n), 0
	for v >= 1024 && unit < len(sizeUnits)-1 {
		v /= 1024
		unit++
	}
	digits := 0
	if unit > 0 && v < 10 {
		digits = 1
	}
	return strconv.FormatFloat(v, 'f', digits, 64) + " " + sizeUnits[unit]
}

// TakeOffline takes a Backup of db outside the Backup task, for a host
// command that holds the data dir lock while no Node runs. It prunes
// nothing.
func (e *Engine) TakeOffline(ctx context.Context, db *storage.DB[storage.Library], keys *secret.Keys, trigger archive.Trigger) (Entry, error) {
	if _, err := e.Vault(keys); err != nil {
		return Entry{}, err
	}
	return e.take(ctx, db, request{Trigger: trigger})
}

// Shipment is the before-handover Backup's snapshot and sources, valid
// until ship returns.
type Shipment struct {
	Manifest archive.Manifest
	// Sources.Index lists Entry Verified.
	Sources archive.Sources
	Entry   Entry
}

// TakeError is a before-handover Backup that failed, which the index
// records as its Failure.
type TakeError struct{ Err error }

func (e *TakeError) Error() string { return e.Err.Error() }

func (e *TakeError) Unwrap() error { return e.Err }

// TakeHandover takes the before-handover Backup as take does, then, still
// holding e.mu, calls ship with the same snapshot and the index that
// lists the Backup Verified, then deletes the snapshot. A Backup that
// fails is a *TakeError. A ship error leaves the Backup Verified and is
// returned as it is.
func (e *Engine) TakeHandover(ctx context.Context, db *storage.DB[storage.Library], keys *secret.Keys, ship func(context.Context, Shipment) error) (Entry, error) {
	if _, err := e.Vault(keys); err != nil {
		return Entry{}, &TakeError{Err: err}
	}
	var shipped error
	entry, err := e.take(ctx, db, request{Trigger: archive.BeforeHandover, ship: func(ctx context.Context, sh Shipment) { shipped = ship(ctx, sh) }})
	if err != nil {
		return entry, &TakeError{Err: err}
	}
	return entry, shipped
}

// Restored is what the restore's Write leaves in the index: this version
// as the last started, and the passphrase confirmed when the Admin typed
// it into the restore.
func Restored(x *Index, version string, typed bool, now time.Time) error {
	return x.Update(func(l *Ledger) error {
		l.StartedVersion = version
		if typed {
			l.PassphraseConfirmedAt = now.UTC()
		}
		return nil
	})
}
