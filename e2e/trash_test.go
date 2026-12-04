package e2e

import (
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
	faketrash "github.com/jatassi/slipstream/fakes/trash"
	"github.com/jatassi/slipstream/fakes/world/worldtest"
	"github.com/jatassi/slipstream/internal/trash"
)

type trashMark struct {
	Kind    string `json:"kind"`
	TrashID string `json:"trashId"`
	Name    string `json:"name"`
}

type trashScore struct {
	FormatID string `json:"formatId"`
	Score    int    `json:"score"`
}

type trashReviews struct {
	Reviews []struct {
		Tracking trashMark `json:"tracking"`
		Fields   []struct {
			Field    string `json:"field"`
			Conflict bool   `json:"conflict"`
		} `json:"fields"`
	} `json:"reviews"`
}

// waits reports whether r has the field of the thing named name waiting,
// as a conflict when conflict is set.
func (r trashReviews) waits(name, field string, conflict bool) bool {
	for _, w := range r.Reviews {
		if w.Tracking.Name != name {
			continue
		}
		for _, f := range w.Fields {
			if f.Field == field && f.Conflict == conflict {
				return true
			}
		}
	}
	return false
}

// checkTrash runs the TRaSH Guides check now, once a run already going
// ends, and waits for the run it started to succeed.
func checkTrash(t *testing.T, a *worldtest.API) {
	t.Helper()
	var started struct {
		RunID int `json:"runId"`
	}
	worldtest.Until(t, "the TRaSH Guides check starts", func() (bool, error) {
		r := a.Admin("home", http.MethodPost, "/api/v1/trash-guides/check", "")
		if r.Status == http.StatusConflict && strings.Contains(r.Body, `"trash_check_running"`) {
			return false, nil
		}
		if r.Status != http.StatusAccepted {
			t.Fatalf("checkTrashGuides = %d %s, want 202", r.Status, r.Body)
		}
		return true, json.Unmarshal([]byte(r.Body), &started)
	})
	var detail struct {
		Task struct {
			LastRun *struct {
				ID     int    `json:"id"`
				Result string `json:"result"`
			} `json:"lastRun"`
		} `json:"task"`
	}
	worldtest.Until(t, "the TRaSH Guides check runs", func() (bool, error) {
		decode(t, "getTask", a.Admin("home", http.MethodGet, "/api/v1/tasks/"+string(trash.TaskID), ""), &detail)
		return detail.Task.LastRun != nil && detail.Task.LastRun.ID >= started.RunID, nil
	})
	if r := detail.Task.LastRun.Result; r != "succeeded" {
		t.Fatalf("the TRaSH Guides check %s, want succeeded", r)
	}
}

// TestACheckFollowsTRaSHGuidesAndKeepsAnEdit adds TRaSH Guides'
// recommended Radarr quality profile at world build, edits a score of
// the Target it made, then has fake-trash serve snapshot B: Check now
// applies B's regex edit and rename, waits on the format B removed and
// on the edited score as a conflict.
func TestACheckFollowsTRaSHGuidesAndKeepsAnEdit(t *testing.T) {
	t.Parallel()
	s, err := scenario.Load("home")
	if err != nil {
		t.Fatal(err)
	}
	s.Name = "trash"
	if s.Library == nil {
		s.Library = &scenario.Library{}
	}
	s.Library.Trash = []scenario.LibraryTrash{{App: "radarr", QualityProfile: trash.Recommended(trash.Radarr)}}
	run := worldtest.LaunchScenario(t, s)
	a := api(t, run)
	checkTrash(t, a)

	var tracking struct {
		Tracking []struct {
			trashMark
			FormatID string `json:"formatId"`
			TargetID string `json:"targetId"`
		} `json:"tracking"`
	}
	decode(t, "listTrashTracking", a.Admin("home", http.MethodGet, "/api/v1/trash-guides/tracking", ""), &tracking)
	var target, tier01, tier01Format string
	for _, m := range tracking.Tracking {
		switch {
		case m.Kind == "target":
			target = m.TargetID
		case m.Kind == "format" && m.Name == "HD Bluray Tier 01":
			tier01, tier01Format = m.TrashID, m.FormatID
		}
	}
	if target == "" || tier01 == "" {
		t.Fatalf("the world followed %+v, want the Target and HD Bluray Tier 01", tracking.Tracking)
	}

	var held map[string]json.RawMessage
	decode(t, "getTarget", a.Admin("home", http.MethodGet, "/api/v1/targets/"+target, ""), &held)
	var name string
	var scores struct {
		Formats      []trashScore `json:"formats"`
		Minimum      int          `json:"minimum"`
		UpgradeUntil int          `json:"upgradeUntil"`
		Increment    int          `json:"increment"`
	}
	if err := errors.Join(json.Unmarshal(held["name"], &name), json.Unmarshal(held["scores"], &scores)); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(scores.Formats, func(f trashScore) bool { return f.FormatID == tier01Format })
	if i < 0 {
		t.Fatalf("the Target scores %+v, want HD Bluray Tier 01 among them", scores.Formats)
	}
	scores.Formats[i].Score = 1234
	body := map[string]any{"scores": scores}
	for _, k := range []string{"name", "tiers", "cutoff", "filters", "sizes", "propers", "holdSeconds"} {
		body[k] = held[k]
	}
	b, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	if r := a.Admin("home", http.MethodPut, "/api/v1/targets/"+target, string(b)); r.Status != http.StatusOK {
		t.Fatalf("updateTarget = %d %s, want 200", r.Status, r.Body)
	}

	if _, err := run.Cue(worldtest.Context(t), faketrash.Next.Name, json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	checkTrash(t, a)

	formats := a.Admin("home", http.MethodGet, "/api/v1/custom-formats", "")
	if formats.Status != http.StatusOK || !strings.Contains(formats.Body, `"WEB Tier 02 (Streaming)"`) || !strings.Contains(formats.Body, "ABBiE") {
		t.Fatalf("after the check listCustomFormats = %d %s, want WEB Tier 02 renamed and WEB Tier 01's group list edited", formats.Status, formats.Body)
	}
	var reviews trashReviews
	decode(t, "listTrashReviews", a.Admin("home", http.MethodGet, "/api/v1/trash-guides/reviews", ""), &reviews)
	if !reviews.waits("HD Bluray Tier 03", "", false) {
		t.Errorf("the Reviews are %+v, want HD Bluray Tier 03's removal waiting", reviews.Reviews)
	}
	if !reviews.waits(name, "score:"+tier01, true) {
		t.Errorf("the Reviews are %+v, want the edited score of HD Bluray Tier 01 waiting as a conflict", reviews.Reviews)
	}
}
