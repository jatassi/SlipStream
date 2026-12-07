package node

import (
	"context"
	"errors"
	"maps"
	"net"
	"net/http"
	"net/netip"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/jatassi/slipstream/internal/backups"
	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/calendar"
	"github.com/jatassi/slipstream/internal/calls"
	"github.com/jatassi/slipstream/internal/certificates"
	"github.com/jatassi/slipstream/internal/contenttype"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/converting"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/downloading"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/firstrun"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/health"
	"github.com/jatassi/slipstream/internal/history"
	"github.com/jatassi/slipstream/internal/history/entry"
	"github.com/jatassi/slipstream/internal/home"
	"github.com/jatassi/slipstream/internal/housekeeping"
	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/indexers"
	"github.com/jatassi/slipstream/internal/intake"
	"github.com/jatassi/slipstream/internal/intake/engine"
	"github.com/jatassi/slipstream/internal/jobs"
	"github.com/jatassi/slipstream/internal/library"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/live"
	"github.com/jatassi/slipstream/internal/mail"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/mediaserverlink"
	mslink "github.com/jatassi/slipstream/internal/mediaserverlink/link"
	"github.com/jatassi/slipstream/internal/mediaservers"
	"github.com/jatassi/slipstream/internal/metadata"
	"github.com/jatassi/slipstream/internal/metadata/artwork"
	"github.com/jatassi/slipstream/internal/moves"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/netfacts"
	"github.com/jatassi/slipstream/internal/netmodel"
	"github.com/jatassi/slipstream/internal/nodes"
	"github.com/jatassi/slipstream/internal/nodesystem"
	"github.com/jatassi/slipstream/internal/notifications"
	notificationproviders "github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/notifying"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1/convertingv1connect"
	dlv1 "github.com/jatassi/slipstream/internal/pb/slipstream/downloading/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/downloading/v1/downloadingv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/housekeeping/v1/housekeepingv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1/intakev1connect"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/media/v1/mediav1connect"
	msv1 "github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1/mediaserverv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/metadata/v1/metadatav1connect"
	netv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/network/v1/networkv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/notify/v1/notifyv1connect"
	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/search/v1/searchv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1/storagev1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/subtitles/v1/subtitlesv1connect"
	"github.com/jatassi/slipstream/internal/pb/slipstream/system/v1/systemv1connect"
	tv1 "github.com/jatassi/slipstream/internal/pb/slipstream/transfer/v1"
	"github.com/jatassi/slipstream/internal/ports/port"
	"github.com/jatassi/slipstream/internal/providers/gestdown"
	"github.com/jatassi/slipstream/internal/providers/omdb"
	"github.com/jatassi/slipstream/internal/providers/plextv"
	"github.com/jatassi/slipstream/internal/providers/subdl"
	"github.com/jatassi/slipstream/internal/providers/subsource"
	"github.com/jatassi/slipstream/internal/providers/tmdb"
	"github.com/jatassi/slipstream/internal/providers/tvdb"
	"github.com/jatassi/slipstream/internal/reachability"
	"github.com/jatassi/slipstream/internal/reachability/judge"
	"github.com/jatassi/slipstream/internal/reconciling"
	"github.com/jatassi/slipstream/internal/relaying"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/requests"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/scanning"
	"github.com/jatassi/slipstream/internal/searches"
	"github.com/jatassi/slipstream/internal/searching"
	"github.com/jatassi/slipstream/internal/serving"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/subtitling"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/tasks"
	"github.com/jatassi/slipstream/internal/trackers"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/transfers/source"
	"github.com/jatassi/slipstream/internal/trash"
	"github.com/jatassi/slipstream/internal/updates"
	"github.com/jatassi/slipstream/internal/works"
	"golang.org/x/sync/errgroup"
	"google.golang.org/protobuf/types/known/emptypb"
)

// peers is how the link treats a peer under the Node's claim: whom it
// admits, how it answers a Pair, and what it does with a peer's word that
// a restore or a Controller change replaced its Controller.
type peers interface {
	link.Trust
	Pair(ctx context.Context, peer link.Key, req *linkv1.PairRequest) (*linkv1.PairResponse, error)
	Told(from link.Key, s link.Superseded)
	Redirected(from link.Key, r link.Redirect)
}

// controlPeers is a Controller's peers. A Controller follows no notice.
type controlPeers struct{ *nodes.Service }

func (controlPeers) Redirected(link.Key, link.Redirect) {}

// half is the claimed part of a running Node. Each Node starts at most one,
// from Unclaimed or at start, and never restarts it in process.
type half struct {
	backups *backups.Backups
	// self is the Node's id in its Controller's library.
	self     role.NodeID
	peers    peers
	dispatch *rpc.Dispatch
	holding  *role.Holding
	// systems reaches every Node's system, on a Controller.
	systems  *nodesystem.Nodes
	nodes    *nodes.Service
	controls *role.Controls
	cluster  *rpc.Cluster
	works    *works.Works
	metadata *metadata.Metadata
	indexers *indexers.Indexers
	trackers *trackers.Trackers
	targets  *targets.Targets
	roots    *roots.Roots
	files    *files.Files
	naming   *naming.Naming
	// trash is what came from TRaSH Guides, on a Controller.
	trash   *trash.Trash
	library *library.Library
	imports *imports.Imports
	grabs   *grabs.Grabs
	clients *downloadclients.Clients
	// reconciling is Reconciling after a restore, on a Controller.
	reconciling *reconciling.Service
	// mediaServers is the Media Servers' operations, on a Controller.
	mediaServers mediaservers.Service

	// mediaServersHealth is the Media Servers' Health category, on a
	// Controller.
	mediaServersHealth health.Source

	// reachability is Remote access, on a Controller.
	reachability *reachability.Reachability
	// certs is the certificate the relayed UI and portal serve, on a
	// Controller.
	certs *certificates.Certificates
	// relays is the Relaying Control, on a Controller.
	relays *relaying.Control

	// notifications is the Admin's notification connections and the bell,
	// on a Controller.
	notifications *notifications.Service

	// calendar reads release dates in a span of days, on a Controller.
	calendar *calendar.Calendar

	// home reads Home and keeps its setting, on a Controller.
	home *home.Service

	// history lists what happened to the library, on a Controller.
	history *history.Service

	// subtitles is the library's wanted subtitles, on a Controller.
	subtitles *subtitles.Subtitles

	tasks    *tasks.Scheduler
	health   *health.Health
	firstRun *firstrun.FirstRun
	intake   *engine.Intake
	// transfers judges every Transfer, on a Controller, and copier sends
	// and receives this Node's, on every Node.
	transfers *transfers.Transfers
	copier    *transfers.Node
	// moves drives every Move, on a Controller.
	moves *moves.Moves
	// conversions queues, places and lands every Conversion, on a
	// Controller.
	conversions *conversions.Conversions
	// requests takes what Members ask for, on a Controller.
	requests *requests.Requests
	// updates installs new versions and rolls back, on a Controller.
	updates *updates.Updates
	// follower converges this Node on the Controller's version, on a
	// Worker.
	follower *updates.Follower
	// scratch is each Converting Node's scratch volume, on a Controller.
	scratch func(node role.NodeID) *cv1.Volume
	// serving proxies to the Controller while a Worker holds Serving.
	serving *serving.Worker
	// handover is S50 (Handover) on this half.
	handover *handover.Service
}

