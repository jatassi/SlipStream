package updates

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sync"
	"time"

	"github.com/jatassi/slipstream/internal/atomicfile"
	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/lifecycle"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

type FollowConfig struct {
	Client linkv1connect.UpdateServiceClient
	// Changes is the Controller key's link changes.
	Changes    <-chan LinkChange
	Dir        lifecycle.Dir
	State      StateFile
	Cache      Cache
	Trust      Trust
	Self       Self
	Install    install.Kind
	Layout     install.Layout
	Mode       Mode
	Supervisor Supervisor
	// Gate is this Node's update hold, held from Quiesce.
	Gate *jobs.UpdateHold
	// Running is the Worker's running Conversions.
	Running func(ctx context.Context) ([]jobs.Job, error)
	Volume  func(ctx context.Context, path string) (storing.Volume, error)
	Swap    func(Swap) error
	// Previous returns once the process this one followed has exited, so
	// the program file it ran from may move (R13).
	Previous func(ctx context.Context) error
	Timings  Timings
	Clock    func() time.Time
	Log      *slog.Logger
}

type LinkChange struct {
	Live    bool
	Matched bool
	// PeerVersion is the Controller's stamp from Hello.
	PeerVersion string
}

// Follower is a Worker converging on the Controller's version, up or
// down.
type Follower struct {
	cfg FollowConfig
	// mu holds an attempt and a pass apart.
	mu sync.Mutex
}

func NewFollower(cfg FollowConfig) *Follower { return &Follower{cfg: cfg} }

var errSwapping = errors.New("the Node is stopping to replace its files")

// Run asks the Controller for its version's set on each link change that
// shows it on another release, and again every timings.updates.ask_again
// while it still is. One attempt runs at a time. A Docker or development
// build never follows.
func (f *Follower) Run(ctx context.Context) error {
	if kinds[f.cfg.Install].Replaces == Nothing || f.cfg.Self.Development() {
		<-ctx.Done()
		return nil
	}
	again := time.NewTimer(0)
	again.Stop()
	defer again.Stop()
	var want semver.Version
	var behind bool
	for {
		select {
		case <-ctx.Done():
			return nil
		case c, ok := <-f.cfg.Changes:
			if !ok {
				return nil
			}
			want, behind = f.wanted(c)
			again.Stop()
			if !behind {
				continue
			}
		case <-again.C:
		}
		err := f.attempt(ctx, want)
		switch {
		case errors.Is(err, errSwapping):
			<-ctx.Done()
			return nil
		case ctx.Err() != nil:
			return nil
		case err != nil && rpc.CodeOf(err) != rpc.CodeUnavailable && rpc.CodeOf(err) != rpc.CodeResourceExhausted:
			f.cfg.Log.Warn("SlipStream couldn't update to "+want.String()+". It tries again in "+f.cfg.Timings.AskAgain.String()+".", "err", err.Error())
		}
		again.Reset(f.cfg.Timings.AskAgain)
	}
}

// wanted is the Controller's version when a live link shows it on
// another release this Node may follow.
func (f *Follower) wanted(c LinkChange) (semver.Version, bool) {
	if !c.Live || c.Matched {
		return semver.Version{}, false
	}
	v, ok := semver.Release(c.PeerVersion)
	if !ok || v.Less(Floor) {
		return semver.Version{}, false
	}
	return v, true
}

// attempt reports the last failure, asks for the set, verifies it, and
// runs it: preflight, staging over FetchArtifact, Quiesce and the swap.
func (f *Follower) attempt(ctx context.Context, want semver.Version) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	state, err := f.cfg.State.Read()
	if err != nil {
		return err
	}
	req := &linkv1.GetManifestRequest{Os: runtime.GOOS, Arch: runtime.GOARCH, InstallKind: f.cfg.Install.Proto()}
	if failed := state.Failed; failed != nil {
		req.FailedVersion, req.Failure = failed.Version.String(), failed.Failure.Proto()
	}
	res, err := f.cfg.Client.GetManifest(ctx, req)
	if state.Failed != nil && (err == nil || rpc.Answered(err)) {
		if err := f.cfg.State.Reported(); err != nil {
			return err
		}
	}
	if err != nil {
		return err
	}
	set := manifest.Set{Manifest: res.GetManifest(), Signatures: res.GetSignatures()}
	m, _, err := f.cfg.Trust.Admit(set, Want{Version: want, Platform: f.platform(), Exempt: ControllersVersion})
	if err != nil {
		return f.fail(want, VerifyFailed, err)
	}
	if err := f.cfg.Cache.Keep(ctx, []SetRef{{Version: f.cfg.Self.Version, Platform: f.platform()}, {Version: want, Platform: f.platform()}}); err != nil {
		return err
	}
	if err := f.cfg.Cache.KeepManifest(want, set); err != nil {
		return err
	}
	return f.run(ctx, want, m)
}

