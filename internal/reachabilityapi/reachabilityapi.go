// Package reachabilityapi is S51 (Reachability diagnostic)'s operations:
// Remote access, its Exposures and suggestions, Run again, each Node's
// Network section and both settings panels, and the echo a tester fetches.
// Every operation translates HTTP; reachability decides.
package reachabilityapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"slices"
	"strconv"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/storage"
)

// Owner is the Node's Remote access.
type Owner interface {
	// Reachability is Remote access, false unless the Node is a Controller.
	Reachability() (*reachability.Reachability, bool)
}

type handlers struct{ n Owner }

func (h handlers) open() *reachability.Reachability {
	r, ok := h.n.Reachability()
	if !ok {
		panic("reachabilityapi: an Admin operation ran on a Node that is no Controller")
	}
	return r
}

var (
	exposureExists   = api.NewCode(http.StatusConflict, "exposure_exists", "This is already set up for use away from home")
	publicRequired   = api.NewCode(http.StatusUnprocessableEntity, "public_required", "Enter the address players outside your home use")
	publicNotURL     = api.NewCode(http.StatusUnprocessableEntity, "public_not_url", "Enter an http:// or https:// address with a host name")
	serverNotFound   = api.NewCode(http.StatusNotFound, "server_not_found", "No Media Server has this id")
	exposureNotFound = api.NewCode(http.StatusNotFound, "exposure_not_found", "Nothing set up for use away from home has this id")
	nothingWanted    = api.NewCode(http.StatusConflict, "nothing_wanted", "Nothing is set up for use away from home, so there is nothing to check")
	nodeNotFound     = api.NewCode(http.StatusNotFound, "node_not_found", "No Node has this id")
	echoNotFound     = api.NewCode(http.StatusNotFound, "echo_not_found", "This check has ended")
	portTaken        = api.NewCode(http.StatusConflict, "port_taken", "Another route or the Relay Node already uses this public port")
	relayNotAssigned = api.NewCode(http.StatusConflict, "relay_not_assigned", "No Node has the Relaying Role")
	alwaysRelayed    = api.NewCode(http.StatusConflict, "always_relayed", "A named port always goes through the Relay Node")
	relayedIPv6      = api.NewCode(http.StatusConflict, "ipv6_enough_relayed", "The route goes through the Relay Node, so IPv6 is enough doesn't apply")
)

func answer(err error) error {
	switch {
	case errors.Is(err, reachability.ErrExists):
		return exposureExists
	case errors.Is(err, reachability.ErrPublicRequired):
		return publicRequired
	case errors.Is(err, reachability.ErrPublicNotURL):
		return publicNotURL
	case errors.Is(err, reachability.ErrServerNotFound):
		return serverNotFound
	case errors.Is(err, reachability.ErrNotFound):
		return exposureNotFound
	case errors.Is(err, reachability.ErrNothingWanted):
		return nothingWanted
	case errors.Is(err, reachability.ErrNodeNotFound):
		return nodeNotFound
	case errors.Is(err, reachability.ErrRelayNotAssigned):
		return relayNotAssigned
	case errors.Is(err, reachability.ErrAlwaysRelayed):
		return alwaysRelayed
	case errors.Is(err, reachability.ErrRelayedIPv6):
		return relayedIPv6
	}
	var taken *reachability.CollisionError
	if errors.As(err, &taken) {
		return portTaken.Because(takenWords(taken))
	}
	return err
}

// takenWords says what has a refused forward's port on the Relay Node.
func takenWords(c *reachability.CollisionError) string {
	port := strconv.Itoa(int(c.Port))
	switch c.Kind {
	case judge.CollidesHTTPS:
		return c.Relay + " uses port 443 for the UI and portal. Choose another public port."
	case judge.CollidesLinkPort:
		return c.Relay + " uses port " + port + " for its connections to other Nodes. Choose another public port."
	case judge.CollidesWebPort:
		return c.Relay + " uses port " + port + " for SlipStream's own web pages. Choose another public port."
	case judge.CollidesForward:
	}
	return c.With + " already uses port " + port + " on " + c.Relay + ". Choose another public port."
}

