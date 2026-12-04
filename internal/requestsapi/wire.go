package requestsapi

import (
	"encoding/json"
	"time"

	"github.com/jatassi/slipstream/internal/api"
	"github.com/jatassi/slipstream/internal/settingapi"
	"github.com/jatassi/slipstream/internal/worksapi"
)

type noun struct {
	One  string `json:"one"`
	Many string `json:"many"`
}

// followable is an active Request a create found covering some of what it
// requested.
type followable struct {
	ID        string  `json:"id" format:"uuid"`
	Requester *string `json:"requester" doc:"The requester's display name; null for a Former Member"`
	Stage     string  `json:"stage" enum:"pending,approved,searching,downloading,processing,available,denied"`
	Following bool    `json:"following" doc:"Whether the caller follows it"`
	Covers    picks   `json:"covers" doc:"What it already requests of what you requested"`
}

type pick struct {
	Key   string `json:"key"`
	Label string `json:"label" doc:"The catalog's words when the Request was made"`
}

type itemPick struct {
	Key   string             `json:"key"`
	Label string             `json:"label" doc:"The catalog's words when the Request was made"`
	In    api.Nullable[pick] `json:"in" doc:"The level the Item sits in; null for a Content Type with no levels"`
}

type picks struct {
	Levels []pick     `json:"levels" nullable:"false"`
	Items  []itemPick `json:"items" nullable:"false" doc:"Items picked on their own. With no levels and no Items the Request is the whole Work"`
}

// pickKeys are picks by catalog key, as a create or an approval's trim names
// them.
type pickKeys struct {
	Levels []string `json:"levels" nullable:"false" maxItems:"1000"`
	Items  []string `json:"items" nullable:"false" maxItems:"10000"`
}

type levelStage struct {
	Key      string                 `json:"key"`
	Label    string                 `json:"label"`
	Stage    string                 `json:"stage" enum:"pending,approved,searching,downloading,processing,available,denied"`
	Progress api.Nullable[progress] `json:"progress" doc:"Summed over the level's downloads; null while none downloads"`
}

type progress struct {
	Done  int64 `json:"done" minimum:"0" doc:"Bytes downloaded, as last recorded"`
	Total int64 `json:"total" minimum:"0"`
}

// Request is what a Member's and an Admin's rows share. It is exported
// because the rows embed it.
type Request struct {
	ID          string                 `json:"id" format:"uuid"`
	ContentType string                 `json:"contentType"`
	Key         string                 `json:"key" doc:"The Work's catalog key"`
	WorkID      *string                `json:"workId" format:"uuid" doc:"null while the Work isn't in the library"`
	Label       string                 `json:"label" doc:"The Work's title when the Request was made"`
	Poster      *string                `json:"poster" doc:"The poster's image path; null when the catalog had none"`
	Picks       picks                  `json:"picks"`
	Future      bool                   `json:"future" doc:"Items a refresh adds are part of the Request"`
	Watchers    int                    `json:"watchers" minimum:"0" doc:"How many Accounts follow it"`
	Note        string                 `json:"note,omitempty" doc:"The requester's note, only to the requester, the Accounts that follow it and Admins"`
	Reason      string                 `json:"reason,omitempty" doc:"Why it was denied, or what approval left out, only to the requester, the Accounts that follow it and Admins"`
	Stage       string                 `json:"stage" enum:"pending,approved,searching,downloading,processing,available,denied"`
	Levels      []levelStage           `json:"levels" nullable:"false" doc:"Each top level a pick touches, in the Work's order"`
	Delayed     bool                   `json:"delayed" doc:"Something released that it requests isn't ready to watch after the Delayed time, failed to download and isn't searched for again, or isn't monitored any more"`
	Unreleased  bool                   `json:"unreleased" doc:"Nothing it requests is out yet"`
	ReleaseDay  *string                `json:"releaseDay" format:"date" doc:"The next day something it requests comes out; null for none"`
	Gone        bool                   `json:"gone" doc:"Approved, and the Work is no longer in the library"`
	Progress    api.Nullable[progress] `json:"progress" doc:"Summed over its requested Items' downloads, at any stage; null while none downloads"`
	MadeAt      time.Time              `json:"madeAt"`
	DecidedAt   *time.Time             `json:"decidedAt" doc:"null while Pending"`
	AvailableAt *time.Time             `json:"availableAt" doc:"null until it is ready to watch"`
}