// startController starts the Controller half: the control half, its own
// holder half in process, and call dispatch over the roster.
func (n *Node) startController(ctx context.Context) error {
	lib, err := n.openLibrary(ctx)
	if err != nil {
		return err
	}
	client := n.httpClient(n.env.Net.DialContext)
	holder := n.openHolder(client)
	opened := n.openLibraries()
	var (
		downloads      *role.Control[*dlv1.Intent, *dlv1.Facts, *dlv1.Report]
		transferring   *role.Control[*tv1.Intent, *tv1.Facts, *tv1.Result]
		linked         *role.Control[*msv1.Intent, *msv1.Facts, *msv1.Report]
		side           *nodes.Service
		cluster        *rpc.Cluster
		homes          *roots.Roots
		seeding        *trackers.Trackers
		mover          *moves.Moves
		pipeline       *grabs.Grabs
		scheduler      *tasks.Scheduler
		meta           *metadata.Metadata
		found          *imports.Imports
		shelf          *files.Files
		searchQueue    = &searches.Late{}
		kept           *backups.Backups
		goals          *targets.Targets
		converts       *conversions.Conversions
		built          atomic.Pointer[conversions.Conversions]
		conversionRuns *role.Control[*cv1.Intent, *cv1.Facts, *cv1.Result]
		certs          *certificates.Certificates
	)
	changing := controlHandover{owed: newOwedLists()}
	scratchOf := func(node role.NodeID) *cv1.Volume {
		f, _ := conversionRuns.Facts(node)
		return conversions.ScratchOf(f)
	}
	var keeping entry.Recorder
	keeper := reconciling.New(reconciling.Config{
		Library: lib.db,
		Self:    func() role.NodeID { return side.Self() },
		History: &keeping,
		Touch:   func(ids ...role.NodeID) { downloads.Touch(ids...) },
		Metainfo: func(ctx context.Context, node role.NodeID, hash bencode.InfoHash, client *downloadclients.ClientID) ([]byte, error) {
			return metainfoOn(ctx, cluster, node, hash, client)
		},
		Page: n.cfg.Timings.Downloading.HoldingsPage,
		Max:  n.cfg.Timings.Downloading.HoldingsMax,
		Rehome: func(ctx context.Context, by identity.Admin, id roots.ID, h roots.Rehome) (roots.View, error) {
			return homes.Rehome(ctx, by, id, h)
		},
		Scan:  func(ctx context.Context, ids []roots.ID) error { return found.ScanRoots(ctx, ids) },
		Ready: func(ctx context.Context) ([]roots.Root, error) { return homes.Ready(ctx) },
		Hub:   n.hub,
		Ending: func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			return pipeline.DecideFetching(ctx, tx)
		},
		Ended: func(ctx context.Context) {
			pipeline.Reconciled(ctx)
			found.Touch()
			shelf.Poke()
			scheduler.Reconciled()
		},
		RootWords: func(ctx context.Context, r storage.Reader[storage.Library]) (map[roots.ID]string, error) {
			return homes.WordsIn(ctx, r)
		},
		Roster: openedRoster{&side},
		Look: func(ctx context.Context, node role.NodeID, folder string, files []downloadclients.LookFile) ([]bool, error) {
			return lookOn(ctx, cluster, node, folder, files)
		},
		Forgot:  func() { pipeline.Rerouted() },
		Changed: reconciling.ChangedEvent.Bind(n.hub),
		Log:     n.rootLog.With("subsystem", "reconciling"),
	})
	var tree *works.Works
	clients := downloadclients.New(downloadclients.Config{
		Library:      lib.db,
		Touch:        func(nodes ...role.NodeID) { downloads.Touch(nodes...) },
		Changed:      downloadclients.ChangedEvent.Bind(n.hub),
		CardsChanged: downloadclients.ClientsChangedEvent.Bind(n.hub),
		Volumes:      roots.VolumesChangedEvent.Bind(n.hub),
		Rerouted:     func() { pipeline.Rerouted() },
		Facts:        func(id role.NodeID) (*dlv1.Facts, bool) { return downloads.Facts(id) },
		Remote: func(id role.NodeID) downloadingv1connect.DownloadingServiceHandler {
			return downloadingv1connect.DownloadingService.On(cluster, id)
		},
		Sealer:    lib.sealer,
		Roster:    openedRoster{&side},
		Uses:      imports.Uses{TorrentUses: grabs.TorrentUses{}},
		Blocklist: grabs.BlocklistOn{Reconciling: reconciling.Blocked, Changes: grabs.BlocklistChangedEvent.Bind(n.hub)},
		Seeding:   lateSeeder{&seeding},
		Moving:    lateMoves{&mover},
		Types:     lateTypes{&tree},
		Live: downloadclients.LiveConfig{
			Watched: func() []role.NodeID { return side.Who(role.Downloading).InStep() },
			Event:   downloadclients.LiveEvent.Bind(n.hub),
			Sample:  n.cfg.Timings.Downloading.LiveSample,
		},
		Hub:          n.hub,
		Keeps:        keeper,
		HoldingsPage: n.cfg.Timings.Downloading.HoldingsPage,
		HoldingsMax:  n.cfg.Timings.Downloading.HoldingsMax,
		Log:          n.rootLog.With("subsystem", "downloadclients"),
	})
	seeding = trackers.New(trackers.Config{
		Library:         lib.db,
		Clients:         clients,
		Grabs:           grabs.TrackerFacts{},
		Roster:          openedRoster{&side},
		Routing:         trackers.Routing{Roster: openedRoster{&side}},
		Rerouted:        func() { pipeline.Rerouted() },
		Soon:            func() { scheduler.Soon(trackers.TaskID) },
		Reconciling:     reconciling.Blocked,
		Changed:         trackers.SeedingChangedEvent.Bind(n.hub),
		TrackersChanged: indexers.TrackersEvent.Bind(n.hub),
		Moving:          lateMoves{&mover},
	})
	downloads = downloading.Def.Serve(downloadclients.Derive{Keeps: keeper, HoldingsPage: n.cfg.Timings.Downloading.HoldingsPage}.Intent, clients.Apply)
	stored := storing.Def.Serve(roots.StorageIntent(files.RootContents{}), roots.ApplyStorage)
	copies := transfers.New(transfers.ControllerConfig{
		Library: lib.db,
		Touch:   func(nodes ...role.NodeID) { transferring.Touch(nodes...) },
		Facts:   func(id role.NodeID) (*tv1.Facts, bool) { return transferring.Facts(id) },
		Board:   func() transfers.Board { return transfers.BoardOf(side.Board()) },
		Destinations: func(ctx context.Context, r storage.Reader[storage.Library], ids []roots.ID) (map[roots.ID]roots.Destination, error) {
			return roots.DestinationsIn(ctx, r, ids, stored, side)
		},
		RootsMoved:   func() <-chan struct{} { return homes.Watch() },
		Readiness:    transferReadiness(clients),
		Moved:        clients.Moved,
		LowWait:      backups.CopyWaitLimitIn,
		Gate:         n.narrow(),
		Folders:      func(id role.NodeID) []transfers.BackupFolder { return kept.Folders(id) },
		FoldersNoted: func(id role.NodeID) { kept.FoldersNoted(id) },
		Sample:       func(ctx context.Context, id role.NodeID) error { return homes.Sample(ctx, id) },
		ScratchVolume: func(node role.NodeID) (string, bool) {
			v := scratchOf(node)
			return v.GetId(), v != nil
		},
		Hub:     n.hub,
		Changed: transfers.ChangedEvent.Bind(n.hub),
		Timings: n.cfg.Timings.Transfers,
		Log:     n.rootLog.With("subsystem", "transfers"),
	})
	transferring = transfers.Def.Serve(copies.Derive, copies.Apply)
	servers := mediaservers.New(mediaservers.Config{
		Library: lib.db,
		Touched: func() { converts.TouchHolders() },
		Sealer:  lib.sealer,
		Roster:  openedRoster{&side},
		Kinds:   mediaserverlink.Kinds,
		HTTP:    client,
		Timings: n.cfg.Timings.MediaServers,
		PlexTV:  n.cfg.Endpoints.PlexTV,
		Link: func(node role.NodeID) mediaserverv1connect.MediaServerLinkServiceHandler {
			return mediaserverv1connect.MediaServerLinkService.On(cluster, node)
		},
		FileIDs:    files.IDsAt,
		FilePlaces: files.PlacesOf,
		Played:     playbackReads{&goals}.played,
		Siblings:   playbackReads{&goals}.siblings,
		Targets:    targets.All,
		Batch:      n.cfg.Timings.Housekeeping.PruneBatch,
		WorkFiles: func(ctx context.Context, r storage.Reader[storage.Library], work works.WorkID) ([]files.File, error) {
			return files.LeftIn(ctx, r, []works.WorkID{work})
		},
		RootWords: func(ctx context.Context, r storage.Reader[storage.Library]) (map[roots.ID]string, error) {
			return homes.WordsIn(ctx, r)
		},
		RootsChanged: func(ctx context.Context) <-chan struct{} { return n.hub.Watch(ctx, roots.ChangedEvent) },
		Tasks:        lateTasks{&scheduler},
		Events: mediaservers.Events{
			Changed:         mediaservers.ChangedEvent.Bind(n.hub),
			SessionsChanged: mediaservers.SessionsChangedEvent.Bind(n.hub),
			PlaysChanged:    mediaservers.PlaysChangedEvent.Bind(n.hub),
			Unhealthy:       mediaservers.UnhealthyEvent.Bind(n.hub),
			Recovered:       mediaservers.RecoveredEvent.Bind(n.hub),
			ItemsFound:      mediaservers.ItemsFoundEvent.Bind(n.hub),
			AccessChanged:   mediaservers.AccessChangedEvent.Bind(n.hub),
			MyAccessChanged: mediaservers.MyAccessChangedEvent.Bind(n.hub),
		},
		Touch: func(nodes ...role.NodeID) { linked.Touch(nodes...) },
		Facts: func(node role.NodeID) (*msv1.Facts, bool) { return linked.Facts(node) },
		Zone:  n.zone,
		Log:   n.rootLog.With("subsystem", "mediaservers"),
		Admins: func(ctx context.Context) ([]mail.Address, error) {
			return identity.EnabledAdminAddresses(ctx, lib.db)
		},
		Mail:      lib.mail,
		Outbox:    lib.outbox,
		PlexFacts: plextv.Recorded,
	})
	linked = mediaserverlink.Def.Serve(servers.Intent, servers.Apply)
	var relays *relaying.Control
	var network *role.Control[*netv1.Intent, *netv1.Facts, *emptypb.Empty]
	reach := reachability.New(reachability.Config{
		Library: lib.db,
		Hub:     n.hub,
		Log:     n.rootLog.With("subsystem", "reachability"),
		Roster:  reachRoster{openedRoster{&side}},
		Tasks:   lateTasks{&scheduler},
		Network: func(id role.NodeID) networkv1connect.NodeNetworkServiceHandler {
			return networkv1connect.NodeNetworkService.On(cluster, id)
		},
		Facts:        func(id role.NodeID) (*netv1.Facts, bool) { return network.Facts(id) },
		MediaServers: servers,
		Rules:        netmodel.RulesOf(n.cfg.Network),
		LinkSource:   n.linkSource(),
		WebPort:      n.webPort,
		Timings:      n.cfg.Timings.Reachability,
		Zone:         n.zone,
		Changed:      reachability.ChangedEvent.Bind(n.hub),
		Now:          time.Now,
		Relay:        lateRelays{&relays},
		Certs:        certSource{&certs, n.hub},
		PlexURLs:     publishRelay(servers),
		DNSRecheck:   n.cfg.Timings.Relaying.DNSRecheck,
	})
	network = netmodel.Def.Serve(reach.Intent, reach.Apply)
	var relayed *role.Control[*relayingv1.Intent, *relayingv1.Facts, *relayingv1.Result]
	relays = relaying.NewControl(relaying.ControlConfig{
		Library: lib.db,
		Roster:  openedRoster{&side},
		Reach:   reach,
		Touch:   func(nodes ...role.NodeID) { relayed.Touch(nodes...) },
		Facts:   func(node role.NodeID) (*relayingv1.Facts, bool) { return relayed.Facts(node) },
		Changed: func(ctx context.Context) <-chan struct{} {
			return n.hub.Watch(ctx, nodes.ChangedEvent, reachability.ChangedEvent, certificates.ChangedEvent)
		},
		Timings: n.cfg.Timings.Relaying,
		Now:     time.Now,
		Log:     n.rootLog.With("subsystem", "relaying"),
	})
	relayed = relaying.Def.Serve(relays.Derive, relays.Apply)
	reach.Serve(network)
	openIn := n.openIn(servers)
	cat := entry.NewCatalog()
	n.notifications = notifications.New(notifications.Config{
		Library:   lib.db,
		Catalog:   cat,
		Sealer:    lib.sealer,
		Providers: notificationproviders.Table,
		Courier:   lateCourier{&cluster},
		Roster:    openedRoster{&side},
		Mail:      lib.mail,
		Artwork:   lateArtwork{&meta},
		Endpoints: n.cfg.Endpoints.Notify,
		Changed:   notifications.ChangedEvent.Bind(n.hub),
		Seen:      notifications.SeenEvent.Bind(n.hub),
		Mine:      notifications.MyChangedEvent.Bind(n.hub),
		Timings:   n.cfg.Timings.Notifications,
		Rand:      n.notificationsRand,
		Zone:      n.zone,
		Log:       n.rootLog.With("subsystem", "notifications"),
		OpenIn:    noticeOpenIns(openIn),
		AccountsChanged: func(ctx context.Context) <-chan struct{} {
			return n.hub.Watch(ctx, identity.AccountsChangedEvent)
		},
	})
	n.history = history.New(history.Config{
		Library: lib.db, Catalog: cat, Outbox: n.notifications, Changed: history.ChangedEvent.Bind(n.hub), Cleared: history.ClearedEvent.Bind(n.hub),
		Batch: n.cfg.Timings.Housekeeping.PruneBatch, Log: n.rootLog.With("subsystem", "history"),
	})
	keeping = n.history.Recorder("reconciling", reconciling.Entries())
	kept, err = backups.Open(ctx, backups.Config{
		Library: lib.db,
		Keys:    lib.keys,
		Engine:  n.backups,
		Start: func(ctx context.Context, st tasks.Start) (tasks.Started, error) {
			return scheduler.Start(ctx, st)
		},
		Reconciling: whileReconciling,
		Updating:    n.updating,
		History:     n.history.Recorder("backups", backups.Entries()),
		Log:         n.rootLog.With("subsystem", "backups"),
		Transfers:   copies,
		Self:        func() role.NodeID { return side.Self() },
		Check: func(ctx context.Context, admin identity.Admin, node role.NodeID, folder string) (roots.Verdict, error) {
			return homes.Check(ctx, admin, node, folder, storing.PurposeBackups, nil)
		},
		Tasks: lateTasks{&scheduler},
		Roster: func(id role.NodeID) (string, bool) {
			v, _ := side.Board().Node(id)
			return v.Name, v.Standing == nodes.InStep
		},
		Changed: backups.ChangedEvent.Bind(n.hub),
		Zone:    n.zone,
	})
	if err != nil {
		return err
	}
	arrivals := roots.NewArrivals()
	fenced := nodes.FencedEvent.Bind(n.hub)
	var (
		systems  *nodesystem.Nodes
		upgrader *updates.Updates
	)
	conversionRuns = converting.Def.Serve(
		deriveConversions(&built),
		func(ctx context.Context, tx *storage.Tx[storage.Library], id role.NodeID, res *cv1.Result) error {
			return converts.Apply(ctx, tx, id, res)
		},
	)
	side, err = nodes.Open(ctx, nodes.Config{
		Library: lib.db,
		Key:     n.key.Public(),
		Name:    n.cfg.Name,
		Node:    n.info,
		Link:    n.link,
		Changed: nodes.ChangedEvent.Bind(n.hub),
		Traffic: nodes.TrafficEvent.Bind(n.hub),

		SettingsChanged: nodes.SettingsChangedEvent.Bind(n.hub),
		Served:          append([]role.Served{downloads, stored, transferring, linked, network, conversionRuns, relayed}, n.env.Test.Served...),
		Owners:          owners(clients, servers, n.notifications),
		Kept:            grabs.Kept,
		Torrents:        clients,
		Storage: func(ctx context.Context, r storage.Reader[storage.Library], id role.NodeID) (nodes.StorageFigures, error) {
			return homes.Figures(ctx, r, id)
		},
		Television: servers.Television,
		Facts: func(id role.NodeID, scope string) {
			arrivals.Note(id, scope)
			clients.Arrived(id, scope)
			copies.Noted(id, scope)
			servers.Noted(id, scope)
			reach.Noted(id, scope)
			notedConversions(&built, id, scope)
		},
		Applied: func(id role.NodeID, scope string) {
			clients.Applied(id, scope)
			keeper.Applied(id, scope)
			copies.Applied(id, scope)
			servers.Applied(id, scope)
		},
		Reach: func(ctx context.Context, id role.NodeID, t nodesystem.Target) (nodesystem.Reached, error) {
			return systems.Reach(ctx, id, t)
		},
		Probe:  func(ctx context.Context, id role.NodeID) ([]role.ProbeResult, error) { return systems.Probe(ctx, id) },
		Always: n.env.Test.Always,
		Fence:  kept,
		Fenced: func(ctx context.Context, superseded bool, ids []role.NodeID) {
			downloads.Touch(ids...)
			fenced.Publish(ctx, nodes.Fenced{Superseded: superseded})
		},
		Updating:    func(id nodes.ID) nodes.UpdateStanding { return upgrader.Updating(id) },
		RelayRoutes: func(id nodes.ID) int { return len(reach.RoutesThrough(id)) },
		AddressAt:   reach.AddressAt,
		Relaying:    func(id nodes.ID) (nodes.RelayFigures, bool) { return relayFigures(relayed.Facts(id)) },
		Paired:      reconciling.Paired,
		Pending:     reconciling.Pending,
		Following:   func(redirector nodes.ID, remaining []nodes.ID) { changing.pushFollowing(redirector, remaining) },
		Clock:       n.clock(),
		Timings:     n.cfg.Timings.Nodes,
		Stall:       n.cfg.Timings.Role.Stall,
		Log:         n.rootLog.With("subsystem", "nodes"),
	})
	if err != nil {
		return err
	}
	n.zoned.Store(side)
	controls := side.Controls()
	self := n.key.Public()
	var holding *role.Holding
	dispatch := rpc.NewDispatch(n.link, self, self, func(r role.Name) bool { return holding.Holds(r) })
	cluster = rpc.NewCluster(dispatch, side)
	n.mediaLink = n.newMediaLink()
	fromRelay := func(peer link.Key) (role.NodeID, bool) {
		id, ok := side.NodeOf(peer)
		return id, ok && side.Serves(role.Relaying, id)
	}
	holding, local, copier, err := n.startHolding(ctx, side.Self(), role.InProcess(controls), dispatch, nil, nil, fromRelay)
	if err != nil {
		return err
	}
	certs, err = certificates.Open(ctx, certificates.Config{
		Local:     local,
		Library:   lib.db,
		Sealer:    lib.sealer,
		HTTP:      client,
		Endpoints: n.cfg.Endpoints.Certificates,
		NameReady: func(ctx context.Context, name string) (certificates.NameCheck, error) {
			rc, err := reach.CertificateRoute(ctx, name, "")
			return nameCheckOf(rc, relayName(side), n.relayClient.Targets), err
		},
		Shown: func(ctx context.Context, rd storage.Reader[storage.Library]) (bool, error) {
			t, err := reach.Table(ctx, rd)
			return slices.ContainsFunc(t.Forwards, func(f judge.Forward) bool { return f.SNI != "" }), err
		},
		Tasks: lateTasks{&scheduler},
		Moved: func(ctx context.Context) <-chan struct{} {
			return n.hub.Watch(ctx, nodes.ChangedEvent, reachability.ChangedEvent)
		},
		Changed: certificates.ChangedEvent.Bind(n.hub),
		Log:     n.rootLog.With("subsystem", "certificates"),
		Now:     time.Now,
	})
	if err != nil {
		return err
	}
	searchv1connect.SearchingService.Mount(dispatch, n.searchingService())
	metadatav1connect.MetadataService.Mount(dispatch, metadata.NewHolder(holder))
	subtitlesv1connect.SubtitlesService.Mount(dispatch, n.subtitlesHolder(client))
	mediav1connect.MediaService.Mount(dispatch, media.NewService(n.env.Media, n.downloading, n.store.Holds, n.store.LibraryFile, n.cfg.Timings.Media))
	notifyv1connect.NotifyingService.Mount(dispatch, notifying.Serve(n.cfg.Timings.Mail, n.env.Net.DialContext, n.env.Scripts, notifying.Reach{Rules: netmodel.RulesOf(n.cfg.Network), Public: n.cfg.Endpoints.Notifying.Public}))
	if err := n.mountSidecars(ctx, dispatch, local); err != nil {
		return err
	}
	storagev1connect.StorageService.Mount(dispatch, n.store)
	storagev1connect.FolderService.Mount(dispatch, n.store)
	intakev1connect.IntakeService.Mount(dispatch, n.taking)
	downloadingv1connect.DownloadingService.Mount(dispatch, n.downloading)
	mediaserverv1connect.MediaServerLinkService.Mount(dispatch, n.mediaLink.Service())
	convertingv1connect.ConvertingService.Mount(dispatch, converting.Service(n.proofs))
	n.serveSystem(dispatch)
	networkv1connect.NodeNetworkService.Mount(dispatch, netfacts.NewService(n.network))
	providers := make([]calls.Provider, len(holder.Testers))
	for i, t := range holder.Testers {
		providers[i] = t.Provider()
	}
	typeChanged := works.TypeChangedEvent.Bind(n.hub)
	meta, err = metadata.Open(ctx, metadata.Config{
		Library: lib.db,
		Sealer:  lib.sealer,
		Roster:  side,
		Service: func(node role.NodeID) metadatav1connect.MetadataServiceHandler {
			return metadatav1connect.MetadataService.On(cluster, node)
		},
		Providers:   providers,
		Changed:     metadata.ChangedEvent.Bind(n.hub),
		Timings:     n.cfg.Timings.Metadata,
		Rand:        n.cacheRand,
		Types:       n.env.Types.IDs(),
		TypeChanged: typeChanged,
		Minter:      lib.minter,
		Local:       local,
		ArtworkDir:  n.env.DataDir.ArtworkDir(),
		Sources:     holder.Sources(),
	})
	if err != nil {
		return err
	}
	tree, err = works.Open(ctx, works.Config{
		Library:      lib.db,
		Catalogs:     contenttype.Project(opened, func(t contenttype.Library) works.Catalog { return t }),
		Source:       meta,
		Artwork:      meta,
		Timings:      n.cfg.Timings.Works,
		Changed:      works.ChangedEvent.Bind(n.hub),
		Removed:      works.RemovedEvent.Bind(n.hub),
		TypesChanged: works.ContentTypesChangedEvent.Bind(n.hub),
		TypeChanged:  typeChanged,
		Log:          n.rootLog.With("subsystem", "works"),
		ItemsAdded: func(ctx context.Context, tx *storage.Tx[storage.Library], work works.WorkID, items []works.ItemID) error {
			return searchQueue.Queue(ctx, tx, searches.Refresh, searches.Ask{Work: work, Items: items})
		},
	})
	if err != nil {
		return err
	}
	downloadingv1connect.DownloadingControlService.Mount(cluster, downloadclients.ControlService{Library: lib.db, Sealer: lib.sealer, Nodes: side, Types: tree})
	mediaserverv1connect.MediaServerControlService.Mount(cluster, mediaservers.ControlService{Library: lib.db, Sealer: lib.sealer, Nodes: side})
	systems = nodesystem.NewNodes(
		func(id role.NodeID) systemv1connect.NodeSystemServiceHandler {
			return systemv1connect.NodeSystemService.On(cluster, id)
		},
		func(ctx context.Context, id role.NodeID) (string, error) {
			node, err := side.Get(ctx, id)
			if errors.Is(err, nodes.ErrNotFound) {
				return "", nodesystem.ErrNotFound
			}
			return node.Name, err
		},
		nodesystem.FollowTimings{RetryMin: n.cfg.Timings.Link.RedialMin, RetryMax: n.cfg.Timings.Link.RedialMax},
		n.systemRand,
	)
	housekeepingv1connect.HousekeepingService.Mount(dispatch, housekeeping.Service{Local: local})
	lib.mail.SetCourier(notifying.Courier{Roster: side, Self: side.Self(), Cluster: cluster})
	n.lockstep.Handle(controls.Handler())
	n.lockstep.Handle("/", dispatch)
	types := n.env.Types.IDs()
	registry := indexers.New(indexers.Config{
		Library: lib.db,
		Sealer:  lib.sealer,
		Roster:  side,
		Searching: func(node role.NodeID) searching.Remote {
			return searching.RemoteOf(searchv1connect.SearchingService.On(cluster, node))
		},
		Ports:      n.ports,
		Types:      contenttype.Project(opened, func(t contenttype.Library) indexers.Facet { return t }),
		Works:      tree,
		Changed:    indexers.ChangedEvent.Bind(n.hub),
		Status:     indexers.StatusChangedEvent.Bind(n.hub),
		Catalogs:   indexers.CatalogChangedEvent.Bind(n.hub),
		Trackers:   indexers.TrackersEvent.Bind(n.hub),
		Settings:   indexers.SettingsChangedEvent.Bind(n.hub),
		RSSChanged: indexers.RSSChangedEvent.Bind(n.hub),
		Repoints:   []indexers.Repoint{grabs.RepointTracker, downloadclients.RepointTracker, trackers.RepointTracker},
		HTTP:       client,
		Endpoints:  n.cfg.Endpoints.Indexers,
		CatalogNext: func(ctx context.Context) (time.Time, error) {
			return scheduler.Next(ctx, indexers.CatalogRefreshTaskID)
		},
		Timings: n.cfg.Timings.Indexers,
		JobCap:  n.cfg.Timings.Searching.JobCap,
		RSS: func(ctx context.Context, r storage.Reader[storage.Library]) (time.Duration, bool, error) {
			return pipeline.RSSIn(ctx, r)
		},
		Zone: n.zone,
		Log:  n.rootLog.With("subsystem", "indexers"),
	})
	goals, err = targets.Open(ctx, targets.Config{
		Library:   lib.db,
		Works:     tree,
		Types:     contenttype.Project(opened, func(t contenttype.Library) targets.Facet { return t }),
		Subtitled: func(t works.TypeID) bool { return len(opened[t].Subtitled()) > 0 },
		Changed:   targets.ChangedEvent.Bind(n.hub),
		Log:       n.rootLog.With("subsystem", "targets"),
		Formats:   n.cfg.Timings.Formats,
	})
	if err != nil {
		return err
	}
	stores := storing.Remote(func(id role.NodeID) storagev1connect.StorageServiceHandler {
		return storagev1connect.StorageService.On(cluster, id)
	})
	homes, err = roots.Open(ctx, roots.Config{
		Library: lib.db,
		Types:   types,
		Roster:  side,
		Storage: stored,
		Remote:  stores,
		Folders: func(id role.NodeID) storagev1connect.FolderServiceHandler {
			return storagev1connect.FolderService.On(cluster, id)
		},
		Arrivals:    arrivals,
		Contents:    files.RootContents{},
		Inflight:    imports.RootImports{},
		Busy:        rootBusy,
		Reconciling: reconciling.Blocked,
		Rehomed:     servers,
		Videos:      imports.Videos,
		Changed:     roots.ChangedEvent.Bind(n.hub),
		Volumes:     roots.VolumesChangedEvent.Bind(n.hub),
		Cadence:     clients.CadenceChanged,
		Names:       side.Names,
		Describe:    tree.Describe,
		Log:         n.rootLog.With("subsystem", "roots"),
	})
	if err != nil {
		return err
	}
	router := downloadclients.Router{Roster: side, Routes: trackers.Routing{Roster: side}}
	names := naming.New(naming.Config{
		Library: lib.db, Facets: contenttype.Project(opened, func(t contenttype.Library) naming.Facet { return t }),
		Describe: tree.Describe, Budget: roots.SmallestBudget, Changed: naming.ChangedEvent.Bind(n.hub),
	})
	subs := &lateSubtitles{Subtitles: files.NoSubtitles{}}
	poke := conversions.NewPoke()
	shelf, err = files.Open(ctx, files.Config{
		Queue:   searchQueue,
		Library: lib.db, Targets: goals, Grabs: imports.Cells{Grabs: grabs.GrabCells{InStep: side.InStep, Router: router}}, Transfers: transfers.LiveIn, MediaServers: servers, Subtitles: subs,
		Naming:      names,
		Names:       contenttype.Project(opened, func(t contenttype.Library) release.Names { return t }),
		TRaSH:       n.env.Types.TRaSH(),
		Today:       n.today,
		Disk:        homes,
		Changed:     files.ChangedEvent.Bind(n.hub),
		Moved:       files.MovedEvent.Bind(n.hub),
		Timings:     n.cfg.Timings.Files,
		Rand:        n.filesRand,
		Reconciling: reconciling.Blocked,
		Moves:       moves.FilesHooks{},
		Conversions: conversions.Seam{Poke: poke, Conversions: func() *conversions.Conversions { return converts }},
		Homes:       homes,
		Log:         n.rootLog.With("subsystem", "files"),
		Hub:         n.hub,
		Ready:       files.ReadyChangedEvent.Bind(n.hub),
	})
	if err != nil {
		return err
	}
	subtitler, err := subtitles.Open(ctx, subtitles.Config{
		Library: lib.db, Files: shelf, Targets: goals, Roots: homes,
		Types: contenttype.Project(opened, func(t contenttype.Library) subtitles.Facet { return t }),
		Storage: func(id role.NodeID) storing.SidecarCalls {
			return storing.SidecarCallsOf(storagev1connect.SidecarService.On(cluster, id))
		},
		Holders: func(id role.NodeID) subtitling.Remote {
			return subtitling.NewRemote(subtitlesv1connect.SubtitlesService.On(cluster, id))
		},
		Videos:    imports.Videos,
		Providers: n.subtitleSpecs(),

		MediaServers: servers,
		Works:        tree,
		FetchCap:     n.cfg.Timings.Subtitling.FetchCap,
		Requestable:  n.env.Types.Requestable(),
		Zone:         n.zone,

		Tasks:       lateTasks{&scheduler},
		Roster:      side,
		Reconciling: reconciling.Blocked,
		Gate:        n.wide(),
		History:     n.history.Recorder("subtitles", subtitles.Entries()),
		Timings:     n.cfg.Timings.Subtitles,
		Clock:       time.Now,
		Rand:        n.subtitlesRand,
		Log:         n.rootLog.With("subsystem", "subtitles"),

		Sealer:           lib.sealer,
		Describe:         tree.Describe,
		Changed:          subtitles.ChangedEvent.Bind(n.hub),
		ProvidersChanged: subtitles.ProvidersChangedEvent.Bind(n.hub),
		Attempt:          subtitles.AttemptEvent.Bind(n.hub),
		Reports:          subtitles.ReportsChangedEvent.Bind(n.hub),
		MyReports:        subtitles.MyReportsChangedEvent.Bind(n.hub),
	})
	if err != nil {
		return err
	}
	subs.Subtitles = subtitler
	dates := calendar.New(calendar.Config{
		Library: lib.db, Types: contenttype.Project(opened, func(t contenttype.Library) calendar.Facet { return t }),
		Works: tree, Files: shelf, Today: n.today,
	})
	var reqs *requests.Requests
	pipeline = grabs.New(grabs.Config{
		Library:          lib.db,
		Works:            tree,
		Targets:          goals,
		Files:            shelf,
		Indexers:         registry,
		Sealer:           lib.sealer,
		Terms:            contenttype.Project(opened, func(t contenttype.Library) indexers.Facet { return t }),
		Names:            contenttype.Project(opened, func(t contenttype.Library) release.Names { return t }),
		Roster:           side,
		Downloads:        clients,
		Router:           router,
		Roots:            homes,
		Imports:          imports.GrabImports{},
		Timings:          n.cfg.Timings.Grabs,
		Rand:             n.grabsRand,
		Changed:          grabs.ChangedEvent.Bind(n.hub),
		SearchChanged:    grabs.SearchChangedEvent.Bind(n.hub),
		FilesChanged:     files.ChangedEvent.Bind(n.hub),
		BlocklistChanged: grabs.BlocklistChangedEvent.Bind(n.hub),
		Reconciling:      reconciling.Blocked,
		Gate:             n.wide(),
		BeforeStep:       n.env.Test.BeforeStep,
		Tasks:            lateTasks{&scheduler},
		GapCap:           requests.GapCap,
		Waits:            engine.Waits,
		Requested:        func(w works.WorkID, items []works.ItemID) bool { return reqs.Requested(w, items) },
		QueueChanged:     grabs.QueueChangedEvent.Bind(n.hub),
		Clock:            time.Now,
		Today:            n.today,
		History:          n.history.Recorder("grabs", grabs.Entries()),
		Log:              n.rootLog.With("subsystem", "grabs"),
	})
	searchQueue.Bind(pipeline)
	var composer *library.Library
	probes := func(node role.NodeID) mediav1connect.MediaServiceHandler {
		return mediav1connect.MediaService.On(cluster, node)
	}
	found = imports.New(imports.Config{
		Library: lib.db,
		Remote:  stores,
		Roots:   homes,
		Files:   shelf,
		Works:   tree,
		Targets: goals,
		Facets:  contenttype.Project(opened, func(t contenttype.Library) scanning.Facet { return t }),
		Add: func(ctx context.Context, by identity.Admin, a library.Adding) (library.Added, error) {
			return composer.Add(ctx, by, a)
		},
		Start: func(ctx context.Context, st tasks.Start) (tasks.Started, error) {
			return scheduler.Start(ctx, st)
		},
		Steps: func(task tasks.TaskID) (tasks.RunID, map[tasks.UnitKey]tasks.Step, bool) {
			return scheduler.Steps(task)
		},
		Hub:          n.hub,
		Changed:      imports.ChangedEvent.Bind(n.hub),
		FilesChanged: files.ChangedEvent.Bind(n.hub),
		Probes:       probes,
		Transfers:    copies,
		OtherCopies:  otherCopies(&converts),
		Grabs:        pipeline,
		Conversions:  lateConversions{converts: &converts},
		Timings:      imports.Timings{RetryMin: n.cfg.Timings.Grabs.RetryMin, RetryMax: n.cfg.Timings.Grabs.RetryMax},
		Rand:         n.importsRand,
		BeforeStep:   n.env.Test.BeforeScanStep,
		BeforeImport: n.env.Test.BeforeImport,
		History:      n.history.Recorder("imports", imports.Entries()),
		Subtitles:    subtitler,
		Gate:         n.wide(),
		Reconciling:  keeper,
		Intake:       engine.Scans{},
		Log:          n.rootLog.With("subsystem", "imports"),
	})
	pipeline.Register(found.Importer())
	mover = moves.New(moves.Config{
		Library: lib.db, Works: tree, Files: shelf, Roots: homes, Disk: homes, Imports: found, Transfers: copies, MediaServers: servers,
		Destinations: func(ctx context.Context, r storage.Reader[storage.Library], ids []roots.ID) (map[roots.ID]roots.Destination, error) {
			return roots.DestinationsIn(ctx, r, ids, stored, side)
		},
		Writing: writing, Roster: side, Open: reach.OpenIn, Videos: imports.Videos, Reconciling: reconciling.Blocked, Gate: n.wide(), Hub: n.hub,
		Changed: moves.ChangedEvent.Bind(n.hub), FilesChanged: files.ChangedEvent.Bind(n.hub),
		Touch:   func(nodes ...role.NodeID) { stored.Touch(nodes...) },
		Clients: clients,
		Downloading: func(id role.NodeID) downloadingv1connect.DownloadingServiceHandler {
			return downloadingv1connect.DownloadingService.On(cluster, id)
		},
		Repoint: grabs.RepointTorrentIn, CopyGoalRun: trackers.CopyGoalRunIn, Reroute: trackers.RerouteIn,
		Recorder: n.history.Recorder("moves", moves.Entries()), Timings: n.cfg.Timings.Moves, BeforeStep: n.env.Test.BeforeMoveStep,
		Clock: time.Now, Log: n.rootLog.With("subsystem", "moves"),
	})
	copies.Register(mover.Purpose())
	converts = conversions.New(conversions.Config{
		Library:   lib.db,
		Files:     shelf,
		Targets:   goals,
		Transfers: copies,
		Board:     side.Board,
		Control:   func() *role.Control[*cv1.Intent, *cv1.Facts, *cv1.Result] { return conversionRuns },
		Converting: func(node role.NodeID) convertingv1connect.ConvertingServiceClient {
			return convertingv1connect.ConvertingService.On(cluster, node)
		},
		Probes:        probes,
		RootRoom:      found.CopyRoom,
		TranscodingOn: servers.TranscodingOn,
		History:       n.history.Recorder("conversions", conversions.Entries()),
		Describe:      tree.Describe,
		Changed:       conversions.ChangedEvent.Bind(n.hub),
		Live:          conversions.LiveEvent.Bind(n.hub),
		Hub:           n.hub,
		Poke:          poke,
		Gate:          n.wide(),
		Zone:          n.zone,
		Seeds:         seeds{files: shelf},
		Busy:          busy(shelf, servers),
		Moves:         moves.FilesHooks{},
		Timings:       n.cfg.Timings.Conversions,
		Run:           n.cfg.Timings.Converting,
		Clock:         time.Now,
		Log:           n.rootLog.With("subsystem", "conversions"),
	})
	built.Store(converts)
	copies.Register(converts.Purpose())
	converts.Register(found.Converter())
	front := home.New(home.Config{
		Library: lib.db, Moves: mover, Grabs: pipeline, Imports: found, Works: tree, Files: shelf, Clients: clients,
		Changed: home.SettingsChangedEvent.Bind(n.hub),
		TRaSH:   trash.WaitingIn,
		Relay:   func() (home.RelayOutage, bool) { return relayOutage(side, reach) },
	})
	if err := found.Carry(ctx); err != nil {
		return err
	}
	composer = library.New(library.Config{Library: lib.db, Works: tree, Targets: goals, Roots: homes, Files: shelf, Imports: found, Leaver: found, Queue: searchQueue, Moves: mover.Hooks().Library,
		History: n.history.Recorder("library", library.Entries()), Subtitles: subtitler,
	})
	reqs = requests.New(requests.Config{
		Library:     lib.db,
		Works:       tree,
		Composer:    composer,
		Files:       shelf,
		Grabs:       pipeline,
		Requestable: n.env.Types.Requestable(),
		Hub:         n.hub,
		Changed:     requests.ChangedEvent.Bind(n.hub),
		Mine:        requests.MyChangedEvent.Bind(n.hub),
		Listed:      requests.ListedEvent.Bind(n.hub),
		History:     n.history.Recorder("requests", requests.Entries()),
		Timings:     n.cfg.Timings.Requests,
		Clock:       n.today,
		Zone:        n.zone,
		Log:         n.rootLog.With("subsystem", "requests"),
		ReadHook:    n.env.Test.BeforeRequestsPass,
		BroughtIn:   n.broughtIn(),
		OpenIn: func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]requests.OpenIn, error) {
			links, err := openIn(ctx, who, w)
			return requestOpenIns(links), err
		},
		Targets: goals,
	})
	guides := trash.New(trash.Config{
		Library: lib.db, Files: shelf, Naming: names, Types: n.env.Types.TRaSH(),
		Store:   trash.OpenStore(filepath.Join(n.env.DataDir.Path(), "trash")),
		Fetcher: trash.Fetcher{Client: client, Endpoints: n.cfg.Endpoints.Trash, Timings: n.cfg.Timings.Trash},
		Tasks:   lateTasks{&scheduler},
		History: n.history.Recorder("trash", trash.Entries()),
		Changed: trash.ChangedEvent.Bind(n.hub),
		Zone:    n.zone,
	})
	recorder := n.history.Recorder("updates", updates.Entries())
	changing.history = n.history.Recorder("handover", handover.Entries())
	lib.ids.SetGranter(identity.Granters{servers.Granter(), reqs.Granter()})
	cat.Seal()
	if upgrader, err = n.startUpdates(ctx, client, updates.Config{
		Library:       lib.db,
		Dir:           n.lifecycleDir(),
		State:         n.stateFile(),
		Self:          n.self(),
		Install:       n.env.Install,
		Layout:        n.env.Layout,
		Gate:          n.updating,
		Backups:       kept,
		Roster:        side,
		History:       recorder,
		Swap:          n.swapForUpdate,
		Previous:      n.awaitRestartOf,
		Restart:       n.Restart,
		Stager:        n.stager,
		Tasks:         lateTasks{&scheduler},
		Jobs:          updateOwners(converts, found, copies, mover, &scheduler),
		Streams:       noStreams,
		Reconciling:   reconciling.Blocked,
		Converting:    convertingOn(converts),
		Estimate:      lib.db.Estimate,
		Volume:        n.store.Volume,
		BackupsFolder: n.env.DataDir.Resolve(n.cfg.Backups.Folder),
		DataDir:       n.env.DataDir.Path(),
		Mode:          n.updateMode(),
		Supervisor:    n.env.Supervisor,
		Hub:           n.hub,
		Clock:         time.Now,
		Timings:       n.cfg.Timings.Updates,
		Log:           n.rootLog.With("subsystem", "updates"),
	}); err != nil {
		return err
	}

	started := Half{Link: n.link, Dispatch: dispatch, Local: local, Library: lib.db, Controls: controls, Cluster: cluster, Clients: clients, Imports: found, Transfers: copies, Moves: mover, Conversions: converts, Requests: reqs, Notifications: n.notifications, Hub: n.hub, Updating: n.updating}
	scheduler, err = tasks.Open(ctx, tasks.Config{
		Library: lib.db,
		Catalog: append(catalog(housekeeping.Config{
			Library:  lib.db,
			Nodes:    side,
			Identity: lib.ids,
			Tidy: func(node role.NodeID) housekeepingv1connect.HousekeepingServiceHandler {
				return housekeepingv1connect.HousekeepingService.On(cluster, node)
			},
			Keep:  n.history,
			Batch: n.cfg.Timings.Housekeeping.PruneBatch,
			Steps: append(housekeepingSteps(registry, servers, n.history, pipeline, found, converts, shelf, subtitler), moves.Retention(lib.db)),
			Reconciling: func(ctx context.Context) (paused bool, err error) {
				err = lib.db.Read(ctx, func(ctx context.Context, r storage.Reader[storage.Library]) error {
					paused, err = reconciling.Blocked(ctx, r)
					return err
				})
				return paused, err
			},
		}, metadata.RefreshConfig{
			Library:  lib.db,
			Metadata: meta,
			Works:    tree,
			Targets:  goals,
			Types:    contenttype.Project(opened, func(t contenttype.Library) metadata.Refreshing { return t }),
			Today:    n.today,
			Log:      n.rootLog.With("subsystem", "metadata-refresh"),
		}, found, kept, upgrader), append(append(append(registry.Tasks(), seeding.Task(), servers.RenewalTask(), subtitler.Task(), reach.Task(), certs.Task(), guides.Task()), pipeline.Tasks()...), n.env.Test.tasks(started)...)...),
		Roster:     side,
		Zone:       n.zone,
		Rand:       n.tasksRand,
		Hub:        n.hub,
		Changed:    tasks.ChangedEvent.Bind(n.hub),
		Progressed: tasks.ProgressEvent.Bind(n.hub),
		Gate:       n.wide(),
		Log:        n.rootLog.With("subsystem", "tasks"),
	})
	if err != nil {
		return err
	}
	changing.n, changing.lib, changing.side, changing.systems, changing.cluster, changing.dispatch = n, lib, side, systems, cluster, dispatch
	changing.reach, changing.servers, changing.kept, changing.upgrader, changing.certs = reach, servers, kept, upgrader, certs
	moving := changing.service()
	handoverv1connect.HandoverService.Mount(dispatch, moving.Node())
	handoverv1connect.HandoverPeerService.Mount(cluster, moving.Peer())
	h := &half{
		handover: moving,
		self:     side.Self(), peers: controlPeers{side}, dispatch: dispatch, holding: holding, systems: systems, nodes: side, controls: controls, cluster: cluster, works: tree, metadata: meta, indexers: registry,
		trackers: seeding, reconciling: keeper,
		targets: goals,
		roots:   homes,
		files:   shelf,
		naming:  names,
		trash:   guides,
		library: composer,
		imports: found,
		grabs:   pipeline,
		clients: clients,
		tasks:   scheduler,
		backups: kept,
		updates: upgrader,

		mediaServers: servers.Service(),

		mediaServersHealth: servers.HealthSource(),

		reachability: reach,
		certs:        certs,
		relays:       relays,

		notifications: n.notifications,

		calendar: dates,

		home: front,

		requests: reqs,

		history: n.history,

		subtitles: subtitler,

		transfers:   copies,
		copier:      copier,
		moves:       mover,
		conversions: converts,
		scratch:     scratchOf,
	}
	if h.health, err = n.openHealth(ctx, lib.db, h); err != nil {
		return err
	}
	h.intake = engine.New(engine.Config{
		Library: lib.db,
		Dir:     n.env.DataDir.IntakeDir(),
		Parts:   contenttype.Project(opened, func(t contenttype.Library) intake.V1Part { return t.IntakeV1() }),
		Catalog: tree,
		Nodes: func(id role.NodeID) intakev1connect.IntakeServiceHandler {
			return intakev1connect.IntakeService.On(cluster, id)
		},
		Folders: func(id role.NodeID) storagev1connect.FolderServiceHandler {
			return storagev1connect.FolderService.On(cluster, id)
		},
		Remote: stores,
		Roster: side,
		Owners: engine.Owners{
			Library: composer, Requests: reqs, Notifications: n.notifications, Grabs: pipeline, Naming: names, Mail: lib.mail,
			Clients: clients, Identity: lib.ids, Accounts: identity.AccountsChangedEvent.Bind(n.hub), Sealer: lib.sealer,
		},
		Gate:        n.wide(),
		Changed:     engine.ChangedEvent.Bind(n.hub),
		Parallel:    intakeParallel,
		Retry:       intakeRetry,
		Log:         n.rootLog.With("subsystem", "intake"),
		BeforeBatch: n.env.Test.BeforeIntakeBatch,
	})
	h.firstRun = n.openFirstRun(lib, h)
	n.setHalf(h)
	n.claimed.Go("nodes", side.Run)
	n.claimed.Go("roots", homes.Run)
	n.claimed.Go("indexers", registry.Run)
	n.claimed.Go("grabs", pipeline.Run)
	n.claimed.Go("update hold", liftWakes(n.hub, pipeline.Lifted, found.Touch, poke.Wake, copies.Touch, scheduler.Lifted))
	n.claimed.Go("torrent clients", clients.Run)
	n.claimed.Go("reconciling", keeper.Run)
	n.claimed.Go("transfers", copies.Run)
	n.claimed.Go("backup copies", kept.Run)
	n.claimed.Go("media servers", servers.Run)
	n.claimed.Go("reachability", reach.Run)
	n.claimed.Go("relaying", relays.Run)
	n.claimed.Go("certificates", certs.Run)
	n.claimed.Go("files", shelf.Run)
	n.claimed.Go("files-ready", shelf.RunReady)
	n.claimed.Go("moves", mover.Run)
	n.claimed.Go("conversions", converts.Run)
	n.claimed.Go("requests", reqs.Run)
	n.claimed.Go("subtitles", subtitler.Run)
	n.claimed.Go("tasks", scheduler.Run)
	n.claimed.Go("updates", upgrader.Run)
	n.claimed.Go("update serving", upgrader.Serve)
	n.claimed.Go("node builds", func(ctx context.Context) error { return n.recordBuilds(ctx, side, upgrader) })
	n.claimed.Go("library scan", found.Run)
	n.claimed.Go("metadata", meta.Run)
	n.claimed.Go("availability", metadata.NewAvailability(metadata.AvailabilityConfig{
		Library: lib.db, Local: local, Targets: goals, Hub: n.hub, Changed: works.ChangedEvent.Bind(n.hub),
		Now: n.today, Released: pipeline.Released, Log: n.rootLog.With("subsystem", "availability"),
	}).Run)
	n.claimed.Go("health", h.health.Run)
	n.claimed.Go("notifications", n.notifications.Run)
	n.claimed.Go("history", n.history.Run)
	n.claimed.Go("first setup", h.firstRun.Run)
	n.claimed.Go("intake", h.intake.Run)
	changing.run(moving)
	n.claimed.Go("controller change announce", func(ctx context.Context) error { return n.announceHandover(ctx, h, changing.history) })
	started.Handover = moving
	n.env.Test.started(started)
	return nil
}

