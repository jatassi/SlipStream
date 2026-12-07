package engine

import (
	"github.com/jatassi/slipstream/internal/intake"
	"time"

	"github.com/jatassi/slipstream/internal/works"
)

// Snapshot is a source's data in neutral rows, read from the snapshot
// file whenever a run needs it and never stored. Secrets stay in it.
type Snapshot struct {
	Folders  []Folder
	Profiles []Profile
	Works    []TypedWork
	People   []Person
	Limits   []Limit
	Requests []Request
	Clients  []Client
	// Connections are the Admins' and each Member's.
	Connections []Connection
	Settings    []intake.Setting
	Indexers    []Indexer
}

// Folder is a v1 library folder of a type a part claims.
type Folder struct {
	ID   intake.FolderID
	Path string
	Type works.TypeID
}

type Profile struct {
	ID          intake.ProfileID
	Name        string
	Type        works.TypeID
	AutoApprove bool
}

type TypedWork struct {
	Type works.TypeID
	intake.Work
}

// Person is a v1 portal_users row: an admin or a Member.
type Person struct {
	ID          intake.PersonID
	Username    string
	Admin       bool
	Disabled    bool
	AutoApprove bool
	CreatedAt   time.Time
}

// Limit is a Member's weekly Request limit for one type. Quota nil is
// v1's default, 0 is no limit.
type Limit struct {
	Person intake.PersonID
	Type   works.TypeID
	Quota  *int64
	// Profile is the v1 quality profile the Member's Requests of the type
	// wanted, nil for the type's default.
	Profile *intake.ProfileID
}

type Request struct {
	SourceID string
	Type     works.TypeID
	// Key is "" when v1 has no id of the type's key.
	Key        works.Key
	Label      string
	Requester  intake.PersonID
	Status     string
	Entity     intake.Entity
	ApprovedBy *intake.PersonID
	Future     bool
	// Work is the SourceID of the Work v1 tracks it as, "" for none.
	Work       string
	Denied     string
	CreatedAt  time.Time
	ApprovedAt time.Time
	UpdatedAt  time.Time
	Watchers   []Watcher
}

type Watcher struct {
	Person intake.PersonID
	At     time.Time
}

// Client is a v1 download client, secrets included.
type Client struct {
	SourceID    string
	Name        string
	Type        string
	Host        string
	Port        int64
	SSL         bool
	URLBase     string
	Username    string
	Password    string
	APIKey      string
	Category    string
	Enabled     bool
	ImportDelay time.Duration
}

// Connection is a v1 notification connection: an Admin's when Owner is
// nil, else a Member's. Settings is v1's settings JSON, secrets included.
type Connection struct {
	SourceID string
	Owner    *intake.PersonID
	Name     string
	Type     string
	Enabled  bool
	Settings map[string]any
	// Events and HealthWarnings are an Admin connection's toggles.
	Events         map[string]bool
	HealthWarnings bool
	// OnAvailable, OnApproved and OnDenied are a Member connection's.
	OnAvailable bool
	OnApproved  bool
	OnDenied    bool
}

// Indexer is a v1 indexer or v1's Prowlarr link.
type Indexer struct {
	SourceID string
	Label    string
}
