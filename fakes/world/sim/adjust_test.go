package sim_test

import (
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/sim"
	"github.com/jatassi/slipstream/fakes/world/sim/movestest"
	"github.com/jatassi/slipstream/fakes/world/sim/simtest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// heat is the adjust Scenario's remux of Heat, the stem its runs are cued
// by, and its TMDB id.
const (
	heat     = "Heat.1995.2160p.UHD.BluRay.REMUX.HEVC.TrueHD.5.1-FKW"
	heatTMDB = "9000301"
)

// adjustWorld is the adjust Scenario launched in the simulation tier.
type adjustWorld struct {
	t *testing.T
	w *sim.World
}

// adjustRow is a Conversion as the Conversions tab lists it.
type adjustRow struct {
	ID     string `json:"id"`
	Action string `json:"action"`
	Stage  string `json:"stage"`
	Target struct {
		Name string `json:"name"`
	} `json:"target"`
	Node *struct {
		Name string `json:"name"`
	} `json:"node"`
	Wait *struct {
		Code  string `json:"code"`
		Plays int    `json:"plays"`
	} `json:"wait"`
}

func (r adjustRow) waits() string {
	if r.Wait == nil {
		return ""
	}
	return r.Wait.Code
}

func (r adjustRow) on() string {
	if r.Node == nil {
		return ""
	}
	return r.Node.Name
}

// launchAdjust launches the adjust Scenario as edit changes it, with conv
// in front of each Node's runner and test runs.
func launchAdjust(t *testing.T, conv *simtest.Conversions, edit func(s *scenario.Scenario), opts ...sim.Option) adjustWorld {
	t.Helper()
	s, err := scenario.Load("adjust")
	if err != nil {
		t.Fatal(err)
	}
	edit(&s)
	return adjustWorld{t: t, w: sim.Launch(t, s, append([]sim.Option{sim.WithWalk(), conv.Option()}, opts...)...)}
}

// target is the Scenario's library Target named name.
func target(s *scenario.Scenario, name string) *scenario.LibraryTarget {
	return &s.Library.Targets[slices.IndexFunc(s.Library.Targets, func(t scenario.LibraryTarget) bool { return t.Name == name })]
}

func (a adjustWorld) call(method, route, body string) []byte {
	a.t.Helper()
	r := a.w.API().Admin("home", method, route, body)
	if r.Status/100 != 2 {
		a.t.Fatalf("%s %s = %d %s, want success", method, route, r.Status, r.Body)
	}
	return []byte(r.Body)
}

// grab adds Heat, searches it, waits for its one Grab to import, and
// returns its Work.
func (a adjustWorld) grab() string {
	a.t.Helper()
	work := decode[struct {
		Work struct {
			ID string `json:"id"`
		} `json:"work"`
	}](a.t, a.call(http.MethodPost, "/api/v1/works", `{"contentType":"movie","key":"`+heatTMDB+`","preset":"all"}`)).Work.ID
	simtest.Search(a.t, a.w, work)
	simtest.ExpectImported(a.t, simtest.Await(a.t, a.w))
	return work
}

// rows are work's Conversions in every band of the Conversions tab.
func (a adjustWorld) rows(work string) []adjustRow {
	a.t.Helper()
	l := decode[struct {
		Attention  []adjustRow `json:"attention"`
		Converting []adjustRow `json:"converting"`
		Next       []struct {
			Rows []json.RawMessage `json:"rows"`
		} `json:"next"`
	}](a.t, a.call(http.MethodGet, "/api/v1/conversions?work="+work, ""))
	rows := slices.Concat(l.Attention, l.Converting)
	for _, lane := range l.Next {
		for _, raw := range lane.Rows {
			rows = append(rows, decode[adjustRow](a.t, raw))
		}
	}
	return rows
}

// await waits in fake time until work's Conversions are as ok says.
func (a adjustWorld) await(work, what string, ok func([]adjustRow) bool) []adjustRow {
	a.t.Helper()
	var rows []adjustRow
	for range simtest.Settled / time.Second {
		if rows = a.rows(work); ok(rows) {
			return rows
		}
		time.Sleep(time.Second)
	}
	a.t.Fatalf("the Conversions are %+v after %s, want %s", rows, simtest.Settled, what)
	return nil
}

// of is the row of rows with action for the Target named target.
func of(rows []adjustRow, action, target string) (adjustRow, bool) {
	i := slices.IndexFunc(rows, func(r adjustRow) bool { return r.Action == action && r.Target.Name == target })
	if i < 0 {
		return adjustRow{}, false
	}
	return rows[i], true
}

// cells are work's cells by Target name, each with its file's path.
func (a adjustWorld) cells(work string) map[string]string {
	a.t.Helper()
	out := map[string]string{}
	for _, c := range decode[struct {
		Cells []convCell `json:"cells"`
	}](a.t, a.call(http.MethodGet, "/api/v1/works/"+work+"/cells", "")).Cells {
		if c.File != nil {
			out[c.TargetName] = c.File.Path
		}
	}
	return out
}

// TestALandingQueuesOneAdjustmentAndTheMadeFromWaits: Heat's remux lands
// in 2160p HDR and 1080p Dub, one adjustment of it runs for 2160p HDR,
// the higher Target with choices, and 720p mobile, made from 2160p HDR,
// waits for it.
func TestALandingQueuesOneAdjustmentAndTheMadeFromWaits(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		edit func(s *scenario.Scenario)
	}{
		{"1080p Dub has no choices", func(*scenario.Scenario) {}},
		{"1080p Dub has choices too", func(s *scenario.Scenario) {
			target(s, "1080p Dub").Steps = &scenario.LibrarySteps{AddAC3: true}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				conv := simtest.NewConversions()
				conv.Cue(heat, simtest.Hold)
				a := launchAdjust(t, conv, tc.edit)
				work := a.grab()
				if c := a.cells(work); c["2160p HDR"] == "" || c["1080p Dub"] != c["2160p HDR"] {
					t.Fatalf("cells = %v, want Heat's remux in 2160p HDR and 1080p Dub", c)
				}
				rows := a.await(work, "the adjustment runs and 720p mobile waits for it", func(rows []adjustRow) bool {
					adj, ok := of(rows, "adjust", "2160p HDR")
					made, queued := of(rows, "make", "720p mobile")
					return ok && adj.Stage == "running" && queued && made.Stage == "queued" && made.waits() == "source_steps"
				})
				if n := len(slices.DeleteFunc(rows, func(r adjustRow) bool { return r.Action != "adjust" })); n != 1 {
					t.Errorf("%d adjustments, want 1", n)
				}
				conv.Release(heat)
			})
		})
	}
}