// broughtIn is which Requests the Intake brought in, or the test's
// stand-in for it.
func (n *Node) broughtIn() requests.BroughtInFunc {
	if n.env.Test.BroughtIn != nil {
		return n.env.Test.BroughtIn
	}
	return engine.RequestsBroughtIn
}

// intakeParallel is how many records the SlipStream v1 preview reads at
// once, and intakeRetry how long it waits for a Node or provider that
// didn't answer.
const (
	intakeParallel = 8
	intakeRetry    = 30 * time.Second
)

// liftWakes runs each wake once this Node's update hold begins or lifts,
// so the start loops that read it read it again.
func liftWakes(hub *live.Hub, wakes ...func()) func(context.Context) error {
	return func(ctx context.Context) error {
		lifted := hub.Watch(ctx, jobs.ChangedEvent)
		for {
			select {
			case <-ctx.Done():
				return nil
			case <-lifted:
				for _, wake := range wakes {
					wake()
				}
			}
		}
	}
}

// wide is the Controller's start gate for the sites that wait while
// Reconciling or Superseded, and while this Node updates.
func (n *Node) wide() jobs.Gate {
	return jobs.Gate{Reconciling: reconciling.Blocked, Updating: n.updating}
}

// narrow is the start gate for the sites that wait only while
// Reconciling, and while this Node updates.
func (n *Node) narrow() jobs.Gate {
	return jobs.Gate{Reconciling: whileReconciling, Updating: n.updating}
}

