package targetsapi_test

import (
	"context"
	"encoding/json"
	"github.com/jatassi/slipstream/internal/converting"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"log/slog"
	"net/http"
	"regexp"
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
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodes/nodestest"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/roots/rootstest"
	"github.com/jatassi/slipstream/internal/secret"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storage/storagetest"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/targetsapi"
	"github.com/jatassi/slipstream/internal/works"
)

type published struct{ n int }

func (p *published) Publish(context.Context, targets.Changed) { p.n++ }

type goals struct {
	t *targets.Targets
	f *files.Files
	c *conversions.Conversions
	n *nodes.Service
}

func (g goals) Targets() (*targets.Targets, bool) { return g.t, true }

func (g goals) Files() (*files.Files, bool) { return g.f, true }

func (g goals) Conversions() (*conversions.Conversions, bool) { return g.c, true }

func (g goals) Nodes() (*nodes.Service, bool) { return g.n, true }

func (goals) RequestedWorks() map[works.WorkID]bool { return nil }

func (goals) MediaServers() (mediaservers.Service, bool) { return nil, false }

// noSteps is a whole Target body's fields for no After download choices
// on a library with no Media Server.
const noSteps = `"steps":null,"stepsVersion":null,"stepsView":{"advice":{"works":0,"surroundOnlyLossless":0,"transcodedPlays":null,"suggest":null},` +
	`"staysMkv":0,"olderFiles":0,"notAdjusted":0,"adjustedFiles":0,"noNode":false,"mkvmergeMissing":[],"dolbyVision7Proved":false},`

type served struct {
	*ownertest.Owner
	lib     *storage.DB[storage.Library]
	changed *published
	works   *works.Works
	fx      *contenttypetest.Fixture
	files   *files.Files
	// subtitled is whether the fixture type takes subtitle languages.
	subtitled *bool
	// starter and fixture are the ids of the starter Target and the
	// fixture type's default Profile, which Open made.
	starter, fixture string
}

type discard[T any] struct{}

func (discard[T]) Publish(context.Context, T) {}

func serve(t *testing.T) *served {
	t.Helper()
	lib := storagetest.Library(t, secret.Schema(), identity.Schema(), nodes.Schema(), role.LibrarySchema(), works.Schema(), targets.Schema(), roots.Schema(), downloadclients.Schema(), grabs.Schema(), indexers.Schema(), files.Schema(), naming.Schema(), conversions.Schema())
	fx := contenttypetest.New()
	w, err := works.Open(t.Context(), works.Config{
		Library: lib, Catalogs: map[works.TypeID]works.Catalog{contenttypetest.ID: fx}, Source: fx.Source(), Artwork: fx,
		Changed: discard[works.Changed]{}, TypesChanged: discard[works.ContentTypesChanged]{},
	})
	if err != nil {
		t.Fatal(err)
	}
	changed := &published{}
	subtitled := true
	svc, err := targets.Open(t.Context(), targets.Config{
		Library: lib, Works: w, Types: map[works.TypeID]targets.Facet{contenttypetest.ID: fx}, Changed: changed,
		Subtitled: func(works.TypeID) bool { return subtitled },
	})
	if err != nil {
		t.Fatal(err)
	}
	if changed.n != 1 {
		t.Fatalf("Open on a fresh library published %d times, want once", changed.n)
	}
	changed.n = 0
	shelf, err := files.Open(t.Context(), files.Config{
		Library: lib, Targets: svc, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: func(role.NodeID) bool { return true }}}, Naming: naming.New(naming.Config{Facets: map[works.TypeID]naming.Facet{contenttypetest.ID: fx}}), Today: time.Now,
	})
	if err != nil {
		t.Fatal(err)
	}
	runs := converting.Def.Serve(
		func(context.Context, storage.Reader[storage.Library], role.NodeID) (*cv1.Intent, error) {
			return &cv1.Intent{}, nil
		},
		func(context.Context, *storage.Tx[storage.Library], role.NodeID, *cv1.Result) error { return nil },
	)
	roster, err := nodes.Open(t.Context(), nodes.Config{Library: lib, Name: "home", Owners: nodestest.Unowned(), Served: []role.Served{runs}, Log: slog.New(slog.DiscardHandler)})
	if err != nil {
		t.Fatal(err)
	}
	converts := conversions.New(conversions.Config{
		Library: lib, Files: shelf, Moves: moves.FilesHooks{}, Board: roster.Board,
		Control: func() *role.Control[*cv1.Intent, *cv1.Facts, *cv1.Result] { return runs },
	})
	g := goals{svc, shelf, converts, roster}
	s := &served{Owner: ownertest.Serve(t, lib, func(r *api.Router) { targetsapi.Routes(r, g) }), lib: lib, changed: changed, works: w, fx: fx, files: shelf, subtitled: &subtitled}
	_, body := s.Call(t, http.MethodGet, "/api/v1/targets", "")
	s.starter = ownertest.FirstID(body)
	_, body = s.Call(t, http.MethodGet, "/api/v1/profiles", "")
	s.fixture = ownertest.FirstID(body)
	return s
}

