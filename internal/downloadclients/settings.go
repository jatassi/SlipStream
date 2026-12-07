package downloadclients

import (
	"context"
	"errors"
	"time"

	"github.com/jatassi/slipstream/internal/downloadclients/internal/db"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
)

// libtorrent keeps a rate limit in an int.
const maxRate = 2000 * 1024 * 1024

var (
	DownloadLimit   = setting.Rate{Key: "downloading.downloadLimit", Label: "Download limit", Max: maxRate, Zero: "No limit"}
	UploadLimit     = setting.Rate{Key: "downloading.uploadLimit", Label: "Upload limit", Max: maxRate, Zero: "No limit"}
	ActiveDownloads = setting.Count{Key: "downloading.activeDownloads", Label: "Downloads at once", Default: 3, Min: 0, Max: 1000, Unit: setting.Noun{One: "download", Many: "downloads"}, Zero: "No limit"}
	ActiveChecks    = setting.Count{Key: "downloading.activeChecks", Label: "File checks at once", Default: 1, Min: 1, Max: 50, Unit: setting.Noun{One: "check", Many: "checks"}}
	Connections     = setting.Count{Key: "downloading.connections", Label: "Peer connections", Default: 8000, Min: 50, Max: 65535, Unit: setting.Noun{One: "connection", Many: "connections"}}
	UTP             = setting.Switch{Key: "downloading.utp", Label: "uTP, incoming and outgoing", Default: true}
	DHT             = setting.Switch{Key: "downloading.dht", Label: "DHT for public torrents", Default: true}
	StalledAfter    = setting.Duration{Key: "downloading.stalledAfter", Label: "Stalled after", Default: 10 * time.Minute, Min: time.Minute, Max: 24 * time.Hour, Step: time.Minute}
	FaultStall      = setting.Duration{Key: "downloading.faultStall", Label: "A download with no data at all fails after", Default: 12 * time.Hour, Min: time.Hour, Max: 30 * 24 * time.Hour, Step: time.Hour}
	UnregisteredGap = setting.Duration{Key: "downloading.unregisteredGap", Label: "Tracker reports unregistered twice, this far apart", Default: 30 * time.Minute, Min: time.Minute, Max: 7 * 24 * time.Hour, Step: time.Minute}
	MetadataWait    = setting.Duration{Key: "downloading.metadataWait", Label: "A magnet link with no metadata fails after", Default: 30 * time.Minute, Min: time.Minute, Max: 7 * 24 * time.Hour, Step: time.Minute}
	ClientErrorFail = setting.Duration{Key: "downloading.clientErrorFail", Label: "Grabs fail after a client error of", Default: time.Hour, Min: 5 * time.Minute, Max: 7 * 24 * time.Hour, Step: time.Minute}
	CheckEvery      = setting.Duration{Key: "downloadClients.checkEvery", Label: "Check every", Default: 10 * time.Second, Min: 2 * time.Second, Max: time.Hour, Step: time.Second}
	ImportDelay     = setting.Duration{Key: "downloadClients.importDelay", Label: "Import delay", Default: 0, Min: 0, Max: 24 * time.Hour, Step: time.Minute}
)

// NodeSettings is one Node's client settings with every default applied.
type NodeSettings struct {
	// DownloadLimit and UploadLimit are bytes a second, 0 for none.
	DownloadLimit, UploadLimit int64
	// ActiveDownloads is 0 for none.
	ActiveDownloads           int64
	ActiveChecks, Connections int64
	UTP, DHT                  bool
	StalledAfter              time.Duration
}

// NodeOverrides is one Node's stored overrides, each nil at its default.
type NodeOverrides struct {
	DownloadLimit, UploadLimit, ActiveDownloads, ActiveChecks, Connections, StalledAfter *int64
	UTP, DHT                                                                             *bool
	// GrabsTo is the external client the Node's New Grabs go to, nil for
	// its built-in client.
	GrabsTo *ClientID
}

// NodeChange is the per-Node settings to store, each nil to leave.
type NodeChange struct {
	DownloadLimit, UploadLimit, ActiveDownloads, ActiveChecks, Connections, StalledAfter *setting.Stored[int64]
	UTP, DHT                                                                             *setting.Stored[bool]
	// GrabsTo is where the Node's new Grabs go: one of its on external
	// clients, or its built-in client for a nil *ClientID.
	GrabsTo **ClientID
}

// GrabsToError refuses New Grabs go to for client Name: it is off, or on
// another Node.
type GrabsToError struct {
	Name string
	Off  bool
}