// openedRoster is the nodes service once it opens: the download clients
// and the Trackers are made before it, since the service reads the
// clients' owner, which reads the Trackers.
type openedRoster struct{ side **nodes.Service }

func (r openedRoster) InStep(node role.NodeID) bool { return (*r.side).InStep(node) }

func (r openedRoster) Standing(node role.NodeID) (nodes.Standing, time.Time) {
	return (*r.side).Standing(node)
}

func (r openedRoster) WrittenOff(name role.Name, node role.NodeID) bool {
	return (*r.side).WrittenOff(name, node)
}

func (r openedRoster) Changed() <-chan struct{} { return (*r.side).Changed() }

func (r openedRoster) Board() *nodes.Board { return (*r.side).Board() }

func (r openedRoster) NodeOf(key link.Key) (role.NodeID, bool) { return (*r.side).NodeOf(key) }

func (r openedRoster) Unknowns() []nodes.Unknown { return (*r.side).Unknowns() }

func (r openedRoster) Self() role.NodeID { return (*r.side).Self() }

func (r openedRoster) Serving(name role.Name) []role.NodeID { return (*r.side).Serving(name) }

func (r openedRoster) Holding(name role.Name) []role.NodeID { return (*r.side).Holding(name) }

func (r openedRoster) Holds(name role.Name, node role.NodeID) bool {
	return (*r.side).Holds(name, node)
}