type memberRequest struct {
	Request
	Requester  *string `json:"requester" doc:"The requester's display name; null for a Former Member"`
	Mine       bool    `json:"mine" doc:"The caller made it"`
	Following  bool    `json:"following" doc:"The caller follows it"`
	FollowedBy *string `json:"followedBy,omitempty" doc:"On your own Request, the display name of who it passes to if you cancel"`
	Approval   *string `json:"approval" enum:"admin,auto,own,library" doc:"On your own approved Request, how it was approved: by an Admin, automatically within your limit, as an Admin's own, or because the library already monitored everything; null otherwise"`
	DeniedBy   *string `json:"deniedBy" doc:"On a denied Request you made or follow, the display name of the Admin who denied it; null otherwise, and for the API key or a deleted Admin"`
}

type requester struct {
	ID       string `json:"id" format:"uuid"`
	Name     string `json:"name"`
	Disabled bool   `json:"disabled"`
}

// AdminRequest is exported because a Request's detail embeds it.
type AdminRequest struct {
	Request
	Requester  api.Nullable[requester] `json:"requester" doc:"null for a Former Member"`
	Approval   *string                 `json:"approval" enum:"admin,auto,own,library" doc:"How it was approved: by an Admin or the API key, automatically within the Member's limit, an Admin's own, or because the library already monitored everything; null unless approved"`
	DecidedBy  *string                 `json:"decidedBy" doc:"The Admin who approved or denied it; null for the API key, an automatic approval, a deleted Admin and while Pending"`
	DelayedWhy []string                `json:"delayedWhy" nullable:"false" enum:"no_file,failed,unmonitored" doc:"Each reason it is Delayed: no_file after the Delayed time, failed when a download failed and searching stopped, unmonitored when it isn't monitored any more; empty unless Delayed"`
	Blocked    *string                 `json:"blocked" enum:"type_off,no_root" doc:"Why an approval when it was made couldn't add it; null for none"`
}

type memberTypeUse struct {
	ContentType string    `json:"contentType"`
	Noun        noun      `json:"noun"`
	Used        int       `json:"used" minimum:"0" doc:"Requests this week that were approved automatically"`
	Limit       *int      `json:"limit" minimum:"0" maximum:"100" doc:"Requests a week approved automatically; null for No limit"`
	RenewsAt    time.Time `json:"renewsAt" doc:"When the week renews"`
}

type memberStatus struct {
	Open           bool            `json:"open" doc:"Whether Members can request anything"`
	AutoApprove    bool            `json:"autoApprove"`
	Zone           string          `json:"zone" doc:"The Controller's time zone, as an IANA name, that the week renews in"`
	Types          []memberTypeUse `json:"types" nullable:"false" doc:"Each Content Type Members can request"`
	EmailWhenReady bool            `json:"emailWhenReady" doc:"Whether you get an email when something you requested or follow is ready to watch"`
	MailSetUp      bool            `json:"mailSetUp" doc:"Whether SlipStream can send email"`
}

type emailsInput struct {
	Body struct {
		On bool `json:"on"`
	}
}

type searchInput struct {
	ContentType string `query:"contentType" maxLength:"64" doc:"Leave out to search every Content Type Members can request"`
	Query       string `query:"query" required:"true" minLength:"1" maxLength:"200"`
}

// brief is the Request a standing names.
type brief struct {
	ID         string                 `json:"id" format:"uuid"`
	Stage      string                 `json:"stage" enum:"pending,approved,searching,downloading,processing,available,denied"`
	Delayed    bool                   `json:"delayed"`
	Unreleased bool                   `json:"unreleased" doc:"Nothing it requests is out yet"`
	ReleaseDay *string                `json:"releaseDay" format:"date" doc:"The first day something it requests comes out; null unless unreleased with a known day"`
	Progress   api.Nullable[progress] `json:"progress" doc:"Summed over its requested Items' downloads; null while none downloads"`
	Gone       bool                   `json:"gone" doc:"Approved, and the Work is no longer in the library"`
	Mine       bool                   `json:"mine"`
	Following  bool                   `json:"following"`
	Requester  *string                `json:"requester" doc:"The requester's display name; null for a Former Member"`
}

type readyLevel struct {
	Key    string `json:"key"`
	Label  string `json:"label"`
	Number int    `json:"number"`
}

type ready struct {
	Levels   []readyLevel `json:"levels" nullable:"false" doc:"Levels whose released Items are all ready to watch"`
	Items    int          `json:"items" minimum:"0" doc:"Other Items ready to watch"`
	Released int          `json:"released" minimum:"0" doc:"Items that are out"`
	Playable int          `json:"playable" minimum:"0" doc:"Items that are out and ready to watch"`
}

