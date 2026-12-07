package engine

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/notifications"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/works"
)

// v1Fields is each provider's v1 settings key by the field it fills. A
// v1 key no field names stays behind.
var v1Fields = map[string]map[string]string{
	"discord":    {"webhookUrl": "webhookUrl", "username": "username", "avatarUrl": "avatarUrl"},
	"telegram":   {"botToken": "botToken", "chatId": "chatId", "topicId": "topicId", "silent": "silent"},
	"slack":      {"webhookUrl": "webhookUrl"},
	"pushover":   {"appToken": "apiToken", "userKey": "userKey", "devices": "devices", "priority": "priority", "sound": "sound"},
	"gotify":     {"serverUrl": "serverUrl", "appToken": "appToken", "priority": "priority"},
	"ntfy":       {"serverUrl": "serverUrl", "topic": "topic", "priority": "priority"},
	"pushbullet": {"accessToken": "accessToken", "device": "deviceId"},
	"apprise":    {"key": "configKey", "serverUrl": "serverUrl", "urls": "urls", "tags": "tags"},
	"webhook":    {"url": "url", "method": "method", "username": "username", "password": "password", "headers": "headers"},
	"email":      {},
}

// v1Sent are the providers v1 sent with. A Member's connection of
// another comes over off, since it never sent.
var v1Sent = map[string]bool{"discord": true, "telegram": true, "slack": true, "pushover": true, "webhook": true}

// v1Events are v1's event toggles by the event each turns on, before
// each type's added and deleted.
var v1Events = map[string]entry.Kind{
	"grab": "grabbed", "import": "imported", "upgrade": "upgraded",
	"health_issue": "new_health_item", "health_restored": "health_item_cleared", "app_update": "update_available",
}

// draftOf is v1 connection c as a connection SlipStream makes: an
// Admin's off, a Member's as v1 had it when v1 sent with its provider.
func draftOf(c Connection, parts map[works.TypeID]intake.V1Part) (notifications.Draft, error) {
	id := providers.ID(c.Type)
	p, ok := providers.ByID(id)
	if !ok {
		return notifications.Draft{}, fmt.Errorf("SlipStream doesn't send to %s", c.Type)
	}
	d := notifications.Draft{Name: c.Name, Provider: id, Settings: providers.Values{}, Secrets: map[string]string{}}
	for _, f := range p.Fields {
		raw, ok := c.Settings[v1Fields[c.Type][f.Key]]
		if f.Key == "addresses" && c.Type == "email" {
			raw, ok = addressesOf(c.Settings), true
		}
		if !ok {
			continue
		}
		v, ok := valueOf(f.Kind, raw)
		if !ok {
			continue
		}
		if f.Secret {
			d.Secrets[f.Key] = secretText(v)
			continue
		}
		b, err := json.Marshal(v)
		if err != nil {
			return notifications.Draft{}, fmt.Errorf("encode %s's %s: %w", c.Name, f.Key, err)
		}
		d.Settings[f.Key] = b
	}
	if c.Owner != nil {
		d.On = c.Enabled && v1Sent[c.Type]
		d.Events = requests.BroughtInSwitches(c.OnApproved, c.OnDenied, c.OnAvailable)
		return d, nil
	}
	d.Warnings = c.HealthWarnings
	d.Posters, _ = c.Settings["includePosters"].(bool)
	d.Events = adminEvents(c.Events, parts)
	return d, nil
}

// adminEvents is the events v1's toggles turn on for an Admin
// connection, sorted.
func adminEvents(toggles map[string]bool, parts map[works.TypeID]intake.V1Part) []entry.Kind {
	events := maps.Clone(v1Events)
	for _, part := range parts {
		if m := part.ModuleType(); m != "" {
			events[m+":added"], events[m+":deleted"] = "works_added", "works_deleted"
		}
	}
	out := []entry.Kind{}
	for toggle, on := range toggles {
		if k, ok := events[toggle]; ok && on && !slices.Contains(out, k) {
			out = append(out, k)
		}
	}
	slices.Sort(out)
	return out
}

// addressesOf is a v1 Email connection's to, cc and bcc as one list.
func addressesOf(settings map[string]any) any {
	var out []string
	for _, k := range []string{"to", "cc", "bcc"} {
		s, _ := settings[k].(string)
		out = append(out, listOf(s)...)
	}
	return out
}

// listOf is a v1 text list: one value per comma or line.
func listOf(s string) []string {
	var out []string
	for v := range strings.FieldsFuncSeq(s, func(r rune) bool { return r == ',' || r == '\n' }) {
		if v = strings.TrimSpace(v); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// valueOf is v1's value v as a field of kind k takes it, false for an
// empty value or one it can't read.
func valueOf(k providers.FieldKind, v any) (any, bool) {
	switch k {
	case providers.Number:
		switch n := v.(type) {
		case float64:
			return int(n), true
		case string:
			i, err := strconv.Atoi(n)
			return i, err == nil
		}
	case providers.Switch:
		b, ok := v.(bool)
		return b, ok
	case providers.List:
		var out []string
		switch l := v.(type) {
		case []string:
			out = l
		case string:
			out = listOf(l)
		case []any:
			for _, e := range l {
				if s, ok := e.(string); ok && s != "" {
					out = append(out, s)
				}
			}
		}
		return out, len(out) > 0
	case providers.Headers:
		return headersOf(v)
	case providers.Text, providers.URL, providers.Select, providers.NodeField, providers.Duration:
	}
	var s string
	switch t := v.(type) {
	case string:
		s = t
	case float64:
		s = strconv.FormatFloat(t, 'f', -1, 64)
	case bool:
		s = strconv.FormatBool(t)
	}
	return s, s != ""
}

// headersOf is Webhook's v1 headers, a JSON object as text, as header
// rows.
func headersOf(v any) (any, bool) {
	text, _ := v.(string)
	var named map[string]string
	if err := json.Unmarshal([]byte(text), &named); err != nil || len(named) == 0 {
		return nil, false
	}
	out := make([]providers.Header, 0, len(named))
	for _, name := range slices.Sorted(maps.Keys(named)) {
		out = append(out, providers.Header{Name: name, Value: named[name]})
	}
	return out, true
}

// secretText is v as a connection's secret text: a list one value per
// line, and header rows "Name: value".
func secretText(v any) string {
	switch t := v.(type) {
	case []string:
		return strings.Join(t, "\n")
	case []providers.Header:
		lines := make([]string, len(t))
		for i, h := range t {
			lines[i] = h.Name + ": " + h.Value
		}
		return strings.Join(lines, "\n")
	case string:
		return t
	}
	return fmt.Sprint(v)
}
