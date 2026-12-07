// Package intakeapi serves the SlipStream v1 step's Intake: what a Node
// found, a run's preview and its mappings.
package intakeapi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

type Guide interface {
	// Intake is the Intake, false unless the Node is a Controller.
	Intake() (*engine.Intake, bool)
}

func open(g Guide) *engine.Intake {
	in, ok := g.Intake()
	if !ok {
		panic("intakeapi: an operation ran on a Node that is no Controller")
	}
	return in
}

type emailProblem struct {
	Person   int64  `json:"person" doc:"The v1 user's id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

var (
	runNotFound      = api.NewCode(http.StatusNotFound, "intake_run_not_found", "No Intake run has that id")
	notFirstSetup    = api.NewCode(http.StatusConflict, "not_first_setup", "SlipStream v1 can be brought in only during first setup")
	libraryNotEmpty  = api.NewCode(http.StatusConflict, "library_not_empty", "SlipStream v1 can be brought in only while the library has no movie or series")
	runStarted       = api.NewCode(http.StatusConflict, "run_started", "The run is bringing in or brought in, so it can't change")
	runNotReady      = api.NewCode(http.StatusConflict, "run_not_ready", "The run's preview isn't ready yet")
	nodeNotReady     = api.NewCode(http.StatusConflict, "node_not_ready", "The Node isn't Ready")
	runNotBrought    = api.NewCode(http.StatusConflict, "run_not_brought_in", "Reset links go out once the run is brought in")
	addressUnset     = api.NewCode(http.StatusConflict, "address_unset", "Set SlipStream's address first, so links point somewhere people can reach")
	mappingInvalid   = api.NewCode(http.StatusUnprocessableEntity, "mapping_invalid", "A mapping names something the run or SlipStream doesn't have")
	emailTaken       = api.NewCarryingMembers[emailProblem](http.StatusConflict, "email_taken", "An Account already has this email")
	emailRepeated    = api.NewCarryingMembers[emailProblem](http.StatusConflict, "email_repeated", "Two people have this email")
	emailInvalid     = api.NewCarryingMembers[emailProblem](http.StatusUnprocessableEntity, "email_invalid", "Enter an email like name@example.com")
	firstSetupErrors = []*api.Code{notFirstSetup, libraryNotEmpty}
)

func answer(err error) error {
	switch {
	case errors.Is(err, engine.ErrNoRun):
		return runNotFound
	case errors.Is(err, engine.ErrNotFirstSetup):
		return notFirstSetup
	case errors.Is(err, engine.ErrLibraryNotEmpty):
		return libraryNotEmpty
	case errors.Is(err, engine.ErrRunStarted):
		return runStarted
	case errors.Is(err, engine.ErrNotReady):
		return runNotReady
	case errors.Is(err, engine.ErrNodeAway):
		return nodeNotReady
	case errors.Is(err, engine.ErrNotBrought):
		return runNotBrought
	case errors.Is(err, engine.ErrReconciling):
		return api.Reconciling
	case errors.Is(err, jobs.ErrUpdating):
		return api.Updating
	case errors.Is(err, identity.ErrAddressUnset):
		return addressUnset
	}
	if e, ok := errors.AsType[*engine.EmailError](err); ok {
		p := emailProblem{Person: int64(e.Person), Username: e.Username, Email: e.Email}
		switch e.Problem {
		case engine.EmailTaken:
			return emailTaken.Explained("You use "+e.Email+". Choose This is you, or enter another email.", p)
		case engine.EmailRepeated:
			return emailRepeated.Explained("Two people have "+e.Email+".", p)
		case engine.EmailInvalid:
		}
		return emailInvalid.Explained("Enter an email like name@example.com.", p)
	}
	if e, ok := errors.AsType[*engine.MappingError](err); ok {
		return mappingInvalid.Because(e.What)
	}
	return err
}

type foundNode struct {
	Node    string   `json:"node" format:"uuid"`
	Name    string   `json:"name"`
	Account string   `json:"account" doc:"The account SlipStream runs as on the Node, whose default place was searched"`
	Paths   []string `json:"paths" nullable:"false" doc:"SlipStream v1 databases at v1's default place, in the Node's path style"`
}

type intakeFoundOutput struct {
	Body struct {
		Nodes []foundNode `json:"nodes" nullable:"false" doc:"Each Ready Node that answered"`
	}
}

type intakeSourceInput struct {
	Source string `query:"source" enum:"slipstream-v1" required:"true"`
}

type createIntakeRunInput struct {
	Body struct {
		Source string `json:"source" enum:"slipstream-v1"`
		Node   string `json:"node" format:"uuid"`
		Path   string `json:"path" minLength:"1" maxLength:"4096" doc:"The database file's absolute path in the Node's path style"`
	}
}

type intakeRunIDInput struct {
	ID string `path:"id" format:"uuid"`
}

type count struct {
	Kind    string `json:"kind" doc:"setting, mail, client, connection, account, request, member, member-connection, email, indexer, or work:<Content Type> for Works"`
	Outcome string `json:"outcome" enum:"bring,stay,have"`
	N       int    `json:"n"`
}

type refusal struct {
	Code string `json:"code" enum:"not_v1,v1_too_old,v1_too_new,v1_developer,wal_without_shm,unreadable"`
	Text string `json:"text" doc:"What to do"`
}

type folder struct {
	ID          int64   `json:"id"`
	Path        string  `json:"path" doc:"As SlipStream v1 stored it"`
	ContentType string  `json:"contentType"`
	Works       int     `json:"works"`
	Root        *string `json:"root" nullable:"true" format:"uuid" doc:"The library root its Works go to; null leaves them behind"`
	Found       int     `json:"found" doc:"How many of its Works' folders are in the root"`
}

type profile struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	ContentType string  `json:"contentType"`
	Works       int     `json:"works"`
	Profile     *string `json:"profile" nullable:"true" format:"uuid" doc:"The Profile its Works want; null while its kind has no default Profile"`
}

type person struct {
	ID       int64  `json:"id"`
	Username string `json:"username"`
	Admin    bool   `json:"admin"`
	Disabled bool   `json:"disabled"`
	Email    string `json:"email" doc:"Empty for none"`
	You      bool   `json:"you" doc:"This is the Admin who chose the file"`
}

type plex struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type run struct {
	ID            string           `json:"id" format:"uuid"`
	Source        string           `json:"source" enum:"slipstream-v1"`
	Node          string           `json:"node" format:"uuid"`
	Path          string           `json:"path"`
	State         string           `json:"state" enum:"reading,refused,fetching,ready,bringing-in,brought-in"`
	SnapshotAt    *time.Time       `json:"snapshotAt,omitempty" doc:"When the snapshot was taken; absent while reading"`
	Refusal       *refusal         `json:"refusal,omitempty" doc:"Why the file isn't read; only while refused"`
	Progress      *engine.Progress `json:"progress,omitempty" doc:"Records read so far; only while fetching"`
	Counts        []count          `json:"counts" nullable:"false"`
	Folders       []folder         `json:"folders" nullable:"false" doc:"SlipStream v1's library folders; empty until ready"`
	Profiles      []profile        `json:"profiles" nullable:"false" doc:"SlipStream v1's quality profiles; empty until ready"`
	People        []person         `json:"people" nullable:"false" doc:"SlipStream v1's users; empty until ready"`
	Plex          *plex            `json:"plex,omitempty" doc:"SlipStream v1's Plex server, which Connect Plex chooses"`
	NotResponding string           `json:"notResponding,omitempty" doc:"The metadata source that didn't answer the last read while fetching, such as TMDB; SlipStream retries automatically"`
	Kinds         []kindProgress   `json:"kinds" nullable:"false" doc:"Rows brought in so far per kind, once bringing in started"`
	Roots         []rootMatching   `json:"roots" nullable:"false" doc:"How matching files goes on each library root, once brought in"`
	Unsent        int              `json:"unsent" doc:"People brought in a Reset link reaches who weren't sent one"`
	Sent          int              `json:"sent" doc:"People brought in whose Reset link email went out"`
}

type kindProgress struct {
	Kind  string `json:"kind"`
	Done  int    `json:"done"`
	Total int    `json:"total"`
}

type rootMatching struct {
	Root        string `json:"root" format:"uuid"`
	Label       string `json:"label" doc:"The root in words, such as Movies library root on den"`
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	Works       int    `json:"works" doc:"Works brought in to the root"`
	Matched     int    `json:"matched" doc:"Of them, those with files"`
	Compared    bool   `json:"compared" doc:"The root's first comparison after the run finished"`
	Waiting     string `json:"waiting,omitempty" doc:"The Node the comparison waits for while it isn't Ready"`
}

type intakeRunOutput struct{ Body run }

func idOf(u storage.UUID) string { return u.String() }

func runOf(v engine.View, source func(works.TypeID) string) run {
	r := v.Run
	out := run{
		ID: idOf(r.ID.UUID), Source: string(r.Source), Node: idOf(r.Node.UUID), Path: r.Path, State: string(r.State),
		Counts: []count{}, Folders: []folder{}, Profiles: []profile{}, People: []person{}, Kinds: []kindProgress{}, Roots: []rootMatching{},
		Unsent: v.Unsent, Sent: v.Sent,
	}
	if v.Waiting != "" {
		out.NotResponding = source(v.Waiting)
	}
	for _, k := range v.Kinds {
		out.Kinds = append(out.Kinds, kindProgress{Kind: string(k.Kind), Done: k.Done, Total: k.Total})
	}
	for _, m := range v.Roots {
		out.Roots = append(out.Roots, rootMatching{
			Root: idOf(m.Root.ID.UUID), Label: m.Label, Path: m.Root.Path, ContentType: string(m.Root.ContentType), Works: m.Works, Matched: m.Matched,
			Compared: m.Compared, Waiting: m.Waiting,
		})
	}
	if !r.SnapshotAt.IsZero() {
		at := r.SnapshotAt.Time().UTC()
		out.SnapshotAt = &at
	}
	if r.State == engine.Refused {
		out.Refusal = &refusal{Code: string(r.Refusal), Text: refusals[r.Refusal]}
	}
	if v.Progress != nil {
		out.Progress = v.Progress
	}
	for _, c := range v.Counts {
		out.Counts = append(out.Counts, count{Kind: string(c.Kind), Outcome: string(c.Outcome), N: c.N})
	}
	for _, f := range v.Folders {
		w := folder{ID: int64(f.ID), Path: f.Path, ContentType: string(f.Type), Works: f.Works, Found: f.Found}
		if f.To != nil {
			s := f.To.String()
			w.Root = &s
		}
		out.Folders = append(out.Folders, w)
	}
	for _, p := range v.Profiles {
		w := profile{ID: int64(p.ID), Name: p.Name, ContentType: string(p.Type), Works: p.Works}
		if p.To != nil {
			s := p.To.String()
			w.Profile = &s
		}
		out.Profiles = append(out.Profiles, w)
	}
	for _, p := range v.People {
		out.People = append(out.People, person{ID: int64(p.ID), Username: p.Username, Admin: p.Admin, Disabled: p.Disabled, Email: p.Email, You: p.You})
	}
	if r.Mappings.Plex != nil {
		out.Plex = &plex{ID: r.Mappings.Plex.ID, Name: r.Mappings.Plex.Name}
	}
	return out
}

type intakeRowsInput struct {
	ID      string `path:"id" format:"uuid"`
	Kind    string `query:"kind" maxLength:"64" doc:"Only rows of this kind"`
	Outcome string `query:"outcome" enum:"bring,stay,have" doc:"Only rows with this outcome"`
	After   string `query:"after" maxLength:"512" doc:"The next cursor of the page before"`
	Limit   int    `query:"limit" minimum:"1" maximum:"500" default:"100"`
}

type reason struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

type row struct {
	Kind     string  `json:"kind"`
	SourceID string  `json:"sourceId" doc:"The row's id in the source"`
	Label    string  `json:"label"`
	Outcome  string  `json:"outcome" enum:"bring,stay,have"`
	Reason   *reason `json:"reason,omitempty" doc:"Why it stays behind, or how it comes over changed"`
	Folder   string  `json:"folder,omitempty" doc:"A Work's folder in its library root, once found there"`
}

type intakeRowsOutput struct {
	Body struct {
		Rows []row  `json:"rows" nullable:"false"`
		Next string `json:"next,omitempty" doc:"The cursor of the next page; absent on the last"`
	}
}

type folderChoice struct {
	ID   int64   `json:"id"`
	Root *string `json:"root" required:"true" nullable:"true" format:"uuid" doc:"A library root of the folder's kind; null leaves its Works behind"`
}

type profileChoice struct {
	ID      int64  `json:"id"`
	Profile string `json:"profile" format:"uuid"`
}

type personChoice struct {
	ID    int64  `json:"id"`
	Email string `json:"email,omitempty" maxLength:"320" doc:"Empty for none"`
	You   bool   `json:"you,omitempty" doc:"This admin row is you"`
}

type leaveChoice struct {
	Kind     string `json:"kind" maxLength:"64"`
	SourceID string `json:"sourceId" maxLength:"512"`
	Leave    bool   `json:"leave" doc:"Leave the row behind; false brings it in"`
}

type patchIntakeRunInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Folders  []folderChoice  `json:"folders,omitempty" maxItems:"10000"`
		Profiles []profileChoice `json:"profiles,omitempty" maxItems:"10000"`
		People   []personChoice  `json:"people,omitempty" maxItems:"10000"`
		Leave    []leaveChoice   `json:"leave,omitempty" maxItems:"10000"`
	}
}

func uuidOf(s string, c *api.Code) (storage.UUID, error) {
	u, err := storage.ParseUUID(s)
	if err != nil {
		return storage.UUID{}, c
	}
	return u, nil
}

func patchOf(in *patchIntakeRunInput) (engine.Patch, error) {
	p := engine.Patch{Folders: map[intake.FolderID]*roots.ID{}, Profiles: map[intake.ProfileID]targets.ProfileID{}, People: map[intake.PersonID]engine.Choice{}, Leave: map[string]bool{}}
	for _, f := range in.Body.Folders {
		if f.Root == nil {
			p.Folders[intake.FolderID(f.ID)] = nil
			continue
		}
		u, err := uuidOf(*f.Root, mappingInvalid)
		if err != nil {
			return engine.Patch{}, err
		}
		p.Folders[intake.FolderID(f.ID)] = &roots.ID{UUID: u}
	}
	for _, pr := range in.Body.Profiles {
		u, err := uuidOf(pr.Profile, mappingInvalid)
		if err != nil {
			return engine.Patch{}, err
		}
		p.Profiles[intake.ProfileID(pr.ID)] = targets.ProfileID{UUID: u}
	}
	for _, pe := range in.Body.People {
		p.People[intake.PersonID(pe.ID)] = engine.Choice{Email: pe.Email, You: pe.You}
	}
	for _, l := range in.Body.Leave {
		p.Leave[engine.RowKey{Kind: engine.Kind(l.Kind), SourceID: l.SourceID}.String()] = l.Leave
	}
	return p, nil
}

// cursor is a row key as a page's next cursor.
func cursor(k engine.RowKey) string { return string(k.Kind) + "\n" + k.SourceID }

func afterOf(s string) engine.RowKey {
	kind, id, _ := strings.Cut(s, "\n")
	return engine.RowKey{Kind: engine.Kind(kind), SourceID: id}
}

type handlers struct{ g Guide }

// source names t's metadata source, such as TMDB.
func (h handlers) source(t works.TypeID) string {
	d, _ := open(h.g).Describe(t)
	return d.Source
}

type resetLink struct {
	Account   string    `json:"account" format:"uuid"`
	Name      string    `json:"name"`
	Email     string    `json:"email" format:"email"`
	URL       string    `json:"url" format:"uri"`
	ExpiresAt time.Time `json:"expiresAt"`
}

type intakeResetLinksOutput struct {
	Body struct {
		Batch    string      `json:"batch" format:"uuid" doc:"The batch identity.reset-link-sent names as each email settles"`
		Mail     bool        `json:"mail" doc:"Mail is set up, so the links are emailed one at a time; false: copy them only"`
		Lifetime int64       `json:"lifetime" doc:"How long each link works, in seconds"`
		Links    []resetLink `json:"links" nullable:"false" doc:"Shown only in this response"`
	}
}

func (h handlers) startIntakeRun(ctx context.Context, by identity.Admin, in *intakeRunIDInput) (*intakeRunOutput, error) {
	id, err := uuidOf(in.ID, runNotFound)
	if err != nil {
		return nil, err
	}
	v, err := open(h.g).Start(ctx, by, engine.RunID{UUID: id})
	if err != nil {
		return nil, answer(err)
	}
	return &intakeRunOutput{Body: runOf(v, h.source)}, nil
}

func (h handlers) sendIntakeResetLinks(ctx context.Context, by identity.Admin, in *intakeRunIDInput) (*intakeResetLinksOutput, error) {
	id, err := uuidOf(in.ID, runNotFound)
	if err != nil {
		return nil, err
	}
	b, err := open(h.g).ResetLinks(ctx, by, engine.RunID{UUID: id})
	if err != nil {
		return nil, answer(err)
	}
	out := &intakeResetLinksOutput{}
	out.Body.Batch, out.Body.Mail, out.Body.Lifetime = b.ID.String(), b.Mail, int64(b.Lifetime.Seconds())
	out.Body.Links = make([]resetLink, len(b.Links))
	for i, l := range b.Links {
		out.Body.Links[i] = resetLink{Account: l.Account.String(), Name: l.Name, Email: l.Email, URL: l.URL, ExpiresAt: l.ExpiresAt}
	}
	return out, nil
}

func (h handlers) getIntakeFound(ctx context.Context, by identity.Admin, _ *intakeSourceInput) (*intakeFoundOutput, error) {
	found, err := open(h.g).Found(ctx, by)
	if err != nil {
		return nil, answer(err)
	}
	out := &intakeFoundOutput{}
	out.Body.Nodes = []foundNode{}
	for _, f := range found {
		out.Body.Nodes = append(out.Body.Nodes, foundNode{Node: idOf(f.Node.UUID), Name: f.Name, Account: f.Account, Paths: append([]string{}, f.Paths...)})
	}
	return out, nil
}

func (h handlers) createIntakeRun(ctx context.Context, by identity.Admin, in *createIntakeRunInput) (*intakeRunOutput, error) {
	node, err := uuidOf(in.Body.Node, nodeNotReady)
	if err != nil {
		return nil, err
	}
	created, err := open(h.g).Create(ctx, by, engine.Source(in.Body.Source), role.NodeID{UUID: node}, in.Body.Path)
	if err != nil {
		return nil, answer(err)
	}
	return &intakeRunOutput{Body: runOf(engine.View{Run: created}, h.source)}, nil
}

func (h handlers) getCurrentIntakeRun(ctx context.Context, by identity.Admin, _ *struct{}) (*intakeRunOutput, error) {
	v, ok, err := open(h.g).Current(ctx, by)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, runNotFound
	}
	return &intakeRunOutput{Body: runOf(v, h.source)}, nil
}

func (h handlers) listIntakeRows(ctx context.Context, by identity.Admin, in *intakeRowsInput) (*intakeRowsOutput, error) {
	id, err := uuidOf(in.ID, runNotFound)
	if err != nil {
		return nil, err
	}
	limit := in.Limit
	got, err := open(h.g).Rows(ctx, by, engine.RunID{UUID: id}, engine.Page{
		Kind: engine.Kind(in.Kind), Outcome: engine.Outcome(in.Outcome), After: afterOf(in.After), Limit: limit + 1,
	})
	if err != nil {
		return nil, answer(err)
	}
	out := &intakeRowsOutput{}
	out.Body.Rows = []row{}
	describe := open(h.g).Describe
	for i, r := range got {
		if i == limit {
			out.Body.Next = cursor(got[i-1].RowKey)
			break
		}
		w := row{Kind: string(r.Kind), SourceID: r.SourceID, Label: r.Label, Outcome: string(r.Outcome), Folder: r.Folder}
		if r.Reason != nil {
			w.Reason = &reason{Code: string(r.Reason.Code), Text: words(*r.Reason, describe)}
		}
		out.Body.Rows = append(out.Body.Rows, w)
	}
	return out, nil
}

func (h handlers) patchIntakeRun(ctx context.Context, by identity.Admin, in *patchIntakeRunInput) (*intakeRunOutput, error) {
	id, err := uuidOf(in.ID, runNotFound)
	if err != nil {
		return nil, err
	}
	p, err := patchOf(in)
	if err != nil {
		return nil, err
	}
	v, err := open(h.g).Patch(ctx, by, engine.RunID{UUID: id}, p)
	if err != nil {
		return nil, answer(err)
	}
	return &intakeRunOutput{Body: runOf(v, h.source)}, nil
}

func (h handlers) discardIntakeRun(ctx context.Context, by identity.Admin, in *intakeRunIDInput) (*struct{}, error) {
	id, err := uuidOf(in.ID, runNotFound)
	if err != nil {
		return nil, err
	}
	return nil, answer(open(h.g).Discard(ctx, by, engine.RunID{UUID: id}))
}

func Routes(r *api.Router, g Guide) {
	o := r.Owner("intake", api.Admin)
	h := handlers{g}

	api.Register(o, api.Admin, api.Op{
		ID:      "getIntakeFound",
		Method:  http.MethodGet,
		Path:    "/intake/found",
		Summary: "Find SlipStream v1's database at its default place on each Ready Node",
		Status:  http.StatusOK,
		Errors:  firstSetupErrors,
	}, h.getIntakeFound)

	api.Register(o, api.Admin, api.Op{
		ID:      "createIntakeRun",
		Method:  http.MethodPost,
		Path:    "/intake/runs",
		Summary: "Read a database file on a Node, replacing a run that hasn't started bringing in",
		Status:  http.StatusCreated,
		Errors:  append([]*api.Code{runStarted, nodeNotReady}, firstSetupErrors...),
	}, h.createIntakeRun)

	api.Register(o, api.Admin, api.Op{
		ID:      "getCurrentIntakeRun",
		Method:  http.MethodGet,
		Path:    "/intake/runs/current",
		Summary: "Get the open Intake run, or the one brought in, with its preview",
		Status:  http.StatusOK,
		Errors:  []*api.Code{runNotFound},
	}, h.getCurrentIntakeRun)

	api.Register(o, api.Admin, api.Op{
		ID:      "listIntakeRows",
		Method:  http.MethodGet,
		Path:    "/intake/runs/{id}/rows",
		Summary: "List a run's rows in pages",
		Status:  http.StatusOK,
		Errors:  []*api.Code{runNotFound},
	}, h.listIntakeRows)

	api.Register(o, api.Admin, api.Op{
		ID:      "patchIntakeRun",
		Method:  http.MethodPatch,
		Path:    "/intake/runs/{id}",
		Summary: "Change a ready run's mappings and which rows come over",
		Status:  http.StatusOK,
		Errors:  []*api.Code{runNotFound, runStarted, runNotReady, mappingInvalid, emailTaken.Code, emailRepeated.Code, emailInvalid.Code},
	}, h.patchIntakeRun)

	api.Register(o, api.Admin, api.Op{
		ID:      "startIntakeRun",
		Method:  http.MethodPost,
		Path:    "/intake/runs/{id}/start",
		Summary: "Start bringing in a ready run; a run already bringing in changes nothing",
		Status:  http.StatusOK,
		Errors:  []*api.Code{runNotFound, runNotReady, api.Reconciling, api.Updating, emailTaken.Code, emailRepeated.Code, emailInvalid.Code},
	}, h.startIntakeRun)

	api.Register(o, api.Admin, api.Op{
		ID:      "sendIntakeResetLinks",
		Method:  http.MethodPost,
		Path:    "/intake/runs/{id}/reset-links",
		Summary: "Issue a Reset link to each person the run brought in who wasn't sent one, and email them in the background",
		Status:  http.StatusOK,
		Errors:  []*api.Code{runNotFound, runNotBrought, addressUnset},
	}, h.sendIntakeResetLinks)

	api.Register(o, api.Admin, api.Op{
		ID:      "discardIntakeRun",
		Method:  http.MethodDelete,
		Path:    "/intake/runs/{id}",
		Summary: "Discard a run that hasn't started bringing in, and its snapshot",
		Status:  http.StatusNoContent,
		Errors:  []*api.Code{runNotFound, runStarted},
	}, h.discardIntakeRun)
}