// standing is where a Work stands for the caller. Search, the library and
// the Work read share it.
type standing struct {
	WorkID       *string             `json:"workId" format:"uuid" doc:"null while the Work isn't in the library"`
	Availability string              `json:"availability" enum:"none,partly,requested,playable" doc:"playable when everything released is ready to watch, partly when some of it is, requested when an active Request names some of it"`
	Ready        ready               `json:"ready"`
	Unreleased   bool                `json:"unreleased" doc:"Nothing of it is out yet, by the catalog's date for a Work not in the library"`
	ReleaseDay   *string             `json:"releaseDay" format:"date" doc:"null unless unreleased with a known day"`
	Request      api.Nullable[brief] `json:"request" doc:"The active Request naming it, else your own latest ended one; null for none"`
}

type found struct {
	ContentType string   `json:"contentType"`
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Year        *int     `json:"year" doc:"null when the catalog has none"`
	Poster      *string  `json:"poster" doc:"null when the catalog has none"`
	Overview    string   `json:"overview"`
	Standing    standing `json:"standing"`
}

type searchResults struct {
	Results []found  `json:"results" nullable:"false"`
	Missing []string `json:"missing" nullable:"false" doc:"Content Types whose catalog didn't respond"`
}

type libraryInput struct {
	ContentType string `query:"contentType" maxLength:"64" doc:"Leave out for every Content Type Members can request"`
	Q           string `query:"q" maxLength:"200" doc:"Words of the title"`
	Sort        string `query:"sort" enum:"added,title" default:"added"`
	Limit       int    `query:"limit" minimum:"1" maximum:"50" default:"50"`
	Cursor      string `query:"cursor" maxLength:"200"`
}

type libraryRow struct {
	ContentType string    `json:"contentType"`
	Key         string    `json:"key"`
	Label       string    `json:"label"`
	Year        *int      `json:"year" doc:"null when the Work has none"`
	Poster      *string   `json:"poster" doc:"null when the Work has none"`
	Cuts        []string  `json:"cuts" nullable:"false" doc:"Cuts beyond the standard one that are ready to watch, such as Extended"`
	AddedAt     time.Time `json:"addedAt"`
	Standing    standing  `json:"standing"`
}

type libraryPage struct {
	Rows []libraryRow `json:"rows" nullable:"false"`
	Next string       `json:"next,omitempty" doc:"The cursor of the next page; absent on the last"`
}

type workInput struct {
	ContentType string `path:"contentType" maxLength:"64"`
	Key         string `path:"key" maxLength:"200"`
}

type workItem struct {
	Key        string              `json:"key"`
	Label      string              `json:"label"`
	Playable   bool                `json:"playable" doc:"Ready to watch"`
	Released   bool                `json:"released"`
	ReleaseDay *string             `json:"releaseDay" format:"date" doc:"null when unknown"`
	Cuts       []string            `json:"cuts" nullable:"false" doc:"Cuts beyond the standard one that are ready to watch"`
	Request    api.Nullable[brief] `json:"request" doc:"The Request naming it; null for none"`
}

type workLevel struct {
	Key   string     `json:"key"`
	Label string     `json:"label"`
	Aside bool       `json:"aside"`
	Items []workItem `json:"items" nullable:"false"`
}

type openIn struct {
	Server string `json:"server" doc:"The Media Server's name"`
	App    string `json:"app" doc:"The app it opens in, such as Plex"`
	URL    string `json:"url" format:"uri"`
}

type memberWork struct {
	ContentType string            `json:"contentType"`
	Key         string            `json:"key"`
	Label       string            `json:"label"`
	Year        *int              `json:"year" doc:"null when the Work has none"`
	Overview    string            `json:"overview"`
	Poster      *string           `json:"poster" doc:"null when the Work has none"`
	Fields      []worksapi.Field  `json:"fields" nullable:"false" doc:"Each field with its place, as the Content Type describes it; details left out"`
	Ratings     []worksapi.Rating `json:"ratings" nullable:"false"`
	InLibrary   bool              `json:"inLibrary"`
	Standing    standing          `json:"standing"`
	Grows       bool              `json:"grows" doc:"The Content Type's Works gain Items, so future means something"`
	Levels      []workLevel       `json:"levels" nullable:"false"`
	Items       []workItem        `json:"items" nullable:"false" doc:"Items in no level"`
	Requests    []memberRequest   `json:"requests" nullable:"false" doc:"The Requests naming it that you can see"`
	OpenIn      []openIn          `json:"openIn" nullable:"false" doc:"Where you can watch it"`
}