// TestANodeWhoseAdjustTestRunFailsTakesNone: Heat's adjustment runs on
// den when home's test run of its step key fails: adjust's, or for a
// Profile 7 remux, adjust_dv7's on a home without mkvmerge.
func TestANodeWhoseAdjustTestRunFailsTakesNone(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		home    simtest.Adjusts
		profile *media.DolbyVision
		step    string
		err     string
	}{
		{"adjust fails", simtest.NoAdjust, nil, "adjust", "Conversion failed!"},
		{"no mkvmerge for a Profile 7 remux", simtest.NoMKVMerge, &media.DolbyVision{Profile: 7, Level: 6, Compatibility: 6}, "adjust_dv7", converting.MKVMergeMissing},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			synctest.Test(t, func(t *testing.T) {
				conv := simtest.NewConversions()
				conv.Cue(heat, simtest.Hold)
				conv.Adjusts("home", tc.home)
				opts := []sim.Option{}
				if tc.profile != nil {
					opts = append(opts, sim.Edit(func(_ string, e *node.Env) { e.Media = dolbyVision{e.Media, *tc.profile} }))
				}
				a := launchAdjust(t, conv, func(s *scenario.Scenario) {
					s.Nodes = append(s.Nodes, scenario.Node{Name: "den", Setup: scenario.SetupJoin, Roles: []role.Name{role.Converting}})
					target(s, "2160p HDR").Steps.DV7To81 = tc.profile != nil
				}, opts...)
				if err := os.MkdirAll(a.w.Node("den").DataDir().Resolve(converting.DefaultSettings().Scratch), 0o700); err != nil {
					t.Fatal(err)
				}
				work := a.grab()
				a.await(work, "the adjustment runs on den", func(rows []adjustRow) bool {
					adj, ok := of(rows, "adjust", "2160p HDR")
					return ok && adj.Stage == "running" && adj.on() == "den"
				})
				simtest.Eventually(t, "home's "+tc.step+" test run failed with "+tc.err, func() bool {
					return a.failed("home", tc.step) == tc.err
				})
				conv.Release(heat)
			})
		})
	}
}

