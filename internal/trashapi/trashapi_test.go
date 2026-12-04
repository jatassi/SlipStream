package trashapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/history/entry/entrytest"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/trashapi"
	"github.com/jatassi/slipstream/internal/works"
)

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

// scheduler starts every run as run 7, or refuses it with err, and keeps
// the check's cadence and the tasks asked to run soon.
type scheduler struct {
	cadence setting.Stored[int64]
	err     error
	soon    []tasks.TaskID
}

func (s *scheduler) EveryIn(context.Context, storage.Reader[storage.Library], tasks.TaskID) (*int64, error) {
	return s.cadence.Override(), nil
}

func (s *scheduler) SetCadence(_ context.Context, _ tasks.TaskID, v setting.Stored[int64]) error {
	s.cadence = v
	return nil
}

func (s *scheduler) Start(context.Context, tasks.Start) (tasks.Started, error) {
	return tasks.Started{Run: 7}, s.err
}

func (s *scheduler) Soon(id tasks.TaskID) { s.soon = append(s.soon, id) }

type guides struct{ t *trash.Trash }

func (g guides) Trash() (*trash.Trash, bool) { return g.t, true }

// serve is the trash API over a library whose fixture type reads Radarr's
// data, against the bundled snapshot.
func serve(t *testing.T) (o *ownertest.Owner, profile string) {
	t.Helper()
	o, profile, _ = serveWith(t)
	return o, profile
}

func serveWith(t *testing.T) (o *ownertest.Owner, profile string, s *scheduler) {
	t.Helper()
	s = &scheduler{}
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), works.Schema(), targets.Schema(), roots.Schema(),
		downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), naming.Schema(), conversions.Schema(), mediaservers.Schema(), trash.Schema())
	fx := contenttypetest.New()
	w, err := works.Open(t.Context(), works.Config{
		Library: lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	})
	if err != nil {
		t.Fatal(err)
	}
	goals, err := targets.Open(t.Context(), targets.Config{
		Library: lib, Works: w, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx}, Changed: discard[targets.Changed]{},
		Subtitled: func(works.TypeID) bool { return false },
	})
	if err != nil {
		t.Fatal(err)
	}
	names := naming.New(naming.Config{Library: lib, Facets: map[works.TypeID]naming.Facet{contenttypetest.ID: fx}, Describe: w.Describe, Budget: roots.SmallestBudget, Changed: discard[naming.Changed]{}})
	types := map[works.TypeID]formats.Dialect{contenttypetest.ID: formats.Radarr}
	shelf, err := files.Open(t.Context(), files.Config{
		Library: lib, Targets: goals, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: func(role.NodeID) bool { return true }}},
		Naming: names, TRaSH: types, Today: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	g := guides{trash.New(trash.Config{
		Library: lib, Files: shelf, Naming: names, Types: types,
		History: entrytest.Ignored("trash", trash.Entries()), Changed: discard[trash.Changed]{}, Tasks: s,
	})}
	o = ownertest.Serve(t, lib, func(r *api.Router) { trashapi.Routes(r, g) })
	ps, err := goals.ListProfiles(t.Context(), identity.Admin{})
	if err != nil {
		t.Fatal(err)
	}
	return o, ps[0].ID.String(), s
}

