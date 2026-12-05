package mediaservers

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers/internal/db"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
)

// LastPlayed is the file of fs who played last on any Media Server, by
// the server's user id their S43 (Member access to Media Servers) link
// names, false when none of their plays is of fs.
func (m *MediaServers) LastPlayed(ctx context.Context, r storage.Reader[storage.Library], who identity.AccountID, fs []files.ID) (file files.ID, ok bool, err error) {
	file, err = db.New(r).LastPlayed(ctx, db.LastPlayedParams{AccountID: who, FileIds: fs})
	if errors.Is(err, storage.ErrNoRows) {
		return files.ID{}, false, nil
	}
	return file, err == nil, err
}

// Covering is the names of the servers whose mapping shows root, by name.
func (m *MediaServers) Covering(ctx context.Context, r storage.Reader[storage.Library], root roots.ID) ([]string, error) {
	cs, err := m.Coverage(ctx, r, []roots.ID{root})
	if err != nil {
		return nil, err
	}
	servers, err := db.New(r).ListServers(ctx)
	if err != nil {
		return nil, err
	}
	names := make(map[link.ServerID]string, len(servers))
	for _, s := range servers {
		names[s.ID] = s.Name
	}
	var out []string
	for _, c := range cs {
		if c.State == MapUnconfirmed || c.State == MapConfirmed {
			out = append(out, names[c.Server])
		}
	}
	return out, nil
}
