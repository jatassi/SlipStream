package node

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node/internal/control"
	"github.com/jatassi/slipstream/internal/node/internal/lock"
	"github.com/jatassi/slipstream/internal/node/op"
	"github.com/jatassi/slipstream/internal/pairing"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/works"
)

// UpdateRollbackOp is slipstream update rollback on a running Controller:
// without Confirm it answers the dialog's lines, with it it rolls back to
// Version once Typed matches.
var UpdateRollbackOp = op.Op[UpdateRollbackRequest, UpdateRollbackReply]{Name: "update rollback"}

type UpdateRollbackRequest struct {
	Confirm bool   `json:"confirm"`
	Version string `json:"version"`
	Typed   string `json:"typed"`
}

type UpdateRollbackReply struct {
	Version string   `json:"version"`
	Lines   []string `json:"lines"`
}

// UpdateNowOp is slipstream update now: Update now for Version.
var UpdateNowOp = op.Op[UpdateNowRequest, UpdateNowReply]{Name: "update now"}

type UpdateNowRequest struct {
	Version string `json:"version"`
}

type UpdateNowReply struct{}

type updateFlags struct {
	dataDir, version string
}

func parseUpdate(verb string, args []string) (updateFlags, error) {
	var f updateFlags
	fs := flag.NewFlagSet("update "+verb, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.StringVar(&f.dataDir, "data-dir", "", "")
	fs.StringVar(&f.version, "version", "", "")
	if err := fs.Parse(args); err != nil {
		return f, fmt.Errorf("update %s: %w", verb, err)
	}
	if fs.NArg() > 0 {
		return f, fmt.Errorf("update %s: unexpected argument %q", verb, fs.Arg(0))
	}
	return f, nil
}

func updateCommand(args []string, types contenttype.Set) int {
	if len(args) == 0 {
		return usage(errors.New("update takes now or rollback"))
	}
	verb := args[0]
	f, err := parseUpdate(verb, args[1:])
	if err != nil {
		return usage(err)
	}
	env, err := ProcessEnv("update", f.dataDir)
	if err != nil {
		return usage(fmt.Errorf("update: %w", err))
	}
	env.Types = types
	ctx := context.Background()
	switch verb {
	case "now":
		if f.version == "" {
			return usage(errors.New("update now takes --version"))
		}
		_, err = Call(ctx, env.Net, env.DataDir, UpdateNowOp, UpdateNowRequest{Version: f.version})
		if err == nil {
			fmt.Println("Updating to " + f.version + ". SlipStream restarts once the running jobs finish.")
		}
	case "rollback":
		err = UpdateRollback(ctx, env, f.version, os.Stdin, os.Stdout)
	default:
		return usage(fmt.Errorf("unknown update command %q", verb))
	}
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "slipstream update %s: %v\n", verb, err)
		return ExitCode(err)
	}
	return ExitOK
}

// UpdateRollback is slipstream update rollback: offline while no Node
// holds env's data dir, else through the running Controller. It prints
// the dialog's lines on out and reads the typed version from in unless
// version names it.
func UpdateRollback(ctx context.Context, env Env, version string, in io.Reader, out io.Writer) error {
	lk, err := lock.Acquire(env.DataDir.RunDir())
	if _, held := errors.AsType[*lock.HeldError](err); held {
		return rollBackOnline(ctx, env, version, in, out)
	}
	if err != nil {
		return err
	}
	err = rollBackOffline(ctx, env, version, in, out)
	return errors.Join(err, lk.Release())
}

func rollBackOnline(ctx context.Context, env Env, version string, in io.Reader, out io.Writer) error {
	preview, err := Call(ctx, env.Net, env.DataDir, UpdateRollbackOp, UpdateRollbackRequest{})
	if err != nil {
		return err
	}
	typed, err := typedVersion(preview.Lines, preview.Version, version, in, out)
	if err != nil {
		return err
	}
	if _, err := Call(ctx, env.Net, env.DataDir, UpdateRollbackOp, UpdateRollbackRequest{Confirm: true, Version: preview.Version, Typed: typed}); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(out, "Rolling back to "+preview.Version+". SlipStream restarts once the running jobs finish.")
	return nil
}