// TestAddingAQualityProfileOverTheAPI adds TRaSH Guides' recommended
// Radarr quality profile, then refuses it again and one the snapshot
// lacks with the spec's sentences.
func TestAddingAQualityProfileOverTheAPI(t *testing.T) {
	o, profile := serve(t)
	id := trash.Recommended(trash.Radarr)
	status, body := o.Call(t, http.MethodGet, "/api/v1/trash-guides/quality-profiles?app=radarr", "")
	if status != http.StatusOK || !strings.Contains(body, `"trashId":"`+id+`"`) || !strings.Contains(body, `"recommended":true,"scoreSet":"default"`) {
		t.Fatalf("listing Radarr's quality profiles answered %d %s", status, body)
	}
	add := `{"app":"radarr","qualityProfile":"` + id + `","groups":[],"optional":[],"profiles":["` + profile + `"]}`
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/targets", add)
	var added struct {
		Target struct{ ID, Name string }
	}
	if err := json.Unmarshal([]byte(body), &added); status != http.StatusOK || err != nil {
		t.Fatalf("adding it answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/targets", add)
	if want := "It's the Target " + added.Target.Name + ". Edit it there."; status != http.StatusConflict || !strings.Contains(body, `"already_tracked"`) || !strings.Contains(body, want) {
		t.Fatalf("adding it again answered %d %s, want already_tracked saying %q", status, body, want)
	}
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/targets", strings.Replace(add, id, "nope", 1))
	if status != http.StatusUnprocessableEntity || !strings.Contains(body, `"trash_not_in_snapshot"`) || !strings.Contains(body, "SlipStream reads TRaSH Guides again at its next check.") {
		t.Fatalf("adding a quality profile the snapshot lacks answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodGet, "/api/v1/trash-guides/tracking?target="+added.Target.ID, "")
	if status != http.StatusOK || strings.Count(body, `"kind":"target"`) != 1 || strings.Contains(body, `"kind":"format"`) ||
		!strings.Contains(body, `"scoreSet":"default","newChoices":[]`) {
		t.Fatalf("the Target's mark answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodGet, "/api/v1/trash-guides", "")
	if status != http.StatusOK || !strings.Contains(body, `"targets":1`) || !strings.Contains(body, `"reviews":0`) || !strings.Contains(body, `"newChoices":0`) ||
		!strings.Contains(body, `"apps":[{"contentType":"`+string(contenttypetest.ID)+`","app":"radarr"}]`) {
		t.Fatalf("the state answered %d %s", status, body)
	}
}

// TestTheCheckOverTheAPI: the section reads and changes its settings, and
// Check now answers the run it started, or why it started none.
func TestTheCheckOverTheAPI(t *testing.T) {
	o, _, s := serveWith(t)
	status, body := o.Call(t, http.MethodGet, "/api/v1/trash-guides", "")
	if status != http.StatusOK || !strings.Contains(body, `"failure":null`) || !strings.Contains(body, `"behind":false`) ||
		!strings.Contains(body, `"key":"trash.take"`) || !strings.Contains(body, `"key":"tasks.trash-check.cadence"`) {
		t.Fatalf("the state answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodPatch, "/api/v1/trash-guides/settings", `{"values":{"trash.take":"review"}}`)
	if status != http.StatusOK || !strings.Contains(body, `"value":"review"`) {
		t.Fatalf("changing the setting answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodPatch, "/api/v1/trash-guides/settings", `{"values":{"trash.when":"ask"}}`)
	if status != http.StatusUnprocessableEntity || !strings.Contains(body, `"unknown_setting"`) {
		t.Fatalf("changing an unknown setting answered %d %s", status, body)
	}
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/check", "")
	if status != http.StatusAccepted || strings.TrimSpace(body) != `{"runId":7}` {
		t.Fatalf("Check now answered %d %s", status, body)
	}
	s.err = tasks.ErrUnknownTask
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/check", "")
	if status != http.StatusConflict || !strings.Contains(body, `"trash_check_off"`) {
		t.Fatalf("Check now while the check isn't listed answered %d %s", status, body)
	}
	s.err = &tasks.ErrRunning{Since: time.Now()}
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/check", "")
	if status != http.StatusConflict || !strings.Contains(body, `"trash_check_running"`) {
		t.Fatalf("Check now while it runs answered %d %s", status, body)
	}
}

// TestFirstRunRunsTheCheck: Continue on first-run setup's TRaSH Guides
// step runs the check once it saves, and its preview runs none.
func TestFirstRunRunsTheCheck(t *testing.T) {
	o, _, s := serveWith(t)
	save := `{"rows":[{"contentType":"` + string(contenttypetest.ID) + `","qualityProfile":"` + trash.Recommended(trash.Radarr) + `"}]}`
	status, body := o.Call(t, http.MethodPost, "/api/v1/trash-guides/first-run?preview=true", save)
	if status != http.StatusOK || len(s.soon) != 0 {
		t.Fatalf("the preview answered %d %s and asked for %v", status, body, s.soon)
	}
	status, body = o.Call(t, http.MethodPost, "/api/v1/trash-guides/first-run", save)
	if status != http.StatusOK || len(s.soon) != 1 || s.soon[0] != trash.TaskID {
		t.Fatalf("Continue answered %d %s and asked for %v, want the check", status, body, s.soon)
	}
}
