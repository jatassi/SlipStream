package updates

import (
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/nodes"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates/internal/db"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// fetch is a Worker's set the Controller is sending, held for display.
type fetch struct {
	Version semver.Version
	Sent    int64
	Total   int64
	// Done is zero while fetching.
	Done time.Time
	// ForNode is the Controller downloading the set from GitHub first.
	ForNode bool
}

// service is the Controller's UpdateService: the Controller version's
// set, for the platform each Worker reported at Hello. Its only writes
// are a Worker's failure and the fetch progress it keeps in memory.
type service struct {
	u *Updates
	// sets asks Serve for the Controller version's set for a platform.
	sets chan Platform

	mu        sync.Mutex
	streams   int
	streaming map[nodes.ID]bool
	per       map[nodes.ID]*fetch
	getting   map[Platform]*fetch
}

func newService(u *Updates) *service {
	return &service{u: u, sets: make(chan Platform, 1), streaming: map[nodes.ID]bool{}, per: map[nodes.ID]*fetch{}, getting: map[Platform]*fetch{}}
}

// Service is the frozen handler every Node version calls.
func (u *Updates) Service() linkv1connect.UpdateServiceHandler { return u.serving }

var (
	errNoBuild    = errors.New("the Node's build isn't recorded yet")
	errRetryLater = errors.New("the Node's last update failed and waits to be tried again")
	errFetching   = errors.New("the Controller is downloading this Node's files")
	errNotSet     = errors.New("the file isn't in the Controller's version for this Node")
	errBusy       = errors.New("too many Nodes are downloading")
)

func (s *service) GetManifest(ctx context.Context, req *linkv1.GetManifestRequest) (*linkv1.GetManifestResponse, error) {
	node, build, err := s.caller(ctx)
	if err != nil {
		return nil, err
	}
	switch {
	case build.Platform.Kind == install.Docker:
		return nil, rpc.Errorf(rpc.CodeFailedPrecondition, "%s", ErrDocker)
	case s.u.cfg.Self.Development():
		return nil, rpc.Errorf(rpc.CodeFailedPrecondition, "the Controller is a development build")
	}
	want := s.u.cfg.Self.Version
	waits, err := s.report(ctx, node, req, want)
	if err != nil {
		return nil, err
	}
	if waits {
		return nil, rpc.Errorf(rpc.CodeUnavailable, "%s", errRetryLater)
	}
	set, m, ok, err := s.set(want)
	if err != nil {
		return nil, err
	}
	if !ok || !s.u.cfg.Cache.Complete(m, build.Platform) {
		s.ask(node, build.Platform, want)
		return nil, rpc.Errorf(rpc.CodeUnavailable, "%s", errFetching)
	}
	s.mu.Lock()
	s.per[node] = &fetch{Version: want, Total: sizeOf(needs(m, build.Platform))}
	s.mu.Unlock()
	return &linkv1.GetManifestResponse{Manifest: set.Manifest, Signatures: set.Signatures}, nil
}

func (s *service) caller(ctx context.Context) (nodes.ID, Build, error) {
	node, ok := s.u.cfg.Roster.Caller(ctx)
	if !ok {
		return nodes.ID{}, Build{}, rpc.Errorf(rpc.CodePermissionDenied, "the caller isn't a Node of this Controller")
	}
	var row db.UpdatesNodeBuild
	err := s.u.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		row, err = db.New(r).NodeBuild(ctx, node)
		return err
	})
	if errors.Is(err, storage.ErrNoRows) {
		return nodes.ID{}, Build{}, rpc.Errorf(rpc.CodeUnavailable, "%s", errNoBuild)
	}
	if err != nil {
		return nodes.ID{}, Build{}, err
	}
	return node, buildOf(row), nil
}

// report stores the failure the request reports, then says whether the
// Node's stored failure for want holds it back: a failed check or
// verification until Retry, the rest until the next Maintenance window.
func (s *service) report(ctx context.Context, node nodes.ID, req *linkv1.GetManifestRequest, want semver.Version) (bool, error) {
	var stored db.UpdatesNodeFailure
	var found bool
	err := s.u.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		if f := FailureOf(req.GetFailure()); f != 0 {
			v, err := semver.Parse(req.GetFailedVersion())
			if err != nil {
				return rpc.Errorf(rpc.CodeInvalidArgument, "the failed version %q isn't a version", req.GetFailedVersion())
			}
			if err := q.SetNodeFailure(ctx, db.SetNodeFailureParams{NodeID: node, Version: v.String(), Failure: failureTokens[f], At: storage.FromTime(s.u.cfg.Clock())}); err != nil {
				return err
			}
		}
		var err error
		stored, err = q.NodeFailure(ctx, node)
		if errors.Is(err, storage.ErrNoRows) {
			return nil
		}
		found = err == nil
		return err
	})
	if err != nil {
		return false, fmt.Errorf("record a Node's failed update: %w", err)
	}
	return found && stored.Version == want.String(), nil
}