func Routes(r *api.Router, n Owner) {
	o := r.Owner("reachability", api.Public)
	h := handlers{n}

	api.Register(o, api.Admin, api.Op{
		ID: "getRemoteAccess", Method: http.MethodGet, Path: "/remote-access",
		Summary: "Get Remote access: every route set up for use away from home with its verdict, the suggestions and each Node's class",
		Status:  http.StatusOK,
	}, h.get)
	api.Register(o, api.Admin, api.Op{
		ID: "addExposure", Method: http.MethodPost, Path: "/remote-access/exposures",
		Summary: "Set the UI and portal, a Media Server or a named port up for use away from home, and check it",
		Status:  http.StatusCreated, Errors: []*api.Code{exposureExists, publicRequired, publicNotURL, serverNotFound, nodeNotFound, portTaken, relayNotAssigned},
	}, h.add)
	api.Register(o, api.Admin, api.Op{
		ID: "editExposure", Method: http.MethodPatch, Path: "/remote-access/exposures/{id}",
		Summary: "Change a Media Server's public address, whether a route goes through the Relay Node, whether IPv6 is enough, or a named port, and check it again",
		Status:  http.StatusOK, Errors: []*api.Code{exposureNotFound, publicRequired, publicNotURL, nodeNotFound, portTaken, relayNotAssigned, alwaysRelayed, relayedIPv6},
	}, h.edit)
	api.Register(o, api.Admin, api.Op{
		ID: "getRelaySetup", Method: http.MethodGet, Path: "/remote-access/relay-setup",
		Summary: "Get what each step of setting up a Relay Node shows, and whether it is done",
		Status:  http.StatusOK,
	}, h.relaySetup)
	api.Register(o, api.Admin, api.Op{
		ID: "addPlexRelayUrls", Method: http.MethodPost, Path: "/remote-access/exposures/{id}/plex-urls",
		Summary: "Add the Relay Node's addresses to a relayed Plex server's custom server access URLs",
		Status:  http.StatusOK, Errors: []*api.Code{exposureNotFound, relayNotAssigned},
	}, h.addPlexRelayURLs)
	api.Register(o, api.Admin, api.Op{
		ID: "removeExposure", Method: http.MethodDelete, Path: "/remote-access/exposures/{id}",
		Summary: "Stop checking a route, and forget its result",
		Status:  http.StatusNoContent, Errors: []*api.Code{exposureNotFound},
	}, h.remove)
	api.Register(o, api.Admin, api.Op{
		ID: "dismissSuggestion", Method: http.MethodPost, Path: "/remote-access/suggestions/{id}/dismiss",
		Summary: "Hide a suggestion: ui-portal, or a Media Server's id",
		Status:  http.StatusNoContent, Errors: []*api.Code{serverNotFound},
	}, h.dismiss)
	api.Register(o, api.Admin, api.Op{
		ID: "runRemoteAccess", Method: http.MethodPost, Path: "/remote-access/run",
		Summary: "Check every route again, or one, with a fresh look at each Node's network",
		Status:  http.StatusAccepted, Errors: []*api.Code{nothingWanted, exposureNotFound},
	}, h.run)
	api.Register(o, api.Admin, api.Op{
		ID: "getNodeNetwork", Method: http.MethodGet, Path: "/remote-access/nodes/{id}",
		Summary: "Get a Node's Network section, read now with nothing sent outside the machine",
		Status:  http.StatusOK, Errors: []*api.Code{nodeNotFound},
	}, h.node)
	api.Register(o, api.Admin, api.Op{
		ID: "getNodeNetworkSettings", Method: http.MethodGet, Path: "/remote-access/nodes/{id}/settings",
		Summary: "Get a Node's Remote access settings",
		Status:  http.StatusOK, Errors: []*api.Code{nodeNotFound},
	}, h.nodeSettings)
	api.Register(o, api.Admin, api.Op{
		ID: "patchNodeNetworkSettings", Method: http.MethodPatch, Path: "/remote-access/nodes/{id}/settings",
		Summary: "Change a Node's Remote access settings by key, all or none",
		Status:  http.StatusOK, Errors: []*api.Code{nodeNotFound, settingapi.ErrOutOfRange, settingapi.ErrUnknown},
	}, h.patchNodeSettings)
	api.Register(o, api.Admin, api.Op{
		ID: "getRemoteAccessSettings", Method: http.MethodGet, Path: "/remote-access/settings",
		Summary: "Get the Remote access settings of Settings > Access",
		Status:  http.StatusOK,
	}, h.settings)
	api.Register(o, api.Admin, api.Op{
		ID: "patchRemoteAccessSettings", Method: http.MethodPatch, Path: "/remote-access/settings",
		Summary: "Change the Remote access settings by key, all or none",
		Status:  http.StatusOK, Errors: []*api.Code{settingapi.ErrOutOfRange, settingapi.ErrUnknown},
	}, h.patchSettings)
	api.RegisterDownload(o, api.Public, api.Op{
		ID: "remoteAccessEcho", Method: http.MethodGet, Path: "/remote-access/echo/{id}",
		Summary: "Answer a route test's single-use check once, so the Controller sees the test arrived from outside",
		Status:  http.StatusOK, Errors: []*api.Code{echoNotFound},
	}, "text/plain; charset=utf-8", h.echo)
}

