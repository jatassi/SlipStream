package trashapi

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/trash"
)

type tracked struct {
	Formats   int `json:"formats" minimum:"0"`
	Targets   int `json:"targets" minimum:"0"`
	FileNames int `json:"fileNames" minimum:"0" doc:"Folder and file templates"`
}

type status struct {
	Commit      string                        `json:"commit" doc:"The TRaSH Guides commit the library follows; empty before anything came from TRaSH Guides"`
	Date        *time.Time                    `json:"date" doc:"The commit's date; null before anything came from TRaSH Guides"`
	CheckedAt   *time.Time                    `json:"checkedAt" doc:"When the last download from GitHub succeeded; null before one"`
	Failure     *string                       `json:"failure" doc:"Why the latest download from GitHub failed, in words; null when it worked"`
	Behind      bool                          `json:"behind" doc:"The library follows a snapshot this server doesn't hold, as after a restore onto a new machine; nothing is compared until a download reads it"`
	Tracked     tracked                       `json:"tracked" doc:"How many things of each kind follow TRaSH Guides"`
	Reviews     int                           `json:"reviews" minimum:"0" doc:"Changes from TRaSH Guides waiting for the Admin"`
	ChangedHere int                           `json:"changedHere" minimum:"0" doc:"Fields of tracked things the Admin changed"`
	Missing     []string                      `json:"missing" nullable:"false" doc:"The enabled Content Types that read TRaSH Guides' data with no Target from TRaSH Guides, in id order"`
	Apps        []typeApp                     `json:"apps" nullable:"false" doc:"The app whose TRaSH Guides data each enabled Content Type reads, in id order"`
	NewChoices  int                           `json:"newChoices" minimum:"0" doc:"Custom Formats the Targets' picked groups newly offer that TRaSH Guides doesn't tick, which each Target's tracking lists"`
	Settings    []api.OneOf[settingapi.Field] `json:"settings" nullable:"false" doc:"Changes from TRaSH Guides, then how often the check runs"`
}

type typeApp struct {
	ContentType string `json:"contentType"`
	App         string `json:"app" enum:"radarr,sonarr"`
}

type statusOutput struct{ Body status }