func (f *Follower) platform() Platform {
	return Platform{OS: runtime.GOOS, Arch: runtime.GOARCH, Kind: f.cfg.Install}
}

// fail keeps the failure in state.json, which the next ask reports.
func (f *Follower) fail(want semver.Version, why Failure, cause error) error {
	if err := f.cfg.State.Fail(want, why); err != nil {
		return errors.Join(cause, err)
	}
	return cause
}

func (f *Follower) run(ctx context.Context, want semver.Version, m manifest.Manifest) error {
	root, err := kinds[f.cfg.Install].Root(f.cfg.Layout, f.cfg.Dir.Path)
	if err != nil {
		return err
	}
	staged, err := f.stage(ctx, want, m, root)
	if err != nil {
		return err
	}
	run := Run{ID: newRunID(), From: f.cfg.Self.Version, To: want, Cause: lifecycle.CauseWindow}
	f.cfg.Gate.Hold(ctx, run.ID)
	rec := run.Record(lifecycle.Quiescing, f.cfg.Clock())
	if err := f.cfg.Dir.Begin(rec); err != nil {
		f.cfg.Gate.Release(ctx, run.ID)
		return errors.Join(err, f.unstage(staged))
	}
	if err := f.finishJobs(ctx); err != nil {
		return err
	}
	err = f.cfg.Swap(Swap{
		Record: rec, Moves: staged.Moves, Want: want,
		Restart: kinds[f.cfg.Install].Restart(f.cfg.Layout, f.cfg.Mode, f.cfg.Supervisor),
	})
	if err == nil {
		return errSwapping
	}
	f.cfg.Gate.Release(ctx, run.ID)
	return f.fail(want, SwapFailed, errors.Join(err, f.cfg.Dir.Finish(), f.unstage(staged)))
}

// stage checks the space, fetches each file the cache lacks from the
// Controller, and writes the changed files inside the staging folder. It
// holds no lock and writes no record.
func (f *Follower) stage(ctx context.Context, want semver.Version, m manifest.Manifest, root string) (Staged, error) {
	assets := f.toFetch(m, root)
	var fetching, staging int64
	for b := range assets {
		staging += b.Size
		if !f.cfg.Cache.Has(b) {
			fetching += b.Size - f.cfg.Cache.PartSize(b)
		}
	}
	if err := f.fits(ctx, root, staging, fetching); err != nil {
		return Staged{}, f.fail(want, NoSpace, err)
	}
	for _, name := range f.order(m, assets) {
		b := name.blob
		if err := f.cfg.Cache.Put(ctx, b, artifact{client: f.cfg.Client, name: name.asset}); err != nil {
			if ctx.Err() != nil || rpc.CodeOf(err) == rpc.CodeResourceExhausted {
				return Staged{}, err
			}
			return Staged{}, f.fail(want, DownloadFailed, err)
		}
	}
	staged, err := f.cfg.Cache.StageChanged(m, f.platform(), root)
	if err != nil {
		return Staged{}, f.fail(want, DownloadFailed, errors.Join(err, f.unstage(staged)))
	}
	return staged, nil
}

// toFetch is the kind's Whole, or each file whose installed copy differs.
func (f *Follower) toFetch(m manifest.Manifest, root string) map[Blob]string {
	all := assetsOf(m, f.platform())
	line, _ := m.Platform(runtime.GOOS, runtime.GOARCH)
	if _, whole := wholeOf(line, f.cfg.Install); whole {
		return all
	}
	out := map[Blob]string{}
	for _, file := range changed(line.Files, root) {
		b := Blob{SHA256: file.SHA256, Size: file.Size}
		out[b] = all[b]
	}
	return out
}

type named struct {
	blob  Blob
	asset string
	main  bool
}

