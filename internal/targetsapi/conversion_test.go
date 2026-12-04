package targetsapi_test

import (
	"encoding/json"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/api/ownertest"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/targetsapi"
)

func TestTheProblemCodesAreTargetsProblemCodes(t *testing.T) {
	f, _ := reflect.TypeFor[targetsapi.Problem]().FieldByName("Code")
	var want []string
	for _, c := range targets.ProblemCodes() {
		want = append(want, string(c))
	}
	if got := f.Tag.Get("enum"); got != strings.Join(want, ",") {
		t.Errorf("Problem.Code enum = %q, want %q", got, strings.Join(want, ","))
	}
}

// mobile is a 720p Target body whose Conversion settings are settings.
func mobile(settings string) string {
	return `{"name":"720p mobile","tiers":[["bluray-720p","webdl-720p"]],"cutoff":"webdl-720p","conversion":{` + settings + `}}`
}

const mobileSettings = `"codec":"h264","maxHeight":720,"kbps":2000,"depth":8,"range":"sdr","keepDolbyVision":false,"curve":"bt2390",` +
	`"audio":"stereo_aac","dropCommentary":true,"container":"mkv","runOnNodeId":null`

type problem struct {
	Code     string `json:"code"`
	Errors   []struct{ Location string }
	Problems []targetsapi.Problem `json:"problems"`
	Profiles []string             `json:"profiles"`
	Impact   *struct {
		Made struct{ Files int } `json:"made"`
	} `json:"impact"`
}

