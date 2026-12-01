package node

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"path/filepath"
	"runtime"
	"slices"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/backups/archive"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

// cacheFrom signs a manifest of fromVersion for this platform with a key
// the env then trusts, and caches it with programFiles holding
// fromVersion.
func cacheFrom(t *testing.T, env *Env) {
	t.Helper()
	pub, sec, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	text, err := pub.MarshalText()
	if err != nil {
		t.Fatal(err)
	}
	env.Environ = append(slices.Clone(env.Environ), "SLIPSTREAM_UPDATES_EXTRA_KEY="+string(text))
	cache := updates.NewCache(filepath.Join(env.DataDir.Path(), UpdatesDir), 0)
	src := shortTempDir(t)
	put(t, filepath.Join(src, "blob"), []byte(fromVersion))
	sum := sha256.Sum256([]byte(fromVersion))
	blob := updates.Blob{SHA256: hex.EncodeToString(sum[:]), Size: int64(len(fromVersion))}
	if err := cache.Adopt(filepath.Join(src, "blob"), blob); err != nil {
		t.Fatal(err)
	}
	m := manifest.Manifest{Format: manifest.Format, Version: fromVersion, Channel: manifest.Stable, Published: time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC),
		Platforms: []manifest.Platform{{OS: runtime.GOOS, Arch: runtime.GOARCH}}}
	for _, name := range programFiles {
		m.Platforms[0].Files = append(m.Platforms[0].Files, manifest.File{Name: name, Asset: manifest.AssetName(fromVersion, runtime.GOOS, runtime.GOARCH, name), Size: blob.Size, SHA256: blob.SHA256, Exec: true})
	}
	b, err := manifest.Encode(m)
	if err != nil {
		t.Fatal(err)
	}
	sig, err := manifest.Sign(b, sec)
	if err != nil {
		t.Fatal(err)
	}
	if err := cache.KeepManifest(semver.MustParse(fromVersion), manifest.Set{Manifest: b, Signatures: [][]byte{sig}}); err != nil {
		t.Fatal(err)
	}
}

func writeState(t *testing.T, env Env, s updates.State) {
	t.Helper()
	b, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	put(t, filepath.Join(env.DataDir.Path(), UpdatesDir, "state.json"), b)
}

// TestAnOfflineRollbackStoppedAtEachStepConverges runs slipstream update
// rollback on a stopped 2.5.1 Controller, stopped before each of its
// steps, then starts whichever binary sits at the path until one is
// ready. It must run on one version's files with no record, and once the
// commit was written, on 2.5.0 with the before-restore Backup listed and
// the restore finished.
func TestAnOfflineRollbackStoppedAtEachStepConverges(t *testing.T) {
	base, _ := testEnv(t)
	var apiKey string
	synctest.Test(t, func(t *testing.T) {
		_, _, apiKey = controllerWithBackup(t, base)
		cacheFrom(t, &base)
		backup := takeUpdateBackup(t, onVersion(base, toVersion, program{dir: shortTempDir(t)}, new(atomic.Int32)))
		writeState(t, base, updates.State{Accepted: semver.MustParse(toVersion), LastRun: runID,
			Previous: &updates.Previous{Version: semver.MustParse(fromVersion), RunID: runID, BackupID: backup}})
	})
	for n := 0; ; n++ {
		if !rollBackStoppedAt(t, base, apiKey, n) {
			return
		}
	}
}

// rollBackStoppedAt is one walk, the command stopped before its n-th
// step. It answers whether the stop was reached.
func rollBackStoppedAt(t *testing.T, base Env, apiKey string, n int) bool {
	t.Helper()
	var stopped bool
	synctest.Test(t, func(t *testing.T) {
		data, err := ParseDataDir(shortTempDir(t))
		if err != nil {
			t.Fatal(err)
		}
		copyTree(t, base.DataDir.Path(), data.Path())
		base.DataDir = data
		p := program{dir: shortTempDir(t)}
		p.lay(t, crashRow{files: toVersion})
		steps := 0
		crash := func(updates.UpdateStep) error {
			steps++
			if steps == n+1 {
				stopped = true
				return errCrash
			}
			return nil
		}
		var restarts atomic.Int32
		env := onVersion(base, toVersion, p, &restarts)
		env.Test.BeforeUpdateStep = crash
		if err := UpdateRollback(t.Context(), env, fromVersion, nil, io.Discard); err != nil && !errors.Is(err, errCrash) {
			t.Fatalf("update rollback = %v", err)
		}
		_, committed := record(t, env).(*lifecycle.Restore)
		committed = committed || !stopped
		node, start, host := readyAtThePath(t, base, p)
		at, _ := p.at(t)
		want := toVersion
		if committed {
			want = fromVersion
		}
		if at != want || record(t, start) != nil {
			t.Fatalf("ready on %s with %+v left, want %s with no record", at, record(t, start), want)
		}
		p.assertOneVersion(t, at)
		if committed {
			c := client{t: t, c: &http.Client{Transport: &http.Transport{DialContext: host.DialContext, DisableKeepAlives: true}}, base: "http://" + node.Ready().Listeners.HTTP.String()}
			assertRolledBack(t, node, start, c, apiKey)
		}
		stop(node)
	})
	return stopped
}

// readyAtThePath starts the version p.started finds until one start is
// ready, each exec starting the next.
func readyAtThePath(t *testing.T, base Env, p program) (*Node, Env, *fault.Host) {
	t.Helper()
	var restarts atomic.Int32
	for range 4 {
		v, exe := p.started(t)
		env := onVersion(base, v, p, &restarts)
		env.Layout = layoutAt(exe, nil)
		start, host := inMemory(env)
		node, err := Start(t.Context(), start)
		switch {
		case err == nil:
			return node, start, host
		case ExitCode(err) != ExitOK:
			t.Fatalf("start = %v", err)
		}
	}
	t.Fatalf("no start was ready after four")
	return nil, Env{}, nil
}

func assertRolledBack(t *testing.T, n *Node, env Env, c client, apiKey string) {
	t.Helper()
	if !slices.Contains(triggers(ledgerOf(t, env)), archive.BeforeRestore) {
		t.Fatalf("Backups %v, want the before-restore Backup listed", triggers(ledgerOf(t, env)))
	}
	if r := c.admin(apiKey, http.MethodGet, "/api/v1/nodes", ""); r.status != http.StatusUnauthorized {
		t.Fatalf("the API key the rolled back library held = %d, want it replaced", r.status)
	}
	synctest.Wait()
	var subject string
	err := n.lib.Load().db.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		return r.QueryRowContext(ctx, `SELECT subject FROM history_event WHERE kind = ?`, reconciling.RestoredRow.Kind).Scan(&subject)
	})
	var facts reconciling.RestoredFacts
	if err == nil {
		err = json.Unmarshal([]byte(subject), &facts)
	}
	if err != nil || facts.RolledBackFrom != toVersion || facts.RolledBackTo != fromVersion {
		t.Fatalf("Backup restored %+v, %v; want it from %s to %s", facts, err, toVersion, fromVersion)
	}
	s, err := n.stateFile().Read()
	if err != nil || s.Previous != nil {
		t.Fatalf("state %+v, %v; want previous spent", s, err)
	}
}