// order is assets with the main binary last, so the Controller's stream
// of it ends the Worker's download.
func (f *Follower) order(m manifest.Manifest, assets map[Blob]string) []named {
	line, _ := m.Platform(runtime.GOOS, runtime.GOARCH)
	var out []named
	for _, file := range line.Files {
		b := Blob{SHA256: file.SHA256, Size: file.Size}
		if name, ok := assets[b]; ok {
			out = append(out, named{blob: b, asset: name, main: isMain(file.Name)})
		}
	}
	if len(out) == 0 {
		for b, name := range assets {
			out = append(out, named{blob: b, asset: name})
		}
	}
	slices.SortStableFunc(out, func(a, b named) int { return cmp.Compare(boolInt(a.main), boolInt(b.main)) })
	return out
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

// fits is the program folder's volume holding the staged files and the
// cache's holding the downloads, both together on one volume.
func (f *Follower) fits(ctx context.Context, root string, staging, fetching int64) error {
	folder := root
	if kinds[f.cfg.Install].Replaces != Files {
		folder = filepath.Dir(root)
	}
	program, err := f.cfg.Volume(ctx, folder)
	if err != nil {
		return err
	}
	cache, err := f.cfg.Volume(ctx, f.cfg.Dir.Path)
	if err != nil {
		return err
	}
	if program.ID == cache.ID {
		staging += fetching
		fetching = 0
	}
	if staging > program.Free || fetching > cache.Free {
		return errNoSpace
	}
	return nil
}

var errNoSpace = errors.New("not enough free space to update")

func (f *Follower) unstage(s Staged) error {
	if s.Root == "" {
		return nil
	}
	return atomicfile.Retried(f.cfg.Timings.WindowsRetry, func() error { return os.RemoveAll(s.Root) })
}

// quiescePoll is how often Quiesce asks whether the Worker's
// Conversions finished.
const quiescePoll = 5 * time.Second

// finishJobs waits for the running Conversions up to
// timings.updates.quiesce. The Controller queues again what a stop cuts
// short.
func (f *Follower) finishJobs(ctx context.Context) error {
	limit := time.NewTimer(f.cfg.Timings.Quiesce)
	defer limit.Stop()
	poll := time.NewTicker(quiescePoll)
	defer poll.Stop()
	for {
		running, err := f.cfg.Running(ctx)
		if err != nil {
			return err
		}
		if len(running) == 0 {
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("finish the running Conversions: %w", ctx.Err())
		case <-limit.C:
			f.cfg.Log.Info("replacing the files with Conversions still running after "+f.cfg.Timings.Quiesce.String(), "conversions", len(running))
			return nil
		case <-poll.C:
		}
	}
}

// Pass ends a run whose start-up check passed on this Worker: state.json,
// then the record, then, once the process it followed has exited, the
// files the swap set aside move into the cache.
func (f *Follower) Pass(ctx context.Context, rec *lifecycle.Update) error {
	if _, _, err := lifecycle.UpdateStep(rec.Stage, lifecycle.Passed); err != nil {
		return err
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if err := f.cfg.State.Passed(rec, false); err != nil {
		return err
	}
	if err := f.cfg.Dir.Finish(); err != nil {
		return err
	}
	f.cfg.Gate.Release(ctx, rec.ID)
	err := f.cfg.Previous(ctx)
	if err == nil {
		err = cacheOld(f.cfg.Cache, rec.Moves, f.cfg.Timings.WindowsRetry)
	}
	if err != nil {
		f.cfg.Log.Warn("SlipStream couldn't move the previous version's files into the update cache", "err", err.Error())
	}
	return nil
}

type artifact struct {
	client linkv1connect.UpdateServiceClient
	name   string
}

func (a artifact) Open(ctx context.Context, offset int64) (io.ReadCloser, error) {
	stream, err := a.client.FetchArtifact(ctx, &linkv1.FetchArtifactRequest{Name: a.name, Offset: uint64(offset)}) //nolint:gosec // a part's size, never negative
	if err != nil {
		return nil, fmt.Errorf("ask the Controller for %s: %w", a.name, err)
	}
	return &streamReader{stream: stream}, nil
}

type streamReader struct {
	stream linkv1connect.UpdateServiceFetchArtifactClientStream
	left   []byte
}

func (r *streamReader) Read(p []byte) (int, error) {
	for len(r.left) == 0 {
		res, err := r.stream.Receive()
		if err != nil {
			return 0, err
		}
		r.left = res.GetData()
	}
	n := copy(p, r.left)
	r.left = r.left[n:]
	return n, nil
}

func (r *streamReader) Close() error { return r.stream.Close() }
