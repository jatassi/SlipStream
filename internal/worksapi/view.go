package worksapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/works"
)

type workView struct {
	Tree
	Links         []webLink                     `json:"links" nullable:"false" doc:"Pages about the Work on other sites, in its Content Type's order"`
	Profile       workProfile                   `json:"profile" doc:"The Profile the Work wants from"`
	Root          api.Nullable[workRoot]        `json:"root" doc:"The root the Work lives in; null while it has none"`
	MonitorNew    bool                          `json:"monitorNew" doc:"Items a refresh adds arrive monitored, unless they sit in an aside level and monitorAsides is off"`
	MonitorAsides bool                          `json:"monitorAsides" doc:"The Items of aside levels are part of the Work's monitoring choice"`
	LevelFolders  bool                          `json:"levelFolders" doc:"New files sit in a folder per level; unread for a Content Type with no levels"`
	Options       []api.OneOf[settingapi.Field] `json:"options" nullable:"false" doc:"The Content Type's own options for the Work, in Edit's order; empty when it has none"`
	OpenIn        []openIn                      `json:"openIn" nullable:"false" doc:"A link to the Work on each Media Server that holds it"`
	Move          api.Nullable[workMove]        `json:"move" doc:"Its Move in flight, or failed; null for none"`
	RequestedBy   *string                       `json:"requestedBy" doc:"The display name of whoever made the earliest Request naming the Work; null for none"`
}

type workMove struct {
	UnitID     string `json:"unitId" format:"uuid"`
	BatchID    string `json:"batchId" format:"uuid"`
	Phase      string `json:"phase" enum:"queued,transfer,place,switch,cleanup,failed,canceled"`
	Waiting    string `json:"waiting,omitempty" enum:"pair_busy,low_priority,node_offline,no_route,space,renames,downloading,importing,open_files,playing,media_servers,guard,linked_torrent,reconciling" doc:"What it waits for; absent while it waits for nothing"`
	ToNodeID   string `json:"toNodeId" format:"uuid"`
	ToNodeName string `json:"toNodeName"`
	Words      string `json:"words" doc:"What it does now, such as Copying to den"`
}

type openIn struct {
	ServerID string                      `json:"serverId" format:"uuid"`
	Kind     api.Enum[mediaservers.Kind] `json:"kind"`
	Label    string                      `json:"label" doc:"The kind's name, such as Plex"`
	Name     string                      `json:"name" doc:"The Media Server's name, such as Living room Plex"`
	URL      string                      `json:"url" format:"uri"`
}

type webLink struct {
	Key   string `json:"key" doc:"The link's key, such as imdb"`
	Label string `json:"label" doc:"The site's name as a person reads it"`
	URL   string `json:"url" format:"uri"`
	Kind  string `json:"kind" enum:"page,trailer"`
}

type workProfile struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name"`
}

type workRoot struct {
	ID     string `json:"id" format:"uuid"`
	NodeID string `json:"nodeId" format:"uuid" doc:"The Storage Node whose disk holds it"`
	Path   string `json:"path" doc:"The folder's path on that Node, in that Node's format"`
}

type viewOutput struct{ Body workView }

func (h handlers) getWork(ctx context.Context, by identity.Admin, in *workInput) (*viewOutput, error) {
	id, err := workID(in.WorkID)
	if err != nil {
		return nil, err
	}
	out, err := h.view(ctx, by, id)
	if err != nil {
		return nil, err
	}
	return &viewOutput{Body: out}, nil
}

func (h handlers) view(ctx context.Context, by identity.Admin, id works.WorkID) (workView, error) {
	w, err := composer(h.shelf).Work(ctx, by, id)
	if err != nil {
		return workView{}, answer(err)
	}
	links, err := h.shelf.OpenIn(ctx, id)
	if err != nil {
		return workView{}, err
	}
	out := viewOf(minter(h.shelf), w, links)
	if name, ok := h.shelf.RequestedBy(id); ok {
		out.RequestedBy = &name
	}
	return out, nil
}

func viewOf(m artwork.Minter, w library.Work, links []mediaservers.OpenIn) workView {
	out := workView{
		Tree: treeOf(m, w.Tree, w.Timings), Links: make([]webLink, len(w.Links)), Profile: workProfile{ID: w.Profile.ID.String(), Name: w.Profile.Name},
		MonitorNew: w.MonitorNew, MonitorAsides: w.MonitorAsides, LevelFolders: w.Options.LevelFolders, Options: settingapi.FieldsOf(w.Options.Fields), OpenIn: []openIn{},
	}
	for i, l := range w.Links {
		out.Links[i] = webLink{Key: l.Key, Label: l.Label, URL: l.URL, Kind: l.Kind.String()}
	}
	for _, l := range links {
		out.OpenIn = append(out.OpenIn, openIn{ServerID: l.Server.String(), Kind: mediaservers.KindOf(l.Kind), Label: l.Label, Name: l.Name, URL: l.URL})
	}
	if r := w.Root; r != nil {
		out.Root = api.Some(workRoot{ID: r.ID.String(), NodeID: r.Node.String(), Path: r.Path})
	}
	if mv := w.Move; mv != nil {
		out.Move = api.Some(workMove{
			UnitID: mv.Unit.String(), BatchID: mv.Batch.String(), Phase: mv.Phase, Waiting: mv.Waiting,
			ToNodeID: mv.ToNode.String(), ToNodeName: mv.ToNodeName, Words: mv.Words,
		})
	}
	return out
}