func (r openedRoster) Draining(name role.Name, node role.NodeID) bool {
	return (*r.side).Draining(name, node)
}

func (r openedRoster) Pick(name role.Name, prefer role.NodeID) (role.NodeID, bool) {
	return (*r.side).Pick(name, prefer)
}

func (r openedRoster) Name(node role.NodeID) string { return (*r.side).Name(node) }

// lateCourier reaches the Nodes once the cluster opens: notifications is
// made before the nodes service, which the cluster runs over.
type lateCourier struct{ cluster **rpc.Cluster }

func (c lateCourier) Post(ctx context.Context, node role.NodeID, r notifying.Request) (notifying.Response, error) {
	return notifying.Client{Cluster: *c.cluster}.Post(ctx, node, r)
}

func (c lateCourier) Run(ctx context.Context, node role.NodeID, s notifying.Script) (notifying.Ran, error) {
	return notifying.Client{Cluster: *c.cluster}.Run(ctx, node, s)
}

func (c lateCourier) Send(ctx context.Context, node role.NodeID, s mail.Server, m mail.Message) (mail.Outcome, error) {
	return notifying.Client{Cluster: *c.cluster}.Send(ctx, node, s, m)
}

// lateArtwork is the metadata store once it opens.
type lateArtwork struct{ meta **metadata.Metadata }

func (a lateArtwork) Image(ctx context.Context, ref artwork.Ref, size artwork.Size) (artwork.Image, error) {
	return (*a.meta).Image(ctx, ref, size)
}

func (a lateArtwork) PublicURL(ref artwork.Ref, size artwork.Size) (string, error) {
	return (*a.meta).PublicURL(ref, size)
}

// lateSubtitles is the Controller's Subtitles once it opens: files opens
// before it, since subtitles reads files.
type lateSubtitles struct{ files.Subtitles }

// lateConversions is the Controller's Conversions once they are made:
// imports is made before them, since they read its copy room.
type lateConversions struct{ converts **conversions.Conversions }

func (c lateConversions) Follow(ctx context.Context, tx *storage.Tx[storage.Library], id conversions.ID, r conversions.Report) (conversions.Followed, error) {
	return (*c.converts).Follow(ctx, tx, id, r)
}

func (c lateConversions) Followed(ctx context.Context, fs ...conversions.Followed) {
	(*c.converts).Followed(ctx, fs...)
}

// lateTasks is the Scheduled tasks once they open: the Media Servers and
// grabs are made before them, since the tasks' catalog lists their tasks.
type lateTasks struct{ tasks **tasks.Scheduler }

// transferReadiness is each ref's readiness from its download client,
// and from the library for refs the library already holds.
func transferReadiness(clients *downloadclients.Clients) func(context.Context, storage.Reader[storage.Library], role.NodeID, []source.Ref) (map[source.Ref]source.Readiness, error) {
	return func(ctx context.Context, rd storage.Reader[storage.Library], node role.NodeID, refs []source.Ref) (map[source.Ref]source.Readiness, error) {
		out, err := clients.ReadinessIn(ctx, rd, node, refs)
		if err != nil {
			return nil, err
		}
		held, err := roots.LibraryReadiness(ctx, rd, refs)
		maps.Copy(out, held)
		return out, err
	}
}

// certSource is the certificate reachability's table and Set up a Relay
// Node dialog read, through certs once the Controller opened it.
type certSource struct {
	certs **certificates.Certificates
	hub   *live.Hub
}

func (c certSource) Name(ctx context.Context, rd storage.Reader[storage.Library]) (string, error) {
	return certificates.NameIn(ctx, rd)
}

func (c certSource) Changed(ctx context.Context) <-chan struct{} {
	return c.hub.Watch(ctx, certificates.ChangedEvent)
}

func (c certSource) State(name string) *judge.CertState {
	notAfter, ok := (*c.certs).Serving(name)
	if !ok {
		return nil
	}
	return &judge.CertState{Name: name, Valid: time.Now().Before(notAfter), NotAfter: notAfter}
}

// publishRelay is mediaservers' PublishRelay as reachability's PlexURLs.
func publishRelay(servers *mediaservers.MediaServers) func(context.Context, mslink.ServerID, []string, func(context.Context, *storage.Tx[storage.Library]) error) (reachability.PlexApplied, error) {
	return func(ctx context.Context, server mslink.ServerID, want []string, also func(context.Context, *storage.Tx[storage.Library]) error) (reachability.PlexApplied, error) {
		p, err := servers.PublishRelay(ctx, server, want, also)
		return reachability.PlexApplied{Wrote: p.Wrote, Manual: p.Manual}, err
	}
}

// relayName is the Relay Node's name, empty while no Node has Relaying.
func relayName(side *nodes.Service) string {
	if ids := side.Holding(role.Relaying); len(ids) > 0 {
		return side.Name(ids[0])
	}
	return ""
}

// nameCheckOf is reachability's route check of the certificate's name as
// certificates reads it. The forward counts once the Controller's own
// intent targets it, so the relay's connections for it are let in.
func nameCheckOf(rc judge.RouteCheck, relay string, delivers func([16]byte) bool) certificates.NameCheck {
	c := certificates.NameCheck{Relay: relay}
	switch {
	case !rc.Assigned || rc.Standing != judge.RelayInStep:
		c.Reason = certificates.RelayAway
	case !rc.Forward || !delivers([16]byte(rc.Exposure.Bytes())):
		c.Reason = certificates.NoForward
	case !rc.Listening:
		c.Reason = certificates.NoListener
	default:
		switch rc.Name.Verdict {
		case judge.NamesOnlyRelay:
			c.Ready = true
		case judge.NoRecord, judge.MixedA, judge.AAAAElsewhere:
			c.Reason = certificates.NotOnlyRelay
		case judge.BehindCloudflare:
			c.Reason = certificates.Cloudflare
		case judge.CAALeavesOut:
			c.Reason, c.Record = certificates.CAA, rc.Name.Record
		}
	}
	return c
}

func (t lateTasks) Every(ctx context.Context, id tasks.TaskID) (*int64, error) {
	return (*t.tasks).Every(ctx, id)
}

func (t lateTasks) EveryIn(ctx context.Context, r storage.Reader[storage.Library], id tasks.TaskID) (*int64, error) {
	return (*t.tasks).EveryIn(ctx, r, id)
}

func (t lateTasks) Next(ctx context.Context, id tasks.TaskID) (time.Time, error) {
	return (*t.tasks).Next(ctx, id)
}

func (t lateTasks) Start(ctx context.Context, st tasks.Start) (tasks.Started, error) {
	return (*t.tasks).Start(ctx, st)
}

