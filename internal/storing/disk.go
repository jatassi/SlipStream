package storing

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/storage"
)

// Disk is every filesystem call the Storage holder makes. Each OS has its
// own; the simulation tier wraps it to play a full disk, a missing
// mount, a hung share or a read-only folder on cue. Every method may block;
// the Store bounds those that answer questions (stat, listing, volume) with
// Timings.Stat.
type Disk interface {
	// Stat follows links and junctions.
	Stat(ctx context.Context, path string) (Info, error)
	// Resolve is the absolute path with every link and junction on it
	// followed. A path that isn't there wraps fs.ErrNotExist.
	Resolve(ctx context.Context, path string) (string, error)
	ReadDir(ctx context.Context, dir string) ([]Entry, error)
	Mkdir(ctx context.Context, path string) error
	Open(ctx context.Context, path string) (io.ReadCloser, error)
	OpenAt(ctx context.Context, path string) (ReadAtCloser, error)
	Create(ctx context.Context, path string) (File, error)
	// OpenWrite opens path to write at offsets, creating it when missing
	// and keeping what it holds.
	OpenWrite(ctx context.Context, path string) (WriteAtFile, error)
	// OpenPrivate is OpenWrite, creating the file readable and writable
	// by its owner alone, as a Backup is.
	OpenPrivate(ctx context.Context, path string) (WriteAtFile, error)
	Remove(ctx context.Context, path string) error
	// RemoveAll removes path and everything beneath it; a missing path is
	// already removed.
	RemoveAll(ctx context.Context, path string) error
	Rename(ctx context.Context, from, to string) error
	Link(ctx context.Context, from, to string) error
	// Clone makes to a clone of from that shares its extents, through
	// to+".part" renamed into place. Where the volume or the OS can't, as
	// on Windows, ext4, a share or across two volumes, it fails with
	// errors.ErrUnsupported.
	Clone(ctx context.Context, from, to string) error
	// Writable writes nothing: access(W_OK) and the volume's read-only flag.
	Writable(ctx context.Context, dir string) (bool, error)
	// Runnable is whether path is a file to run: any file on Windows, one
	// with an execute bit elsewhere.
	Runnable(ctx context.Context, path string) (bool, error)
	Volume(ctx context.Context, path string) (Volume, error)
	Places(ctx context.Context) ([]Place, error)
	Host() Host
}

type Info interface {
	Dir() bool
	Size() int64
	ModTime() time.Time
	// Same compares file identity, as os.SameFile does.
	Same(o Info) bool
	// FileID is the file's id on its volume, nil where the volume doesn't
	// keep ids across mounts: vfat, exFAT and network filesystems.
	FileID() []byte
	// Volume names the volume FileID is unique on, empty where FileID is
	// nil: st_dev in hex on Unix, the 64-bit serial in FILE_ID_INFO in hex
	// on Windows. It is not Volume.ID, which names a volume for its space,
	// and the two are never compared.
	Volume() string
}

type File interface {
	io.Writer
	Sync() error
	io.Closer
}

type ReadAtCloser interface {
	io.ReaderAt
	io.Closer
}

type WriteAtFile interface {
	io.WriterAt
	Truncate(size int64) error
	Sync() error
	io.Closer
}

type Entry struct {
	Name string
	// Dir is a folder, or a link or junction to one.
	Dir bool
	// Link is a symbolic link, or on Windows a junction or mount point.
	Link   bool
	Hidden bool
	// Readable is a folder SlipStream can list; a file is always Readable.
	Readable bool
}

type Host struct {
	Style   PathStyle
	Account string
	// Service is a Windows service, which sees no mapped drive letters.
	Service bool
	// Data is a folder no root may overlap.
	Data string
}

type Volume struct {
	// ID is the fsid on Unix, or the volume serial on Windows.
	ID string
	// Name reads "D: (Media)", "/mnt/media", "/Volumes/Archive" or "\\nas\media".
	Name  string
	Mount string
	Kind  Kind
	Total int64
	// Free is what SlipStream may use.
	Free      int64
	SampledAt time.Time
}

// Place is where browsing starts: a root this Node holds, a drive, "/" or
// a real mount.
type Place struct {
	Name, Path  string
	Kind        Kind
	Free, Total int64
	// Root is the root the place is, zero for any other place.
	Root storage.UUID
}

// Segment is one breadcrumb as the Node split a path; a drive or a share
// is one segment.
type Segment struct{ Name, Path string }

type Folder struct {
	Name, Path string
	Readable   bool
}

// DatabaseFile is a file Browse lists for PurposeDatabase.
type DatabaseFile struct{ Name, Path string }

// Listing is a Browse answer: a folder, or the Node's places for an empty
// path.
type Listing struct {
	Path, Parent string
	Segments     []Segment
	Volume       *Volume
	// Folders are in natural, case-insensitive order.
	Folders []Folder
	// Files are the .db files for PurposeDatabase, in the same order.
	Files   []DatabaseFile
	Hidden  int
	Places  []Place
	Service bool
}

// FolderError is a folder the Node could not read or use, never folded
// into an empty answer.
type FolderError struct {
	Kind FolderErrorKind
	Text string
	// Account is the account SlipStream runs as, for FolderDenied.
	Account string
}

func (e *FolderError) Error() string { return fmt.Sprintf("folder %s: %s", e.Kind, e.Text) }

// NotReady is a root that may not take a write now.
type NotReady struct {
	// State is the marker's verdict at the instant of the write.
	State RootState
	// Draining: the Node drains Storage and takes no new imports.
	Draining bool
	// Unknown: the root isn't in its Node's intent yet.
	Unknown bool
}

func (e *NotReady) Error() string {
	switch {
	case e.Unknown:
		return "the root's Node hasn't confirmed the root yet"
	case e.Draining:
		return "the root's Node is finishing its Storage work and takes no new files"
	case e.State == Foreign:
		return "another library root already uses the root's folder"
	}
	return "the root is " + e.State.String()
}

// Source is where a placed or probed file's bytes are on its Node: a
// Payload or a NodePath.
type Source interface{ source() }

// Payload is a finished download's file on the root's Node.
type Payload struct {
	InfoHash  bencode.InfoHash
	FileIndex int
}

// NodePath is an absolute path on the Node in one of its library roots or
// download folders. The Node refuses any other with *OutsideError.
type NodePath struct{ Abs string }

func (Payload) source()  {}
func (NodePath) source() {}

// Recorded is a file the library records in a root, for Verify. Its bytes
// are at Sits, or at Next while the disk queue moves them: the queue
// renames them before the Write that records it.
type Recorded struct {
	Path Rel
	Sits Rel
	// Next is zero for a file not moving.
	Next Rel
	Size int64
}

// MissingFile is a recorded file Verify didn't find as recorded: an index
// into its files.
type MissingFile struct {
	Index  int
	Reason MissingReason
}

// Other is a root a folder may not overlap.
type Other struct {
	ID   storage.UUID
	Path string
}

// CheckResult is Check's verdict on a folder. Refusal is nil when the
// folder is usable.
type CheckResult struct {
	Path    string
	Volume  *Volume
	Refusal *Refusal
	// Marker is the root id the folder's marker names, zero for none.
	Marker storage.UUID
}

// Refusal is why a folder can't be a root, and the root it overlaps.
type Refusal struct {
	Reason Reason
	Root   storage.UUID
}
