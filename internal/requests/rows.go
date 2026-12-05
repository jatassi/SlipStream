package requests

import (
	"context"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

type Person struct {
	Account  identity.AccountID
	Name     string
	Disabled bool
}

type Watcher struct {
	Person
	At time.Time
}

// stored is one row with its picks and Watchers, as read.
type stored struct {
	ID   ID
	Type works.TypeID
	Key  works.Key
	Work *works.WorkID
	// Label is the catalog's at create.
	Label string
	// Poster is zero when the catalog had none.
	Poster artwork.Ref
	// RequesterID nil reads Former Member.
	RequesterID *identity.AccountID
	Note        Note
	Future      bool
	MadeAt      time.Time
	Decision    Decision
	Approval    Approval
	// DecidedBy is the Admin who decided, nil for the API key, an
	// automatic approval and an Admin whose Account was deleted.
	DecidedBy   *Person
	DecidedAt   time.Time
	Reason      Reason
	Blocked     Blocked
	PassedAt    time.Time
	AvailableAt time.Time
	DelayedAt   time.Time
	Picks       Picks
	// Watchers are earliest first.
	Watchers []Watcher
	// Levels are by ready_at.
	Levels []Level
}

// The column words of the stored enums, indexed by value.
var (
	decisionColumn = [...]string{Pending: "pending", Approved: "approved", Denied: "denied"}
	approvalColumn = [...]string{ByAdmin: "admin", ByAuto: "auto", ByOwn: "own", ByLibrary: "library"}
	blockedColumn  = [...]string{BlockedTypeOff: "type_off", BlockedNoRoot: "no_root"}
)

// columnValue is the value whose column word is s, zero for none.
func columnValue[T ~uint8](words []string, s *string) T {
	if s == nil {
		return 0
	}
	return T(slices.Index(words, *s))
}

// loadStored reads the Requests of ids, in made_at order; all reads every
// Request and ignores ids.
func loadStored(ctx context.Context, r storage.Reader[storage.Library], all bool, ids []ID) ([]db.RequestsRequest, error) {
	q := db.New(r)
	if all {
		return q.ListRequests(ctx, db.ListRequestsParams{})
	}
	var out []db.RequestsRequest
	for chunk := range slices.Chunk(ids, works.Batch) {
		rows, err := q.ListRequests(ctx, db.ListRequestsParams{Named: 1, Ids: chunk})
		if err != nil {
			return nil, err
		}
		out = append(out, rows...)
	}
	return out, nil
}

// storedOf joins rows to their picks, Watchers and levels, with the
// names of their requesters and Watchers.
func storedOf(ctx context.Context, r storage.Reader[storage.Library], rows []db.RequestsRequest) ([]stored, map[identity.AccountID]identity.Contacted, error) {
	q := db.New(r)
	ids := make([]ID, len(rows))
	for i, row := range rows {
		ids[i] = row.ID
	}
	picks := map[ID]Picks{}
	watchers := map[ID][]db.RequestsWatcher{}
	levels := map[ID][]Level{}
	for chunk := range slices.Chunk(ids, works.Batch) {
		ps, err := q.ListPicksOf(ctx, chunk)
		if err != nil {
			return nil, nil, err
		}
		for _, p := range ps {
			picks[p.RequestID] = picks[p.RequestID].with(p)
		}
		ws, err := q.ListWatchersOf(ctx, chunk)
		if err != nil {
			return nil, nil, err
		}
		for _, w := range ws {
			watchers[w.RequestID] = append(watchers[w.RequestID], w)
		}
		ls, err := q.ListLevels(ctx, chunk)
		if err != nil {
			return nil, nil, err
		}
		for _, l := range ls {
			levels[l.RequestID] = append(levels[l.RequestID], Level{Key: l.Level, ReadyAt: l.ReadyAt.Time(), NoticeDue: l.NoticeDueAt.Time()})
		}
	}
	names, err := identity.Contacts(ctx, r, accountsOf(rows, watchers))
	if err != nil {
		return nil, nil, err
	}
	out := make([]stored, len(rows))
	for i, row := range rows {
		out[i] = storedRow(row, picks[row.ID], watchers[row.ID], names)
		out[i].Levels = levels[row.ID]
	}
	return out, names, nil
}

// accountsOf is every requester, decider and Watcher of rows, once each.
func accountsOf(rows []db.RequestsRequest, watchers map[ID][]db.RequestsWatcher) []identity.AccountID {
	var out []identity.AccountID
	for _, row := range rows {
		for _, a := range []identity.AccountID{row.AccountID, row.DecidedBy} {
			if !a.IsZero() {
				out = append(out, a)
			}
		}
	}
	for _, ws := range watchers {
		for _, w := range ws {
			out = append(out, w.AccountID)
		}
	}
	return unique(out)
}

func (p Picks) with(row db.RequestsPick) Picks {
	if row.LevelKey != nil {
		p.Levels = append(p.Levels, Pick{Key: *row.LevelKey, Label: row.Label})
		return p
	}
	pick := Pick{Key: *row.ItemKey, Label: row.Label}
	if row.ParentKey != nil {
		pick.In = &Parent{Key: *row.ParentKey, Label: *row.ParentLabel}
	}
	p.Items = append(p.Items, pick)
	return p
}

func storedRow(row db.RequestsRequest, picks Picks, ws []db.RequestsWatcher, names map[identity.AccountID]identity.Contacted) stored {
	s := stored{
		ID:          row.ID,
		Type:        row.ContentType,
		Key:         row.WorkKey,
		Label:       row.Label,
		Future:      row.Future,
		MadeAt:      row.MadeAt.Time(),
		Decision:    columnValue[Decision](decisionColumn[:], &row.Decision),
		Approval:    columnValue[Approval](approvalColumn[:], row.Approval),
		DecidedAt:   row.DecidedAt.Time(),
		Blocked:     columnValue[Blocked](blockedColumn[:], row.Blocked),
		PassedAt:    row.PassedAt.Time(),
		AvailableAt: row.AvailableAt.Time(),
		DelayedAt:   row.DelayedAt.Time(),
		Picks:       picks,
	}
	if !row.WorkID.IsZero() {
		s.Work = &row.WorkID
	}
	if row.PosterSource != nil {
		s.Poster = artwork.Ref{Source: artwork.SourceID(*row.PosterSource), Shape: artwork.ShapePoster, Path: *row.PosterPath}
	}
	if !row.AccountID.IsZero() {
		s.RequesterID = &row.AccountID
	}
	if !row.DecidedBy.IsZero() {
		c := names[row.DecidedBy]
		s.DecidedBy = &Person{Account: row.DecidedBy, Name: c.Name, Disabled: c.Disabled}
	}
	if row.Note != nil {
		s.Note = Note{s: *row.Note}
	}
	if row.Reason != nil {
		s.Reason = Reason{s: *row.Reason}
	}
	for _, w := range ws {
		c := names[w.AccountID]
		s.Watchers = append(s.Watchers, Watcher{Person: Person{Account: w.AccountID, Name: c.Name, Disabled: c.Disabled}, At: w.WatchedAt.Time()})
	}
	return s
}

func unique[T comparable](s []T) []T {
	seen := make(map[T]bool, len(s))
	out := s[:0:0]
	for _, v := range s {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}