func (t lateTasks) SetCadence(ctx context.Context, id tasks.TaskID, v setting.Stored[int64]) error {
	return (*t.tasks).SetCadence(ctx, id, v)
}

func (t lateTasks) SetCadenceIn(ctx context.Context, tx *storage.Tx[storage.Library], id tasks.TaskID, v setting.Stored[int64]) error {
	return (*t.tasks).SetCadenceIn(ctx, tx, id, v)
}

func (t lateTasks) CadenceSet(ctx context.Context, id tasks.TaskID) { (*t.tasks).CadenceSet(ctx, id) }

func (t lateTasks) Soon(id tasks.TaskID) { (*t.tasks).Soon(id) }

// lateSeeder is the Trackers' seeder once they are made: the download
// clients are made before them, since the Trackers read Torrents through
// them.
// lateTypes is the Content Types once the Works open, which open after
// the Download Clients.
type lateTypes struct{ works **works.Works }

func (t lateTypes) Describe(id works.TypeID) (works.Description, bool) {
	return (*t.works).Describe(id)
}

type lateSeeder struct{ trackers **trackers.Trackers }

func (s lateSeeder) Judge(ctx context.Context, r storage.Reader[storage.Library], rows []downloadclients.Row) (map[downloadclients.ID]downloadclients.Judged, error) {
	return (*s.trackers).Seeder().Judge(ctx, r, rows)
}

func (s lateSeeder) EndlessUnits(ctx context.Context, r storage.Reader[storage.Library], node role.NodeID) (int64, error) {
	return (*s.trackers).Seeder().EndlessUnits(ctx, r, node)
}

// lateMoves is the Moves once they are made: downloadclients and
// trackers are made first.
type lateMoves struct{ moves **moves.Moves }

func (l lateMoves) Moving(ctx context.Context, r storage.Reader[storage.Library], ids []downloadclients.ID) (map[downloadclients.ID]downloadclients.MovingTo, error) {
	return (*l.moves).Moving(ctx, r, ids)
}

func (l lateMoves) CancelIn(ctx context.Context, tx *storage.Tx[storage.Library], id downloadclients.ID) error {
	return (*l.moves).CancelIn(ctx, tx, id)
}

func (l lateMoves) MovesOf(ctx context.Context, r storage.Reader[storage.Library], ids []downloadclients.ID) (map[downloadclients.ID]downloadclients.Move, error) {
	return (*l.moves).MovesOf(ctx, r, ids)
}

func (l lateMoves) UsesClient(ctx context.Context, r storage.Reader[storage.Library], client downloadclients.ClientID) (int64, error) {
	return (*l.moves).UsesClient(ctx, r, client)
}

// today is the time now in the Controller's zone.
func (n *Node) today() time.Time {
	if n.env.Test.Today != nil {
		return n.env.Test.Today().In(n.zone())
	}
	return time.Now().In(n.zone())
}

// updateOwners is what an update waits on and puts back: the placed
// Conversions, which a stop doesn't checkpoint, the searches, Imports,
// Moves, Transfers and subtitle searches that run now, which resume from
// a stop, and the open task runs other than Install update's own.
func updateOwners(converts *conversions.Conversions, found *imports.Imports, copies *transfers.Transfers, mover *moves.Moves, scheduler **tasks.Scheduler) jobs.Owners {
	return jobs.Owners{
		{Name: "conversions", Running: converts.Running, PutBack: converts.PutBackAll, Changed: conversions.ChangedEvent},
		{Name: "grabs", Running: grabs.Running, Changed: grabs.QueueChangedEvent},
		{Name: "imports", Running: found.Running, Changed: imports.ChangedEvent},
		{Name: "intake", Running: engine.Running, Changed: engine.ChangedEvent},
		{Name: "moves", Running: mover.Running, Changed: moves.ChangedEvent},
		{Name: "transfers", Running: copies.Running, Changed: transfers.ChangedEvent},
		{Name: "subtitles", Running: subtitles.Running, Changed: subtitles.ChangedEvent},
		{
			Name: "tasks",
			Running: func(ctx context.Context, _ storage.Reader[storage.Library]) ([]jobs.Job, error) {
				open, err := (*scheduler).Running(ctx)
				var out []jobs.Job
				for _, a := range open {
					if a.Task != updates.InstallTaskID {
						out = append(out, jobs.Job{Kind: "task", Label: a.Name, Node: strings.Join(a.Nodes, ", ")})
					}
				}
				return out, err
			},
			Changed: tasks.ChangedEvent,
		},
	}
}

// convertingOn names the Nodes a Conversion is placed on, which hold an
// automatic install for one window.
func convertingOn(converts *conversions.Conversions) func(context.Context, storage.Reader[storage.Library]) ([]updates.NodeName, error) {
	return func(ctx context.Context, r storage.Reader[storage.Library]) ([]updates.NodeName, error) {
		on, err := converts.RunningOn(ctx, r)
		names := make([]updates.NodeName, len(on))
		for i, name := range on {
			names[i] = updates.NodeName(name)
		}
		return names, err
	}
}

// noStreams is the streams a restart drops: no Node serves or relays
// one yet (R19).
func noStreams(context.Context) ([]updates.Playing, error) { return nil, nil }

func (n *Node) updateMode() updates.Mode {
	if n.env.Mode == ModeApp {
		return updates.ModeApp
	}
	return updates.ModeRun
}

// startUpdates is cfg with the feed, the cache and the trust rule of this
// Node's config, started once History's catalog is sealed: a version that
// started without a run records Update installed.
func (n *Node) startUpdates(ctx context.Context, client *http.Client, cfg updates.Config) (*updates.Updates, error) {
	trust, err := updates.NewTrust(n.cfg.Updates.ExtraKey)
	if err != nil {
		return nil, err
	}
	cfg.Trust = trust
	cfg.Feed = updates.NewFeed(client, n.cfg.Endpoints.Updates, n.userAgent())
	cfg.Cache = updates.NewCache(filepath.Join(n.env.DataDir.Path(), UpdatesDir), n.cfg.Timings.Updates.WindowsRetry)
	u := updates.New(cfg)
	if err := u.Started(ctx); err != nil {
		return nil, err
	}
	return u, nil
}

// zone is the Node's time zone: the Controller's Time zone setting once
// its library opens and while it is set, else the machine's clock.
func (n *Node) zone() *time.Location {
	if side := n.zoned.Load(); side != nil {
		if z := side.Zone(); z != nil {
			return z
		}
	}
	return n.clock()
}

// clock is the machine's own time zone.
func (n *Node) clock() *time.Location {
	if n.env.Zone == nil {
		return time.Local
	}
	return n.env.Zone
}

// searchingService is the Searching service a half mounts, reaching each
// site through endpoints.searching ahead of the Node's network. Its jobs
// stop with the Node.
func (n *Node) searchingService() *searching.Service {
	client := n.httpClient(n.cfg.Endpoints.Searching.Dial(n.env.Net.DialContext))
	svc := searching.New(searching.Config{
		HTTP: client, Native: port.Driver(n.ports), Timings: n.cfg.Timings.Searching, Log: n.rootLog.With("subsystem", "searching"),
	})
	n.claimed.OnStop("searching jobs", svc.Stop)
	return svc
}

// httpClient is a half's client for the hosts the Node reaches, dialing
// with dial and trusting the OS roots.
func (n *Node) httpClient(dial searching.DialFunc) *http.Client { return httpClient(n.claimed, dial) }

// httpClient is a client that dials with dial and trusts the OS roots,
// whose idle connections close as stack stops.
func httpClient(stack *Stack, dial searching.DialFunc) *http.Client {
	transport := &http.Transport{
		DialContext:         dial,
		ForceAttemptHTTP2:   true,
		TLSHandshakeTimeout: 10 * time.Second,
		IdleConnTimeout:     90 * time.Second,
	}
	stack.OnStop("http client", func(context.Context) error {
		transport.CloseIdleConnections()
		return nil
	})
	return &http.Client{Transport: transport}
}

// openHolder opens every Content Type's provider half over the Node's one
// call layer, each provider's Line registered once, and the providers'
// tests, in the order status lists them.
func (n *Node) openHolder(client *http.Client) metadata.HolderConfig {
	lines := metadata.NewLines(client, n.userAgent(), n.cfg.Timings.Metadata, n.metadataRand)
	deps := contenttype.ProviderDeps{
		TMDB:  tmdb.New(lines, n.cfg.Endpoints.TMDB, n.cfg.Timings.TMDB),
		TVDB:  tvdb.New(lines, n.cfg.Endpoints.TVDB, n.cfg.Timings.TVDB),
		OMDb:  omdb.New(lines, n.cfg.Endpoints.OMDb, n.cfg.Timings.OMDb),
		Lines: lines,
		Now:   n.today,
	}
	sources := map[works.TypeID]metadata.Source{}
	for _, t := range n.env.Types.All() {
		deps.Log = n.rootLog.With("subsystem", "contenttype."+string(t.ID()))
		sources[t.ID()] = t.OpenProvider(deps, n.cfg.Endpoints.ContentTypes.section(t.ID()))
	}
	return metadata.HolderConfig{Types: sources, Testers: deps.Testers(), Timings: n.cfg.Timings.Metadata, Lines: lines}
}

func (n *Node) userAgent() string {
	return "SlipStream/" + n.env.Version + " ( github.com/jatassi/SlipStream )"
}

// subtitlesHolder is SubtitlesService over the subtitles Lines, whose
// client refuses every redirect, so a key never reaches a host its
// provider didn't name.
func (n *Node) subtitlesHolder(client *http.Client) *subtitling.Holder {
	lines := calls.NewLines(calls.NoRedirects(client), n.userAgent(), n.cfg.Timings.Subtitling.Calls, n.subtitlingRand)
	return subtitling.Serve(subtitleProviders(lines, n.cfg), n.cfg.Timings.Subtitling)
}

// subtitleSpecs is every Subtitle Provider's Spec, for the Controller,
// which calls none of them.
func (n *Node) subtitleSpecs() []subtitling.Spec {
	var out []subtitling.Spec
	for _, p := range subtitleProviders(calls.NewLines(http.DefaultClient, n.userAgent(), n.cfg.Timings.Subtitling.Calls, n.subtitlingRand), n.cfg) {
		out = append(out, p.Spec())
	}
	return out
}

// subtitleProviders is every Subtitle Provider, in its default search
// order.
func subtitleProviders(lines *calls.Lines, cfg Config) []subtitling.Provider {
	return []subtitling.Provider{
		subdl.New(lines, cfg.Endpoints.SubDL, cfg.Timings.SubDL),
		subsource.New(lines, cfg.Endpoints.SubSource, cfg.Timings.SubSource),
		gestdown.New(lines, cfg.Endpoints.Gestdown, cfg.Timings.Gestdown),
	}
}

// openLibraries opens every Content Type's library half, on the
// Controller.
func (n *Node) openLibraries() map[works.TypeID]contenttype.Library {
	libraries := map[works.TypeID]contenttype.Library{}
	for _, t := range n.env.Types.All() {
		libraries[t.ID()] = t.OpenLibrary(contenttype.LibraryDeps{
			Region: metadata.Region,
			Log:    n.rootLog.With("subsystem", "contenttype."+string(t.ID())),
		}, n.cfg.Endpoints.ContentTypes.section(t.ID()))
	}
	return libraries
}

