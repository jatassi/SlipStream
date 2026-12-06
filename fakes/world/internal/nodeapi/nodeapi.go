// Package nodeapi is the Node API as the world speaks it: hand-written
// requests and responses, the way a script calls the API. Each call sends
// one request and never retries, and an answer it did not expect fails
// with the answer's body.
package nodeapi

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/identity"
)

type Admin struct {
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	PIN         string `json:"pin"`
}

// ClaimController creates the first Admin through the Setup code and
// returns the session cookie the claim signed in with.
func ClaimController(ctx context.Context, c *http.Client, baseURL, setupCode string, admin Admin) (*http.Cookie, error) {
	var cookies []*http.Cookie
	err := call(ctx, c, request{
		what: "claim the Controller", method: http.MethodPost, url: baseURL + "/api/v1/setup/controller",
		header: http.Header{"X-Setup-Code": {setupCode}}, body: admin, want: http.StatusCreated, cookies: &cookies,
	}, nil)
	if err != nil {
		return nil, err
	}
	for _, ck := range cookies {
		if ck.Name == identity.CookieName {
			return ck, nil
		}
	}
	return nil, errors.New("claim the Controller: no session cookie")
}

// RegenerateAPIKey replaces the API key as the signed-in Admin of session
// and returns the new key, the one way a script sees a key.
func RegenerateAPIKey(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie) (string, error) {
	var regenerated struct {
		APIKey string `json:"apiKey"`
	}
	err := call(ctx, c, request{
		what: "regenerate the API key", method: http.MethodPost, url: baseURL + "/api/v1/api-key",
		header: http.Header{"Cookie": {session.String()}}, want: http.StatusOK,
	}, &regenerated)
	return regenerated.APIKey, err
}

// FinishFirstRun ends first setup, so the web lands in the app.
func FinishFirstRun(ctx context.Context, c *http.Client, baseURL, apiKey string) error {
	return call(ctx, c, request{
		what: "finish first setup", method: http.MethodPost, url: baseURL + "/api/v1/first-run/finish",
		header: apiKeyHeader(apiKey), want: http.StatusNoContent,
	}, nil)
}

func CreateJoinCode(ctx context.Context, c *http.Client, baseURL, apiKey string) (string, error) {
	var minted struct {
		Code string `json:"code"`
	}
	err := call(ctx, c, request{
		what: "create a Join Code", method: http.MethodPost, url: baseURL + "/api/v1/join-codes",
		header: apiKeyHeader(apiKey), want: http.StatusCreated,
	}, &minted)
	return minted.Code, err
}

// ClaimWorker joins an Unclaimed Node with code through its Setup code,
// and returns the id its Controller gave it. It answers once the link is
// live.
func ClaimWorker(ctx context.Context, c *http.Client, baseURL, setupCode, code string) (string, error) {
	var joined struct {
		NodeID string `json:"nodeId"`
	}
	err := call(ctx, c, request{
		what: "claim the Worker", method: http.MethodPost, url: baseURL + "/api/v1/setup/worker",
		header: http.Header{"X-Setup-Code": {setupCode}}, body: struct {
			Code string `json:"code"`
		}{code}, want: http.StatusCreated,
	}, &joined)
	return joined.NodeID, err
}

// Node is a listNodes row, as much of it as the world reads.
type Node struct {
	ID            string     `json:"id"`
	Name          string     `json:"name"`
	Self          bool       `json:"self"`
	Roles         []RoleView `json:"roles"`
	IntentVersion string     `json:"intentVersion"`
	Link          struct {
		State string `json:"state"`
	} `json:"link"`
	Facts *struct {
		AppliedVersion string `json:"appliedVersion"`
	} `json:"facts"`
}

