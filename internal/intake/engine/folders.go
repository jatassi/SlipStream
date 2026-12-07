package engine

import (
	"context"
	"github.com/jatassi/slipstream/internal/intake"
	"regexp"
	"strconv"
	"strings"

	"github.com/jatassi/slipstream/internal/intake/v1db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storing"
)

func personKey(id intake.PersonID) string { return strconv.FormatInt(int64(id), 10) }

func formatInt(n int64) string { return strconv.FormatInt(n, 10) }

// windowsPath is a path with a drive letter or a UNC share, which v1 on
// Windows compares without case.
var windowsPath = regexp.MustCompile(`^([A-Za-z]:|//)`)

// under is p's part under folder, both slashed, false when p isn't
// strictly inside it.
func under(folder, p string) (string, bool) {
	folder, p = v1db.Slashed(folder), v1db.Slashed(p)
	if folder == "" || len(p) <= len(folder)+1 {
		return "", false
	}
	head, rest := p[:len(folder)], p[len(folder):]
	same := head == folder || windowsPath.MatchString(folder) && strings.EqualFold(head, folder)
	if !same || (rest[0] != '/' && !strings.HasSuffix(folder, "/")) {
		return "", false
	}
	return strings.TrimPrefix(rest, "/"), true
}

// folderOf is the v1 library folder w lies in, the deepest holding its
// path, and its folder under it. A Work whose path lies in none is in
// its root_folder_id, with no folder of its own there.
func folderOf(w intake.Work, folders []Folder) (Folder, string, bool) {
	var best Folder
	var rel string
	for _, f := range folders {
		if r, ok := under(f.Path, w.Path); ok && len(f.Path) > len(best.Path) {
			best, rel = f, r
		}
	}
	if rel != "" {
		return best, rel, true
	}
	for _, f := range folders {
		if f.ID == w.Folder {
			return f, "", false
		}
	}
	return Folder{ID: w.Folder}, "", false
}

// locate is each Work's folder as found under the root its v1 folder
// maps to, on that root's Node. A root its Node can't search now finds
// nothing.
func (in *Intake) locate(ctx context.Context, s Snapshot, m Mappings, all map[roots.ID]roots.Root) map[RowKey]string {
	type wanted struct {
		keys []RowKey
		rels []string
	}
	byRoot := map[roots.ID]*wanted{}
	for _, w := range s.Works {
		folder, rel, ok := folderOf(w.Work, s.Folders)
		to := m.Folders[folder.ID]
		if !ok || to == nil {
			continue
		}
		if _, ok := all[*to]; !ok {
			continue
		}
		if byRoot[*to] == nil {
			byRoot[*to] = &wanted{}
		}
		byRoot[*to].keys = append(byRoot[*to].keys, RowKey{WorkKind(w.Type), w.SourceID})
		byRoot[*to].rels = append(byRoot[*to].rels, rel)
	}
	found := map[RowKey]string{}
	for id, want := range byRoot {
		root := all[id]
		spelled, err := in.cfg.Remote.Locate(ctx, storing.At{Node: root.Node, Root: root.ID.UUID}, want.rels)
		if err != nil {
			in.cfg.Log.Info("library root can't count SlipStream v1's folders now", "root", root.Path, "error", err)
			continue
		}
		for i, rel := range spelled {
			if rel.String() != "" {
				found[want.keys[i]] = rel.String()
			}
		}
	}
	return found
}
