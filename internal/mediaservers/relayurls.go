package mediaservers

import (
	"context"
	"errors"
	"slices"

	"github.com/jatassi/slipstream/internal/mediaserverlink"
	"github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers/internal/db"
	msv1 "github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1"
	"github.com/jatassi/slipstream/internal/storage"
)

var prefsWriteMeasured = mediaserverlink.PlexPrefsWriteMeasured

// Published is what PublishRelay did.
type Published struct {
	// Wrote is whether SlipStream writes the URLs to Plex itself.
	Wrote bool
	// Manual are the wanted URLs Plex doesn't list, for the Admin to add
	// by hand while SlipStream doesn't write them.
	Manual []string
}

// PublishRelay makes the custom URLs SlipStream added to server equal
// want, in two writes around one PUT, so a crash at any point converges on
// the next run. Theirs are the URLs Plex lists that SlipStream didn't add:
//
//	Write 1: ours := ours ∪ (want − theirs)       claimed before the PUT
//	PUT:     customConnections := theirs ∪ want
//	Write 2: ours := want − theirs; also(tx)
//
// A URL Plex lists before SlipStream claims it is never recorded, so it is
// never removed. While Plex's write isn't measured it sends no PUT and
// returns the wanted URLs Plex doesn't list as Manual.
func (m *MediaServers) PublishRelay(ctx context.Context, server link.ServerID, want []string,
	also func(ctx context.Context, tx *storage.Tx[storage.Library]) error,
) (Published, error) {
	row, ours, err := m.relayURLs(ctx, server)
	if err != nil {
		return Published{}, err
	}
	h := m.cfg.Link(row.ReachingNodeID)
	resp, err := h.Exposed(ctx, &msv1.ExposedRequest{ServerId: row.ID.Bytes(), SettingsVersion: row.SettingsVersion})
	if err != nil {
		return Published{}, err
	}
	exposed, err := mediaserverlink.ExposedOf(resp)
	if err != nil {
		return Published{}, err
	}
	listed := exposed.Custom
	theirs := without(listed, ours)
	claim := without(want, theirs)
	err = m.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		for _, u := range without(claim, ours) {
			if err := q.ClaimRelayURL(ctx, db.ClaimRelayURLParams{ServerID: server, Url: u, At: storage.Now()}); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return Published{}, err
	}
	out := Published{Wrote: prefsWriteMeasured()}
	if !out.Wrote {
		out.Manual = without(want, listed)
	} else if custom := append(slices.Clone(theirs), claim...); !sameSet(custom, listed) {
		ref := link.ServerRef{ID: row.ID, Kind: row.Kind, Identity: row.Identity, SettingsVersion: row.SettingsVersion}
		if err := mediaserverlink.RemoteSetCustom(ctx, h, ref, custom); err != nil {
			return Published{}, err
		}
	}
	err = m.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		q := db.New(tx)
		for _, u := range without(ours, claim) {
			if err := q.ForgetRelayURL(ctx, db.ForgetRelayURLParams{ServerID: server, Url: u}); err != nil {
				return err
			}
		}
		return also(ctx, tx)
	})
	if err != nil {
		return Published{}, err
	}
	return out, nil
}

// relayURLs is server's row and the URLs SlipStream added to it.
func (m *MediaServers) relayURLs(ctx context.Context, server link.ServerID) (row db.MediaserversServer, ours []string, err error) {
	err = m.cfg.Library.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
		q := db.New(r)
		if row, err = q.GetServer(ctx, server); err != nil {
			return err
		}
		ours, err = q.ListRelayURLs(ctx, server)
		return err
	})
	if errors.Is(err, storage.ErrNoRows) {
		return row, nil, ErrNotFound
	}
	return row, ours, err
}

// without is the URLs of from not in drop, in from's order.
func without(from, drop []string) []string {
	var out []string
	for _, u := range from {
		if !slices.Contains(drop, u) {
			out = append(out, u)
		}
	}
	return out
}

func sameSet(a, b []string) bool { return len(without(a, b)) == 0 && len(without(b, a)) == 0 }