func optionalTime(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (h handlers) status(ctx context.Context, _ identity.Admin, _ *struct{}) (*statusOutput, error) {
	t := open(h.guides)
	s, err := t.Status(ctx)
	if err != nil {
		return nil, err
	}
	fields, err := t.Settings().Fields(ctx)
	if err != nil {
		return nil, err
	}
	out := status{
		Commit: s.Commit, Date: optionalTime(s.Date), CheckedAt: optionalTime(s.CheckedAt), Behind: s.Behind,
		Settings:    settingapi.FieldsOf(fields),
		Tracked:     tracked{Formats: s.Tracked[trash.FormatKind], Targets: s.Tracked[trash.TargetKind], FileNames: s.Tracked[trash.NamingKind]},
		Reviews:     s.Reviews,
		ChangedHere: s.ChangedHere,
		Missing:     []string{},
		Apps:        []typeApp{},
		NewChoices:  s.NewChoices,
	}
	for _, ct := range slices.Sorted(maps.Keys(s.Apps)) {
		out.Apps = append(out.Apps, typeApp{ContentType: string(ct), App: string(s.Apps[ct])})
	}
	if s.Failure != "" {
		out.Failure = &s.Failure
	}
	for _, ct := range s.Missing {
		out.Missing = append(out.Missing, string(ct))
	}
	return &statusOutput{Body: out}, nil
}

type appInput struct {
	App string `query:"app" required:"true" enum:"radarr,sonarr" doc:"The app whose quality profiles to list"`
}

type groupFormat struct {
	TrashID  string `json:"trashId"`
	Name     string `json:"name"`
	Required bool   `json:"required" doc:"Comes with the group; any other is picked one at a time"`
	Default  bool   `json:"default" doc:"TRaSH Guides picks it"`
}

type formatGroup struct {
	TrashID string        `json:"trashId"`
	Name    string        `json:"name"`
	Default bool          `json:"default" doc:"TRaSH Guides picks the group"`
	Formats []groupFormat `json:"formats" nullable:"false"`
}

type unrefused struct {
	Name    string `json:"name" doc:"TRaSH Guides' quality, such as BR-DISK"`
	Quality string `json:"quality" doc:"The quality SlipStream reads it as, which the Target accepts"`
}

type targetRef struct {
	ID   string `json:"id" format:"uuid"`
	Name string `json:"name"`
}

type offered struct {
	TrashID      string                  `json:"trashId"`
	Name         string                  `json:"name" doc:"TRaSH Guides' name for it"`
	TargetName   string                  `json:"targetName" doc:"The name its Target takes among the Targets there are"`
	Recommended  bool                    `json:"recommended" doc:"The quality profile first-run setup picks for the app"`
	ScoreSet     string                  `json:"scoreSet" doc:"The score set its Target reads each Custom Format's score from, such as default or sqp-1-1080p"`
	Tiers        [][]string              `json:"tiers" nullable:"false" doc:"Its Target's qualities, best tier first"`
	Cutoff       string                  `json:"cutoff"`
	UpgradeUntil int                     `json:"upgradeUntil" doc:"The score its Target stops upgrading at, 0 for none"`
	Formats      int                     `json:"formats" minimum:"0" doc:"The Custom Formats its Target needs under TRaSH Guides' picks"`
	LeftOut      []string                `json:"leftOut" nullable:"false" doc:"TRaSH Guides' qualities SlipStream has no quality for"`
	Unrefused    []unrefused             `json:"unrefused" nullable:"false" doc:"Qualities it refuses that read as one its Target accepts, so a tier can't refuse them"`
	Groups       []formatGroup           `json:"groups" nullable:"false" doc:"The Custom Format groups that apply to it"`
	Tracked      api.Nullable[targetRef] `json:"tracked" doc:"The Target it already is; null when it isn't one"`
}

type offeredGroup struct {
	Group           string    `json:"group"`
	QualityProfiles []offered `json:"qualityProfiles" nullable:"false" doc:"By name"`
}

type qualityProfiles struct {
	Commit string         `json:"commit" doc:"The TRaSH Guides commit they come from"`
	Date   time.Time      `json:"date"`
	Groups []offeredGroup `json:"groups" nullable:"false" doc:"In TRaSH Guides' order"`
}

type qualityProfilesOutput struct{ Body qualityProfiles }

func qualities(qs []release.Quality) []string {
	out := make([]string, len(qs))
	for i, q := range qs {
		out[i] = q.String()
	}
	return out
}

func offeredOf(o trash.Offered, g *trash.Guide) offered {
	t := o.Target
	out := offered{
		TrashID: t.QualityProfile.TrashID, Name: t.QualityProfile.Name, TargetName: o.Name, Recommended: o.Recommended, ScoreSet: t.QualityProfile.ScoreSet,
		Tiers: make([][]string, len(t.Spec.Tiers)), Cutoff: t.Spec.Cutoff.String(), UpgradeUntil: t.Spec.Scores.UpgradeUntil, Formats: len(t.Formats),
		LeftOut: append([]string{}, t.LeftOut...), Unrefused: []unrefused{}, Groups: []formatGroup{},
	}
	for i, tier := range t.Spec.Tiers {
		out.Tiers[i] = qualities(tier)
	}
	for _, u := range t.Unrefused {
		out.Unrefused = append(out.Unrefused, unrefused{Name: u.Name, Quality: u.Quality.String()})
	}
	for _, gr := range o.Groups {
		fg := formatGroup{TrashID: gr.TrashID, Name: gr.Name, Default: gr.Default, Formats: []groupFormat{}}
		for _, f := range gr.Formats {
			fg.Formats = append(fg.Formats, groupFormat{TrashID: f.TrashID, Name: g.Formats[f.TrashID].Format.Name, Required: f.Required, Default: f.Default})
		}
		out.Groups = append(out.Groups, fg)
	}
	if o.Tracked != nil {
		out.Tracked = api.Some(targetRef{ID: o.Tracked.ID.String(), Name: o.Tracked.Name})
	}
	return out
}

func (h handlers) qualityProfiles(ctx context.Context, _ identity.Admin, in *appInput) (*qualityProfilesOutput, error) {
	t := open(h.guides)
	groups, g, err := t.Offer(ctx, trash.App(in.App))
	if err != nil {
		return nil, err
	}
	snap, err := t.Current(ctx)
	if err != nil {
		return nil, err
	}
	out := qualityProfiles{Commit: snap.Commit, Date: snap.Date, Groups: []offeredGroup{}}
	for _, og := range groups {
		group := offeredGroup{Group: og.Group, QualityProfiles: []offered{}}
		for _, o := range og.QualityProfiles {
			group.QualityProfiles = append(group.QualityProfiles, offeredOf(o, g))
		}
		out.Groups = append(out.Groups, group)
	}
	return &qualityProfilesOutput{Body: out}, nil
}

type mark struct {
	ID           string      `json:"id" format:"uuid"`
	Kind         string      `json:"kind" enum:"format,target,naming"`
	App          string      `json:"app" enum:"radarr,sonarr"`
	TrashID      string      `json:"trashId" doc:"TRaSH Guides' trash_id, or for a template its naming key, such as file.plex-tmdb"`
	FormatID     string      `json:"formatId,omitempty" format:"uuid" doc:"The Custom Format, for kind format"`
	TargetID     string      `json:"targetId,omitempty" format:"uuid" doc:"The Target, for kind target"`
	ContentType  string      `json:"contentType,omitempty" doc:"The Content Type whose template it is, for kind naming"`
	Name         string      `json:"name" doc:"The Custom Format's or Target's name, or the template's field, such as file.standard"`
	Removed      bool        `json:"removed" doc:"TRaSH Guides no longer has it"`
	ChangedHere  []string    `json:"changedHere" nullable:"false" doc:"The fields the Admin changed, such as name, score:<trash_id> or size:webdl-1080p.min"`
	Waiting      int         `json:"waiting" minimum:"0" doc:"Its changes from TRaSH Guides waiting for the Admin"`
	ConflictSets [][]string  `json:"conflictSets" nullable:"false" doc:"For a Target, each set of Custom Formats TRaSH Guides says to score only one of that it scores two or more of, by name"`
	ScoreSet     string      `json:"scoreSet,omitempty" doc:"For a Target, the score set its quality profile reads Custom Formats' scores from, such as default; left out while the library is behind every snapshot held"`
	NewChoices   []newChoice `json:"newChoices" nullable:"false" doc:"For a Target, the Custom Formats its picked groups newly offer that TRaSH Guides doesn't tick, in TRaSH Guides' order"`
}

type newChoice struct {
	TrashID string `json:"trashId"`
	Name    string `json:"name"`
}

func markOf(m trash.Mark) mark {
	tr := m.Tracking
	out := mark{
		ID: tr.ID.String(), Kind: string(tr.Key.Kind), App: string(tr.Key.App), TrashID: tr.Key.Upstream,
		Name: m.Name, Removed: tr.Removed, ChangedHere: []string{}, Waiting: len(m.Waiting), ConflictSets: [][]string{},
		ScoreSet: m.ScoreSet, NewChoices: []newChoice{},
	}
	for _, f := range m.NewChoices {
		out.NewChoices = append(out.NewChoices, newChoice{TrashID: f.TrashID, Name: f.Format.Name})
	}
	switch tr.Key.Kind {
	case trash.FormatKind:
		out.FormatID = tr.Local.Format.String()
	case trash.TargetKind:
		out.TargetID = tr.Local.Target.String()
	case trash.NamingKind:
		out.ContentType = string(tr.Local.Naming.ContentType)
	}
	for _, f := range m.ChangedHere {
		out.ChangedHere = append(out.ChangedHere, string(f))
	}
	out.ConflictSets = append(out.ConflictSets, m.ConflictSets...)
	return out
}

type trackingInput struct {
	Format string `query:"format" format:"uuid" doc:"Only the Custom Format with this id"`
	Target string `query:"target" format:"uuid" doc:"Only the Target with this id"`
}

type trackingList struct {
	Tracking []mark `json:"tracking" nullable:"false"`
}

type trackingListOutput struct{ Body trackingList }

func (h handlers) tracking(ctx context.Context, _ identity.Admin, in *trackingInput) (*trackingListOutput, error) {
	ms, err := open(h.guides).Marks(ctx)
	if err != nil {
		return nil, err
	}
	out := trackingList{Tracking: []mark{}}
	for _, m := range ms {
		mk := markOf(m)
		if in.Format != "" && mk.FormatID != in.Format || in.Target != "" && mk.TargetID != in.Target {
			continue
		}
		out.Tracking = append(out.Tracking, mk)
	}
	return &trackingListOutput{Body: out}, nil
}

type waitingField struct {
	Field    string          `json:"field" doc:"The field; empty for a whole thing TRaSH Guides removed"`
	Yours    json.RawMessage `json:"yours,omitempty" doc:"Its value here; left out when it has none"`
	Theirs   json.RawMessage `json:"theirs,omitempty" doc:"TRaSH Guides' value; left out when TRaSH Guides removed it"`
	Conflict bool            `json:"conflict" doc:"Changed both here and in TRaSH Guides; false for a change that waits only because it is held"`
	Reason   string          `json:"reason,omitempty" doc:"Why a check refused TRaSH Guides' value, when one did"`
	Commit   string          `json:"commit" doc:"The TRaSH Guides commit its value comes from"`
}

type waitingThing struct {
	Tracking mark           `json:"tracking"`
	Fields   []waitingField `json:"fields" nullable:"false" doc:"By field"`
}

type reviewList struct {
	Reviews []waitingThing `json:"reviews" nullable:"false"`
}

type reviewListOutput struct{ Body reviewList }

func (h handlers) reviews(ctx context.Context, _ identity.Admin, _ *struct{}) (*reviewListOutput, error) {
	ms, err := open(h.guides).Marks(ctx)
	if err != nil {
		return nil, err
	}
	out := reviewList{Reviews: []waitingThing{}}
	for _, m := range ms {
		if len(m.Waiting) == 0 {
			continue
		}
		w := waitingThing{Tracking: markOf(m), Fields: []waitingField{}}
		for _, r := range m.Waiting {
			w.Fields = append(w.Fields, waitingField{
				Field: string(r.Field), Yours: m.Yours[r.Field], Theirs: r.Theirs, Conflict: r.Conflict, Reason: r.Reason, Commit: r.Commit,
			})
		}
		out.Reviews = append(out.Reviews, w)
	}
	return &reviewListOutput{Body: out}, nil
}
