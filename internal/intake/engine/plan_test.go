package engine_test

import (
	"fmt"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"testing"

	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type planCase struct {
	s engine.Snapshot
	f engine.Facts
	m engine.Mappings
}

func smallV1() planCase {
	root := roots.ID{UUID: storage.NewUUID()}
	member := intake.PersonID(2)
	return planCase{
		s: engine.Snapshot{
			Folders: []engine.Folder{{ID: 1, Path: `D:\Movies`, Type: "films"}},
			Works: []engine.TypedWork{{Type: "films", Work: intake.Work{
				SourceID: "1", Key: "100", Label: "Heat (1995)", Path: `D:\Movies\Heat (1995)`, Folder: 1,
			}}},
			People: []engine.Person{{ID: 1, Username: "admin", Admin: true}, {ID: member, Username: "maya"}},
			Requests: []engine.Request{
				{SourceID: "1", Type: "films", Key: "100", Label: "Heat (1995)", Requester: member, Status: "available", Work: "1"},
				{SourceID: "2", Type: "films", Key: "200", Label: "Alien (1979)", Requester: member, Status: "pending"},
			},
			Clients: []engine.Client{{SourceID: "1", Name: "Seedbox", Type: "transmission", Enabled: true}},
			Connections: []engine.Connection{
				{SourceID: "admin-1", Name: "Mail", Type: "email", Enabled: true, Settings: map[string]any{"server": "smtp.example.com"}},
				{SourceID: "admin-2", Name: "Alerts", Type: "discord", Enabled: true},
				{SourceID: "member-1", Owner: &member, Name: "Mine", Type: "discord", Enabled: true},
			},
			Settings: []intake.Setting{{SourceID: "requests_portal_enabled", Label: "Portal"}},
			Indexers: []engine.Indexer{{SourceID: "prowlarr", Label: "Prowlarr"}},
		},
		f: engine.Facts{
			On:    map[works.TypeID]bool{"films": true},
			Roots: map[roots.ID]roots.Root{root: {ID: root, ContentType: "films"}},
		},
		m: engine.Mappings{Folders: map[intake.FolderID]*roots.ID{1: &root}},
	}
}

func TestEachV1RowHasItsOutcome(t *testing.T) {
	work := engine.RowKey{Kind: engine.WorkKind("films"), SourceID: "1"}
	tests := []struct {
		name    string
		change  func(c *planCase)
		row     engine.RowKey
		outcome engine.Outcome
		code    intake.Code
	}{
		{"a Work under a mapped folder", nil, work, engine.Bring, ""},
		{"a Work whose part notes what stays", func(c *planCase) { c.s.Works[0].Note = &intake.Reason{Code: intake.Anime} }, work, engine.Bring, intake.Anime},
		{"a Work with no key", func(c *planCase) { c.s.Works[0].Key = "" }, work, engine.Stay, intake.NoKey},
		{"a Work with no record", func(c *planCase) {
			c.f.Fetched = map[engine.RowKey]*intake.Reason{work: {Code: intake.NoRecord}}
		}, work, engine.Stay, intake.NoRecord},
		{"a Work of a type turned off", func(c *planCase) { c.f.On["films"] = false }, work, engine.Stay, intake.TypeOff},
		{"a Work whose folder maps to none", func(c *planCase) { c.m.Folders[1] = nil }, work, engine.Stay, intake.NoRoot},
		{"a Work whose root is gone", func(c *planCase) { c.f.Roots = nil }, work, engine.Stay, intake.NoRoot},
		{"an approved Request whose Work stays", func(c *planCase) { c.s.Works[0].Key = "" },
			engine.RowKey{Kind: engine.KindRequest, SourceID: "1"}, engine.Stay, intake.WorkStays},
		{"a pending Request whose Work stays", func(c *planCase) { c.s.Works[0].Key = "" },
			engine.RowKey{Kind: engine.KindRequest, SourceID: "2"}, engine.Bring, ""},
		{"a Request with no key", func(c *planCase) { c.s.Requests[1].Key = "" },
			engine.RowKey{Kind: engine.KindRequest, SourceID: "2"}, engine.Stay, intake.NoKey},
		{"a Request with no picks", func(c *planCase) {
			c.f.Fetched = map[engine.RowKey]*intake.Reason{{Kind: engine.KindRequest, SourceID: "2"}: {Code: intake.NoPicks}}
		}, engine.RowKey{Kind: engine.KindRequest, SourceID: "2"}, engine.Stay, intake.NoPicks},
		{"a Request of a type turned off", func(c *planCase) { c.f.On["films"] = false },
			engine.RowKey{Kind: engine.KindRequest, SourceID: "2"}, engine.Stay, intake.TypeOff},
		{"a client", nil, engine.RowKey{Kind: engine.KindClient, SourceID: "1"}, engine.Bring, ""},
		{"a client SlipStream lacks", func(c *planCase) { c.s.Clients[0].Type = "nzbget" },
			engine.RowKey{Kind: engine.KindClient, SourceID: "1"}, engine.Stay, intake.Client},
		{"a client turned off", func(c *planCase) { c.s.Clients[0].Enabled = false },
			engine.RowKey{Kind: engine.KindClient, SourceID: "1"}, engine.Stay, intake.ClientOff},
		{"a client SlipStream has", func(c *planCase) { c.f.Held = map[string]bool{"1": true} },
			engine.RowKey{Kind: engine.KindClient, SourceID: "1"}, engine.Have, ""},
		{"a client left behind", func(c *planCase) { c.m.Leave = map[string]bool{"client:1": true} },
			engine.RowKey{Kind: engine.KindClient, SourceID: "1"}, engine.Stay, intake.Left},
		{"v1's mail server", nil, engine.RowKey{Kind: engine.KindMail, SourceID: "admin-1"}, engine.Bring, ""},
		{"v1's mail server when SlipStream has one", func(c *planCase) { c.f.MailSet = true },
			engine.RowKey{Kind: engine.KindMail, SourceID: "admin-1"}, engine.Have, ""},
		{"an Admin connection", nil, engine.RowKey{Kind: engine.KindConnection, SourceID: "admin-2"}, engine.Bring, ""},
		{"v1's Plex connection", func(c *planCase) { c.s.Connections[1].Type = "plex" },
			engine.RowKey{Kind: engine.KindConnection, SourceID: "admin-2"}, engine.Stay, intake.Plex},
		{"an Admin connection SlipStream lacks", func(c *planCase) { c.s.Connections[1].Type = "matrix" },
			engine.RowKey{Kind: engine.KindConnection, SourceID: "admin-2"}, engine.Stay, intake.Provider},
		{"a Member connection", nil, engine.RowKey{Kind: engine.KindMine, SourceID: "member-1"}, engine.Bring, ""},
		{"a Member's own email", func(c *planCase) { c.s.Connections[2].Type = "email" },
			engine.RowKey{Kind: engine.KindMine, SourceID: "member-1"}, engine.Stay, intake.BuiltInEmail},
		{"the Admin who is you", func(c *planCase) { c.m.People = map[intake.PersonID]engine.Choice{1: {You: true}} },
			engine.RowKey{Kind: engine.KindAccount, SourceID: "1"}, engine.Have, ""},
		{"another Account", nil, engine.RowKey{Kind: engine.KindAccount, SourceID: "2"}, engine.Bring, ""},
		{"a Member's limit above SlipStream's", func(c *planCase) {
			quota := int64(150)
			c.s.Limits = []engine.Limit{{Person: 2, Type: "films", Quota: &quota}}
		}, engine.RowKey{Kind: engine.KindMember, SourceID: "2"}, engine.Bring, intake.Capped},
		{"a setting", nil, engine.RowKey{Kind: engine.KindSetting, SourceID: "requests_portal_enabled"}, engine.Bring, ""},
		{"a setting out of range", func(c *planCase) { c.s.Settings[0].Stays = &intake.Reason{Code: intake.Range} },
			engine.RowKey{Kind: engine.KindSetting, SourceID: "requests_portal_enabled"}, engine.Stay, intake.Range},
		{"a setting its part lowered", func(c *planCase) { c.s.Settings[0].Note = &intake.Reason{Code: intake.Range} },
			engine.RowKey{Kind: engine.KindSetting, SourceID: "requests_portal_enabled"}, engine.Bring, intake.Range},
		{"an indexer", nil, engine.RowKey{Kind: engine.KindIndexer, SourceID: "prowlarr"}, engine.Stay, intake.Indexers},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := smallV1()
			if tt.change != nil {
				tt.change(&c)
			}
			for _, r := range engine.Plan(c.s, c.f, c.m) {
				if r.RowKey != tt.row {
					continue
				}
				if r.Outcome != tt.outcome || codeOf(r.Reason) != tt.code {
					t.Fatalf("%s = %s %q, want %s %q", tt.row, r.Outcome, codeOf(r.Reason), tt.outcome, tt.code)
				}
				return
			}
			t.Fatalf("no row %s", tt.row)
		})
	}
}