func (e *GrabsToError) Error() string {
	if e.Off {
		return e.Name + " is off"
	}
	return e.Name + " is on another Node"
}

func (o NodeOverrides) Settings() NodeSettings {
	return NodeSettings{
		DownloadLimit:   DownloadLimit.Value(o.DownloadLimit),
		UploadLimit:     UploadLimit.Value(o.UploadLimit),
		ActiveDownloads: ActiveDownloads.Value(o.ActiveDownloads),
		ActiveChecks:    ActiveChecks.Value(o.ActiveChecks),
		Connections:     Connections.Value(o.Connections),
		UTP:             UTP.Value(o.UTP),
		DHT:             DHT.Value(o.DHT),
		StalledAfter:    StalledAfter.Value(o.StalledAfter),
	}
}

// nodeOverridesOf reads node's overrides. A Node with no row has none.
func nodeOverridesOf(ctx context.Context, r storage.Reader[file], node role.NodeID) (NodeOverrides, error) {
	row, err := db.New(r).GetNodeSettings(ctx, node)
	if errors.Is(err, storage.ErrNoRows) {
		return NodeOverrides{}, nil
	}
	if err != nil {
		return NodeOverrides{}, err
	}
	return NodeOverrides{
		DownloadLimit: row.DownloadLimit, UploadLimit: row.UploadLimit, ActiveDownloads: row.ActiveDownloads,
		ActiveChecks: row.ActiveChecks, Connections: row.Connections, StalledAfter: row.StalledAfterSeconds, UTP: row.Utp, DHT: row.Dht,
		GrabsTo: row.GrabsTo,
	}, nil
}

// NodeSettings is node's stored overrides.
func (c *Clients) NodeSettings(ctx context.Context, node role.NodeID) (NodeOverrides, error) {
	return nodeOverridesOf(ctx, c.cfg.Library, node)
}

// SetNodeSettings stores ch as node's settings, which node applies from
// its next intent. A GrabsTo naming no client is ErrNoClient, and one
// naming an off client or another Node's is *GrabsToError.
func (c *Clients) SetNodeSettings(ctx context.Context, node role.NodeID, ch NodeChange) (NodeOverrides, error) {
	var o NodeOverrides
	err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		o, err = setNodeSettings(ctx, tx, node, ch)
		return err
	})
	if err != nil {
		return NodeOverrides{}, err
	}
	c.cfg.Touch(node)
	c.cardsChanged(node)
	return o, nil
}

// SetGrabsToIn makes client id where node's New Grabs go, inside the
// caller's Write, while none is set, and says whether it did. A client off
// or on another Node is *GrabsToError. Its caller calls Saved once tx
// commits.
func SetGrabsToIn(ctx context.Context, tx *storage.Tx[file], node role.NodeID, id ClientID) (bool, error) {
	o, err := nodeOverridesOf(ctx, tx, node)
	if err != nil || o.GrabsTo != nil {
		return false, err
	}
	_, err = setNodeSettings(ctx, tx, node, NodeChange{GrabsTo: new(&id)})
	return err == nil, err
}

func setNodeSettings(ctx context.Context, tx *storage.Tx[file], node role.NodeID, c NodeChange) (NodeOverrides, error) {
	o, err := nodeOverridesOf(ctx, tx, node)
	if err != nil {
		return NodeOverrides{}, err
	}
	for _, f := range []struct {
		change *setting.Stored[int64]
		column **int64
	}{
		{c.DownloadLimit, &o.DownloadLimit},
		{c.UploadLimit, &o.UploadLimit},
		{c.ActiveDownloads, &o.ActiveDownloads},
		{c.ActiveChecks, &o.ActiveChecks},
		{c.Connections, &o.Connections},
		{c.StalledAfter, &o.StalledAfter},
	} {
		if f.change != nil {
			*f.column = f.change.Override()
		}
	}
	if c.UTP != nil {
		o.UTP = c.UTP.Override()
	}
	if c.DHT != nil {
		o.DHT = c.DHT.Override()
	}
	if c.GrabsTo != nil {
		if id := *c.GrabsTo; id != nil {
			e, err := ExternalOf(ctx, tx, *id)
			switch {
			case err != nil:
				return NodeOverrides{}, err
			case e.Node != node:
				return NodeOverrides{}, &GrabsToError{Name: e.Name}
			case !e.On:
				return NodeOverrides{}, &GrabsToError{Name: e.Name, Off: true}
			}
		}
		o.GrabsTo = *c.GrabsTo
	}
	return o, db.New(tx).SetNodeSettings(ctx, db.SetNodeSettingsParams{
		NodeID: node, DownloadLimit: o.DownloadLimit, UploadLimit: o.UploadLimit, ActiveDownloads: o.ActiveDownloads,
		ActiveChecks: o.ActiveChecks, Connections: o.Connections, Utp: o.UTP, StalledAfterSeconds: o.StalledAfter, Dht: o.DHT,
		GrabsTo: o.GrabsTo,
	})
}

