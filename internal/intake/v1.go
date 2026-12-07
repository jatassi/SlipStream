package intake

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"

	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// V1Defaults is module's v1 add defaults among values that stay behind,
// labeled for nouns, such as "movies": its default root and Profile,
// which first setup chose, and its default download client and indexer,
// which SlipStream has no setting for.
func V1Defaults(module, nouns string, values map[string]string) []Setting {
	var out []Setting
	for _, d := range []struct {
		key, label string
		reason     Code
	}{
		{"default_root_folder_", "Default library root for ", FirstRun},
		{"default_quality_profile_", "Default Profile for ", FirstRun},
		{"default_download_client_", "Default download client for ", NoSetting},
		{"default_indexer_", "Default indexer for ", NoSetting},
	} {
		if _, ok := values[d.key+module]; ok {
			out = append(out, V1Stays(d.key+module, d.label+nouns, Because(d.reason)))
		}
	}
	return out
}

// V1Stays is the v1 setting source, shown as label, staying behind for r.
func V1Stays(source, label string, r *Reason) Setting {
	return Setting{SourceID: source, Label: label, Stays: r}
}

// V1Takes is the v1 setting source, shown as label, as section's key =
// value for t, which words says.
func V1Takes(source, label string, section Section, t works.TypeID, key string, value any, words string) Setting {
	raw, err := json.Marshal(value)
	if err != nil {
		panic(err)
	}
	return Setting{SourceID: source, Label: label, Value: words, Section: section, Type: t, Patch: setting.Patch{key: raw}}
}

// OnOff is a switch's value in words.
func OnOff(on bool) string {
	if on {
		return "On"
	}
	return "Off"
}

// V1Limit is t's default weekly Request limit from v1's value raw of
// source, shown as label: 0 is No limit, and one above MaxLimit becomes
// MaxLimit, noted.
func V1Limit(source, label string, t works.TypeID, raw string) Setting {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 0 {
		return V1Stays(source, label, Because(NoSetting))
	}
	key := "requests.limit." + string(t)
	switch {
	case n == 0:
		return V1Takes(source, label, SectionRequests, t, key, setting.LimitValue{NoLimit: true}, "No limit")
	case n > MaxLimit:
		s := V1Takes(source, label, SectionRequests, t, key, setting.LimitValue{Count: MaxLimit}, setting.Grouped(MaxLimit))
		s.Note = Because(Range, "sentence", fmt.Sprintf("The default limit of %s became %s, the most SlipStream allows.", setting.Grouped(n), setting.Grouped(MaxLimit)))
		return s
	}
	return V1Takes(source, label, SectionRequests, t, key, setting.LimitValue{Count: n}, setting.Grouped(n))
}

// MonitorKeys sets each Item of Work id in on to its value, by key, in
// tx, through works.SetMonitoredIn.
func MonitorKeys(ctx context.Context, tx *storage.Tx[storage.Library], id works.WorkID, on map[works.Key]bool) error {
	trees, err := works.OutlinesIn(ctx, tx, works.Only([]works.WorkID{id}))
	if err != nil {
		return err
	}
	parts := map[bool]*works.Within{true: {}, false: {}}
	for _, it := range trees[0].Items {
		if v, ok := on[it.Key]; ok {
			parts[v].Items = append(parts[v].Items, it.ID)
		}
	}
	for v, part := range parts {
		if len(part.Items) == 0 {
			continue
		}
		if _, err := works.SetMonitoredIn(ctx, tx, id, *part, v); err != nil {
			return err
		}
	}
	return nil
}

// V1Names is v1's naming of type t from source as one Setting shown as
// label: v1's
// naming settings by setting_key, with its rename, colon replacement and,
// when multi, multi-episode style. folder is v1's Work folder template,
// levels each other folder field's, and files each file field's, read
// through naming.FromTRaSH as app's. It stays behind when FromTRaSH or
// declaration d can't read a template.
func V1Names(source, label string, t works.TypeID, d naming.Declaration, app formats.Dialect, v1 map[string]string, multi bool,
	folder string, levels, files map[string]string,
) Setting {
	templates := map[string]string{"folder": naming.FolderFromTRaSH(folder)}
	maps.Copy(templates, levels)
	for field, text := range files {
		_, file, err := naming.FromTRaSH(app, folder, text)
		if err != nil {
			return V1Stays(source, label, Because(Range, "sentence", "SlipStream can't read SlipStream v1's file name "+text+": "+err.Error()+"."))
		}
		templates[field] = file
	}
	s := naming.Settings{Templates: map[string]*string{}}
	for field, text := range templates {
		s.Templates[field] = &text
	}
	if _, err := naming.SchemeOf(d, s); err != nil {
		sentence := err.Error()
		if refused, ok := errors.AsType[*naming.RefusedError](err); ok {
			sentence = refused.Problems[0].Sentence
		}
		return V1Stays(source, label, Because(Range, "sentence", sentence))
	}
	prefix := string(t) + ".naming."
	patch := setting.Patch{}
	put := func(key string, v any) {
		raw, err := json.Marshal(v)
		if err != nil {
			panic(err)
		}
		patch[prefix+key] = raw
	}
	put("renameFiles", v1["rename_enabled"] == "true")
	put("colon", v1["colon_replacement"])
	if v1["colon_replacement"] == "custom" {
		put("colonCustom", v1["custom_colon_replacement"])
	}
	if multi {
		put("multiEpisode", v1["multi_episode_style"])
	}
	for field, text := range templates {
		put(field, text)
	}
	return Setting{SourceID: source, Label: label, Section: SectionNaming, Type: t, Patch: patch}
}