// startWorker starts the Worker half: the holder half over the link to its
// Controller, and call dispatch toward it.
func (n *Node) startWorker(ctx context.Context) error {
	side := n.pairing
	controller := side.Controller()
	front := serving.NewWorker(n.link, controller.Key, n.cfg.Timings.Serving, n.rootLog.With("subsystem", "serving"))
	var holding *role.Holding
	dispatch := rpc.NewDispatch(n.link, n.key.Public(), controller.Key, func(r role.Name) bool { return holding.Holds(r) })
	n.mediaLink = n.newMediaLink()
	rec, _ := side.Record()
	holding, local, copier, err := n.startHolding(ctx, rec.NodeID, role.OverLink(n.link, controller.Key, n.cfg.Timings.Link), dispatch, []role.Held{role.HoldRun(role.Serving, front.Run, front.Release)}, side.Remember, nil)
	if err != nil {
		return err
	}
	searchv1connect.SearchingService.Mount(dispatch, n.searchingService())
	client := n.httpClient(n.env.Net.DialContext)
	metadatav1connect.MetadataService.Mount(dispatch, metadata.NewHolder(n.openHolder(client)))
	subtitlesv1connect.SubtitlesService.Mount(dispatch, n.subtitlesHolder(client))
	mediav1connect.MediaService.Mount(dispatch, media.NewService(n.env.Media, n.downloading, n.store.Holds, n.store.LibraryFile, n.cfg.Timings.Media))
	notifyv1connect.NotifyingService.Mount(dispatch, notifying.Serve(n.cfg.Timings.Mail, n.env.Net.DialContext, n.env.Scripts, notifying.Reach{Rules: netmodel.RulesOf(n.cfg.Network), Public: n.cfg.Endpoints.Notifying.Public}))
	if err := n.mountSidecars(ctx, dispatch, local); err != nil {
		return err
	}
	storagev1connect.StorageService.Mount(dispatch, n.store)
	storagev1connect.FolderService.Mount(dispatch, n.store)
	intakev1connect.IntakeService.Mount(dispatch, n.taking)
	downloadingv1connect.DownloadingService.Mount(dispatch, n.downloading)
	mediaserverv1connect.MediaServerLinkService.Mount(dispatch, n.mediaLink.Service())
	convertingv1connect.ConvertingService.Mount(dispatch, converting.Service(n.proofs))
	n.serveSystem(dispatch)
	networkv1connect.NodeNetworkService.Mount(dispatch, netfacts.NewService(n.network))
	housekeepingv1connect.HousekeepingService.Mount(dispatch, housekeeping.Service{Local: local})
	if err := errors.Join(certificates.Forget(ctx, local), artwork.Forget(ctx, local)); err != nil {
		return err
	}
	cfg := n.handoverConfig(rec.NodeID, dispatch, nil)
	cfg.Pausing, cfg.Redirecting = front.Pausing, side
	moving := handover.New(cfg)
	handoverv1connect.HandoverService.Mount(dispatch, moving.Node())
	var staged *lifecycle.Handover
	if n.handoverStart.Run == handover.RunStaged {
		staged = n.handoverOp
	}
	receiver := moving.Receiver(staged)
	n.lockstep.Handle("/", dispatch)
	changes := make(chan updates.LinkChange)
	follower := n.newFollower(controller.Key, changes)
	n.setHalf(&half{self: rec.NodeID, peers: side, dispatch: dispatch, holding: holding, serving: front, copier: copier, follower: follower, handover: moving})
	n.claimed.Go("handover", receiver.Run)
	if _, ok := side.Redirects(); ok {
		n.claimed.Go("controller change redirects", moving.Redirector().Run)
	}
	n.claimed.Go("update follow", follower.Run)
	n.claimed.Go("controller link", func(ctx context.Context) error { return n.feedController(ctx, controller.Key, changes) })
	n.claimed.Go("pairing", side.Run)
	n.claimed.Go("superseded", func(ctx context.Context) error { return side.Tell(ctx, n.cfg.Timings.Pairing.SupersededDial) })
	n.claimed.Go("serving", front.Follow)
	n.env.Test.started(Half{Link: n.link, Dispatch: dispatch, Local: local, Updating: n.updating, Handover: moving})
	return nil
}

// removed answers the Controller's removal of this Worker: the holder
// half forgets its cached intents, so its Roles stop and a later Join
// can't resume them, waits a bounded time for its Node-wide channels to
// let go, such as the network channel deleting its router mappings, and
// the Node restarts Unclaimed.
func (n *Node) removed(ctx context.Context) {
	if h := n.half.Load(); h != nil {
		ctx, cancel := context.WithTimeout(ctx, n.cfg.Timings.Role.Release)
		defer cancel()
		if err := h.holding.Reset(ctx); err != nil {
			n.log.Error("forget the removed Worker's Roles", "err", err.Error())
		}
	}
	if err := n.Restart(); err != nil {
		n.log.Error("restart the removed Worker", "err", err.Error())
	}
}

func (n *Node) mountSidecars(ctx context.Context, dispatch *rpc.Dispatch, local *storage.DB[storage.Local]) error {
	sidecars, err := storing.NewSidecars(ctx, n.store, local, n.env.DataDir.SpeechMapsDir(), n.env.Speech, n.cfg.Timings.Sidecars)
	if err != nil {
		return err
	}
	storagev1connect.SidecarService.Mount(dispatch, sidecars)
	return nil
}

// startHolding opens local.db and runs the holder half toward upstream,
// holding the half's own Roles beside every Node's, and the Node's
// Transfers engine over local.db. Its Roles call the Controller through
// dispatch. A Worker's holder hands superseded each Controller key its
// node-scope intent names as replaced. It builds the Node's network facts
// over local.db, which keeps self's router mappings, and its side of the
// relay: fromRelay is the Controller's roster check of a relay, nil on a
// Worker.
func (n *Node) startHolding(ctx context.Context, self role.NodeID, upstream role.Upstream, dispatch *rpc.Dispatch, own []role.Held, superseded func([]link.SupersededProof), fromRelay func(link.Key) (role.NodeID, bool)) (*role.Holding, *storage.DB[storage.Local], *transfers.Node, error) {
	local, err := storage.OpenLocal(ctx, n.env.DataDir.LocalDB(), localSchemas(), n.cfg.Timings.Storage, n.rootLog.With("subsystem", "storage"))
	if err != nil {
		return nil, nil, nil, err
	}
	n.claimed.OnStop("local.db", func(context.Context) error { return local.Close() })
	n.network = n.newNetwork(self, local)
	n.relayClient = relaying.NewClient(n.link, fromRelay, n.cfg.Timings.Relaying.Drain, n.network.Pick6)
	sink := relaying.NewSink(n.relayClient.Admit, n.key.Public(), relayNet{n.env.Net}, n.relayed, n.rootLog.With("subsystem", "relaying"))
	n.forwards.Store(sink)
	n.relay = n.newRelay(local, sink)
	n.claimed.OnStop("torrent resume data", n.downloads.Shutdown(local))
	copier := transfers.NewNode(transfers.NodeConfig{
		Local:     local,
		Disk:      n.disk,
		Link:      n.link,
		Sources:   opener{store: n.store, torrents: n.downloading},
		Roots:     n.store,
		Downloads: n.downloading,
		Scratch:   n.scratch,
		Timings:   n.cfg.Timings.Transfers,
		Retry:     n.cfg.Timings.Backups.WindowsRetry,
		Hooks:     n.env.Test.Transfers,
		Log:       n.rootLog.With("subsystem", "transfers"),
	})
	holding, err := role.NewHolding(ctx, role.HoldingConfig{
		Local:      local,
		Upstream:   upstream,
		Held:       slices.Concat(n.heldRoles(local, dispatch, copier), own, n.env.Test.held(local)),
		Superseded: superseded,
		Timings:    n.cfg.Timings.Role,
		Rand:       n.roleRand,
		Log:        n.rootLog.With("subsystem", "role"),
	})
	if err != nil {
		return nil, nil, nil, err
	}
	holding.SetHeld(n.updating.Held())
	n.claimed.Go("role", holding.Run)
	n.claimed.Go("role update hold", liftWakes(n.hub, func() { holding.SetHeld(n.updating.Held()) }))
	return holding, local, copier, nil
}

// setHalf records the half that started and reports the Node's host
// through it, then again at each probe.
func (n *Node) setHalf(h *half) {
	if !n.half.CompareAndSwap(nil, h) {
		panic("node: a second half started; a Node starts one, once")
	}
	n.reportHost()
	n.claimed.Go("probes", n.reprobe)
}

// serveSystem serves the Node's own system to its Controller, or to
// itself on a Controller.
func (n *Node) serveSystem(d *rpc.Dispatch) {
	systemv1connect.NodeSystemService.Mount(d, nodesystem.Serve(n.host, nodesystem.ServeTimings{
		LogPoll:       n.cfg.Timings.Link.LogPoll,
		LogArchiveTTL: n.cfg.Timings.Link.LogArchiveTTL,
	}))
}

// housekeepingSteps is Housekeeping's prunes in their units' order. The
// Grabs step runs before the Imports step, so the Imports step sees the
// Grabs it deleted.
func housekeepingSteps(registry *indexers.Indexers, servers *mediaservers.MediaServers, h *history.Service, pipeline *grabs.Grabs, found *imports.Imports, converts *conversions.Conversions, shelf *files.Files, subtitler *subtitles.Subtitles) []housekeeping.Step {
	return []housekeeping.Step{
		housekeeping.Plain("indexer-queries", "Indexer queries and sessions", tasks.Runs, registry.Prune), servers.Housekeeping(),
		h.Retention(), pipeline.Retention(), found.Retention(), converts.Retention(), shelf.Retention(), subtitler.Retention(), subtitler.MapPrune(),
	}
}

// owners is each Role's owner: the feature that keeps its work.
func owners(clients *downloadclients.Clients, servers *mediaservers.MediaServers, notes *notifications.Service) []nodes.Owner {
	return []nodes.Owner{
		indexers.SearchingOwner,
		clients.DownloadingOwner(),
		roots.StorageOwner(files.RootContents{}),
		conversions.Owner,
		subtitles.Owner,
		metadata.Owner,
		servers.Owner(),
		notes.Owner(),
		relaying.Owner,
		nodes.Unowned(role.Serving),
	}
}

// otherCopies is the bytes other owners expect on node's volume: the
// copies S48 (Moves) granted and the outputs unfinished Conversions write.
// The Conversions are made after imports, which reads them.
func otherCopies(converts **conversions.Conversions) imports.OtherCopies {
	return func(ctx context.Context, r storage.Reader[storage.Library], node role.NodeID, volume string) (int64, error) {
		moved, err := moves.OtherCopies(ctx, r, node, volume)
		if err != nil {
			return 0, err
		}
		made, err := (*converts).OutputsIn(ctx, r, node, volume)
		return moved + made, err
	}
}

// writing is which of fs a Move waits for: a Speech Map or Sidecar
// written for it, or an unfinished Conversion reading or making it.
func writing(ctx context.Context, r storage.Reader[storage.Library], fs []files.ID) (map[files.ID]bool, error) {
	out := map[files.ID]bool{}
	for _, of := range []func(context.Context, storage.Reader[storage.Library], []files.ID) (map[files.ID]bool, error){subtitles.Writing, conversions.Open} {
		busy, err := of(ctx, r, fs)
		if err != nil {
			return nil, err
		}
		for id, b := range busy {
			out[id] = out[id] || b
		}
	}
	return out, nil
}

// heldRoles is every Role this binary runs, and the Node-wide channels
// every Node holds, one held line each.
func (n *Node) heldRoles(local *storage.DB[storage.Local], dispatch *rpc.Dispatch, copier *transfers.Node) []role.Held {
	n.convert = converting.Hold(converting.HolderConfig{
		Converter: n.converter, Proofs: n.proofs, Media: n.env.Media, Probe: n.env.Probe, Seeds: seedReader{torrents: n.downloading},
		Scratch: n.scratch, Override: n.ffmpegPath,
		Local: n.store.Local, Disk: n.disk, DB: local,
		Timings: n.cfg.Timings.Converting, Log: n.rootLog.With("subsystem", "converting"),
	})
	return []role.Held{
		downloading.Def.Hold(n.downloading.Run(local, downloadingv1connect.DownloadingControlService.Call(dispatch)), n.downloading.Release),
		storing.Def.Hold(n.store.Run, n.store.Release),
		transfers.Def.Hold(copier.Run, copier.Release),
		mediaserverlink.Def.Hold(n.mediaLink.Run(local, mediaserverv1connect.MediaServerControlService.Call(dispatch)), n.mediaLink.Release),
		netmodel.Def.Hold(n.watchNetwork, n.releaseNetwork),
		converting.Def.Hold(n.convert.Run, n.convert.Release),
		relaying.Def.Hold(n.relay.Run, n.relay.Release),
	}
}

// newRelay is the half's Relaying holder, released when the Node stops
// so its listeners never outlive it.
func (n *Node) newRelay(local *storage.DB[storage.Local], sink *relaying.Sink) *relaying.Relay {
	r := relaying.NewRelay(relaying.RelayConfig{
		Link:    n.link,
		Net:     relayNet{n.env.Net},
		Self:    n.key.Public(),
		Timings: n.cfg.Timings.Relaying,
		Section: n.cfg.Relaying,
		Local:   sink,
		DB:      local,
		Log:     n.rootLog.With("subsystem", "relaying"),
	})
	n.claimed.OnStop("relay", r.Release)
	return r
}

// watchNetwork runs the network channel: the Node's network facts and its
// side of the relay, both on the Network intent.
func (n *Node) watchNetwork(ctx context.Context, h role.Holder[*netv1.Intent, *netv1.Facts, *emptypb.Empty]) error {
	var g errgroup.Group
	g.Go(func() error { return n.network.Watch(ctx, h) })
	g.Go(func() error { return n.relayClient.Watch(ctx, h) })
	return g.Wait() //nolint:wrapcheck // each run names its own failure
}

func (n *Node) releaseNetwork(ctx context.Context) error {
	return errors.Join(n.network.Release(ctx), n.relayClient.Release(ctx))
}

// relayNet is the Env's network as the relay binds it. A network with no
// UDP, as a test host's, refuses UDP listeners.
type relayNet struct{ link.Network }

func (r relayNet) ListenPacket(network, address string) (net.PacketConn, error) {
	if p, ok := r.Network.(interface {
		ListenPacket(network, address string) (net.PacketConn, error)
	}); ok {
		return p.ListenPacket(network, address)
	}
	return nil, &net.OpError{Op: "listen", Net: network, Err: errors.ErrUnsupported}
}

// relayFigures is what a Relay Node forwards now, summed over its forwards.
func relayFigures(f *relayingv1.Facts, ok bool) (nodes.RelayFigures, bool) {
	var out nodes.RelayFigures
	for _, l := range f.GetLive() {
		out.Open += int(l.GetOpen())
		out.InBps += l.GetInBps()
		out.OutBps += l.GetOutBps()
	}
	return out, ok
}