// starterRules is the starter Target's rules on the wire.
const starterRules = `"tiers":[["bluray-1080p","remux-1080p"],["hdtv-1080p","webrip-1080p","webdl-1080p"],["bluray-720p"],["hdtv-720p","webrip-720p","webdl-720p"]],` +
	`"cutoff":"bluray-1080p","filters":[],"sizes":[{"quality":"bluray-1080p","min":50.8,"max":null},{"quality":"remux-1080p","min":102,"max":null},` +
	`{"quality":"hdtv-1080p","min":33.8,"max":null},{"quality":"webrip-1080p","min":12.5,"max":null},{"quality":"webdl-1080p","min":12.5,"max":null},` +
	`{"quality":"bluray-720p","min":25.7,"max":null},{"quality":"hdtv-720p","min":17.1,"max":null},{"quality":"webrip-720p","min":12.5,"max":null},` +
	`{"quality":"webdl-720p","min":12.5,"max":null}]` + unscored

// unscored is the scores and propers setting of a Target made with
// neither.
const unscored = `,"scores":{"formats":[],"minimum":0,"upgradeUntil":0,"increment":1},"propers":"prefer_and_upgrade"`

// profileBody is a createProfile body for Profile name of the fixture
// type holding the Targets with ids, downloaded.
func profileBody(name string, ids ...string) string {
	var entries []string
	for _, id := range ids {
		entries = append(entries, `{"targetId":"`+id+`","sourcing":"download"}`)
	}
	return `{"name":"` + name + `","contentType":"fixture","targets":[` + strings.Join(entries, ",") + `],"editions":{"kind":"any"},"languages":[]}`
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

var times = regexp.MustCompile(`"\d{4}-\d{2}-\d{2}T[0-9:.]+Z"`)

// get compares the reply to a GET of path with want, in which each @name
// stands for the id ids names.
func get(t *testing.T, s *served, path, want string, ids map[string]string) {
	t.Helper()
	for name, id := range ids {
		want = strings.ReplaceAll(want, "@"+name, id)
	}
	code, got := s.Call(t, http.MethodGet, path, "")
	if got = times.ReplaceAllString(strings.TrimSuffix(got, "\n"), `"T"`); code != http.StatusOK || got != want {
		t.Fatalf("GET %s = %d\n%s\nwant 200\n%s", path, code, got, want)
	}
}

const (
	hdBody = `{"name":"HD","tiers":[["bluray-1080p","remux-1080p"],["webdl-1080p","webrip-1080p"]],"cutoff":"remux-1080p",` +
		`"filters":[{"attribute":"language","mode":"not","values":["deu"]},{"attribute":"hdr","mode":"only","values":["SDR","HDR10"]}],` +
		`"sizes":[{"quality":"webdl-1080p","min":10,"max":40}]}`
	hdRules = `"tiers":[["bluray-1080p","remux-1080p"],["webdl-1080p","webrip-1080p"]],"cutoff":"bluray-1080p",` +
		`"filters":[{"attribute":"hdr","mode":"only","values":["SDR","HDR10"]},{"attribute":"language","mode":"not","values":["de"]}],` +
		`"sizes":[{"quality":"bluray-1080p","min":50.8,"max":null},{"quality":"remux-1080p","min":102,"max":null},` +
		`{"quality":"webdl-1080p","min":10,"max":40},{"quality":"webrip-1080p","min":12.5,"max":null}]` + unscored
	webBody = `{"name":"Web","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p",` +
		`"filters":[{"attribute":"hdr","mode":"only","values":["SDR"]},{"attribute":"language","mode":"not","values":["de","fr"]}],` +
		`"sizes":[{"quality":"webdl-1080p","min":12,"max":30}]}`
	webRules = `"tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p",` +
		`"filters":[{"attribute":"hdr","mode":"only","values":["SDR"]},{"attribute":"language","mode":"not","values":["de","fr"]}],` +
		`"sizes":[{"quality":"webdl-1080p","min":12,"max":30}]` + unscored
)

func TestTargetsAreCreatedReadDuplicatedAndDeletedWithTheirRules(t *testing.T) {
	s := serve(t)
	ids := map[string]string{"starter": s.starter, "fixture": s.fixture}
	_, body := s.Call(t, http.MethodPost, "/api/v1/targets", hdBody)
	ids["hd"] = ownertest.FirstID(body)
	get(t, s, "/api/v1/targets/"+ids["hd"],
		`{"id":"@hd","name":"HD",`+hdRules+`,"holdSeconds":0,"profiles":[],"contains":[],"conversion":null,"defaultKbps":3495,`+noSteps+`"createdAt":"T"}`, ids)
	_, body = s.Call(t, http.MethodPost, "/api/v1/targets", webBody)
	ids["web"] = ownertest.FirstID(body)
	get(t, s, "/api/v1/targets/"+ids["web"],
		`{"id":"@web","name":"Web",`+webRules+`,"holdSeconds":0,"profiles":[],"contains":[],"conversion":null,"defaultKbps":2936,`+noSteps+`"createdAt":"T"}`, ids)

	_, body = s.Call(t, http.MethodPost, "/api/v1/targets/"+ids["hd"]+"/duplicate", "")
	ids["copy"] = ownertest.FirstID(body)
	get(t, s, "/api/v1/targets/"+ids["copy"],
		`{"id":"@copy","name":"HD copy",`+hdRules+`,"holdSeconds":0,"profiles":[],"contains":["@hd","@web"],"conversion":null,"defaultKbps":3495,`+noSteps+`"createdAt":"T"}`, ids)
	_, body = s.Call(t, http.MethodPost, "/api/v1/targets/"+ids["hd"]+"/duplicate", "")
	ids["again"] = ownertest.FirstID(body)

	_, body = s.Call(t, http.MethodPost, "/api/v1/profiles", profileBody("Standard", ids["hd"], ids["web"]))
	ids["standard"] = ownertest.FirstID(body)
	_, body = s.Call(t, http.MethodPost, "/api/v1/profiles", profileBody("Small", ids["web"]))
	ids["small"] = ownertest.FirstID(body)
	get(t, s, "/api/v1/targets", `{"targets":[`+
		`{"id":"@starter","name":"1080p",`+starterRules+`,"holdSeconds":0,"profiles":[{"id":"@fixture","name":"Fixture"}],"contains":[],"conversion":null,"defaultKbps":2185,`+noSteps+`"createdAt":"T"},`+
		`{"id":"@hd","name":"HD",`+hdRules+`,"holdSeconds":0,"profiles":[{"id":"@standard","name":"Standard"}],"contains":["@copy","@again","@web"],"conversion":null,"defaultKbps":3495,`+noSteps+`"createdAt":"T"},`+
		`{"id":"@copy","name":"HD copy",`+hdRules+`,"holdSeconds":0,"profiles":[],"contains":["@hd","@again","@web"],"conversion":null,"defaultKbps":3495,`+noSteps+`"createdAt":"T"},`+
		`{"id":"@again","name":"HD copy 2",`+hdRules+`,"holdSeconds":0,"profiles":[],"contains":["@hd","@copy","@web"],"conversion":null,"defaultKbps":3495,`+noSteps+`"createdAt":"T"},`+
		`{"id":"@web","name":"Web",`+webRules+`,"holdSeconds":0,"profiles":[{"id":"@small","name":"Small"},{"id":"@standard","name":"Standard"}],"contains":[],"conversion":null,"defaultKbps":2936,`+noSteps+`"createdAt":"T"}]}`, ids)

	s.Expect(t, http.MethodDelete, "/api/v1/targets/"+ids["hd"], "", http.StatusConflict,
		`{"status":409,"code":"target_in_use","title":"Profiles use the Target","detail":"Standard uses this Target. Remove it from that Profile first."}`)
	s.Expect(t, http.MethodDelete, "/api/v1/targets/"+ids["web"], "", http.StatusConflict,
		`{"status":409,"code":"target_in_use","title":"Profiles use the Target","detail":"Small and Standard use this Target. Remove it from those Profiles first."}`)
	if code, body := s.Call(t, http.MethodDelete, "/api/v1/targets/"+ids["copy"], ""); code != http.StatusNoContent || body != "" {
		t.Fatalf("deleteTarget = %d %q, want 204", code, body)
	}
	s.Expect(t, http.MethodGet, "/api/v1/targets/"+ids["copy"], "", http.StatusNotFound,
		`{"status":404,"code":"target_not_found","title":"No Target has that id"}`)
	if s.changed.n != 7 {
		t.Fatalf("targets.changed published %d times, want 7", s.changed.n)
	}
}

func TestEachTargetsErrorAnswersItsProblem(t *testing.T) {
	s := serve(t)
	_, body := s.Call(t, http.MethodPost, "/api/v1/targets", webBody)
	id := ownertest.FirstID(body)
	none := storage.NewUUID().String()
	for _, c := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{http.MethodPost, "/api/v1/targets", webBody, http.StatusConflict, `{"status":409,"code":"target_name_taken","title":"A Target already has that name","detail":"Another Target is named Web. Choose another name."}`},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"bluray-1080p"}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"quality_not_in_target","title":"The Target doesn't accept that quality","detail":"No tier has the cutoff, Bluray-1080p. Add it to a tier, or choose another cutoff."}`,
		},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","sizes":[{"quality":"cam","min":0,"max":null}]}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"quality_not_in_target","title":"The Target doesn't accept that quality","detail":"No tier has CAM, so it can't have a size. Add CAM to a tier, or remove its size."}`,
		},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1440p"]],"cutoff":"webdl-1080p"}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","errors":[{"location":"body.tiers[0][0]","message":"SlipStream has no quality with the key \"webdl-1440p\"."}]}`,
		},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"],[]],"cutoff":"webdl-1080p"}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"Tier 2 has no qualities. Add one, or remove the tier.","errors":[{"location":"body.tiers","message":"Tier 2 has no qualities. Add one, or remove the tier."}]}`,
		},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"],["webdl-1080p"]],"cutoff":"webdl-1080p"}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"WEBDL-1080p is in the tiers twice. Keep it in one place.","errors":[{"location":"body.tiers","message":"WEBDL-1080p is in the tiers twice. Keep it in one place."}]}`,
		},
		{
			http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","sizes":[{"quality":"webdl-1080p","min":20,"max":10}]}`, http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"The size for WEBDL-1080p needs a minimum of 0 or more and a maximum no lower than the minimum.","errors":[{"location":"body.sizes","message":"The size for WEBDL-1080p needs a minimum of 0 or more and a maximum no lower than the minimum."}]}`,
		},
		{
			http.MethodPost, "/api/v1/targets",
			`{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","filters":[{"attribute":"video_codec","mode":"only","values":["TrueHD"]},{"attribute":"video_codec","mode":"not","values":["x264"]}],"sizes":[{"quality":"webdl-1080p","min":1,"max":null},{"quality":"webdl-1080p","min":2,"max":null}]}`,
			http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","errors":[` +
				`{"location":"body.filters[0].values","message":"Use only values SlipStream lists for the attribute, each once. A filter set to Any takes no values, and one set to Only or Not takes at least one."},` +
				`{"location":"body.filters[1].attribute","message":"List each attribute once."},` +
				`{"location":"body.sizes[1].quality","message":"List each quality once."}]}`,
		},
		{http.MethodGet, "/api/v1/targets/" + none, "", http.StatusNotFound, `{"status":404,"code":"target_not_found","title":"No Target has that id"}`},
		{http.MethodPost, "/api/v1/targets/" + none + "/duplicate", "", http.StatusNotFound, `{"status":404,"code":"target_not_found","title":"No Target has that id"}`},
		{http.MethodDelete, "/api/v1/targets/" + none, "", http.StatusNotFound, `{"status":404,"code":"target_not_found","title":"No Target has that id"}`},
		{
			http.MethodPost, "/api/v1/profiles", strings.Replace(profileBody("Standard", id), "fixture", "ghost", 1), http.StatusNotFound,
			`{"status":404,"code":"content_type_not_found","title":"No Content Type has that id"}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", profileBody("Standard", none), http.StatusUnprocessableEntity,
			`{"status":422,"code":"target_not_found","title":"No Target has that id"}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", profileBody("Fixture"), http.StatusConflict,
			`{"status":409,"code":"profile_name_taken","title":"A Profile already has that name"}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", `{"name":"Twice","contentType":"fixture","targets":[{"targetId":"` + id + `","sourcing":"download"},{"targetId":"` + strings.ToUpper(id) + `","sourcing":"download"}],"editions":{"kind":"any"},"languages":[]}`,
			http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"Add each Target to the Profile once.","errors":[{"location":"body.targets","message":"Add each Target to the Profile once."}]}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", `{"name":"Standard","contentType":"fixture","targets":[{"targetId":"` + id + `","sourcing":"derive"}],"editions":{"kind":"any"},"languages":[]}`,
			http.StatusUnprocessableEntity,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","detail":"Choose which Target the file is made from. Set a wait only on a Downloaded, or made from row.","errors":[{"location":"body.targets","message":"Choose which Target the file is made from. Set a wait only on a Downloaded, or made from row."}]}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", profileBody("Standard", id), http.StatusCreated,
			`{"id":"id1","name":"Standard","contentType":"fixture","default":false,"targets":[{"targetId":"id2","sourcing":"download"}],"editions":{"kind":"any"},"languages":[],"works":0}`,
		},
		{
			http.MethodPost, "/api/v1/profiles", profileBody("Standard", id), http.StatusConflict,
			`{"status":409,"code":"profile_name_taken","title":"A Profile already has that name"}`,
		},
		{http.MethodGet, "/api/v1/profiles/" + none, "", http.StatusNotFound, `{"status":404,"code":"profile_not_found","title":"No Profile has that id"}`},
		{http.MethodPost, "/api/v1/profiles/" + none + "/default", "", http.StatusNotFound, `{"status":404,"code":"profile_not_found","title":"No Profile has that id"}`},
		{http.MethodGet, "/api/v1/works/" + none + "/wants", "", http.StatusNotFound, `{"status":404,"code":"work_not_found","title":"No Work has that id"}`},
	} {
		if c.want == "@invalid" {
			if code, _ := s.Call(t, c.method, c.path, c.body); code != c.status {
				t.Errorf("%s %s %s = %d, want %d", c.method, c.path, c.body, code, c.status)
			}
			continue
		}
		s.Expect(t, c.method, c.path, c.body, c.status, c.want)
	}
	if s.changed.n != 2 {
		t.Fatalf("targets.changed published %d times, want 2", s.changed.n)
	}
}

func TestListQualitiesAnswersTheTableAndThePresets(t *testing.T) {
	s := serve(t)
	q := func(key, name, source, res string, floor string) string {
		r := `"` + res + `"`
		if res == "" {
			r = "null"
		}
		return `{"key":"` + key + `","name":"` + name + `","source":"` + source + `","resolution":` + r + `,"cinema":` +
			map[bool]string{true: "true", false: "false"}[source == "cinema"] + `,"floor":` + floor + `}`
	}
	qualities := strings.Join([]string{
		q("sdtv", "SDTV", "tv", "480p", "0"), q("dvd", "DVD", "dvd", "480p", "0"), q("webrip-480p", "WEBRip-480p", "webrip", "480p", "0"),
		q("hdtv-720p", "HDTV-720p", "hdtv", "720p", "17.1"), q("webrip-720p", "WEBRip-720p", "webrip", "720p", "12.5"),
		q("webdl-720p", "WEBDL-720p", "webdl", "720p", "12.5"), q("bluray-720p", "Bluray-720p", "bluray", "720p", "25.7"),
		q("hdtv-1080p", "HDTV-1080p", "hdtv", "1080p", "33.8"), q("webrip-1080p", "WEBRip-1080p", "webrip", "1080p", "12.5"),
		q("webdl-1080p", "WEBDL-1080p", "webdl", "1080p", "12.5"), q("bluray-1080p", "Bluray-1080p", "bluray", "1080p", "50.8"),
		q("remux-1080p", "Remux-1080p", "remux", "1080p", "102"), q("hdtv-2160p", "HDTV-2160p", "hdtv", "2160p", "85"),
		q("webrip-2160p", "WEBRip-2160p", "webrip", "2160p", "34.5"), q("webdl-2160p", "WEBDL-2160p", "webdl", "2160p", "34.5"),
		q("bluray-2160p", "Bluray-2160p", "bluray", "2160p", "102"), q("remux-2160p", "Remux-2160p", "remux", "2160p", "187.4"),
		q("cam", "CAM", "cinema", "", "0"),
	}, ",")
	presets := `{"key":"disc-or-resolution","name":"Upgrade for Blu-ray or higher resolution","tiers":[` +
		`["bluray-2160p","remux-2160p"],["hdtv-2160p","webrip-2160p","webdl-2160p"],["bluray-1080p","remux-1080p"],["hdtv-1080p","webrip-1080p","webdl-1080p"],` +
		`["bluray-720p"],["hdtv-720p","webrip-720p","webdl-720p"],["dvd"],["sdtv","webrip-480p"],["cam"]]},` +
		`{"key":"anything-better","name":"Upgrade for any better quality","tiers":[` +
		`["remux-2160p"],["bluray-2160p"],["webdl-2160p"],["webrip-2160p"],["hdtv-2160p"],["remux-1080p"],["bluray-1080p"],["webdl-1080p"],["webrip-1080p"],["hdtv-1080p"],` +
		`["bluray-720p"],["webdl-720p"],["webrip-720p"],["hdtv-720p"],["webrip-480p"],["dvd"],["sdtv"],["cam"]]},` +
		`{"key":"resolution-only","name":"Upgrade for higher resolution only","tiers":[` +
		`["hdtv-2160p","webrip-2160p","webdl-2160p","bluray-2160p","remux-2160p"],["hdtv-1080p","webrip-1080p","webdl-1080p","bluray-1080p","remux-1080p"],` +
		`["hdtv-720p","webrip-720p","webdl-720p","bluray-720p"],["sdtv","dvd","webrip-480p"],["cam"]]}`
	s.Expect(t, http.MethodGet, "/api/v1/qualities", "", http.StatusOK, `{"qualities":[`+qualities+`],"presets":[`+presets+`]}`)
}

func TestProfilesAreListedWithTheirWorksMadeDefaultAndEstimated(t *testing.T) {
	ctx := t.Context()
	s := serve(t)
	_, body := s.Call(t, http.MethodPost, "/api/v1/targets", webBody)
	web := ownertest.FirstID(body)
	_, body = s.Call(t, http.MethodPost, "/api/v1/profiles", profileBody("Small", web, s.starter))
	small := ownertest.FirstID(body)
	_, body = s.Call(t, http.MethodPost, "/api/v1/profiles", profileBody("Empty"))
	empty := ownertest.FirstID(body)
	ids := map[string]string{"starter": s.starter, "fixture": s.fixture, "web": web, "small": small, "empty": empty}

	s.fx.Put("w1", contenttypetest.Record{Tree: works.Fetched{Label: "The Attic", Children: []works.Entry{
		{Key: "b1", Label: "Winter", Children: []works.Entry{{Key: "c1", Label: "Scarf"}}},
	}}})
	tree, _, err := s.works.Add(ctx, identity.Admin{}, contenttypetest.ID, "w1", works.Adding{
		Also: func(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary) error {
			if err := targets.Assign(ctx, tx, w, nil); err != nil {
				return err
			}
			return roots.Assign(ctx, tx, w, nil)
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	ids["work"] = tree.ID.String()
	s.fx.SetTiming(tree.Items[0].ID, targets.Timing{Released: release.Known(contenttypetest.Released), Runtime: release.Known(100 * time.Minute)})
	root := rootstest.Root(t, s.lib, role.NodeID{UUID: storage.NewUUID()}, contenttypetest.ID, t.TempDir())
	err = s.lib.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := files.Add(ctx, tx, files.File{
			WorkID: tree.ID, Items: []works.ItemID{tree.Items[0].ID}, Cut: release.Standard, RootID: root.ID, Path: "a.mkv", Size: 2000 << 20, Quality: release.WEBDL1080p,
		}, []targets.TargetID{{UUID: must[storage.UUID](t)(storage.ParseUUID(s.starter))}})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	entry := func(id string) string { return `{"targetId":"@` + id + `","sourcing":"download"}` }
	fixture := `{"id":"@fixture","name":"Fixture","contentType":"fixture","default":true,"targets":[` + entry("starter") + `],"editions":{"kind":"any"},"languages":[],"works":1}`
	get(t, s, "/api/v1/profiles", `{"profiles":[`+
		`{"id":"@empty","name":"Empty","contentType":"fixture","default":false,"targets":[],"editions":{"kind":"any"},"languages":[],"works":0},`+fixture+`,`+
		`{"id":"@small","name":"Small","contentType":"fixture","default":false,"targets":[`+entry("web")+`,`+entry("starter")+`],"editions":{"kind":"any"},"languages":[],"works":0}]}`, ids)
	get(t, s, "/api/v1/profiles/"+s.fixture, strings.TrimSuffix(fixture, "}")+`,"estimates":[{"targetId":"@starter","mibPerMinute":20,"bytes":2097152000}]}`, ids)
	get(t, s, "/api/v1/profiles/"+small, `{"id":"@small","name":"Small","contentType":"fixture","default":false,"targets":[`+entry("web")+`,`+entry("starter")+`],`+
		`"editions":{"kind":"any"},"languages":[],"works":0,"estimates":[{"targetId":"@web","mibPerMinute":null,"bytes":null},{"targetId":"@starter","mibPerMinute":20,"bytes":0}]}`, ids)
	get(t, s, "/api/v1/works/"+ids["work"]+"/wants", `{"profileId":"@fixture","profileName":"Fixture","editions":{"kind":"any"},"from":"profile"}`, ids)

	published := s.changed.n
	code, body := s.Call(t, http.MethodPost, "/api/v1/profiles/"+small+"/default", "")
	if code != http.StatusOK || !strings.Contains(body, `"name":"Small","contentType":"fixture","default":true`) {
		t.Fatalf("makeDefaultProfile = %d %s, want Small, now default", code, body)
	}
	s.Call(t, http.MethodPost, "/api/v1/profiles/"+small+"/default", "")
	if n := s.changed.n - published; n != 1 {
		t.Fatalf("making Small default twice published %d times, want once", n)
	}
	get(t, s, "/api/v1/profiles/"+s.fixture, strings.Replace(strings.TrimSuffix(fixture, "}"), `"default":true`, `"default":false`, 1)+
		`,"estimates":[{"targetId":"@starter","mibPerMinute":20,"bytes":2097152000}]}`, ids)
	get(t, s, "/api/v1/works/"+ids["work"]+"/wants", `{"profileId":"@fixture","profileName":"Fixture","editions":{"kind":"any"},"from":"profile"}`, ids)
}

func TestListCutsAnswersTheBuiltInCutsThenEachContentTypes(t *testing.T) {
	s := serve(t)
	s.fx.SetCuts([]release.Cut{{Key: "superfan", Name: "Superfan", Aliases: []string{"Superfan", "Superfan Edition"}}})
	builtIn := `{"key":"standard","name":"Standard","aliases":[],"origin":"builtin"},` +
		`{"key":"theatrical","name":"Theatrical","aliases":["Theatrical","Theatrical Cut","Theatrical Edition","Theatrical Version"],"origin":"builtin"},` +
		`{"key":"extended","name":"Extended","aliases":["Extended","Extended Cut","Extended Edition","Extended Version"],"origin":"builtin"},` +
		`{"key":"directors-cut","name":"Director's Cut","aliases":["Director's Cut","Director.s.Cut","Director Cut","Director's Edition","Directors Edition"],"origin":"builtin"},` +
		`{"key":"unrated","name":"Unrated","aliases":["Unrated"],"origin":"builtin"},` +
		`{"key":"uncut","name":"Uncut","aliases":["Uncut"],"origin":"builtin"},` +
		`{"key":"imax","name":"IMAX","aliases":["IMAX","IMAX Edition"],"origin":"builtin"},` +
		`{"key":"remastered","name":"Remastered","aliases":["Remastered"],"origin":"builtin"},` +
		`{"key":"special-edition","name":"Special Edition","aliases":["Special Edition"],"origin":"builtin"},` +
		`{"key":"final-cut","name":"Final Cut","aliases":["Final Cut"],"origin":"builtin"},` +
		`{"key":"ultimate","name":"Ultimate","aliases":["Ultimate","Ultimate Cut","Ultimate Edition"],"origin":"builtin"}`
	s.Expect(t, http.MethodGet, "/api/v1/cuts", "", http.StatusOK, `{"cuts":[`+builtIn+
		`,{"key":"superfan","name":"Superfan","aliases":["Superfan","Superfan Edition"],"origin":"type","contentType":"fixture"}]}`)
}

func TestATargetScoresCustomFormatsAndSetsHowItTakesPropers(t *testing.T) {
	s := serve(t)
	hdr := formats.Format{ID: targets.NewFormatID(), Name: "HDR", Conditions: []formats.Condition{
		{Name: "HDR", Kind: formats.ReleaseTitle, Fields: json.RawMessage(`{"value":"HDR"}`)},
	}}
	must[files.Impact](t)(s.files.Change(t.Context(), identity.Admin{}, targets.AddFormats{Dialect: formats.SlipStream, Add: []formats.Format{hdr}}, files.Mode{}))
	scored := `"scores":{"formats":[{"formatId":"` + hdr.ID.String() + `","score":25}],"minimum":-10,"upgradeUntil":100,"increment":5},"propers":"dont_prefer"`
	_, body := s.Call(t, http.MethodPost, "/api/v1/targets", `{"name":"Scored","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p",`+
		`"scores":{"formats":[{"formatId":"`+hdr.ID.String()+`","score":25},{"formatId":"`+targets.NewFormatID().String()+`","score":0}],"minimum":-10,"upgradeUntil":100,"increment":5},"propers":"dont_prefer"}`)
	ids := map[string]string{"scored": ownertest.FirstID(body)}
	get(t, s, "/api/v1/targets/"+ids["scored"], `{"id":"@scored","name":"Scored","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","filters":[],`+
		`"sizes":[{"quality":"webdl-1080p","min":12.5,"max":null}],`+scored+`,"holdSeconds":0,"profiles":[],"contains":[],"conversion":null,"defaultKbps":2185,`+noSteps+`"createdAt":"T"}`, ids)

	ghost := targets.NewFormatID().String()
	for _, c := range []struct{ scores, want string }{
		{
			`{"formats":[{"formatId":"` + ghost + `","score":10}]}`,
			`{"status":422,"code":"format_not_found","title":"No Custom Format has that id"}`,
		},
		{
			`{"formats":[{"formatId":"` + hdr.ID.String() + `","score":10},{"formatId":"` + strings.ToUpper(hdr.ID.String()) + `","score":20}]}`,
			`{"status":422,"code":"invalid","title":"Some fields have values SlipStream can't accept","errors":[{"location":"body.scores.formats[1].formatId","message":"List each Custom Format once."}]}`,
		},
	} {
		s.Expect(t, http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","scores":`+c.scores+`}`, http.StatusUnprocessableEntity, c.want)
	}
	if code, _ := s.Call(t, http.MethodPost, "/api/v1/targets", `{"name":"X","tiers":[["webdl-1080p"]],"cutoff":"webdl-1080p","scores":{"increment":0}}`); code != http.StatusUnprocessableEntity {
		t.Fatalf("an increment of 0 = %d, want 422", code)
	}
}