// Thresholds decide when a release counts as bad: FaultStall and
// UnregisteredGap on every Node, MetadataWait on the Controller, which
// fails a magnet link's Grab once its metadata search ran this long. And
// ClientErrorFail, which fails a downloading Grab once its external client
// reported an error on its Torrent this long.
type Thresholds struct{ FaultStall, UnregisteredGap, MetadataWait, ClientErrorFail time.Duration }

// ThresholdOverrides is the stored thresholds, each nil at its default.
type ThresholdOverrides struct{ FaultStall, UnregisteredGap, MetadataWait, ClientErrorFail *int64 }

// ThresholdChange is the thresholds to store, each nil to leave.
type ThresholdChange struct {
	FaultStall, UnregisteredGap, MetadataWait, ClientErrorFail *setting.Stored[int64]
}

func (o ThresholdOverrides) Thresholds() Thresholds {
	return Thresholds{
		FaultStall: FaultStall.Value(o.FaultStall), UnregisteredGap: UnregisteredGap.Value(o.UnregisteredGap),
		MetadataWait: MetadataWait.Value(o.MetadataWait), ClientErrorFail: ClientErrorFail.Value(o.ClientErrorFail),
	}
}

func thresholdOverridesOf(ctx context.Context, r storage.Reader[file]) (ThresholdOverrides, error) {
	row, err := db.New(r).GetThresholds(ctx)
	return ThresholdOverrides{
		FaultStall: row.FaultStallSeconds, UnregisteredGap: row.UnregisteredGapSeconds, MetadataWait: row.MetadataWaitSeconds,
		ClientErrorFail: row.ClientErrorFailSeconds,
	}, err
}

// ThresholdsIn is the thresholds with every default applied, read in r.
func ThresholdsIn(ctx context.Context, r storage.Reader[file]) (Thresholds, error) {
	o, err := thresholdOverridesOf(ctx, r)
	return o.Thresholds(), err
}

// Thresholds is the stored thresholds.
func (c *Clients) Thresholds(ctx context.Context) (ThresholdOverrides, error) {
	return thresholdOverridesOf(ctx, c.cfg.Library)
}

// SetThresholds stores ch, which every downloading Node applies from its
// next intent, and wakes what reads the Torrents' outcomes, as a changed
// ClientErrorFail may fail a Grab.
func (c *Clients) SetThresholds(ctx context.Context, ch ThresholdChange) (ThresholdOverrides, error) {
	var o ThresholdOverrides
	err := c.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		var err error
		o, err = setThresholds(ctx, tx, ch)
		return err
	})
	if err != nil {
		return ThresholdOverrides{}, err
	}
	downloaders := c.cfg.Roster.Serving(role.Downloading)
	c.cfg.Touch(downloaders...)
	c.cardsChanged(downloaders...)
	c.wake()
	return o, nil
}

func setThresholds(ctx context.Context, tx *storage.Tx[file], c ThresholdChange) (ThresholdOverrides, error) {
	o, err := thresholdOverridesOf(ctx, tx)
	if err != nil {
		return ThresholdOverrides{}, err
	}
	if c.FaultStall != nil {
		o.FaultStall = c.FaultStall.Override()
	}
	if c.UnregisteredGap != nil {
		o.UnregisteredGap = c.UnregisteredGap.Override()
	}
	if c.MetadataWait != nil {
		o.MetadataWait = c.MetadataWait.Override()
	}
	if c.ClientErrorFail != nil {
		o.ClientErrorFail = c.ClientErrorFail.Override()
	}
	return o, db.New(tx).SetThresholds(ctx, db.SetThresholdsParams{
		FaultStallSeconds: o.FaultStall, UnregisteredGapSeconds: o.UnregisteredGap, MetadataWaitSeconds: o.MetadataWait,
		ClientErrorFailSeconds: o.ClientErrorFail,
	})
}