type remoteAccessOutput struct{ Body remoteAccess }

func (h handlers) get(ctx context.Context, admin identity.Admin, _ *struct{}) (*remoteAccessOutput, error) {
	p, err := h.open().RemoteAccess(ctx, admin)
	if err != nil {
		return nil, err
	}
	return &remoteAccessOutput{Body: pageOf(p)}, nil
}

type newExposure struct {
	Kind       string `json:"kind" enum:"ui-portal,media-server,named-port"`
	ServerID   string `json:"serverId,omitempty" format:"uuid" doc:"The Media Server, for kind media-server"`
	Public     string `json:"public,omitempty" doc:"The address players outside the home use, for kind media-server"`
	Transport  string `json:"transport,omitempty" enum:"tcp,udp" doc:"For kind named-port"`
	PublicPort int    `json:"publicPort,omitempty" minimum:"1" maximum:"65535" doc:"The port the Relay Node listens on, for kind named-port"`
	Target     string `json:"target,omitempty" format:"uuid" doc:"The Node the Relay Node forwards the port to, for kind named-port"`
	Local      string `json:"local,omitempty" doc:"Where the target Node delivers the port, as host:port, for kind named-port; left out, 127.0.0.1 and the public port"`
}

type addInput struct{ Body newExposure }

type exposureOutput struct{ Body exposureView }

func writtenOf(e reachability.Named) exposureView {
	v := exposureViewOf(e.Exposure, e.Subject)
	if e.IPv6EnoughOff {
		v.Notice = "ipv6-enough-off"
	}
	return v
}