// rollBackOffline runs the dashboard's steps with no Node to quiesce:
// Begin, the old files, the Backup staged, CommitOver, then the put-backs
// in this process. The next start finishes the restore.
func rollBackOffline(ctx context.Context, env Env, version string, in io.Reader, out io.Writer) error {
	cfg, _, err := LoadConfig(env.DataDir, env.Environ, env.Types, env.Install)
	if err != nil {
		return err
	}
	d := env.DataDir.lifecycle(cfg.Timings.Backups.WindowsRetry)
	if err := offlineIdle(env, d); err != nil {
		return err
	}
	lib, err := openOffline(ctx, env, cfg)
	if err != nil {
		return err
	}
	defer func() { _ = lib.close(ctx) }()
	m, src, err := offlineRollback(env, cfg, d, lib)
	if err != nil {
		return err
	}
	offer, err := updates.Offer(ctx, src)
	if err != nil {
		return err
	}
	preview, err := updates.PreviewRollback(ctx, lib.db, offer)
	if err != nil {
		return rollbackRefused(err)
	}
	typed, err := typedVersion(rollbackLines(preview), preview.Version.String(), version, in, out)
	if err != nil {
		return err
	}
	if v, err := semver.Parse(typed); err != nil || v.Compare(preview.Version) != 0 {
		return errTypedMismatch
	}
	run := updates.Run{ID: strings.ToLower(storage.NewUUID().String()), From: src.Self.Version, To: offer.Version, Cause: lifecycle.CauseRollback, Old: &offer}
	if err := m.Before(updates.UpdateStep{Stage: lifecycle.Quiescing, Move: -1}); err != nil {
		return err
	}
	if err := d.Begin(run.Record(lifecycle.Quiescing, time.Now())); err != nil {
		return err
	}
	if err := m.Commit(ctx, run, func(context.Context) error { return nil }); err != nil {
		return err
	}
	rec, _, err := d.Read()
	if err != nil {
		return err
	}
	r, _ := rec.(*lifecycle.Restore)
	if err := updates.PutBack(ctx, d, r, offer.Version, m.Before); err != nil {
		return err
	}
	_, _ = fmt.Fprintln(out, "Rolled back the program files to "+offer.Version.String()+". Start SlipStream to finish restoring the Backup.")
	return nil
}

// offlineIdle refuses a Worker and a data dir whose record is open.
func offlineIdle(env Env, d lifecycle.Dir) error {
	worker, err := pairing.IsWorker(env.DataDir.Path())
	if err != nil {
		return refusedRecord(err)
	}
	if worker {
		return errWorkerRollback
	}
	_, busy, err := readLifecycle(d)
	if err != nil {
		return err
	}
	if busy {
		return lifecycle.ErrBusy
	}
	return nil
}

// offlineRollback is the stopped Controller's offer source and steps,
// over its opened library.
func offlineRollback(env Env, cfg Config, d lifecycle.Dir, lib *libraryDB) (updates.ManualRollback, updates.OfferSource, error) {
	var m updates.ManualRollback
	var src updates.OfferSource
	disk, err := env.Disk(env.DataDir.Path())
	if err != nil {
		return m, src, fmt.Errorf("open the disk: %w", err)
	}
	key, err := openKey(env.DataDir)
	if err != nil {
		return m, src, err
	}
	log := slog.New(slog.DiscardHandler)
	engine, err := backupsEngine(env.DataDir, cfg, disk, key.Public(), env.Version, append(LibrarySchemas(env.Types), env.Test.Library...), log)
	if err != nil {
		return m, src, err
	}
	trust, err := updates.NewTrust(cfg.Updates.ExtraKey)
	if err != nil {
		return m, src, err
	}
	root, err := updates.ProgramRoot(env.Install, env.Layout, env.DataDir.Path())
	if err != nil {
		return m, src, err
	}
	dir := filepath.Join(env.DataDir.Path(), UpdatesDir)
	src = updates.OfferSource{
		Library: lib.db, State: updates.NewStateFile(filepath.Join(dir, "state.json"), cfg.Timings.Updates.WindowsRetry),
		Cache: updates.NewCache(dir, cfg.Timings.Updates.WindowsRetry), Trust: trust,
		Self: updates.SelfOf(env.Build, env.Build.Version != ""), Platform: updates.ThisPlatform(env.Install), Ledger: engine.Index().Read(),
	}
	stager := &backups.Stager{Engine: engine, Live: lib.db, Keys: lib.keys, Storage: cfg.Timings.Storage, Log: log, Before: func(ctx context.Context) error {
		_, err := engine.TakeOffline(ctx, lib.db, lib.keys, archive.BeforeRestore)
		return err
	}}
	m = updates.ManualRollback{Dir: d, Cache: src.Cache, Platform: src.Platform, Root: root, Stager: stager, Before: env.Test.beforeUpdateStep}
	return m, src, nil
}

var (
	errWorkerRollback = errors.New("this Node is a Worker. Roll back the Controller, and each Worker follows it")
	errTypedMismatch  = errors.New("the version you typed isn't the one Roll back returns to. Nothing changed")
)

// rollbackRefused words why Roll back isn't offered for the terminal.
func rollbackRefused(err error) error {
	refused, ok := errors.AsType[*updates.RollbackUnavailableError](err)
	if !ok {
		return err
	}
	return errors.New(rollbackWords[refused.Reason])
}

