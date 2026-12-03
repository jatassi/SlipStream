package backups

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
)

// StageConfig is where and how a shipped library is staged.
type StageConfig struct {
	// Dir is the data dir.
	Dir     string
	Retry   time.Duration
	Schemas []storage.Schema[storage.Library]
	Limits  archive.Limits
}

// StageStream reads the archive r into the .restore files in the data
// dir, then checks them as a restore's staging does: library.db.restore
// holds no schema newer than Schemas, and library.key.restore opens it.
// The caller compares the answer's sums with the sender's. Any error
// discards every .restore file.
func StageStream(ctx context.Context, r io.Reader, pass archive.Passphrase, c StageConfig) (archive.Opened, error) {
	opened, _, err := stage(ctx, r, pass, c)
	if err != nil {
		return archive.Opened{}, errors.Join(err, stagedFiles{dir: c.Dir, retry: c.Retry}.Discard())
	}
	return opened, nil
}

// stage is StageStream's reading and checks, without the discard. On a
// failed check the answer still carries what Read opened.
func stage(ctx context.Context, r io.Reader, pass archive.Passphrase, c StageConfig) (archive.Opened, *secret.Keys, error) {
	opened, err := archive.Read(r, pass, c.Limits, stagedFiles{dir: c.Dir, retry: c.Retry})
	if err != nil {
		return archive.Opened{}, nil, err
	}
	inspected, err := storage.Inspect(ctx, restored(c.Dir, storage.LibraryFile), c.Schemas)
	if err != nil {
		return opened, nil, err
	}
	keys, err := secret.Verify(restored(c.Dir, secret.KeyFile), inspected.Check, inspected.Check != nil)
	if err != nil {
		return opened, nil, fmt.Errorf("%w: %w", errForeignKey, err)
	}
	return opened, keys, nil
}

// HandoverHome is the Controller a library was shipped from: its Node,
// its Backups folder, the destination that folder becomes and when.
type HandoverHome struct {
	Node   role.NodeID
	Folder string
	Dest   DestinationID
	At     time.Time
}

// DestinationOf is the destination id a handover gives the old
// Controller's Backups folder, so a repeat draws the same one.
func DestinationOf(handoverID string) DestinationID {
	sum := sha256.Sum256([]byte(handoverID))
	return DestinationID(sum[:16])
}

// HandoverIndex is the index nas starts with as the Controller, from the
// one home shipped. home's Backups folder becomes the destination
// home.Dest, holding a copy of every Backup home kept locally. Each
// destination in nas's own Backups folder goes, since nas keeps those
// Backups locally now. Nothing waits to be copied: the ordinary queue
// does that. An index that lists home.Dest already is answered as it is.
func HandoverIndex(l Ledger, home HandoverHome, nas role.NodeID, nasFolder string) Ledger {
	l = l.clone()
	if _, ok := l.Destination(home.Dest); ok {
		return l
	}
	var mine []DestinationID
	for _, d := range l.Destinations {
		if d.Node == nas && sameFolder(d.Folder, nasFolder) {
			mine = append(mine, d.ID)
		}
	}
	for i := range l.Backups {
		e := &l.Backups[i]
		if e.Local {
			e.Local = false
			e.setCopy(Copy{Destination: home.Dest, State: Copied, CopiedAt: home.At})
		}
		for _, d := range mine {
			if c, ok := e.Copy(d); ok && c.State == Copied {
				e.Local = true
			}
			e.dropCopy(d)
			if e.Pull != nil && e.Pull.From == d {
				e.Pull = nil
			}
		}
	}
	l.Destinations = slices.DeleteFunc(l.Destinations, func(d Destination) bool { return slices.Contains(mine, d.ID) })
	l.Destinations = append(l.Destinations, Destination{ID: home.Dest, Node: home.Node, Folder: home.Folder, AddedAt: home.At})
	return l
}

// sameFolder is whether a and b name one folder, written with either
// separator and with or without a trailing one.
func sameFolder(a, b string) bool {
	norm := func(s string) string { return strings.TrimRight(strings.ReplaceAll(s, `\`, "/"), "/") }
	return norm(a) == norm(b)
}

// ReadStagedIndex reads the staged backups.json.restore in dir.
func ReadStagedIndex(dir string) (Ledger, error) {
	b, err := os.ReadFile(restored(dir, IndexFile))
	if err != nil {
		return Ledger{}, fmt.Errorf("read the staged %s: %w", IndexFile, err)
	}
	l, err := decodeIndex(b)
	if err != nil {
		return Ledger{}, fmt.Errorf("read the staged %s: %w", IndexFile, err)
	}
	return l, nil
}

// WriteStagedIndex replaces the staged backups.json.restore in dir with l.
func WriteStagedIndex(dir string, l Ledger, retry time.Duration) error {
	b, err := encodeIndex(l)
	if err != nil {
		return err
	}
	if err := atomicfile.Replace(restored(dir, IndexFile), b, retry); err != nil {
		return fmt.Errorf("write the staged %s: %w", IndexFile, err)
	}
	return nil
}