type makeRequestInput struct {
	Body struct {
		ContentType string   `json:"contentType" maxLength:"64"`
		Key         string   `json:"key" maxLength:"200"`
		Levels      []string `json:"levels,omitempty" maxItems:"1000" doc:"Level keys to request whole"`
		Items       []string `json:"items,omitempty" maxItems:"10000" doc:"Item keys to request on their own. With no levels and no Items the Request is the whole Work, for a Content Type whose Works have one Item"`
		Future      bool     `json:"future,omitempty" doc:"Also request the Items a refresh adds"`
		Note        string   `json:"note,omitempty" maxLength:"200" doc:"A note for the Admins"`
	}
}

type made struct {
	Request memberRequest `json:"request"`
	Covered []followable  `json:"covered" nullable:"false" doc:"The active Requests that already named some of what you requested, to follow"`
}

type memberListInput struct {
	Scope       string `query:"scope" enum:"mine,all" default:"mine"`
	View        string `query:"view" enum:"pending,in-progress,available,denied" default:"pending"`
	Sort        string `query:"sort" enum:"newest,recently-available,title" default:"newest"`
	ContentType string `query:"contentType" maxLength:"64" doc:"Leave out for every Content Type"`
	Cursor      string `query:"cursor" maxLength:"200"`
}

type memberPage struct {
	Rows   []memberRequest            `json:"rows" nullable:"false"`
	Next   string                     `json:"next,omitempty" doc:"The cursor of the next page; absent on the last"`
	Counts api.Nullable[memberCounts] `json:"counts" doc:"Your Requests in each view; null for all Members' Requests"`
}

type memberCounts struct {
	Pending    int `json:"pending" minimum:"0"`
	InProgress int `json:"inProgress" minimum:"0"`
	Available  int `json:"available" minimum:"0"`
	Denied     int `json:"denied" minimum:"0"`
}

type idInput struct {
	ID string `path:"id" format:"uuid"`
}

type listInput struct {
	View        string `query:"view" enum:"pending,in-progress,available,denied" default:"pending"`
	ContentType string `query:"contentType" maxLength:"64" doc:"Leave out for every Content Type"`
	Account     string `query:"account" format:"uuid" doc:"Leave out for every Account"`
	Cursor      string `query:"cursor" maxLength:"200"`
}

type viewCounts struct {
	Pending    int `json:"pending" minimum:"0"`
	InProgress int `json:"inProgress" minimum:"0"`
	Available  int `json:"available" minimum:"0"`
	Denied     int `json:"denied" minimum:"0"`
	Delayed    int `json:"delayed" minimum:"0" doc:"The In progress Requests that are Delayed"`
}

type adminPage struct {
	Rows   []AdminRequest `json:"rows" nullable:"false"`
	Next   string         `json:"next,omitempty" doc:"The cursor of the next page; absent on the last"`
	Counts viewCounts     `json:"counts"`
}

type placement struct {
	ProfileID *string `json:"profileId" format:"uuid" doc:"null when none is set"`
	RootID    *string `json:"rootId" format:"uuid" doc:"null when none is set"`
}

type detail struct {
	AdminRequest
	InLibrary   bool                    `json:"inLibrary"`
	Defaults    placement               `json:"defaults" doc:"The Profile and root an approval gives a new Work"`
	GonePicks   []pick                  `json:"gonePicks" nullable:"false" doc:"Picks the Work no longer has"`
	Work        api.Nullable[placement] `json:"work" doc:"The Work's own Profile and root; null while it isn't in the library"`
	SearchItems int                     `json:"searchItems" minimum:"0" doc:"How many Items approving searches for"`
}

type approveInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Picks     api.Patch[pickKeys] `json:"picks,omitempty" doc:"The picks to keep, a subset of the Request's; null or absent keeps every pick"`
		Future    *bool               `json:"future,omitempty" doc:"Absent keeps the Request's"`
		ProfileID *string             `json:"profileId,omitempty" format:"uuid" doc:"A new Work only; absent gives the default"`
		RootID    *string             `json:"rootId,omitempty" format:"uuid" doc:"A new Work only; absent gives the default"`
		Reason    *string             `json:"reason,omitempty" minLength:"1" maxLength:"200" doc:"A note to the requester on what approval left out"`
		Search    string              `json:"search,omitempty" enum:"now,by-hand" default:"now" doc:"now searches for the approved Items; by-hand searches nothing, for the Admin to search by hand"`
	}
}