var rollbackWords = map[updates.RollbackReason]string{
	updates.NoPrevious:        "Roll back isn't available: SlipStream has no previous version to go back to. A rollback or a restore spends it, and the next update sets it again",
	updates.BackupDeleted:     "Roll back isn't available: the Backup taken before the update was deleted. To keep Roll back available longer next time, raise Keep the newest Backups taken before updates and restores in Settings > Backups",
	updates.FilesMissing:      "Roll back isn't available: SlipStream no longer has the files of the previous version",
	updates.OnDocker:          "Roll back isn't available: this Node runs in Docker. Pull the previous image and recreate the container",
	updates.OnDevelopment:     "Roll back isn't available: this is a development build",
	updates.ControllerChanged: "Roll back isn't available: this machine became the Controller after the update",
}

// typedVersion prints lines and answers version, else the line typed at
// in after the prompt.
func typedVersion(lines []string, want, version string, in io.Reader, out io.Writer) (string, error) {
	for _, l := range lines {
		_, _ = fmt.Fprintln(out, l)
	}
	if version != "" {
		return version, nil
	}
	_, _ = fmt.Fprintf(out, "Type %s to confirm: ", want)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && (!errors.Is(err, io.EOF) || line == "") {
		return "", fmt.Errorf("read the typed version: %w", err)
	}
	return strings.TrimSpace(line), nil
}

// rollbackLines is the Roll back dialog as the terminal prints it.
func rollbackLines(p updates.RollbackPreview) []string {
	v := p.Version.String()
	lines := []string{
		"Roll back to " + v + "?",
		"SlipStream restores the Backup taken before the update, on " + p.Backup.TakenAt.Local().Format("Jan 2 at 3:04 PM") + ". " + lostWords(p.Lost) + " Files already on disk stay where they are.",
		"Before it starts, SlipStream takes a Backup of the library as it is now, so you can go back to it.",
		"Afterwards:",
		"- SlipStream runs Reconciling. Searches and removals wait until every Node is on " + v + " and SlipStream has checked the torrents and files on it.",
	}
	for _, w := range p.DockerWorkers {
		lines = append(lines, "- "+w.Name+" runs in Docker. Pull "+w.Pull+" on it and recreate the container, or Reconciling waits for it.")
	}
	return append(lines, "- The API key changes. Copy the new one into every app that uses it.", "- Everyone is signed out, including you.")
}

// lostWords is the dialog's sentence on what the rollback undoes.
func lostWords(l history.Lost) string {
	var parts []string
	if l.Grabs > 0 {
		parts = append(parts, entry.Count(l.Grabs, works.Noun{One: "Grab", Many: "Grabs"}))
	}
	if l.Imports > 0 {
		parts = append(parts, entry.Count(l.Imports, works.Noun{One: "Import", Many: "Imports"}))
	}
	if len(parts) == 0 {
		return "Everything since then is lost."
	}
	return "Everything since then is lost: " + strings.Join(parts, " and ") + "."
}

// serveUpdateRollback is UpdateRollbackOp on the running Controller.
func (n *Node) serveUpdateRollback(ctx context.Context, body json.RawMessage, send func(any) error) error {
	var req UpdateRollbackRequest
	if err := control.Decode(body, &req); err != nil {
		return err
	}
	fail := func(err error) error { return &control.Error{Code: control.CodeFailed, Message: err.Error()} }
	u, ok := n.updatesService()
	if !ok {
		return fail(errWorkerRollback)
	}
	if !req.Confirm {
		p, err := u.RollbackPreview(ctx)
		if err != nil {
			return fail(rollbackRefused(err))
		}
		return send(UpdateRollbackReply{Version: p.Version.String(), Lines: rollbackLines(p)})
	}
	v, verr := semver.Parse(req.Version)
	typed, terr := semver.Parse(req.Typed)
	if verr != nil || terr != nil {
		return fail(errTypedMismatch)
	}
	if err := u.RollBack(ctx, identity.Account{}, v, typed); err != nil {
		if errors.Is(err, updates.ErrTypedMismatch) {
			err = errTypedMismatch
		}
		return fail(rollbackRefused(err))
	}
	return send(UpdateRollbackReply{Version: req.Version})
}

// serveUpdateNow is UpdateNowOp on the running Controller.
func (n *Node) serveUpdateNow(ctx context.Context, body json.RawMessage, send func(any) error) error {
	var req UpdateNowRequest
	if err := control.Decode(body, &req); err != nil {
		return err
	}
	fail := func(err error) error { return &control.Error{Code: control.CodeFailed, Message: err.Error()} }
	u, ok := n.updatesService()
	if !ok {
		return fail(errors.New("this Node is a Worker. Update the Controller, and each Worker follows it"))
	}
	v, err := semver.Parse(req.Version)
	if err != nil {
		return fail(err)
	}
	if err := u.Install(ctx, identity.Account{}, v); err != nil {
		return fail(err)
	}
	return send(UpdateNowReply{})
}

// updatesService is the Controller's Updates, false on a Worker.
func (n *Node) updatesService() (*updates.Updates, bool) {
	h := n.half.Load()
	if h == nil || h.updates == nil {
		return nil, false
	}
	return h.updates, true
}