// failed is the error of the Node named name's failed test run of step,
// "" while none failed.
func (a adjustWorld) failed(name, step string) string {
	a.t.Helper()
	var err string
	q := `SELECT coalesce(max(p.error), '') FROM conversions_proof p JOIN nodes_node n ON n.id = p.node_id
		WHERE n.name = ? AND p.shape = ? AND p.class = 'any' AND p.failed_at IS NOT NULL`
	if e := a.w.Node("home").Half().Library.QueryRowContext(a.t.Context(), q, name, step).Scan(&err); e != nil {
		a.t.Fatal(e)
	}
	return err
}

// dolbyVision reads each 2160p HEVC video without Dolby Vision, Heat's
// remux, as HEVC carrying dv.
type dolbyVision struct {
	media.Prober
	dv media.DolbyVision
}

func (d dolbyVision) Probe(ctx context.Context, name string) (media.Record, error) {
	r, err := d.Prober.Probe(ctx, name)
	if err == nil && r.Height == 2160 && r.DolbyVision == nil {
		r.Codec, r.DolbyVision = "hevc", &d.dv
	}
	return r, err
}

// TestAnAdoptedFileIsNotAdjustedOnItsOwn: Heat's remux, found in the movies root
// rather than grabbed, fills 2160p HDR and is never adjusted on its own.
func TestAnAdoptedFileIsNotAdjustedOnItsOwn(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		a := launchAdjust(t, simtest.NewConversions(), func(s *scenario.Scenario) {
			s.Library.Folders = []scenario.LibraryFolder{{Folder: "movies", Files: []scenario.MediaFile{{
				Path:  "Heat (1995) {tmdb-9000301}/" + heat + ".mkv",
				Video: scenario.MediaVideo{Width: 3840, Height: 2160, Seconds: 6, HDR: "sdr"},
				Audio: []scenario.MediaAudio{{Codec: "truehd", Channels: 6, Language: "eng", Default: true}, {Codec: "ac3", Channels: 6, Language: "fra"}},
			}}}}
		})
		work := subWorld{t: t, w: a.w, at: "home"}.work("Heat")
		simtest.Eventually(t, "Heat's remux fills 2160p HDR", func() bool { return a.cells(work)["2160p HDR"] != "" })
		time.Sleep(4 * conversions.DefaultTimings().Pass)
		if rows := a.rows(work); slices.ContainsFunc(rows, func(r adjustRow) bool { return r.Action == "adjust" }) {
			t.Errorf("Conversions = %+v, want no adjustment", rows)
		}
	})
}