func (s *service) set(v semver.Version) (manifest.Set, manifest.Manifest, bool, error) {
	set, ok, err := s.u.cfg.Cache.Manifest(v)
	if err != nil || !ok {
		return manifest.Set{}, manifest.Manifest{}, false, err
	}
	m, _, err := s.u.cfg.Trust.Admit(set, Want{Version: v, Exempt: ControllersVersion})
	if err != nil {
		return manifest.Set{}, manifest.Manifest{}, false, err
	}
	return set, m, true, nil
}

// ask has Serve download the set for p, unless it already is, and shows
// the Node's row as downloading for it.
func (s *service) ask(node nodes.ID, p Platform, v semver.Version) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f, ok := s.getting[p]
	if !ok {
		select {
		case s.sets <- p:
		default:
			return
		}
		f = &fetch{Version: v, ForNode: true}
		s.getting[p] = f
	}
	s.per[node] = f
}

// Serve downloads, for each platform a Worker asks for, the Controller
// version's set the cache lacks: its manifest when the Controller wasn't
// installed by an update, then each file.
func (u *Updates) Serve(ctx context.Context) error {
	s := u.serving
	for {
		select {
		case <-ctx.Done():
			return nil
		case p := <-s.sets:
			err := s.download(ctx, p)
			s.mu.Lock()
			delete(s.getting, p)
			s.mu.Unlock()
			if err != nil && ctx.Err() == nil {
				u.cfg.Log.Warn("SlipStream couldn't download "+u.cfg.Self.Version.String()+" for "+p.OS+"/"+p.Arch, "err", err.Error())
			}
		}
	}
}

func (s *service) download(ctx context.Context, p Platform) error {
	v := s.u.cfg.Self.Version
	rel, err := s.u.cfg.Feed.ByTag(ctx, v)
	if err != nil {
		return err
	}
	_, m, ok, err := s.set(v)
	if err != nil {
		return err
	}
	if !ok {
		set, err := s.u.cfg.Feed.Manifest(ctx, rel)
		if err != nil {
			return err
		}
		if m, _, err = s.u.cfg.Trust.Admit(set, Want{Tag: rel.Tag, Exempt: ControllersVersion}); err != nil {
			return err
		}
		if err := s.u.cfg.Cache.KeepManifest(v, set); err != nil {
			return err
		}
	}
	assets := assetsOf(m, p)
	s.mu.Lock()
	f := s.getting[p]
	f.Total = sizeOf(slices.Collect(maps.Keys(assets)))
	s.mu.Unlock()
	for b, name := range assets {
		if err := s.u.cfg.Cache.Put(ctx, b, s.u.cfg.Feed.Asset(rel, name)); err != nil {
			return fmt.Errorf("download %s: %w", name, err)
		}
		s.mu.Lock()
		f.Sent += b.Size
		s.mu.Unlock()
	}
	return nil
}

// FetchArtifact streams one file of the Controller version's set for the
// caller's platform from an offset, one stream per Worker and
// timings.updates.fetch_streams in all.
func (s *service) FetchArtifact(ctx context.Context, req *linkv1.FetchArtifactRequest, out linkv1connect.UpdateServiceFetchArtifactServerStream) error {
	node, build, err := s.caller(ctx)
	if err != nil {
		return err
	}
	_, m, ok, err := s.set(s.u.cfg.Self.Version)
	if err != nil {
		return err
	}
	b, named := Blob{}, false
	if ok {
		for blob, name := range assetsOf(m, build.Platform) {
			if name == req.GetName() {
				b, named = blob, true
			}
		}
	}
	if !named || int64(req.GetOffset()) > b.Size { //nolint:gosec // compared with a size below 2^63
		return rpc.Errorf(rpc.CodeNotFound, "%s: %s", req.GetName(), errNotSet)
	}
	if !s.enter(node) {
		return rpc.Errorf(rpc.CodeResourceExhausted, "%s", errBusy)
	}
	defer s.leave(node)
	return s.stream(node, b, int64(req.GetOffset()), out) //nolint:gosec // checked against the size above
}