func TestEveryV1RowIsBroughtHeldOrStaysOnce(t *testing.T) {
	s, err := engine.ReadV1(t.Context(), windowsV1(t), testParts)
	if err != nil {
		t.Fatal(err)
	}
	root := roots.ID{UUID: storage.NewUUID()}
	f := engine.Facts{
		On:      map[works.TypeID]bool{"films": true, "shows": true},
		Roots:   map[roots.ID]roots.Root{root: {ID: root}},
		MailSet: true,
	}
	m := engine.Mappings{
		Folders: map[intake.FolderID]*roots.ID{s.Folders[0].ID: &root},
		People:  map[intake.PersonID]engine.Choice{s.People[0].ID: {You: true}},
	}
	want := v1Rows(s, m)

	got := map[engine.RowKey]bool{}
	outcomes := map[engine.Outcome]int{}
	for _, r := range engine.Plan(s, f, m) {
		if got[r.RowKey] {
			t.Errorf("%s planned twice", r.RowKey)
		}
		got[r.RowKey] = true
		outcomes[r.Outcome]++
		switch r.Outcome {
		case engine.Stay:
			if r.Reason == nil {
				t.Errorf("%s stays with no reason", r.RowKey)
			}
		case engine.Bring, engine.Have:
		default:
			t.Errorf("%s has outcome %q", r.RowKey, r.Outcome)
		}
		if !want[r.RowKey] {
			t.Errorf("%s isn't a v1 row", r.RowKey)
		}
	}
	for k := range want {
		if !got[k] {
			t.Errorf("v1 row %s has no outcome", k)
		}
	}
	if outcomes[engine.Bring] == 0 || outcomes[engine.Stay] == 0 || outcomes[engine.Have] == 0 {
		t.Errorf("outcomes = %v, want some of each", outcomes)
	}
}