// TestAnAdjustmentLandsOnceItsOriginalIsFree: Heat's adjustment waits
// checking while a Plex plays the original, then replaces it in 2160p HDR
// and 1080p Dub with an MKV, as TrueHD stays MKV, that has the stereo
// track, and 720p mobile, which waited for it, is made from it.
func TestAnAdjustmentLandsOnceItsOriginalIsFree(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(heat, simtest.Hold)
		a := launchAdjust(t, conv, func(*scenario.Scenario) {})
		work := a.grab()
		original := a.fileAt(a.cells(work)["2160p HDR"])
		a.await(work, "the adjustment runs", func(rows []adjustRow) bool {
			adj, ok := of(rows, "adjust", "2160p HDR")
			return ok && adj.Stage == "running"
		})
		stop := a.play(original)
		conv.Release(heat)
		var waiting adjustRow
		a.await(work, "the adjustment waits for the play", func(rows []adjustRow) bool {
			adj, ok := of(rows, "adjust", "2160p HDR")
			waiting = adj
			return ok && adj.Stage == "checking" && adj.waits() == "playing"
		})
		if waiting.Wait.Plays != 1 {
			t.Errorf("the adjustment waits for %d plays, want 1", waiting.Wait.Plays)
		}
		stop()
		a.await(work, "every Conversion done", func(rows []adjustRow) bool { return len(rows) == 0 })
		cells := a.cells(work)
		adjusted := a.fileAt(cells["2160p HDR"])
		if adjusted == original || a.fileAt(cells["1080p Dub"]) != adjusted || path.Ext(cells["2160p HDR"]) != ".mkv" {
			t.Fatalf("cells = %v, want one adjusted MKV in 2160p HDR and 1080p Dub", cells)
		}
		var originals, made int
		var probe string
		a.query(`SELECT count(*) FROM files_file WHERE id = ?`, []any{original}, &originals)
		a.query(`SELECT count(*) FROM files_file WHERE derived_from_file_id = ? AND path = ?`, []any{adjusted, cells["720p mobile"]}, &made)
		a.query(`SELECT probe FROM files_file WHERE id = ?`, []any{adjusted}, &probe)
		if originals != 0 || made != 1 {
			t.Errorf("%d originals left and %d 720p mobile files made from the adjusted file, want 0 and 1", originals, made)
		}
		rec := decode[media.Record](t, []byte(probe))
		if !slices.ContainsFunc(rec.Audio, func(au media.Audio) bool { return au.Channels == 2 && au.Title == encode.StereoTitle }) {
			t.Errorf("the adjusted file's audio = %+v, want the stereo track", rec.Audio)
		}
	})
}

// TestAFailedAdjustmentFreesTheMadeFrom: Heat's adjustment fails on an
// unreadable original, which stays in 2160p HDR, and 720p mobile is made
// from the original.
func TestAFailedAdjustmentFreesTheMadeFrom(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(heat, simtest.SourceFault(converting.Unreadable))
		a := launchAdjust(t, conv, func(*scenario.Scenario) {})
		work := a.grab()
		original := a.fileAt(a.cells(work)["2160p HDR"])
		a.await(work, "the adjustment failed and 720p mobile made", func(rows []adjustRow) bool {
			adj, ok := of(rows, "adjust", "2160p HDR")
			return len(rows) == 1 && ok && adj.Stage == "failed"
		})
		cells := a.cells(work)
		var made int
		a.query(`SELECT count(*) FROM files_file WHERE derived_from_file_id = ? AND path = ?`, []any{original, cells["720p mobile"]}, &made)
		if a.fileAt(cells["2160p HDR"]) != original || made != 1 {
			t.Errorf("cells = %v with %d 720p mobile files made from the original, want the original kept and one", cells, made)
		}
	})
}

// fileAt is the id of the library file at path.
func (a adjustWorld) fileAt(rel string) storage.UUID {
	a.t.Helper()
	var id storage.UUID
	a.query(`SELECT id FROM files_file WHERE path = ?`, []any{rel}, &id)
	return id
}

// play has a Plex on home play file until the returned stop.
func (a adjustWorld) play(file storage.UUID) (stop func()) {
	a.t.Helper()
	server, now := storage.NewUUID(), storage.FromTime(time.Now())
	a.exec(`INSERT INTO mediaservers_server (id, kind, name, address, identity, version, reaching_node_id, secrets_sealed, created_at, updated_at)
		SELECT ?, 'plex', 'Living room Plex', 'http://192.0.2.10:32400', 'plex-1', '1.41', id, x'00', ?, ? FROM nodes_node WHERE name = 'home'`, server, now, now)
	a.exec(`INSERT INTO mediaservers_play (server_id, id, session_key, file_id, server_path, path_key, player_key, player, platform, product, user_name, decision, video, audio, subtitles, started_at, last_seen_at)
		SELECT ?, ?, 'session-1', id, path, path, '', 'Living room', '', 'Plex Web', 'ada', 'direct_play', 'direct', 'direct', 'none', ?, ? FROM files_file WHERE id = ?`,
		server, storage.NewUUID(), now, now, file)
	return func() { a.exec(`DELETE FROM mediaservers_play WHERE server_id = ?`, server) }
}