func (s *service) enter(node nodes.ID) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.streaming[node] || s.streams >= s.u.cfg.Timings.FetchStreams {
		return false
	}
	s.streaming[node] = true
	s.streams++
	return true
}

func (s *service) leave(node nodes.ID) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.streaming, node)
	s.streams--
}

// chunk is how much of a file one message carries.
const chunk = 1 << 20

// stream sends the blob from offset. Its end marks the Worker's fetch
// done when the blob is the program's main binary, which every version
// changes and the Worker fetches last.
func (s *service) stream(node nodes.ID, b Blob, offset int64, out linkv1connect.UpdateServiceFetchArtifactServerStream) error {
	f, err := os.Open(s.u.cfg.Cache.Path(b))
	if err != nil {
		return fmt.Errorf("open a cached file: %w", err)
	}
	defer func() { _ = f.Close() }()
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return fmt.Errorf("read a cached file: %w", err)
	}
	s.progress(node, offset, false)
	buf := make([]byte, chunk)
	for {
		n, err := f.Read(buf)
		if n > 0 {
			if err := out.Send(&linkv1.FetchArtifactResponse{Data: buf[:n]}); err != nil {
				return fmt.Errorf("send a cached file: %w", err)
			}
			s.progress(node, int64(n), false)
		}
		if errors.Is(err, io.EOF) {
			s.progress(node, 0, s.main(b))
			return nil
		}
		if err != nil {
			return fmt.Errorf("read a cached file: %w", err)
		}
	}
}

func (s *service) progress(node nodes.ID, sent int64, done bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.per[node]
	if f == nil || f.ForNode {
		return
	}
	f.Sent = min(f.Sent+sent, f.Total)
	if done {
		f.Done = s.u.cfg.Clock()
	}
}

// main reports whether b is the main binary or a Whole of the Controller
// version for any platform.
func (s *service) main(b Blob) bool {
	_, m, ok, err := s.set(s.u.cfg.Self.Version)
	if err != nil || !ok {
		return false
	}
	for _, p := range m.Platforms {
		for _, f := range p.Files {
			if f.SHA256 == b.SHA256 && isMain(f.Name) {
				return true
			}
		}
		for _, w := range p.Wholes {
			if w.SHA256 == b.SHA256 {
				return true
			}
		}
	}
	return false
}

// reached ends a Node's fetch once its Hello reports the version.
func (s *service) reached(node nodes.ID, v semver.Version) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if f := s.per[node]; f != nil && f.Version.Compare(v) == 0 {
		delete(s.per, node)
	}
}

// fetchOf is a copy of the Node's fetch, nil without one.
func (s *service) fetchOf(node nodes.ID) *fetch {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.per[node]
	if f == nil {
		return nil
	}
	c := *f
	return &c
}

// assetsOf is each blob platform p needs of m, by its release asset.
func assetsOf(m manifest.Manifest, p Platform) map[Blob]string {
	line, ok := m.Platform(p.OS, p.Arch)
	if !ok {
		return nil
	}
	if w, ok := wholeOf(line, p.Kind); ok {
		return map[Blob]string{{SHA256: w.SHA256, Size: w.Size}: w.Asset}
	}
	out := make(map[Blob]string, len(line.Files))
	for _, f := range line.Files {
		out[Blob{SHA256: f.SHA256, Size: f.Size}] = f.Asset
	}
	return out
}

func sizeOf(blobs []Blob) int64 {
	var n int64
	for _, b := range blobs {
		n += b.Size
	}
	return n
}

var failureTokens = map[Failure]string{
	NoSpace:        "no_space",
	DownloadFailed: "download_failed",
	VerifyFailed:   "verify_failed",
	SwapFailed:     "swap_failed",
	TrialFailed:    "trial_failed",
}

func failureOf(token string) Failure {
	for f, t := range failureTokens {
		if t == token {
			return f
		}
	}
	return 0
}

func isMain(name string) bool { return strings.TrimSuffix(path.Base(name), ".exe") == "slipstream" }

// converging reports a Worker still updating to v outside the lock: it
// was served v's set and its link is up on another version.
func (s *service) converging(board *nodes.Board, v semver.Version) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	for id, f := range s.per {
		if f.Version.Compare(v) != 0 {
			continue
		}
		if view, ok := board.Node(id); ok && view.Standing == nodes.MismatchedNode {
			return true
		}
	}
	return false
}