// v1Rows is the key of every row s has: each setting, client, connection,
// person's Account, Member and Email, Work, Request and indexer, and v1's
// mail server.
func v1Rows(s engine.Snapshot, m engine.Mappings) map[engine.RowKey]bool {
	want := map[engine.RowKey]bool{}
	add := func(k engine.Kind, id string) { want[engine.RowKey{Kind: k, SourceID: id}] = true }
	person := func(id intake.PersonID) string { return fmt.Sprint(id) }
	for _, st := range s.Settings {
		add(engine.KindSetting, st.SourceID)
	}
	for _, c := range s.Clients {
		add(engine.KindClient, c.SourceID)
	}
	mail := false
	for _, c := range s.Connections {
		switch {
		case c.Owner != nil:
			add(engine.KindMine, c.SourceID)
		default:
			add(engine.KindConnection, c.SourceID)
			if c.Type == "email" && c.Enabled && !mail {
				add(engine.KindMail, c.SourceID)
				mail = true
			}
		}
	}
	for _, p := range s.People {
		add(engine.KindAccount, person(p.ID))
		if !p.Admin {
			add(engine.KindMember, person(p.ID))
		}
		if !m.People[p.ID].You {
			add(engine.KindEmail, person(p.ID))
		}
	}
	for _, w := range s.Works {
		add(engine.WorkKind(w.Type), w.SourceID)
	}
	for _, q := range s.Requests {
		add(engine.KindRequest, q.SourceID)
	}
	for _, i := range s.Indexers {
		add(engine.KindIndexer, i.SourceID)
	}
	return want
}