func (a adjustWorld) exec(q string, args ...any) {
	a.t.Helper()
	err := a.w.Node("home").Half().Library.Write(a.t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := tx.ExecContext(ctx, q, args...)
		return err
	})
	if err != nil {
		a.t.Fatal(err)
	}
}

func (a adjustWorld) query(q string, args []any, dest ...any) {
	a.t.Helper()
	if err := a.w.Node("home").Half().Library.QueryRowContext(a.t.Context(), q, args...).Scan(dest...); err != nil {
		a.t.Fatalf("%s: %v", q, err)
	}
}

// TestAMoveMidAdjustmentEndsAndTheAdjustmentLandsAtItsNewRoot: Heat moves
// to movies-b while its adjustment runs, and the adjustment lands during
// the Move's place: the Move ends done, the adjusted file fills 2160p HDR
// in movies-b, and 720p mobile, which waited, is made from it.
func TestAMoveMidAdjustmentEndsAndTheAdjustmentLandsAtItsNewRoot(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(heat, simtest.Hold)
		pause := movestest.PauseAt("place_file")
		a := launchAdjust(t, conv, func(s *scenario.Scenario) {
			s.Library.Roots = append(s.Library.Roots, scenario.LibraryRoot{ContentType: "movie", Folder: "movies-b"})
		}, pause.Option())
		work := a.grab()
		original := a.fileAt(a.cells(work)["2160p HDR"])
		a.await(work, "the adjustment runs", func(rows []adjustRow) bool {
			adj, ok := of(rows, "adjust", "2160p HDR")
			return ok && adj.Stage == "running"
		})
		batch, to := a.move(work, "movies-b")
		pause.Reached(t)
		conv.Release(heat)
		a.await(work, "the adjustment lands", func(rows []adjustRow) bool {
			_, ok := of(rows, "adjust", "2160p HDR")
			return !ok
		})
		pause.Resume()
		var unit moves.View
		simtest.Eventually(t, "the Move ends", func() bool {
			_, units, err := a.w.Node("home").Half().Moves.Get(t.Context(), batch, -1, 10)
			if err != nil || len(units) != 1 {
				return false
			}
			unit = units[0]
			return unit.Phase == moves.PhaseDone || unit.Phase == moves.PhaseFailed
		})
		if unit.Phase != moves.PhaseDone {
			t.Fatalf("the Move ended %s %+v, want done", unit.Phase, unit.Failure)
		}
		a.await(work, "every Conversion done", func(rows []adjustRow) bool { return len(rows) == 0 })
		cells := a.cells(work)
		adjusted := a.fileAt(cells["2160p HDR"])
		var moved, made int
		a.query(`SELECT count(*) FROM files_file WHERE id = ? AND root_id = ?`, []any{adjusted, to}, &moved)
		a.query(`SELECT count(*) FROM files_file WHERE derived_from_file_id = ? AND path = ?`, []any{adjusted, cells["720p mobile"]}, &made)
		if adjusted == original || moved != 1 || made != 1 {
			t.Errorf("cells = %v with the 2160p HDR file in movies-b %d times and %d 720p mobile files made from it, want the adjusted file, 1 and 1", cells, moved, made)
		}
	})
}

// move starts work's Move to the root in folder, answering its batch and
// the root.
func (a adjustWorld) move(work, folder string) (batch moves.BatchID, to roots.ID) {
	a.t.Helper()
	to = roots.ID{UUID: a.uuid(a.root(folder).ID)}
	m := a.w.Node("home").Half().Moves
	plan, err := m.Preview(a.t.Context(), moves.Ask{Origin: moves.OriginWork, Works: []moves.WorkTo{{Work: works.WorkID{UUID: a.uuid(work)}, To: to}}})
	if err != nil || plan.Movable() != 1 {
		a.t.Fatalf("the preview is %+v (%v), want Heat moving", plan.Units, err)
	}
	started, err := m.Start(a.t.Context(), identity.Admin{}, plan.Token, 1)
	if err != nil {
		a.t.Fatal(err)
	}
	return started.Batch, to
}