func problemOf(t *testing.T, reply string) problem {
	t.Helper()
	var p problem
	if err := json.Unmarshal([]byte(reply), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestConversionSettingsAreSavedOrRefusedWithTheirProblem(t *testing.T) {
	s := serve(t)
	for _, c := range []struct {
		name, settings string
		code, location string
		problems       []string
	}{
		{"a Run on Node without the Converting Role", strings.Replace(mobileSettings, `"runOnNodeId":null`, `"runOnNodeId":"`+storage.NewUUID().String()+`"`, 1), "invalid", "body.conversion.runOnNodeId", nil},
		{"10 bit H.264", strings.Replace(mobileSettings, `"depth":8`, `"depth":10`, 1), "invalid", "body.conversion.depth", nil},
		{"a bitrate below every 720p size", strings.Replace(mobileSettings, `"kbps":2000`, `"kbps":200`, 1), "conversion_refused", "", []string{"outside_size kbps"}},
	} {
		status, reply := s.Call(t, http.MethodPost, "/api/v1/targets", mobile(c.settings))
		p := problemOf(t, reply)
		if status/100 != 4 || p.Code != c.code {
			t.Errorf("%s = %d %s, want %s", c.name, status, reply, c.code)
			continue
		}
		if c.location != "" && (len(p.Errors) != 1 || p.Errors[0].Location != c.location) {
			t.Errorf("%s refused at %+v, want %s", c.name, p.Errors, c.location)
		}
		var got []string
		for _, pr := range p.Problems {
			got = append(got, pr.Code+" "+pr.Field)
		}
		if strings.Join(got, ";") != strings.Join(c.problems, ";") {
			t.Errorf("%s has problems %v, want %v", c.name, got, c.problems)
		}
	}

	status, reply := s.Call(t, http.MethodPost, "/api/v1/targets", mobile(mobileSettings))
	var made struct {
		Conversion *struct {
			Codec string `json:"codec"`
			Kbps  int    `json:"kbps"`
			Older int    `json:"older"`
		} `json:"conversion"`
	}
	if err := json.Unmarshal([]byte(reply), &made); status != http.StatusCreated || err != nil || made.Conversion == nil ||
		made.Conversion.Codec != "h264" || made.Conversion.Kbps != 2000 || made.Conversion.Older != 0 {
		t.Fatalf("saving the settings = %d %s, want them back", status, reply)
	}
}

// A Profile that adds a made-from Target previews the files it makes,
// refuses a save past the count confirmed with the Impact it has now, and
// keeps the Target's Conversion settings on while it makes from it.
func TestAMadeFromRowMakesFilesAndHoldsItsSettings(t *testing.T) {
	s, ids := shelved(t)
	_, reply := s.Call(t, http.MethodPost, "/api/v1/targets", mobile(mobileSettings))
	ids["mobile"] = ownertest.FirstID(reply)
	path := "/api/v1/profiles/" + ids["fixture"]
	body := fill(`{"name":"Fixture","contentType":"fixture","targets":[{"targetId":"@starter","sourcing":"download"},`+
		`{"targetId":"@mobile","sourcing":"derive","fromTargetId":"@starter"}],"editions":{"kind":"any"},"languages":[]}`, ids)

	var preview struct {
		Impact struct {
			Made struct{ Files int } `json:"made"`
		} `json:"impact"`
	}
	status, reply := s.Call(t, http.MethodPut, path+"?preview=true", body)
	if err := json.Unmarshal([]byte(reply), &preview); status != http.StatusOK || err != nil || preview.Impact.Made.Files != 1 {
		t.Fatalf("the preview = %d %s, want 1 file made", status, reply)
	}
	status, reply = s.Call(t, http.MethodPut, path+"?confirmMade=0", body)
	if p := problemOf(t, reply); status != http.StatusConflict || p.Code != "impact_changed" || p.Impact == nil || p.Impact.Made.Files != 1 {
		t.Errorf("a save past confirmMade=0 = %d %s, want 409 impact_changed carrying 1 made file", status, reply)
	}
	if status, reply := s.Call(t, http.MethodPut, path+"?confirmMade=1", body); status != http.StatusOK {
		t.Fatalf("the confirmed save = %d %s, want 200", status, reply)
	}

	status, reply = s.Call(t, http.MethodGet, path, "")
	if want := fill(`{"targetId":"@mobile","sourcing":"derive","fromTargetId":"@starter"}`, ids); status != http.StatusOK || !strings.Contains(reply, want) {
		t.Errorf("the Profile = %s, want its made-from row %s", reply, want)
	}
	status, reply = s.Call(t, http.MethodPut, "/api/v1/targets/"+ids["mobile"], `{"name":"720p mobile","tiers":[["bluray-720p","webdl-720p"]],"cutoff":"webdl-720p"}`)
	if p := problemOf(t, reply); status != http.StatusConflict || p.Code != "target_is_a_source" || strings.Join(p.Profiles, ",") != "Fixture" {
		t.Errorf("turning off the settings = %d %s, want 409 target_is_a_source naming Fixture", status, reply)
	}
}

const mobileSteps = `"container":"mp4","dropLanguages":true,"dropCommentary":false,"addStereo":true,"addAc3":false,"dolbyVision7To81":false,` +
	`"loudnessLufs":-24,"truePeakDb":-2,"loudnessRange":7,"stereoKbps":192,"ac3Kbps":640,"runOnNodeId":null`

func phoneWith(filters, steps string) string {
	return `{"name":"720p phone","tiers":[["bluray-720p","webdl-720p"]],"cutoff":"webdl-720p","filters":[` + filters + `],"steps":{` + steps + `}}`
}

func TestAfterDownloadChoicesRoundTripOrAreRefusedWithTheirProblem(t *testing.T) {
	s := serve(t)
	for _, c := range []struct {
		name, filters, steps string
		code, location       string
		problems             []string
	}{
		{"a Run on Node without the Converting Role", "", strings.Replace(mobileSteps, `"runOnNodeId":null`, `"runOnNodeId":"`+storage.NewUUID().String()+`"`, 1), "invalid", "body.steps.runOnNodeId", nil},
		{"a loudness past -5 LUFS", "", strings.Replace(mobileSteps, `"loudnessLufs":-24`, `"loudnessLufs":-4`, 1), "invalid", "body.steps.loudnessLufs", nil},
		{"a stereo track the audio filter refuses", `{"attribute":"audio_codec","mode":"not","values":["AAC"]}`, mobileSteps, "conversion_refused", "", []string{"steps_audio_filtered steps.addStereo"}},
	} {
		status, reply := s.Call(t, http.MethodPost, "/api/v1/targets", phoneWith(c.filters, c.steps))
		p := problemOf(t, reply)
		if status/100 != 4 || p.Code != c.code {
			t.Errorf("%s = %d %s, want %s", c.name, status, reply, c.code)
			continue
		}
		if c.location != "" && (len(p.Errors) != 1 || p.Errors[0].Location != c.location) {
			t.Errorf("%s refused at %+v, want %s", c.name, p.Errors, c.location)
		}
		var got []string
		for _, pr := range p.Problems {
			got = append(got, pr.Code+" "+pr.Field)
		}
		if strings.Join(got, ";") != strings.Join(c.problems, ";") {
			t.Errorf("%s has problems %v, want %v", c.name, got, c.problems)
		}
	}

	type saved struct {
		Steps        json.RawMessage `json:"steps"`
		StepsVersion *int            `json:"stepsVersion"`
	}
	read := func(reply string) saved {
		t.Helper()
		var out saved
		if err := json.Unmarshal([]byte(reply), &out); err != nil {
			t.Fatal(err)
		}
		return out
	}
	status, reply := s.Call(t, http.MethodPost, "/api/v1/targets", phoneWith("", mobileSteps))
	created := read(reply)
	if status != http.StatusCreated || string(created.Steps) != "{"+mobileSteps+"}" || created.StepsVersion == nil {
		t.Fatalf("saving the choices = %d %s, want them back with a version", status, reply)
	}
	id := ownertest.FirstID(reply)
	changed := strings.Replace(mobileSteps, `"stereoKbps":192`, `"stereoKbps":256`, 1)
	if status, reply := s.Call(t, http.MethodPut, "/api/v1/targets/"+id, phoneWith("", changed)); status != http.StatusOK {
		t.Fatalf("changing a choice = %d %s, want 200", status, reply)
	}
	_, reply = s.Call(t, http.MethodGet, "/api/v1/targets/"+id, "")
	if got := read(reply); string(got.Steps) != "{"+changed+"}" || got.StepsVersion == nil || *got.StepsVersion != *created.StepsVersion+1 {
		t.Errorf("the changed Target = %s, want its choices back at version %d", reply, *created.StepsVersion+1)
	}
}

func TestAdviceSuggestsTheTrackTheFactsCallFor(t *testing.T) {
	plays := func(n int) *int { return &n }
	for _, c := range []struct {
		name    string
		lossy   int
		plays   *int
		suggest string
	}{
		{"surround only in TrueHD or DTS", 3, nil, "ac3"},
		{"surround only in TrueHD or DTS, with transcodes", 3, plays(5), "ac3"},
		{"transcodes alone", 0, plays(5), "stereo"},
		{"no transcodes", 0, plays(0), ""},
		{"no Media Server", 0, nil, ""},
	} {
		got := targetsapi.AdviceOf(conversions.StepsView{Works: 10, SurroundOnlyLossless: c.lossy}, c.plays)
		suggest := ""
		if got.Suggest != nil {
			suggest = *got.Suggest
		}
		if suggest != c.suggest || got.Works != 10 || got.SurroundOnlyLossless != c.lossy || got.TranscodedPlays != c.plays {
			t.Errorf("%s: advice = %+v, want suggest %q with the facts passed through", c.name, got, c.suggest)
		}
	}
}
