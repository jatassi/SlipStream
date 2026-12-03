package requests

import (
	"context"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/requests/internal/db"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/works"
)

// AccountUse is one Account's auto-approved Requests this week.
type AccountUse struct {
	Account identity.AccountID
	Total   int
	Types   []TypeCount
}

type TypeCount struct {
	Type works.TypeID
	Used int
}

// Usage is each Account with a Request approved automatically this week,
// by Content Type.
func (s *Requests) Usage(ctx context.Context, _ identity.Admin) ([]AccountUse, error) {
	since, _ := WeekOf(s.cfg.Clock(), s.cfg.Zone())
	var rows []db.UsageSinceRow
	err := s.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		rows, err = db.New(r).UsageSince(ctx, storage.FromTime(since))
		return err
	})
	if err != nil {
		return nil, err
	}
	var out []AccountUse
	for _, row := range rows {
		if len(out) == 0 || out[len(out)-1].Account != row.AccountID {
			out = append(out, AccountUse{Account: row.AccountID})
		}
		u := &out[len(out)-1]
		u.Total += int(row.Used)
		u.Types = append(u.Types, TypeCount{Type: row.ContentType, Used: int(row.Used)})
	}
	return out, nil
}