func (a adjustWorld) uuid(s string) storage.UUID {
	a.t.Helper()
	id, err := storage.ParseUUID(s)
	if err != nil {
		a.t.Fatal(err)
	}
	return id
}

// TestARestoreBeforeTheSwapAdjustsNothingTwice: home is restored in place
// from a Backup taken while Heat's adjustment ran, after the adjustment
// landed. The restored adjustment never runs again and no other queues,
// every Conversion ends, each of Heat's file rows names bytes on disk, and
// 2160p HDR and 1080p Dub keep the adjusted file at its name.
func TestARestoreBeforeTheSwapAdjustsNothingTwice(t *testing.T) {
	t.Parallel()
	synctest.Test(t, func(t *testing.T) {
		conv := simtest.NewConversions()
		conv.Cue(heat, simtest.Hold)
		a := launchAdjust(t, conv, func(*scenario.Scenario) {})
		work := a.grab()
		a.await(work, "the adjustment runs", func(rows []adjustRow) bool {
			adj, ok := of(rows, "adjust", "2160p HDR")
			return ok && adj.Stage == "running"
		})
		home := a.w.Node("home")
		backup := home.Backup(t.Context())
		api := a.w.API()
		passphrase := decode[struct {
			Passphrase string `json:"passphrase"`
		}](t, []byte(api.Signed("home", api.SignIn("home"), http.MethodGet, "/api/v1/backups/passphrase", "").Body)).Passphrase
		conv.Release(heat)
		a.await(work, "every Conversion done", func(rows []adjustRow) bool { return len(rows) == 0 })
		adjusted := a.cells(work)["2160p HDR"]
		home.Restore(t.Context(), backup, passphrase)
		a.await(work, "the restored Conversions end", func(rows []adjustRow) bool { return len(rows) == 0 })
		time.Sleep(4 * conversions.DefaultTimings().Pass)
		var adjusts, open int
		a.query(`SELECT count(*), count(*) FILTER (WHERE stage NOT IN ('done', 'failed', 'canceled')) FROM conversions_conversion WHERE work_id = ? AND action = 'adjust'`,
			[]any{a.uuid(work)}, &adjusts, &open)
		if adjusts != 1 || open != 0 {
			t.Errorf("%d adjustments, %d open, want the restored one ended", adjusts, open)
		}
		movies := a.root("movies").Path
		for _, rel := range a.paths(work) {
			if _, err := os.Stat(filepath.Join(movies, filepath.FromSlash(rel))); err != nil {
				t.Errorf("Heat's row of %s names no file on disk: %v", rel, err)
			}
		}
		if c := a.cells(work); adjusted == "" || c["2160p HDR"] != adjusted || c["1080p Dub"] != adjusted {
			t.Errorf("cells = %v, want %q in 2160p HDR and 1080p Dub", c, adjusted)
		}
	})
}

// root is the root in folder.
func (a adjustWorld) root(folder string) simtest.RootRow {
	a.t.Helper()
	for _, r := range simtest.Decode[struct {
		Roots []simtest.RootRow `json:"roots"`
	}](a.t, "listRoots", a.w.API().Admin("home", http.MethodGet, "/api/v1/roots", "")).Roots {
		if path.Base(filepath.ToSlash(r.Path)) == folder {
			return r
		}
	}
	a.t.Fatalf("no root in %s", folder)
	return simtest.RootRow{}
}

// paths are the paths of work's file rows.
func (a adjustWorld) paths(work string) []string {
	a.t.Helper()
	var list string
	a.query(`SELECT json_group_array(path) FROM files_file WHERE work_id = ?`, []any{a.uuid(work)}, &list)
	return decode[[]string](a.t, []byte(list))
}