// relayOutage is the Relay Node while it is lapsed, so its Nodes item is
// raised.
func relayOutage(side *nodes.Service, reach *reachability.Reachability) (home.RelayOutage, bool) {
	who := side.Who(role.Relaying)
	for _, id := range who.Holding() {
		if who.Lapsed(id) {
			return home.RelayOutage{Node: id, Name: side.Name(id), Routes: reach.RoutesThrough(id)}, true
		}
	}
	return home.RelayOutage{}, false
}

// lateRelays is the Relaying Control as reachability reads its facts,
// made after reachability.
type lateRelays struct{ c **relaying.Control }

func (l lateRelays) Live(node role.NodeID) (reachability.RelayLive, bool) { return (*l.c).Live(node) }

// newMediaLink is the half's Media Server link holder.
func (n *Node) newMediaLink() *mediaserverlink.Link {
	return mediaserverlink.NewLink(mediaserverlink.Config{
		Kinds:   mediaserverlink.Kinds,
		HTTP:    n.httpClient(n.env.Net.DialContext),
		Timings: n.cfg.Timings.MediaServers,
		Log:     n.rootLog.With("subsystem", "media server link"),
	})
}

// claimPeers is how the link treats peers: as the half that started does,
// and refusing every one while the Node is Unclaimed.
type claimPeers struct{ n *Node }

// Admit is the half's answer, or Pinned for a key the Relaying holder's
// intent admits, so a Node it relays for may splice through it.
func (p claimPeers) Admit(key link.Key) link.Admission {
	h := p.n.half.Load()
	if h == nil {
		return link.Refused{}
	}
	a := h.peers.Admit(key)
	if _, refused := a.(link.Refused); refused && p.n.relay.Admit(key) {
		return link.Pinned{}
	}
	return a
}

// claimForwards hands Forward streams to the running half's sink, and
// resets them before a half runs.
type claimForwards struct{ n *Node }

func (c claimForwards) serve(peer link.Key, s link.Stream) {
	if sink := c.n.forwards.Load(); sink != nil {
		sink.Serve(peer, s)
		return
	}
	_ = s.Reset()
}

func (p claimPeers) Pair(ctx context.Context, peer link.Key, req *linkv1.PairRequest) (*linkv1.PairResponse, error) {
	if h := p.n.half.Load(); h != nil {
		return h.peers.Pair(ctx, peer, req)
	}
	return notAController(), nil
}

func (p claimPeers) Told(from link.Key, s link.Superseded) {
	if h := p.n.half.Load(); h != nil {
		h.peers.Told(from, s)
	}
}

func (p claimPeers) Redirected(from link.Key, r link.Redirect) {
	if h := p.n.half.Load(); h != nil {
		h.peers.Redirected(from, r)
	}
}

// Unknown is link.Config.Unknown: a Controller lists each Node it
// doesn't know that says Hello, for the Reconciling page.
func (p claimPeers) Unknown(key link.Key, peer link.NodeInfo, from netip.AddrPort) {
	if h := p.n.half.Load(); h != nil && h.nodes != nil {
		h.nodes.Unknown(key, peer, from)
	}
}

// claimStreams serves Serve streams from a Node that serves on the
// Controller, and resets them on any other Node.
type claimStreams struct{ n *Node }

func (c claimStreams) serve(peer link.Key, s link.Stream) {
	if h := c.n.half.Load(); h != nil && h.nodes != nil {
		if id, ok := h.nodes.NodeOf(peer); ok && h.nodes.Serves(role.Serving, id) {
			c.n.served.Offer(id, s)
			return
		}
	}
	_ = s.Reset()
}

// servingWorker is the Worker half's Serving, nil on any other Node.
func (n *Node) servingWorker() *serving.Worker {
	if h := n.half.Load(); h != nil {
		return h.serving
	}
	return nil
}

// claimLanes serves lanes, and route 3's Transfer streams, with the
// half's Transfers engine, and refuses them while the Node is Unclaimed.
type claimLanes struct{ n *Node }

func (c claimLanes) copier() *transfers.Node {
	if h := c.n.half.Load(); h != nil {
		return h.copier
	}
	return nil
}

func (c claimLanes) Admit(key link.Key) bool {
	t := c.copier()
	return t != nil && t.Admit(key)
}

func (c claimLanes) Serve(ctx context.Context, key link.Key, conn net.Conn) {
	if t := c.copier(); t != nil {
		t.Serve(ctx, key, conn)
	}
}

func (c claimLanes) stream(key link.Key, s link.Stream) {
	if t := c.copier(); t != nil {
		t.ServeStream(key, s)
		return
	}
	_ = s.Reset()
}

func notAController() *linkv1.PairResponse {
	return &linkv1.PairResponse{Outcome: &linkv1.PairResponse_Refused{Refused: &linkv1.Refused{Reason: linkv1.RefusedReason_REFUSED_REASON_NOT_A_CONTROLLER}}}
}

func metainfoOn(ctx context.Context, cluster *rpc.Cluster, node role.NodeID, hash bencode.InfoHash, client *downloadclients.ClientID) ([]byte, error) {
	req := &dlv1.MetainfoRequest{InfoHash: hash[:]}
	if client != nil {
		req.ClientId = client.Bytes()
	}
	res, err := downloadingv1connect.DownloadingService.On(cluster, node).Metainfo(ctx, req)
	return res.GetMetainfo(), err
}

func lookOn(ctx context.Context, cluster *rpc.Cluster, node role.NodeID, folder string, looked []downloadclients.LookFile) ([]bool, error) {
	req := &dlv1.LookRequest{Folder: folder, Entries: make([]*dlv1.LookEntry, len(looked))}
	for i, f := range looked {
		req.Entries[i] = &dlv1.LookEntry{Name: f.Name, Size: f.Size}
	}
	res, err := downloadingv1connect.DownloadingService.On(cluster, node).Look(ctx, req)
	return res.GetFound(), err
}

// opener serves a Transfer's sources on this Node: a library file from
// the root that holds it, read even while the Node drains its Storage,
// and every other source from its Download Client.
type opener struct {
	store    *storing.Store
	torrents transfers.Opener
}

func (o opener) Open(ref source.Ref) (string, error) {
	lib, ok := ref.(source.Library)
	if !ok {
		return o.torrents.Open(ref)
	}
	rel, err := storing.ParseRel(lib.Rel)
	if err != nil {
		return "", &source.Absent{Reason: source.Gone, Detail: err.Error()}
	}
	root, err := storage.UUIDFromBytes(lib.Root[:])
	if err != nil {
		return "", err
	}
	return o.store.OpenLibrary(context.Background(), root, rel)
}

// rootBusy is what uses root: the open Moves naming it, the unfinished
// Imports into it and the live Transfers into or out of it.
func rootBusy(ctx context.Context, r storage.Reader[storage.Library], root roots.ID) (roots.Busy, error) {
	movesIn, err := moves.Busy(ctx, r, root)
	if err != nil {
		return roots.Busy{}, err
	}
	importsIn, err := imports.RootImports{}.Into(ctx, r, root, nil)
	if err != nil {
		return roots.Busy{}, err
	}
	transfersIn, err := transfers.UsingRoot(ctx, r, root)
	if err != nil {
		return roots.Busy{}, err
	}
	return roots.Busy{Moves: int(movesIn), Imports: int(importsIn), Transfers: transfersIn}, nil
}

// deriveConversions derives a Converting intent, which asks nothing of a
// Node until the Controller's Conversions are built.
func deriveConversions(built *atomic.Pointer[conversions.Conversions]) func(context.Context, storage.Reader[storage.Library], role.NodeID) (*cv1.Intent, error) {
	return func(ctx context.Context, r storage.Reader[storage.Library], id role.NodeID) (*cv1.Intent, error) {
		c := built.Load()
		if c == nil {
			return &cv1.Intent{}, nil
		}
		return c.Derive(ctx, r, id)
	}
}

func notedConversions(built *atomic.Pointer[conversions.Conversions], id role.NodeID, scope string) {
	if c := built.Load(); c != nil {
		c.Noted(id, scope)
	}
}

// claimUpdates serves UpdateService on a Controller, recording the build
// each caller's Hello reported first, and answers Unimplemented on any
// other Node.
type claimUpdates struct{ n *Node }

func (c claimUpdates) handler(ctx context.Context) (linkv1connect.UpdateServiceHandler, error) {
	h := c.n.half.Load()
	if h == nil || h.updates == nil {
		return linkv1connect.UnimplementedUpdateServiceHandler{}, nil
	}
	id, known := h.nodes.Caller(ctx)
	info, said := link.PeerInfoOf(ctx)
	if known && said {
		if err := h.updates.NodeBuilt(ctx, id, updates.BuildOf(info.Version, info.OS, info.Arch, info.InstallKind)); err != nil {
			return nil, err
		}
	}
	return h.updates.Service(), nil
}

func (c claimUpdates) GetManifest(ctx context.Context, req *linkv1.GetManifestRequest) (*linkv1.GetManifestResponse, error) {
	h, err := c.handler(ctx)
	if err != nil {
		return nil, err
	}
	return h.GetManifest(ctx, req)
}

func (c claimUpdates) FetchArtifact(ctx context.Context, req *linkv1.FetchArtifactRequest, out linkv1connect.UpdateServiceFetchArtifactServerStream) error {
	h := c.n.half.Load()
	if h == nil || h.updates == nil {
		return linkv1connect.UnimplementedUpdateServiceHandler{}.FetchArtifact(ctx, req, out)
	}
	return h.updates.Service().FetchArtifact(ctx, req, out)
}

// recordBuilds stores each Node's build on every Live change (R16).
func (n *Node) recordBuilds(ctx context.Context, roster *nodes.Service, u *updates.Updates) error {
	for c := range n.link.Subscribe(ctx) {
		up, isLive := c.State.(link.Live)
		id, known := roster.NodeOf(c.Key)
		if !isLive || !known {
			continue
		}
		if err := u.NodeBuilt(ctx, id, updates.BuildOf(up.Peer.Version, up.Peer.OS, up.Peer.Arch, up.Peer.InstallKind)); err != nil && ctx.Err() == nil {
			n.log.Error("SlipStream couldn't record a Node's version", "err", err.Error())
		}
	}
	return nil
}

// newFollower is the Worker's Follower over the Controller key's link
// changes.
func (n *Node) newFollower(controller link.Key, changes <-chan updates.LinkChange) *updates.Follower {
	trust, err := updates.NewTrust(n.cfg.Updates.ExtraKey)
	if err != nil {
		panic("node: the extra key was read at start: " + err.Error())
	}
	return updates.NewFollower(updates.FollowConfig{
		Client:     n.link.UpdateClient(controller),
		Changes:    changes,
		Dir:        n.lifecycleDir(),
		State:      n.stateFile(),
		Cache:      n.updatesCache(),
		Trust:      trust,
		Self:       n.self(),
		Install:    n.env.Install,
		Layout:     n.env.Layout,
		Mode:       n.updateMode(),
		Supervisor: n.env.Supervisor,
		Gate:       n.updating,
		Running:    n.convert.Running,
		Volume:     n.store.Volume,
		Swap:       n.swapForUpdate,
		Previous:   n.awaitRestartOf,
		Timings:    n.cfg.Timings.Updates,
		Clock:      time.Now,
		Log:        n.rootLog.With("subsystem", "updates"),
	})
}

// feedController sends the Controller key's link state now, then each
// change to it.
func (n *Node) feedController(ctx context.Context, controller link.Key, out chan<- updates.LinkChange) error {
	changes := n.link.Subscribe(ctx)
	send := func(st link.State) bool {
		select {
		case out <- linkChangeOf(st):
			return true
		case <-ctx.Done():
			return false
		}
	}
	if !send(n.link.State(controller)) {
		return nil
	}
	for c := range changes {
		if c.Key == controller && !send(c.State) {
			return nil
		}
	}
	return nil
}

func linkChangeOf(s link.State) updates.LinkChange {
	up, isLive := s.(link.Live)
	return updates.LinkChange{Live: isLive, Matched: up.Matched, PeerVersion: up.Peer.Version}
}

// openIn is the Media Servers' Open in, or Test.OpenIn in its place.
func (n *Node) openIn(servers *mediaservers.MediaServers) func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]mediaservers.OpenIn, error) {
	if n.env.Test.OpenIn != nil {
		return n.env.Test.OpenIn
	}
	return servers.OpenInFor
}

// noticeOpenIns is the Media Servers' "Open in" buttons as a notice
// words them.
func noticeOpenIns(openIn func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]mediaservers.OpenIn, error)) func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]entry.OpenIn, error) {
	return func(ctx context.Context, who identity.AccountID, w works.WorkID) ([]entry.OpenIn, error) {
		links, err := openIn(ctx, who, w)
		out := make([]entry.OpenIn, len(links))
		for i, l := range links {
			out[i] = entry.OpenIn{App: l.Label, URL: l.URL}
		}
		return out, err
	}
}

// requestOpenIns is links as requests words them.
func requestOpenIns(links []mediaservers.OpenIn) []requests.OpenIn {
	out := make([]requests.OpenIn, len(links))
	for i, l := range links {
		out[i] = requests.OpenIn{Server: l.Name, App: l.Label, URL: l.URL}
	}
	return out
}
