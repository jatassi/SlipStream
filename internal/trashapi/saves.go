package trashapi

import (
	"context"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/targetsapi"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/works"
)

type addTargetInput struct {
	targetsapi.Changing
	Body struct {
		App            string   `json:"app" enum:"radarr,sonarr"`
		QualityProfile string   `json:"qualityProfile" minLength:"1" doc:"The quality profile's trash_id"`
		Name           string   `json:"name,omitempty" doc:"The Target's name; omitted, the name GET /trash-guides/quality-profiles offers"`
		Groups         []string `json:"groups" nullable:"false" doc:"The Custom Format groups picked, by trash_id"`
		Optional       []string `json:"optional" nullable:"false" doc:"The Custom Formats picked one at a time inside them, by trash_id"`
		Profiles       []string `json:"profiles" nullable:"false" doc:"The Profiles that get the Target at the top, downloaded, by id; each of a Content Type reading the app's data"`
	}
}

type targetAdded struct {
	Impact targetsapi.Impact `json:"impact"`
	Target targetRef         `json:"target"`
}

type targetAddedOutput struct{ Body targetAdded }

func (h handlers) addTarget(ctx context.Context, by identity.Admin, in *addTargetInput) (*targetAddedOutput, error) {
	a := trash.Adding{
		App: trash.App(in.Body.App), QualityProfile: in.Body.QualityProfile, Name: in.Body.Name,
		Groups: in.Body.Groups, Optional: in.Body.Optional,
	}
	for _, s := range in.Body.Profiles {
		u, err := storage.ParseUUID(s)
		if err != nil {
			return nil, profileNotFound
		}
		a.Profiles = append(a.Profiles, targets.ProfileID{UUID: u})
	}
	added, i, err := open(h.guides).AddTarget(ctx, by, a, in.Mode())
	if err != nil {
		return nil, refused(err)
	}
	return &targetAddedOutput{Body: targetAdded{Impact: targetsapi.ImpactOf(i), Target: targetRef{ID: added.ID.String(), Name: added.Name}}}, nil
}

type fileNamesInput struct {
	targetsapi.Changing
	Body struct {
		ContentType string `json:"contentType" pattern:"^[a-z][a-z0-9]{1,15}$"`
		Variant     string `json:"variant,omitempty" enum:"default,plex,jellyfin,emby" doc:"Whose file names: TRaSH Guides' default or a Media Server's; omitted, the linked Media Servers' kind, Jellyfin's for several kinds, and the default for none"`
	}
}

type fileName struct {
	Field    string `json:"field" doc:"The naming field, such as folder or file.standard"`
	Template string `json:"template"`
}

type fileNamesSet struct {
	Impact    targetsapi.Impact `json:"impact"`
	FileNames []fileName        `json:"fileNames" nullable:"false" doc:"Each template set, by field"`
}

type fileNamesOutput struct{ Body fileNamesSet }

func variantOf(s string) *trash.Variant {
	if s == "" {
		return nil
	}
	return new(trash.Variant(s))
}

func (h handlers) fileNames(ctx context.Context, by identity.Admin, in *fileNamesInput) (*fileNamesOutput, error) {
	names, i, err := open(h.guides).SetFileNames(ctx, by, works.TypeID(in.Body.ContentType), variantOf(in.Body.Variant), in.Mode())
	if err != nil {
		return nil, refused(err)
	}
	out := fileNamesSet{Impact: targetsapi.ImpactOf(i), FileNames: []fileName{}}
	for _, n := range names {
		out.FileNames = append(out.FileNames, fileName{Field: n.Field, Template: n.Template})
	}
	return &fileNamesOutput{Body: out}, nil
}

type firstRunRow struct {
	ContentType    string `json:"contentType" pattern:"^[a-z][a-z0-9]{1,15}$"`
	QualityProfile string `json:"qualityProfile" doc:"The quality profile's trash_id; empty keeps SlipStream's starter Target"`
	Name           string `json:"name,omitempty" doc:"The Target's name; omitted, the one its quality profile offers"`
}

type firstRunInput struct {
	targetsapi.Changing
	Body struct {
		Rows      []firstRunRow `json:"rows" nullable:"false" doc:"One per enabled Content Type reading TRaSH Guides' data"`
		FileNames string        `json:"fileNames,omitempty" enum:"default,plex,jellyfin,emby" doc:"Whose file names each row's Content Type takes; omitted keeps SlipStream's"`
	}
}

type firstRunSaved struct {
	Impact  targetsapi.Impact `json:"impact"`
	Targets []targetRef       `json:"targets" nullable:"false" doc:"The Targets added, in the rows' order"`
}

type firstRunOutput struct{ Body firstRunSaved }

func (h handlers) firstRun(ctx context.Context, by identity.Admin, in *firstRunInput) (*firstRunOutput, error) {
	rows := make([]trash.FirstRunRow, len(in.Body.Rows))
	for i, r := range in.Body.Rows {
		rows[i] = trash.FirstRunRow{ContentType: works.TypeID(r.ContentType), QualityProfile: r.QualityProfile, Name: r.Name}
	}
	added, i, err := open(h.guides).FirstRun(ctx, by, rows, variantOf(in.Body.FileNames), in.Mode())
	if err != nil {
		return nil, refused(err)
	}
	out := firstRunSaved{Impact: targetsapi.ImpactOf(i), Targets: []targetRef{}}
	for _, a := range added {
		out.Targets = append(out.Targets, targetRef{ID: a.ID.String(), Name: a.Name})
	}
	return &firstRunOutput{Body: out}, nil
}

type choice struct {
	Tracking string `json:"tracking" format:"uuid" doc:"The tracked thing's id"`
	Field    string `json:"field,omitempty" doc:"The waiting field; omitted for delete, own and reset, which take the whole thing"`
	Choice   string `json:"choice" enum:"keep,use,apply,skip,delete,own,reset"`
}

type chooseInput struct {
	targetsapi.Changing
	Body struct {
		Choices []choice `json:"choices" minItems:"1" nullable:"false"`
	}
}

type chosen struct {
	Impact targetsapi.Impact `json:"impact"`
}

type chosenOutput struct{ Body chosen }

func (h handlers) choose(ctx context.Context, by identity.Admin, in *chooseInput) (*chosenOutput, error) {
	cs := make([]trash.Chosen, len(in.Body.Choices))
	for i, c := range in.Body.Choices {
		id, err := trackingID(c.Tracking)
		if err != nil {
			return nil, err
		}
		cs[i] = trash.Chosen{Tracking: id, Field: trash.Field(c.Field), Choice: trash.Choice(c.Choice)}
	}
	i, err := open(h.guides).Choose(ctx, by, cs, in.Mode())
	if err != nil {
		return nil, refused(err)
	}
	return &chosenOutput{Body: chosen{Impact: targetsapi.ImpactOf(i)}}, nil
}

type trackingIDInput struct {
	TrackingID string `path:"trackingId" format:"uuid"`
}

func (h handlers) stopTracking(ctx context.Context, by identity.Admin, in *trackingIDInput) (*struct{}, error) {
	id, err := trackingID(in.TrackingID)
	if err != nil {
		return nil, err
	}
	// Keeping a thing as the Admin's own changes no live value, so it
	// leaves no file unwanted.
	own := []trash.Chosen{{Tracking: id, Choice: trash.Own}}
	if _, err := open(h.guides).Choose(ctx, by, own, files.Mode{Unwanted: files.Keep}); err != nil {
		return nil, refused(err)
	}
	return nil, nil
}