func ListNodes(ctx context.Context, c *http.Client, baseURL, apiKey string) ([]Node, error) {
	var list struct {
		Nodes []Node `json:"nodes"`
	}
	err := call(ctx, c, request{
		what: "list Nodes", method: http.MethodGet, url: baseURL + "/api/v1/nodes",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &list)
	return list.Nodes, err
}

// RoleView is one Role a Node stands in.
type RoleView struct {
	Role  string `json:"role"`
	State string `json:"state"`
}

// Assigned is the Roles ticked on a Node, in step or not: every Role it
// stands in but those it drains, writes off or covers.
func Assigned(roles []RoleView) []string {
	out := []string{}
	for _, r := range roles {
		switch r.State {
		case "holding", "away", "lapsed":
			out = append(out, r.Role)
		}
	}
	return out
}

// Assignment is the Roles a set gives one Node.
type Assignment struct {
	NodeID string   `json:"nodeId"`
	Roles  []string `json:"roles"`
}

// SetRoles applies set on the basis the Role board reads now. The
// Controller answers once the Nodes in step whose Roles it changed hold
// them.
func SetRoles(ctx context.Context, c *http.Client, baseURL, apiKey string, set []Assignment) error {
	var board struct {
		Basis string `json:"basis"`
	}
	err := call(ctx, c, request{
		what: "read the Role board", method: http.MethodGet, url: baseURL + "/api/v1/nodes/roles",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &board)
	if err != nil {
		return err
	}
	err = call(ctx, c, request{
		what: "set the Roles", method: http.MethodPut, url: baseURL + "/api/v1/nodes/roles",
		header: apiKeyHeader(apiKey), body: struct {
			Basis string       `json:"basis"`
			Set   []Assignment `json:"set"`
		}{board.Basis, set}, want: http.StatusOK,
	}, nil)
	return err
}

// ClientSettings is a change to a Node's built-in client settings, each
// member nil to leave.
type ClientSettings struct {
	UTP *bool `json:"utp,omitempty"`
	// GrabsTo is the id of the external client the Node's New Grabs go to.
	GrabsTo *string `json:"grabsTo,omitempty"`
}

// NewClient is an external Download Client as an Admin adds it.
type NewClient struct {
	NodeID        string         `json:"nodeId"`
	Kind          string         `json:"kind"`
	Name          string         `json:"name,omitempty"`
	Address       string         `json:"address"`
	Username      string         `json:"username,omitempty"`
	Password      string         `json:"password,omitempty"`
	Label         string         `json:"label,omitempty"`
	ClientFolders []ClientFolder `json:"clientFolders,omitempty"`
	ImportDelay   *int64         `json:"importDelay,omitempty"`
}

type ClientFolder struct {
	Client string `json:"client"`
	Node   string `json:"node"`
}

// CreateExternalClient adds the client once its Test passes on its Node,
// and returns its id.
func CreateExternalClient(ctx context.Context, c *http.Client, baseURL, apiKey string, nc NewClient) (string, error) {
	var created struct {
		ID string `json:"id"`
	}
	err := call(ctx, c, request{
		what: "add the " + nc.Kind + " Download Client", method: http.MethodPost, url: baseURL + "/api/v1/external-download-clients",
		header: apiKeyHeader(apiKey), body: nc, want: http.StatusCreated,
	}, &created)
	return created.ID, err
}

func SetClientSettings(ctx context.Context, c *http.Client, baseURL, apiKey, nodeID string, s ClientSettings) error {
	return call(ctx, c, request{
		what: "set a Node's client settings", method: http.MethodPatch, url: baseURL + "/api/v1/download-clients/" + nodeID + "/settings",
		header: apiKeyHeader(apiKey), body: s, want: http.StatusOK,
	}, nil)
}

func CreateRoot(ctx context.Context, c *http.Client, baseURL, apiKey, contentType, nodeID, path string) (string, error) {
	var root struct {
		ID string `json:"id"`
	}
	err := call(ctx, c, request{
		what: "create the " + contentType + " root", method: http.MethodPost, url: baseURL + "/api/v1/roots",
		header: apiKeyHeader(apiKey), body: struct {
			ContentType string `json:"contentType"`
			NodeID      string `json:"nodeId"`
			Path        string `json:"path"`
		}{contentType, nodeID, path}, want: http.StatusCreated,
	}, &root)
	return root.ID, err
}

// AddWork adds the Work of contentType whose catalog key is key, or gets
// the one already added.
func AddWork(ctx context.Context, c *http.Client, baseURL, apiKey, contentType, key, preset string) error {
	return call(ctx, c, request{
		what: "add " + contentType + " " + key, method: http.MethodPost, url: baseURL + "/api/v1/works",
		header: apiKeyHeader(apiKey), body: struct {
			ContentType string `json:"contentType"`
			Key         string `json:"key"`
			Preset      string `json:"preset,omitempty"`
		}{contentType, key, preset}, want: http.StatusOK,
	}, nil)
}

// NewIndexer is an Indexer as an Admin adds it.
type NewIndexer struct {
	Kind            string            `json:"kind"`
	Name            string            `json:"name"`
	HomeNodeID      string            `json:"homeNodeId,omitempty"`
	Definition      string            `json:"definition,omitempty"`
	Port            string            `json:"port,omitempty"`
	BaseAddress     string            `json:"baseAddress,omitempty"`
	Values          map[string]string `json:"values,omitempty"`
	Address         string            `json:"address,omitempty"`
	APIKey          string            `json:"apiKey,omitempty"`
	TrackerName     string            `json:"trackerName,omitempty"`
	Media           []string          `json:"media,omitempty"`
	Cookie          *PastedCookie     `json:"cookie,omitempty"`
	AllowFailover   bool              `json:"allowFailover,omitempty"`
	AutomaticSearch *bool             `json:"automaticSearch,omitempty"`
	Captcha         *CaptchaAnswer    `json:"captcha,omitempty"`
	Priority        int               `json:"priority,omitempty"`
	SearchesAtOnce  int               `json:"searchesAtOnce,omitempty"`
	Searches        *IndexerLimit     `json:"searches,omitempty"`
}

// IndexerLimit is an Indexer's search limit as the API takes it.
type IndexerLimit struct {
	Count int    `json:"count"`
	Per   string `json:"per"`
}

type PastedCookie struct {
	Cookie    string `json:"cookie"`
	UserAgent string `json:"userAgent"`
}

type CaptchaAnswer struct {
	Attempt string `json:"attempt"`
	Answer  string `json:"answer"`
}

// CreateIndexer creates ix and returns its id.
func CreateIndexer(ctx context.Context, c *http.Client, baseURL, apiKey string, ix NewIndexer) (string, error) {
	var indexer struct {
		ID string `json:"id"`
	}
	err := call(ctx, c, request{
		what: "create Indexer " + ix.Name, method: http.MethodPost, url: baseURL + "/api/v1/indexers",
		header: apiKeyHeader(apiKey), body: ix, want: http.StatusCreated,
	}, &indexer)
	return indexer.ID, err
}

// IndexerCaptcha loads the captcha of ix's sign-in and returns its attempt
// and its image.
func IndexerCaptcha(ctx context.Context, c *http.Client, baseURL, apiKey string, ix NewIndexer) (attempt string, image []byte, err error) {
	var captcha struct {
		Attempt string `json:"attempt"`
		Image   string `json:"image"`
	}
	err = call(ctx, c, request{
		what: "load Indexer " + ix.Name + "'s captcha", method: http.MethodPost, url: baseURL + "/api/v1/indexers/captcha",
		header: apiKeyHeader(apiKey), body: ix, want: http.StatusOK,
	}, &captcha)
	if err != nil {
		return "", nil, err
	}
	_, data, ok := strings.Cut(captcha.Image, ";base64,")
	if !ok {
		return "", nil, fmt.Errorf("load Indexer %s's captcha: the image isn't a base64 data URL", ix.Name)
	}
	if image, err = base64.StdEncoding.DecodeString(data); err != nil {
		return "", nil, fmt.Errorf("load Indexer %s's captcha: %w", ix.Name, err)
	}
	return captcha.Attempt, image, nil
}

// SignInCaptcha reports whether signing in with definition id asks for a
// captcha. It fails while the Indexer catalog hasn't been downloaded.
func SignInCaptcha(ctx context.Context, c *http.Client, baseURL, apiKey, id string) (bool, error) {
	var form struct {
		Captcha bool `json:"captcha"`
	}
	err := call(ctx, c, request{
		what: "get definition " + id, method: http.MethodGet, url: baseURL + "/api/v1/indexer-catalog/" + id,
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &form)
	return form.Captcha, err
}

// CatalogRefreshed reports whether a refresh has read the Indexer catalog.
func CatalogRefreshed(ctx context.Context, c *http.Client, baseURL, apiKey string) (bool, error) {
	var catalog struct {
		RefreshedAt *string `json:"refreshedAt"`
	}
	err := call(ctx, c, request{
		what: "get the Indexer catalog", method: http.MethodGet, url: baseURL + "/api/v1/indexer-catalog",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &catalog)
	return catalog.RefreshedAt != nil, err
}

// AwaitCatalog returns once a refresh has read the Indexer catalog, as
// session's event stream tells with indexers.catalog-changed.
func AwaitCatalog(ctx context.Context, c *http.Client, baseURL, apiKey string, session *http.Cookie) error {
	return AwaitEvent(ctx, c, baseURL, session, "indexers.catalog-changed", func() (bool, error) {
		return CatalogRefreshed(ctx, c, baseURL, apiKey)
	})
}

// AwaitEvent returns once done holds. It reads session's event stream,
// checking done when the stream's first message ends and after each
// message named event, so a change that landed before the stream opened
// counts too.
func AwaitEvent(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, event string, done func() (bool, error)) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, baseURL+"/api/v1/events", http.NoBody)
	if err != nil {
		return fmt.Errorf("open the event stream: %w", err)
	}
	req.Header.Set("Cookie", session.String())
	res, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("open the event stream: %w", err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		reply, _ := io.ReadAll(res.Body)
		return fmt.Errorf("open the event stream: %d %s", res.StatusCode, bytes.TrimSpace(reply))
	}
	lines := bufio.NewScanner(res.Body)
	check, checked := false, false
	for lines.Scan() {
		switch line := lines.Text(); {
		case line == "event: "+event:
			check = true
		case line == "" && (check || !checked):
			check, checked = false, true
			if ok, err := done(); err != nil || ok {
				return err
			}
		}
	}
	return fmt.Errorf("the event stream ended before %s: %w", event, cmp.Or(lines.Err(), ctx.Err(), io.ErrUnexpectedEOF))
}

// SignIn signs in as the Account with email and pin and returns its
// session cookie.
func SignIn(ctx context.Context, c *http.Client, baseURL, email, pin string) (*http.Cookie, error) {
	var cookies []*http.Cookie
	err := call(ctx, c, request{
		what: "sign in as " + email, method: http.MethodPost, url: baseURL + "/api/v1/session",
		body: struct {
			Email string `json:"email"`
			PIN   string `json:"pin"`
		}{email, pin}, want: http.StatusOK, cookies: &cookies,
	}, nil)
	if err != nil {
		return nil, err
	}
	for _, ck := range cookies {
		if ck.Name == identity.CookieName {
			return ck, nil
		}
	}
	return nil, fmt.Errorf("sign in as %s: no session cookie", email)
}

// CreateTarget creates the Scenario Target t and returns its id.
func CreateTarget(ctx context.Context, c *http.Client, baseURL, apiKey string, t scenario.LibraryTarget, formats map[string]string) (string, error) {
	body, err := targetBody(t, formats)
	if err != nil {
		return "", err
	}
	var target struct {
		ID string `json:"id"`
	}
	err = call(ctx, c, request{
		what: "create Target " + t.Name, method: http.MethodPost, url: baseURL + "/api/v1/targets",
		header: apiKeyHeader(apiKey), body: body, want: http.StatusCreated,
	}, &target)
	return target.ID, err
}

// UpdateTarget replaces Target id's rules with the Scenario Target t's,
// deleting any file they leave filling nothing.
func UpdateTarget(ctx context.Context, c *http.Client, baseURL, apiKey, id string, t scenario.LibraryTarget, formats map[string]string) error {
	body, err := targetBody(t, formats)
	if err != nil {
		return err
	}
	return call(ctx, c, request{
		what: "update Target " + t.Name, method: http.MethodPut, url: baseURL + "/api/v1/targets/" + id,
		header: apiKeyHeader(apiKey), body: body, want: http.StatusOK,
	}, nil)
}

type targetFilter struct {
	Attribute string   `json:"attribute"`
	Mode      string   `json:"mode"`
	Values    []string `json:"values"`
}

type targetSize struct {
	Quality scenario.QualityKey `json:"quality"`
	Min     float64             `json:"min"`
	Max     *float64            `json:"max"`
}

type formatScore struct {
	FormatID string `json:"formatId"`
	Score    int    `json:"score"`
}

type targetScores struct {
	Formats []formatScore `json:"formats,omitempty"`
	Minimum int           `json:"minimum,omitempty"`
}

type newTarget struct {
	Name       string                  `json:"name"`
	Tiers      [][]scenario.QualityKey `json:"tiers"`
	Cutoff     scenario.QualityKey     `json:"cutoff"`
	Filters    []targetFilter          `json:"filters,omitempty"`
	Sizes      []targetSize            `json:"sizes,omitempty"`
	Scores     *targetScores           `json:"scores,omitempty"`
	Hold       int64                   `json:"holdSeconds,omitempty"`
	Conversion *targetConversion       `json:"conversion,omitempty"`
	Steps      *targetSteps            `json:"steps,omitempty"`
}

type targetSteps struct {
	Container      string  `json:"container"`
	DropLanguages  bool    `json:"dropLanguages"`
	DropCommentary bool    `json:"dropCommentary"`
	AddStereo      bool    `json:"addStereo"`
	AddAC3         bool    `json:"addAc3"`
	DV7To81        bool    `json:"dolbyVision7To81"`
	LoudnessLUFS   float64 `json:"loudnessLufs"`
	TruePeakDB     float64 `json:"truePeakDb"`
	LoudnessRange  float64 `json:"loudnessRange"`
	StereoKbps     int     `json:"stereoKbps"`
	AC3Kbps        int     `json:"ac3Kbps"`
	RunOn          *string `json:"runOnNodeId"`
}

type targetConversion struct {
	RunOn           *string `json:"runOnNodeId"`
	Codec           string  `json:"codec"`
	MaxHeight       int     `json:"maxHeight"`
	Kbps            int     `json:"kbps"`
	Depth           int     `json:"depth"`
	Range           string  `json:"range"`
	KeepDolbyVision bool    `json:"keepDolbyVision"`
	Curve           string  `json:"curve"`
	Audio           string  `json:"audio"`
	DropCommentary  bool    `json:"dropCommentary"`
	Container       string  `json:"container"`
}

// targetBody is t's body, its scores naming each Custom Format by its id
// in formats.
func targetBody(t scenario.LibraryTarget, formats map[string]string) (newTarget, error) {
	body := newTarget{Name: t.Name, Tiers: t.Tiers, Cutoff: t.Cutoff, Hold: int64(t.Hold / time.Second)}
	spec, err := t.Spec()
	if err != nil {
		return newTarget{}, fmt.Errorf("target %s: %w", t.Name, err)
	}
	if c := spec.Conversion; c != nil {
		s := c.Settings
		body.Conversion = &targetConversion{
			Codec: string(s.Codec), MaxHeight: int(s.MaxHeight), Kbps: s.Kbps, Depth: int(s.Depth), Range: string(s.Range),
			KeepDolbyVision: s.KeepDV, Curve: string(s.Curve), Audio: string(s.Audio), DropCommentary: s.DropCommentary, Container: string(s.Container),
		}
	}
	if s := spec.Steps; s != nil {
		body.Steps = &targetSteps{
			Container: string(s.Container), DropLanguages: s.DropLanguages, DropCommentary: s.DropCommentary, AddStereo: s.AddStereo,
			AddAC3: s.AddAC3, DV7To81: s.DV7To81, LoudnessLUFS: s.Loudness.LUFS, TruePeakDB: s.Loudness.TruePeak, LoudnessRange: s.Loudness.Range,
			StereoKbps: s.StereoKbps, AC3Kbps: s.AC3Kbps,
		}
	}
	if t.Scores != nil {
		body.Scores = &targetScores{Minimum: t.Scores.Minimum}
		for _, name := range slices.Sorted(maps.Keys(t.Scores.Formats)) {
			body.Scores.Formats = append(body.Scores.Formats, formatScore{formats[name], t.Scores.Formats[name]})
		}
	}
	for _, f := range t.Filters {
		body.Filters = append(body.Filters, targetFilter(f))
	}
	for _, z := range t.Sizes {
		body.Sizes = append(body.Sizes, targetSize(z))
	}
	return body, nil
}

// CreateFormat creates a Custom Format that matches a Release whose
// release group matches f's pattern, and returns its id.
func CreateFormat(ctx context.Context, c *http.Client, baseURL, apiKey string, f scenario.LibraryFormat) (string, error) {
	type condition struct {
		Name     string            `json:"name"`
		Kind     string            `json:"kind"`
		Negate   bool              `json:"negate"`
		Required bool              `json:"required"`
		Fields   map[string]string `json:"fields"`
	}
	var format struct {
		ID string `json:"id"`
	}
	err := call(ctx, c, request{
		what: "create Custom Format " + f.Name, method: http.MethodPost, url: baseURL + "/api/v1/custom-formats",
		header: apiKeyHeader(apiKey), want: http.StatusCreated, body: struct {
			Name       string      `json:"name"`
			Conditions []condition `json:"conditions"`
		}{f.Name, []condition{{Name: f.Name, Kind: "ReleaseGroupSpecification", Fields: map[string]string{"value": f.Group}}}},
	}, &format)
	return format.ID, err
}

// ListTargets lists the Targets' ids by name.
func ListTargets(ctx context.Context, c *http.Client, baseURL, apiKey string) (map[string]string, error) {
	var list struct {
		Targets []struct {
			ID   string `json:"id"`
			Name string `json:"name"`
		} `json:"targets"`
	}
	err := call(ctx, c, request{
		what: "list Targets", method: http.MethodGet, url: baseURL + "/api/v1/targets", header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &list)
	out := map[string]string{}
	for _, t := range list.Targets {
		out[t.Name] = t.ID
	}
	return out, err
}

// ProfileEntry is one of a Profile's Targets: downloaded, or made from
// the file of Target FromTargetID, after Grace seconds for
// download_then_derive.
type ProfileEntry struct {
	TargetID     string `json:"targetId"`
	Sourcing     string `json:"sourcing"`
	FromTargetID string `json:"fromTargetId,omitempty"`
	Grace        int64  `json:"graceSeconds,omitempty"`
}

// WantedLanguage is a Profile's Wanted Language as the API takes it.
type WantedLanguage struct {
	Language        string `json:"language"`
	Forced          bool   `json:"forced"`
	HearingImpaired string `json:"hearingImpaired"`
	Audio           string `json:"audio"`
}

// CreateProfile creates a Profile of entries, in Profile order, of the
// cuts listed, any cut when none is, wanting languages, and returns its
// id.
func CreateProfile(ctx context.Context, c *http.Client, baseURL, apiKey, name, contentType string, entries []ProfileEntry, cuts []string, languages []WantedLanguage) (string, error) {
	type editions struct {
		Kind string   `json:"kind"`
		Cuts []string `json:"cuts,omitempty"`
	}
	listed := editions{Kind: "any"}
	if len(cuts) > 0 {
		listed = editions{Kind: "cuts", Cuts: cuts}
	}
	var profile struct {
		ID string `json:"id"`
	}
	err := call(ctx, c, request{
		what: "create Profile " + name, method: http.MethodPost, url: baseURL + "/api/v1/profiles",
		header: apiKeyHeader(apiKey), body: struct {
			Name        string           `json:"name"`
			ContentType string           `json:"contentType"`
			Targets     []ProfileEntry   `json:"targets"`
			Editions    editions         `json:"editions"`
			Languages   []WantedLanguage `json:"languages"`
		}{name, contentType, entries, listed, languages}, want: http.StatusCreated,
	}, &profile)
	return profile.ID, err
}

// AddTrashTarget adds TRaSH Guides' quality profile qualityProfile of
// app as a Target in no Profile, with the groups and formats TRaSH Guides
// picks, as the TRaSH Guides section offers them.
func AddTrashTarget(ctx context.Context, c *http.Client, baseURL, apiKey, app, qualityProfile string) error {
	var listed struct {
		Groups []struct {
			QualityProfiles []trashOffered `json:"qualityProfiles"`
		} `json:"groups"`
	}
	err := call(ctx, c, request{
		what: "list TRaSH Guides' " + app + " quality profiles", method: http.MethodGet, url: baseURL + "/api/v1/trash-guides/quality-profiles?app=" + app,
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &listed)
	if err != nil {
		return err
	}
	var offered *trashOffered
	for _, g := range listed.Groups {
		for i, qp := range g.QualityProfiles {
			if qp.TrashID == qualityProfile {
				offered = &g.QualityProfiles[i]
			}
		}
	}
	if offered == nil {
		return fmt.Errorf("TRaSH Guides offers no %s quality profile %s", app, qualityProfile)
	}
	groups, optional := offered.pick()
	return call(ctx, c, request{
		what: "add TRaSH Guides' " + app + " quality profile " + qualityProfile, method: http.MethodPost, url: baseURL + "/api/v1/trash-guides/targets",
		header: apiKeyHeader(apiKey), body: struct {
			App            string   `json:"app"`
			QualityProfile string   `json:"qualityProfile"`
			Groups         []string `json:"groups"`
			Optional       []string `json:"optional"`
			Profiles       []string `json:"profiles"`
		}{app, qualityProfile, groups, optional, []string{}}, want: http.StatusOK,
	}, nil)
}

// trashOffered is a quality profile TRaSH Guides offers, with the Custom
// Format groups that apply to it.
type trashOffered struct {
	TrashID string `json:"trashId"`
	Groups  []struct {
		TrashID string `json:"trashId"`
		Default bool   `json:"default"`
		Formats []struct {
			TrashID  string `json:"trashId"`
			Required bool   `json:"required"`
			Default  bool   `json:"default"`
		} `json:"formats"`
	} `json:"groups"`
}

// pick is the groups TRaSH Guides picks and the formats it picks one at a
// time inside them.
func (o trashOffered) pick() (groups, optional []string) {
	groups, optional = []string{}, []string{}
	for _, g := range o.Groups {
		if !g.Default {
			continue
		}
		groups = append(groups, g.TrashID)
		for _, f := range g.Formats {
			if f.Default && !f.Required {
				optional = append(optional, f.TrashID)
			}
		}
	}
	return groups, optional
}

// DefaultProfiles are the default Profiles' ids by Content Type.
func DefaultProfiles(ctx context.Context, c *http.Client, baseURL, apiKey string) (map[string]string, error) {
	var listed struct {
		Profiles []struct {
			ID          string `json:"id"`
			ContentType string `json:"contentType"`
			Default     bool   `json:"default"`
		} `json:"profiles"`
	}
	if err := call(ctx, c, request{
		what: "list the Profiles", method: http.MethodGet, url: baseURL + "/api/v1/profiles",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, &listed); err != nil {
		return nil, err
	}
	out := map[string]string{}
	for _, p := range listed.Profiles {
		if p.Default {
			out[p.ContentType] = p.ID
		}
	}
	return out, nil
}

// MakeDefaultProfile makes Profile id its Content Type's default.
func MakeDefaultProfile(ctx context.Context, c *http.Client, baseURL, apiKey, id string) error {
	err := call(ctx, c, request{
		what: "make Profile " + id + " the default", method: http.MethodPost, url: baseURL + "/api/v1/profiles/" + id + "/default",
		header: apiKeyHeader(apiKey), want: http.StatusOK,
	}, nil)
	return err
}

// SetAddress sets the address the Controller builds its links on.
func SetAddress(ctx context.Context, c *http.Client, baseURL, apiKey, address string) error {
	var set struct{}
	err := call(ctx, c, request{
		what: "set the address", method: http.MethodPut, url: baseURL + "/api/v1/identity/address",
		header: apiKeyHeader(apiKey), body: struct {
			Address string `json:"address"`
		}{address}, want: http.StatusOK,
	}, &set)
	return err
}

func CreateSignupLink(ctx context.Context, c *http.Client, baseURL, apiKey, email string, grant *scenario.MemberRequests) (string, error) {
	var issued struct {
		URL string `json:"url"`
	}
	err := call(ctx, c, request{
		what: "issue a Signup link for " + email, method: http.MethodPost, url: baseURL + "/api/v1/signup-links",
		header: apiKeyHeader(apiKey), body: struct {
			Email    string        `json:"email"`
			Requests *requestGrant `json:"requests,omitempty"`
		}{email, requestGrantOf(grant)}, want: http.StatusCreated,
	}, &issued)
	return issued.URL, err
}

type requestGrant struct {
	AutoApprove bool           `json:"autoApprove"`
	Limits      []requestLimit `json:"limits"`
}

type requestLimit struct {
	ContentType string `json:"contentType"`
	Weekly      *int   `json:"weekly"`
}

func requestGrantOf(g *scenario.MemberRequests) *requestGrant {
	if g == nil {
		return nil
	}
	out := &requestGrant{AutoApprove: g.AutoApprove, Limits: []requestLimit{}}
	for _, t := range slices.Sorted(maps.Keys(g.Limits)) {
		out.Limits = append(out.Limits, requestLimit{ContentType: t, Weekly: g.Limits[t]})
	}
	return out
}

// MakeRequest makes r as the Member signed in with session, and returns
// the new Request's id.
func MakeRequest(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, r scenario.Request) (string, error) {
	var made struct {
		Request struct {
			ID string `json:"id"`
		} `json:"request"`
	}
	err := call(ctx, c, request{
		what: "make " + r.By + "'s Request for " + r.ContentType + " " + r.Key, method: http.MethodPost, url: baseURL + "/api/v1/account/requests",
		header: http.Header{"Cookie": {session.String()}}, body: struct {
			ContentType string   `json:"contentType"`
			Key         string   `json:"key"`
			Levels      []string `json:"levels,omitempty"`
			Items       []string `json:"items,omitempty"`
			Future      bool     `json:"future,omitempty"`
			Note        string   `json:"note,omitempty"`
		}{r.ContentType, r.Key, r.Levels, r.Items, r.Future, r.Note}, want: http.StatusCreated,
	}, &made)
	return made.Request.ID, err
}

// ReadRequest reads the Request id as the Member signed in with session.
func ReadRequest(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, id string) error {
	return call(ctx, c, request{
		what: "read Request " + id, method: http.MethodGet, url: baseURL + "/api/v1/account/requests/" + id,
		header: http.Header{"Cookie": {session.String()}}, want: http.StatusOK,
	}, nil)
}

// RedeemSignupLink makes the Account a Signup link's token was issued for,
// as its page does, and returns the Account's id and the session cookie
// the redeem signed in with.
func RedeemSignupLink(ctx context.Context, c *http.Client, baseURL, token, displayName, pin string) (string, *http.Cookie, error) {
	var joined struct {
		Account struct {
			ID string `json:"id"`
		} `json:"account"`
	}
	var cookies []*http.Cookie
	err := call(ctx, c, request{
		what: "redeem the Signup link for " + displayName, method: http.MethodPost, url: baseURL + "/api/v1/signup-links/by-token/" + token + "/account",
		body: struct {
			DisplayName string `json:"displayName"`
			PIN         string `json:"pin"`
		}{displayName, pin}, want: http.StatusOK, cookies: &cookies,
	}, &joined)
	if err != nil {
		return "", nil, err
	}
	for _, ck := range cookies {
		if ck.Name == identity.CookieName {
			return joined.Account.ID, ck, nil
		}
	}
	return "", nil, fmt.Errorf("redeem the Signup link for %s: no session cookie", displayName)
}

func SignOut(ctx context.Context, c *http.Client, baseURL string, cookie *http.Cookie) error {
	err := call(ctx, c, request{
		what: "sign out", method: http.MethodDelete, url: baseURL + "/api/v1/session",
		header: http.Header{"Cookie": {cookie.String()}}, want: http.StatusNoContent,
	}, nil)
	return err
}

func MakeAdmin(ctx context.Context, c *http.Client, baseURL, apiKey, id string) error {
	var account struct{}
	err := call(ctx, c, request{
		what: "make Account " + id + " an Admin", method: http.MethodPatch, url: baseURL + "/api/v1/accounts/" + id,
		header: apiKeyHeader(apiKey), body: struct {
			Admin bool `json:"admin"`
		}{true}, want: http.StatusOK,
	}, &account)
	return err
}

// Mail is the email setting as the world saves it: a server without TLS
// or sign-in.
type Mail struct {
	Host        string `json:"host"`
	Port        uint16 `json:"port"`
	Security    string `json:"security"`
	Username    string `json:"username,omitempty"`
	Password    string `json:"password,omitempty"`
	FromAddress string `json:"fromAddress"`
	FromName    string `json:"fromName"`
}

func SetMail(ctx context.Context, c *http.Client, baseURL, apiKey string, m Mail) error {
	var settings struct{}
	err := call(ctx, c, request{
		what: "save the email setting", method: http.MethodPatch, url: baseURL + "/api/v1/mail/settings",
		header: apiKeyHeader(apiKey), body: m, want: http.StatusOK,
	}, &settings)
	return err
}

// SetStorageLevels saves the Health Storage levels in bytes.
func SetStorageLevels(ctx context.Context, c *http.Client, baseURL, apiKey string, l scenario.LibraryLevels) error {
	type amount struct {
		Amount int64  `json:"amount"`
		Unit   string `json:"unit"`
	}
	var settings struct{}
	return call(ctx, c, request{
		what: "save the Storage levels", method: http.MethodPatch, url: baseURL + "/api/v1/system/health/settings",
		header: apiKeyHeader(apiKey), body: struct {
			WarnBelow  amount `json:"warnBelow"`
			ErrorBelow amount `json:"errorBelow"`
		}{amount{int64(l.WarnBelow), "bytes"}, amount{int64(l.ErrorBelow), "bytes"}}, want: http.StatusOK,
	}, &settings)
}

// SetSeeding saves the seeding settings and the Seeding goals task's
// cadence that sd sets, each in whole seconds.
func SetSeeding(ctx context.Context, c *http.Client, baseURL, apiKey string, sd scenario.LibrarySeeding) error {
	values := map[string]int64{}
	if sd.Margin > 0 {
		values["trackers.margin"] = int64(sd.Margin / time.Second)
	}
	if sd.WarnAfter > 0 {
		values["trackers.warnAfter"] = int64(sd.WarnAfter / time.Second)
	}
	if len(values) > 0 {
		var settings struct{}
		err := call(ctx, c, request{
			what: "save the seeding settings", method: http.MethodPatch, url: baseURL + "/api/v1/trackers/settings",
			header: apiKeyHeader(apiKey), body: map[string]any{"values": values}, want: http.StatusOK,
		}, &settings)
		if err != nil {
			return err
		}
	}
	if sd.Cadence == 0 {
		return nil
	}
	var task struct{}
	return call(ctx, c, request{
		what: "set the Seeding goals cadence", method: http.MethodPatch, url: baseURL + "/api/v1/tasks/seeding-goals",
		header: apiKeyHeader(apiKey), body: map[string]int64{"cadence": int64(sd.Cadence / time.Second)}, want: http.StatusOK,
	}, &task)
}

// SetImporting saves the smallest video file and the sample share an
// Import leaves out by, 0 for none.
func SetImporting(ctx context.Context, c *http.Client, baseURL, apiKey string, im scenario.LibraryImporting) error {
	var settings struct{}
	return call(ctx, c, request{
		what: "save the Importing settings", method: http.MethodPatch, url: baseURL + "/api/v1/imports/importing-settings",
		header: apiKeyHeader(apiKey), want: http.StatusOK, body: map[string]any{"values": map[string]int64{
			"library.importing.smallestVideo": int64(im.SmallestVideoFile), "library.importing.sampleShorter": int64(im.SampleShorterThan),
		}},
	}, &settings)
}

// SetAutomaticSearch saves the Backlog search and RSS sync switches a
// sets. A switch a leaves unset keeps its value.
func SetAutomaticSearch(ctx context.Context, c *http.Client, baseURL, apiKey string, a scenario.LibraryAutomaticSearch) error {
	values := map[string]bool{}
	if a.BacklogSearch != nil {
		values["search.backlogOn"] = *a.BacklogSearch
	}
	if a.RSSSync != nil {
		values["search.rssOn"] = *a.RSSSync
	}
	var settings struct{}
	return call(ctx, c, request{
		what: "save the Automatic search settings", method: http.MethodPatch, url: baseURL + "/api/v1/search-settings",
		header: apiKeyHeader(apiKey), want: http.StatusOK, body: map[string]any{"values": values},
	}, &settings)
}

// SetMetadataKey saves key as the Admin's key for provider, which a holder
// tests first.
func SetMetadataKey(ctx context.Context, c *http.Client, baseURL, apiKey, provider, key string) error {
	var status struct{}
	return call(ctx, c, request{
		what: "set the " + provider + " key", method: http.MethodPut, url: baseURL + "/api/v1/metadata/providers/" + provider + "/key",
		header: apiKeyHeader(apiKey), body: struct {
			Key string `json:"key"`
		}{key}, want: http.StatusOK,
	}, &status)
}

// SetChallengeSolver sets the Challenge solver of the Node with id to
// address, as an Admin does in that Node's Searching section.
func SetChallengeSolver(ctx context.Context, c *http.Client, baseURL, apiKey, id, address string) error {
	var solver struct{}
	return call(ctx, c, request{
		what: "set the Challenge solver", method: http.MethodPut, url: baseURL + "/api/v1/nodes/" + id + "/challenge-solver",
		header: apiKeyHeader(apiKey), body: map[string]string{"address": address}, want: http.StatusOK,
	}, &solver)
}

func apiKeyHeader(key string) http.Header { return http.Header{"X-Api-Key": {key}} }

type request struct {
	what, method, url string
	header            http.Header
	body              any
	want              int
	cookies           *[]*http.Cookie
}

// call sends r once and decodes a reply with the status r wants into out.
func call(ctx context.Context, c *http.Client, r request, out any) error {
	var body io.Reader = http.NoBody
	if r.body != nil {
		data, err := json.Marshal(r.body)
		if err != nil {
			return fmt.Errorf("%s: %w", r.what, err)
		}
		body = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, r.method, r.url, body)
	if err != nil {
		return fmt.Errorf("%s: %w", r.what, err)
	}
	for k, v := range r.header {
		req.Header[k] = v
	}
	if r.body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	res, err := c.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", r.what, err)
	}
	defer func() { _ = res.Body.Close() }()
	reply, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("%s: %w", r.what, err)
	}
	if res.StatusCode != r.want {
		return fmt.Errorf("%s: %d %s", r.what, res.StatusCode, bytes.TrimSpace(reply))
	}
	if r.cookies != nil {
		*r.cookies = res.Cookies()
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(reply, out); err != nil {
		return fmt.Errorf("%s: %w", r.what, err)
	}
	return nil
}

// NewConnection is a notification connection as an Admin adds it. Events
// left out are the provider's recommended ones.
type NewConnection struct {
	Name     string            `json:"name"`
	Provider string            `json:"provider"`
	On       bool              `json:"on"`
	Posters  bool              `json:"posters"`
	Node     string            `json:"node,omitempty"`
	Values   map[string]any    `json:"values,omitempty"`
	Secrets  map[string]string `json:"secrets,omitempty"`
}

func AddNotificationConnection(ctx context.Context, c *http.Client, baseURL, apiKey string, nc NewConnection) error {
	return call(ctx, c, request{
		what: "add the notification connection " + nc.Name, method: http.MethodPost, url: baseURL + "/api/v1/notifications/connections",
		header: apiKeyHeader(apiKey), body: nc, want: http.StatusCreated,
	}, nil)
}

// Disable turns the Account id off.
func Disable(ctx context.Context, c *http.Client, baseURL, apiKey, id string) error {
	var account struct{}
	return call(ctx, c, request{
		what: "turn Account " + id + " off", method: http.MethodPatch, url: baseURL + "/api/v1/accounts/" + id,
		header: apiKeyHeader(apiKey), body: struct {
			Disabled bool `json:"disabled"`
		}{true}, want: http.StatusOK,
	}, &account)
}

// SetRequestSettings saves the Requests settings values, by key.
func SetRequestSettings(ctx context.Context, c *http.Client, baseURL, apiKey string, values map[string]any) error {
	var settings struct{}
	return call(ctx, c, request{
		what: "save the Requests settings", method: http.MethodPut, url: baseURL + "/api/v1/requests/settings",
		header: apiKeyHeader(apiKey), body: struct {
			Values map[string]any `json:"values"`
		}{values}, want: http.StatusOK,
	}, &settings)
}

// Follow follows the Request id as the Member signed in with session.
func Follow(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, id string) error {
	return call(ctx, c, request{
		what: "follow Request " + id, method: http.MethodPut, url: baseURL + "/api/v1/account/requests/" + id + "/following",
		header: http.Header{"Cookie": {session.String()}}, want: http.StatusNoContent,
	}, nil)
}

// EditMyEmail turns on the switches of the built-in Email of the Member
// signed in with session, and turns off the rest.
func EditMyEmail(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, switches []string) error {
	var email struct{}
	return call(ctx, c, request{
		what: "set the Member's Email switches", method: http.MethodPatch, url: baseURL + "/api/v1/account/notifications/email",
		header: http.Header{"Cookie": {session.String()}}, body: struct {
			Events []string `json:"events"`
		}{switches}, want: http.StatusOK,
	}, &email)
}

// MyConnection is a notification connection as a Member adds it, on with
// the switches that start on.
type MyConnection struct {
	Name     string            `json:"name"`
	Provider string            `json:"provider"`
	On       bool              `json:"on"`
	Values   map[string]any    `json:"values,omitempty"`
	Secrets  map[string]string `json:"secrets,omitempty"`
}

// AddMyConnection adds nc as the Member signed in with session.
func AddMyConnection(ctx context.Context, c *http.Client, baseURL string, session *http.Cookie, nc MyConnection) error {
	var made struct{}
	return call(ctx, c, request{
		what: "add the Member's notification connection " + nc.Name, method: http.MethodPost, url: baseURL + "/api/v1/account/notifications/connections",
		header: http.Header{"Cookie": {session.String()}}, body: nc, want: http.StatusCreated,
	}, &made)
}