func (h handlers) add(ctx context.Context, admin identity.Admin, in *addInput) (*exposureOutput, error) {
	kind, _ := reachability.ParseKind(in.Body.Kind)
	if kind == judge.NamedPort {
		b := in.Body
		p, err := portSpecOf(portChange{Transport: b.Transport, PublicPort: b.PublicPort, Target: b.Target, Local: b.Local}, "")
		if err != nil {
			return nil, err
		}
		e, err := h.open().WantPort(ctx, admin, p)
		if err != nil {
			return nil, answer(err)
		}
		return &exposureOutput{Body: writtenOf(e)}, nil
	}
	w := reachability.Wanted{Kind: kind, Public: in.Body.Public}
	if kind == judge.MediaServer {
		id, err := storage.ParseUUID(in.Body.ServerID)
		if err != nil {
			return nil, serverNotFound
		}
		w.Server = link.ServerID{UUID: id}
	}
	e, err := h.open().Want(ctx, admin, w)
	if err != nil {
		return nil, answer(err)
	}
	return &exposureOutput{Body: writtenOf(e)}, nil
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

func exposureID(s string) (judge.ExposureID, error) {
	id, err := storage.ParseUUID(s)
	if err != nil {
		return judge.ExposureID{}, exposureNotFound
	}
	return judge.ExposureID{UUID: id}, nil
}

type exposureChange struct {
	Public     *string     `json:"public,omitempty" doc:"A Media Server's address players outside the home use"`
	Relayed    *bool       `json:"relayed,omitempty" doc:"Whether the route goes through the Relay Node"`
	Port       *portChange `json:"port,omitempty" doc:"A named port's new ports and target"`
	IPv6Enough *bool       `json:"ipv6Enough,omitempty" doc:"Whether players who connect over IPv6 are enough, so the route needs no IPv4"`
}

type portChange struct {
	Transport  string `json:"transport" enum:"tcp,udp"`
	PublicPort int    `json:"publicPort" minimum:"1" maximum:"65535" doc:"The port the Relay Node listens on"`
	Target     string `json:"target" format:"uuid" doc:"The Node the Relay Node forwards the port to"`
	Local      string `json:"local,omitempty" doc:"Where the target Node delivers the port, as host:port; left out, 127.0.0.1 and the public port"`
}

type editInput struct {
	ID   string `path:"id" format:"uuid"`
	Body exposureChange
}

func (h handlers) edit(ctx context.Context, admin identity.Admin, in *editInput) (*exposureOutput, error) {
	id, err := exposureID(in.ID)
	if err != nil {
		return nil, err
	}
	b := in.Body
	if sent := len(slices.DeleteFunc([]bool{b.Public != nil, b.Relayed != nil, b.Port != nil, b.IPv6Enough != nil}, func(s bool) bool { return !s })); sent != 1 {
		return nil, api.Invalid.Fields(api.FieldError{Location: "body", Message: "Send one of public, relayed, port or ipv6Enough."})
	}
	var e reachability.Named
	switch {
	case b.Public != nil:
		e, err = h.open().SetPublic(ctx, admin, id, *b.Public)
	case b.Relayed != nil:
		e, err = h.open().SetRelayed(ctx, admin, id, *b.Relayed)
	case b.IPv6Enough != nil:
		e, err = h.open().SetIPv6Enough(ctx, admin, id, *b.IPv6Enough)
	default:
		var p judge.PortSpec
		if p, err = portSpecOf(*b.Port, "port."); err != nil {
			return nil, err
		}
		e, err = h.open().EditPort(ctx, admin, id, p)
	}
	if err != nil {
		return nil, answer(err)
	}
	return &exposureOutput{Body: writtenOf(e)}, nil
}

var transports = map[string]judge.Transport{"tcp": judge.TCP, "udp": judge.UDP}

// portSpecOf parses a named port sent at the body's member at. A Local left
// out is 127.0.0.1 and the public port.
func portSpecOf(v portChange, at string) (judge.PortSpec, error) {
	var missing []api.FieldError
	for _, f := range []struct {
		field, words string
		absent       bool
	}{{"publicPort", "Enter the public port", v.PublicPort == 0}, {"target", "Choose the Node", v.Target == ""}, {"transport", "Choose the transport", v.Transport == ""}} {
		if f.absent {
			missing = append(missing, api.FieldError{Location: "body." + at + f.field, Message: f.words + " for a named port."})
		}
	}
	if len(missing) > 0 {
		return judge.PortSpec{}, api.Invalid.Fields(missing...)
	}
	target, err := nodeID(v.Target)
	if err != nil {
		return judge.PortSpec{}, err
	}
	p := judge.PortSpec{Transport: transports[v.Transport], Public: uint16(v.PublicPort), Target: target, Local: v.Local} //nolint:gosec // G115: the schema bounds publicPort to 1..65535
	if p.Local == "" {
		p.Local = net.JoinHostPort("127.0.0.1", strconv.Itoa(v.PublicPort))
	}
	host, port, err := net.SplitHostPort(p.Local)
	if n, perr := strconv.ParseUint(port, 10, 16); err != nil || host == "" || perr != nil || n == 0 {
		return judge.PortSpec{}, api.Invalid.On(at+"local", "Enter where the Node delivers the port as host:port, such as 127.0.0.1:25565.")
	}
	return p, nil
}

func (h handlers) addPlexRelayURLs(ctx context.Context, _ identity.Admin, in *idInput) (*plexURLsOutput, error) {
	id, err := exposureID(in.ID)
	if err != nil {
		return nil, err
	}
	applied, err := h.open().SyncPlexURLs(ctx, id)
	if err != nil {
		return nil, answer(err)
	}
	return &plexURLsOutput{Body: plexURLs{Wrote: applied.Wrote, Manual: append([]string{}, applied.Manual...)}}, nil
}

func (h handlers) remove(ctx context.Context, admin identity.Admin, in *idInput) (*struct{}, error) {
	id, err := exposureID(in.ID)
	if err != nil {
		return nil, err
	}
	return nil, answer(h.open().Unwant(ctx, admin, id))
}

type dismissInput struct {
	ID string `path:"id" doc:"ui-portal, or a Media Server's id"`
}

func (h handlers) dismiss(ctx context.Context, admin identity.Admin, in *dismissInput) (*struct{}, error) {
	var server link.ServerID
	if in.ID != reachability.KindName(judge.UIPortal) {
		id, err := storage.ParseUUID(in.ID)
		if err != nil {
			return nil, serverNotFound
		}
		server = link.ServerID{UUID: id}
	}
	return nil, answer(h.open().Dismiss(ctx, admin, server))
}

type runInput struct {
	Exposure string `query:"exposure" format:"uuid" doc:"Left out, every route"`
}

type runStarted struct {
	RunID int64 `json:"runId" doc:"The Scheduled task run the routes were queued in"`
}

type runOutput struct{ Body runStarted }

func (h handlers) run(ctx context.Context, admin identity.Admin, in *runInput) (*runOutput, error) {
	var only *judge.ExposureID
	if in.Exposure != "" {
		id, err := exposureID(in.Exposure)
		if err != nil {
			return nil, err
		}
		only = &id
	}
	var by storage.UUID
	if account, ok := admin.Account(); ok {
		by = account.Profile().ID.UUID
	}
	id, err := h.open().RunNow(ctx, by, only)
	if err != nil {
		return nil, answer(err)
	}
	return &runOutput{Body: runStarted{RunID: int64(id)}}, nil
}

func nodeID(s string) (role.NodeID, error) {
	id, err := storage.ParseUUID(s)
	if err != nil {
		return role.NodeID{}, nodeNotFound
	}
	return role.NodeID{UUID: id}, nil
}

type nodeNetworkOutput struct{ Body nodeNetwork }

func (h handlers) node(ctx context.Context, admin identity.Admin, in *idInput) (*nodeNetworkOutput, error) {
	id, err := nodeID(in.ID)
	if err != nil {
		return nil, err
	}
	n, err := h.open().NodeNetwork(ctx, admin, id)
	if err != nil {
		return nil, answer(err)
	}
	return &nodeNetworkOutput{Body: nodeNetworkOf(n)}, nil
}

type settingsBody struct {
	Settings []api.OneOf[settingapi.Field] `json:"settings" nullable:"false"`
}

type settingsOutput struct{ Body settingsBody }

type settingsValues struct {
	Values map[string]json.RawMessage `json:"values" doc:"Each setting's new value by key, all or none; null resets one to its default"`
}

type settingsInput struct{ Body settingsValues }

type nodeSettingsInput struct {
	ID   string `path:"id" format:"uuid"`
	Body settingsValues
}

func settingsOf(ctx context.Context, p setting.Panel) (*settingsOutput, error) {
	fields, err := p.Fields(ctx)
	if err != nil {
		return nil, answer(err)
	}
	return &settingsOutput{Body: settingsBody{Settings: settingapi.FieldsOf(fields)}}, nil
}

func (h handlers) nodeSettings(ctx context.Context, _ identity.Admin, in *idInput) (*settingsOutput, error) {
	id, err := nodeID(in.ID)
	if err != nil {
		return nil, err
	}
	return settingsOf(ctx, h.open().NodePanel(id))
}

func (h handlers) patchNodeSettings(ctx context.Context, _ identity.Admin, in *nodeSettingsInput) (*settingsOutput, error) {
	id, err := nodeID(in.ID)
	if err != nil {
		return nil, err
	}
	p := h.open().NodePanel(id)
	if err := p.Apply(ctx, in.Body.Values); err != nil {
		if errors.Is(err, reachability.ErrNodeNotFound) {
			return nil, nodeNotFound
		}
		return nil, settingapi.Refused(err)
	}
	return settingsOf(ctx, p)
}

func (h handlers) settings(ctx context.Context, _ identity.Admin, _ *struct{}) (*settingsOutput, error) {
	return settingsOf(ctx, h.open().Panel())
}

func (h handlers) patchSettings(ctx context.Context, _ identity.Admin, in *settingsInput) (*settingsOutput, error) {
	p := h.open().Panel()
	if err := p.Apply(ctx, in.Body.Values); err != nil {
		return nil, settingapi.Refused(err)
	}
	return settingsOf(ctx, p)
}

type echoInput struct {
	ID string `path:"id" pattern:"^[0-9a-f]{32}$"`
}

// echo answers on every Node: one with no Remote access answers that the
// check has ended, never a panic.
func (h handlers) echo(ctx context.Context, _ identity.Anyone, in *echoInput) (*api.Download, error) {
	r, ok := h.n.Reachability()
	if !ok {
		return nil, echoNotFound
	}
	body, ok := r.Echo(ctx, in.ID, api.ArrivalOf(ctx))
	if !ok {
		return nil, echoNotFound
	}
	return &api.Download{Name: "echo.txt", Size: int64(len(body)), Body: io.NopCloser(bytes.NewReader([]byte(body)))}, nil
}
