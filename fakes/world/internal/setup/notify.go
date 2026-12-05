package setup

import (
	"context"
	"net/http"
	"slices"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/nodeapi"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/notifications/providers"
)

// NotifyWorld is what the world gives the notify step: the Controller's
// notify-sink front, its capture-script front, and the capture-script
// program the run built.
type NotifyWorld struct {
	Sink, Report, Script string
}

// Notify adds the Scenario's notification connections on the Controller
// as an Admin would, each on, with posters and its recommended events.
// A typed address is the Controller's notify-sink front, and the fixed
// hosts reach the sink through Endpoints.Notify.
func Notify(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, claims Claims, w NotifyWorld) error {
	controller := slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController })
	for _, id := range s.Notify {
		p, _ := providers.ByID(id)
		nc := nodeapi.NewConnection{Name: p.Label, Provider: string(id), On: true, Posters: true}
		switch id {
		case "email":
			nc.Values = map[string]any{"addresses": []string{s.Admin.Email}}
		case "script":
			nc.Node = claims.Members[controller].ID
			nc.Values = map[string]any{"path": w.Script, "args": []string{"--report", w.Report}}
		default:
			nc.Values, nc.Secrets = atSink(id, w.Sink)
		}
		if err := nodeapi.AddNotificationConnection(ctx, c, url(ready[controller]), claims.APIKey, nc); err != nil {
			return err
		}
	}
	return nil
}

// MemberNotify sets each Member's Email switches and adds their own
// connections, as the Member would on Your Account. A connection with no
// host is at the Controller's notify-sink front.
func MemberNotify(ctx context.Context, c *http.Client, s scenario.Scenario, ready []node.Ready, sink string) error {
	base := url(ready[slices.IndexFunc(s.Nodes, func(n scenario.Node) bool { return n.Setup == scenario.SetupController })])
	for _, m := range s.Members {
		if m.EmailSwitches == nil && len(m.Connections) == 0 {
			continue
		}
		if err := memberNotify(ctx, c, base, m, sink); err != nil {
			return err
		}
	}
	return nil
}

func memberNotify(ctx context.Context, c *http.Client, base string, m scenario.Member, sink string) error {
	session, err := nodeapi.SignIn(ctx, c, base, m.Email, m.PIN)
	if err != nil {
		return err
	}
	if m.EmailSwitches != nil {
		if err := nodeapi.EditMyEmail(ctx, c, base, session, append([]string{}, *m.EmailSwitches...)); err != nil {
			return err
		}
	}
	for _, mc := range m.Connections {
		if err := nodeapi.AddMyConnection(ctx, c, base, session, myConnection(mc, sink)); err != nil {
			return err
		}
	}
	return nodeapi.SignOut(ctx, c, base, session)
}

// myConnection is mc as its Member adds it, its typed address mc's host
// when it has one.
func myConnection(mc scenario.MemberConnection, sink string) nodeapi.MyConnection {
	nc := nodeapi.MyConnection{Name: mc.Label(), Provider: string(mc.Provider), On: true}
	nc.Values, nc.Secrets = atSink(mc.Provider, sink)
	if mc.Host == "" {
		return nc
	}
	p, _ := providers.ByID(mc.Provider)
	if f, _ := scenario.Address(p); f.Secret {
		nc.Secrets[f.Key] = mc.Host
	} else {
		nc.Values[f.Key] = mc.Host
	}
	return nc
}

// atSink is the settings of a connection of provider id whose typed
// address is the notify-sink front sink.
func atSink(id providers.ID, sink string) (values map[string]any, secrets map[string]string) {
	switch id {
	case "discord":
		return nil, map[string]string{"webhookUrl": sink + "/api/webhooks/1180000000000000000/discord-token"}
	case "telegram":
		return map[string]any{"chatId": "-1001234567890"}, map[string]string{"botToken": "123456:telegram-token"}
	case "slack":
		return nil, map[string]string{"webhookUrl": sink + "/services/T0000/B0000/slack-token"}
	case "pushover":
		return nil, map[string]string{"appToken": "pushover-app-token", "userKey": "pushover-user-key"}
	case "gotify":
		return map[string]any{"serverUrl": sink + "/gotify"}, map[string]string{"appToken": "gotify-app-token"} //nolint:gosec // a fake token the sink takes
	case "ntfy":
		return nil, map[string]string{"topic": "slipstream-ntfy-topic"}
	case "pushbullet":
		return nil, map[string]string{"accessToken": "o.pushbullet-token"}
	case "apprise":
		return map[string]any{"serverUrl": sink + "/apprise"}, map[string]string{"key": "apprise-key"}
	case "webhook":
		return nil, map[string]string{"url": sink + "/hook/slipstream/webhook-token"}
	}
	return nil, nil
}