type approved struct {
	Request AdminRequest `json:"request"`
	WorkID  string       `json:"workId" format:"uuid"`
	ItemIDs []string     `json:"itemIds" nullable:"false" format:"uuid" doc:"The released Items approval monitored, for Manual search"`
}

type denyInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		Reason string `json:"reason" minLength:"1" maxLength:"200"`
	}
}

type idsBody struct {
	IDs []string `json:"ids" minItems:"1" maxItems:"100" format:"uuid"`
}

type batchInput struct{ Body idsBody }

type denyManyInput struct {
	Body struct {
		IDs    []string `json:"ids" minItems:"1" maxItems:"100" format:"uuid"`
		Reason string   `json:"reason" minLength:"1" maxLength:"200"`
	}
}

type outcome struct {
	ID      string `json:"id" format:"uuid"`
	Outcome string `json:"outcome" enum:"approved,denied,deleted,not_pending,not_found,type_off,no_root,catalog_unreachable"`
}

type outcomes struct {
	Results []outcome `json:"results" nullable:"false" doc:"One per id, in the order sent"`
}

type requestSettings struct {
	Settings []api.OneOf[settingapi.Field] `json:"settings" nullable:"false" doc:"Take Requests and the default limit per Content Type, then the settings under Details"`
}

type settingsInput struct {
	Body struct {
		Values map[string]json.RawMessage `json:"values" doc:"Each setting's new value by key, all or none; null resets one to its default"`
	}
}

type accountInput struct {
	ID string `path:"id" format:"uuid"`
}

type weekly struct {
	Weekly *int `json:"weekly" minimum:"0" maximum:"100" doc:"null for No limit"`
}

type memberLimit struct {
	ContentType string               `json:"contentType"`
	Noun        noun                 `json:"noun"`
	Used        int                  `json:"used" minimum:"0" doc:"Requests this week that were approved automatically"`
	Limit       *int                 `json:"limit" minimum:"0" maximum:"100" doc:"The limit that applies; null for No limit"`
	Override    api.Nullable[weekly] `json:"override" doc:"The Account's own limit; null when it uses the default"`
	Default     *int                 `json:"default" minimum:"0" maximum:"100" doc:"The default limit; null for No limit"`
}

type memberRequests struct {
	AutoApprove bool          `json:"autoApprove"`
	Types       []memberLimit `json:"types" nullable:"false" doc:"Each Content Type Members can request"`
}

type limitInput struct {
	ContentType string `json:"contentType" maxLength:"64"`
	Weekly      *int   `json:"weekly" doc:"Requests a week approved automatically, 0 to 100; null for No limit"`
}

type memberRequestsInput struct {
	ID   string `path:"id" format:"uuid"`
	Body struct {
		AutoApprove bool         `json:"autoApprove"`
		Limits      []limitInput `json:"limits,omitempty" maxItems:"100" doc:"A Content Type left out uses the default"`
	}
}

type typeCount struct {
	ContentType string `json:"contentType"`
	Used        int    `json:"used" minimum:"0"`
}

type accountUse struct {
	AccountID string      `json:"accountId" format:"uuid"`
	Total     int         `json:"total" minimum:"0" doc:"Requests this week that were approved automatically, across every Content Type"`
	Types     []typeCount `json:"types" nullable:"false"`
}

type usage struct {
	Accounts []accountUse `json:"accounts" nullable:"false" doc:"Each Member with a Request approved automatically this week"`
}

type (
	statusOutput         struct{ Body memberStatus }
	searchOutput         struct{ Body searchResults }
	libraryPageOutput    struct{ Body libraryPage }
	memberWorkOutput     struct{ Body memberWork }
	madeOutput           struct{ Body made }
	memberPageOutput     struct{ Body memberPage }
	memberRequestOutput  struct{ Body memberRequest }
	adminPageOutput      struct{ Body adminPage }
	detailOutput         struct{ Body detail }
	approvedOutput       struct{ Body approved }
	outcomesOutput       struct{ Body outcomes }
	settingsOutput       struct{ Body requestSettings }
	memberRequestsOutput struct{ Body memberRequests }
	usageOutput          struct{ Body usage }
)
