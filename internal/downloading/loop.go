package downloading

import (
	"context"
	"errors"
	"maps"
	"net/netip"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/internal/backoff"
	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/downloading/internal/announce"
	"github.com/jatassi/slipstream/internal/downloading/internal/arrival"
	"github.com/jatassi/slipstream/internal/downloading/internal/db"
	"github.com/jatassi/slipstream/internal/downloading/internal/plan"
	"github.com/jatassi/slipstream/internal/magnet"
	dlv1 "github.com/jatassi/slipstream/internal/pb/slipstream/downloading/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/torrent/engine"
)

// attached is one run of the Role: Loop reports through it and fetches
// with it until it detaches.
type attached struct {
	ctx context.Context
	h   Holder
	ctl Control
}

// loop is Loop's state. Only Loop's goroutine touches it.
type loop struct {
	c        *Client
	eng      engine.Engine
	ledger   *announce.Ledger
	torrents map[bencode.InfoHash]*torrent
	byHandle map[engine.Handle]*torrent
	searches map[bencode.InfoHash]*search
	searchOf map[engine.Handle]*search

	run   *attached
	local *storage.DB[storage.Local]
	// intended is set at the first intent and stays through a release.
	intended bool
	// rows is the local rows, read when the first run attaches.
	rows   map[bencode.InfoHash]db.DownloadingTorrent
	intent role.Snapshot[*dlv1.Intent]

	// parted are the confirmations to report, in order.
	parted []*dlv1.Parted
	// saving is the torrents whose resume data a shutdown waits for.
	saving map[engine.Handle]bool
	saved  chan struct{}
	// resync is set once the engine dropped events, until the next
	// Updates carries every torrent.
	resync  bool
	version engine.Version
	listen  listener
	// sentFacts is nil until facts go to a run.
	sentFacts *dlv1.Facts
	wake      *time.Timer
	watching  watching
	// limits is what the engine was last configured with, nil before the
	// first intent.
	limits *engine.Limits
	disk   disk
}

// disk is what the client knows of its downloads folder's volume.
type disk struct {
	// volume is the latest sample, nil before the first.
	volume *storing.Volume
	// every is the intent's cadence, and tick its ticker's channel.
	every    time.Duration
	ticker   *time.Ticker
	tick     <-chan time.Time
	sampling bool
	// full is the latest out-of-space file error, nil before one.
	full *outOfSpace
}

// outOfSpace is a download's file error out of space. The downloads it
// paused may resume once a sample shows more free than the first sample
// after it.
type outOfSpace struct {
	at      time.Time
	free    int64
	sampled bool
}

// listener is what the client knows of its listen port.
type listener struct {
	// bound is where the engine listens, zero while it doesn't, and err
	// why it doesn't.
	bound netip.AddrPort
	err   string
	// last is the last address the engine listened on: incomingAt, the
	// first incoming peer that proved the port reachable, holds for it.
	last       netip.AddrPort
	incomingAt time.Time
}

// torrent is one torrent of the intent or the discards, or one the
// client holds that neither lists.
type torrent struct {
	plan.Torrent
	id     storage.UUID
	handle engine.Handle
	folder string
	// status is the engine's latest, from Updates, and statusAt when it
	// came. Paused stops its clocks where they ran on to, so the paused
	// torrent's report counts up to its pause.
	status   engine.Status
	statusAt time.Time
	trackers []engine.Tracker
	// replied is each tracker that answered since the last TrackerList,
	// with when.
	replied map[int]time.Time
	state   plan.State
	// resuming is a Resume the engine has yet to show by Resumed or a
	// running status: a paused status may be from before it.
	resuming bool
	// failed is the engine's error text, "" while it holds the torrent.
	// It is kept in the local row, so a restart keeps the torrent failed
	// and out of the plan until the Admin's Retry.
	failed string
	// retried is the intent's Retry the torrent last acted on, in unix
	// milliseconds, 0 for none.
	retried int64
	// fault is the release fault recorded on the torrent, nil for none.
	fault *dlv1.Fault
	// freed is the bytes its removal deletes.
	freed int64
	// announced is the seed time its trackers credited it, counted on from
	// the local row or the Controller's baseline.
	announced      time.Duration
	fetching       bool
	fetches        int
	retryAt        time.Time
	sent           *dlv1.TorrentReport
	sentFolder     bool
	sentCompletion bool
	sentTotals     *dlv1.TotalsRow
	listed         bool
	// ask is a Move's open start ask, nil for none, and watch a Move
	// watching its announces.
	ask   *arrival.Ask
	watch bool
}

// Loop is the client's actor: it reads the engine's events and every
// request until the engine closes or ctx ends.
func (c *Client) Loop(ctx context.Context) error {
	defer close(c.stopped)
	t := c.cfg.Timings
	l := &loop{
		c: c, eng: c.cfg.Engine, ledger: announce.New(c.cfg.Rand, t.AnnounceJitter, t.AnnounceFloor),
		torrents: map[bencode.InfoHash]*torrent{}, byHandle: map[engine.Handle]*torrent{},
		searches: map[bencode.InfoHash]*search{}, searchOf: map[engine.Handle]*search{},
		wake: time.NewTimer(time.Hour), version: c.cfg.Engine.Version(), watching: newWatching(),
	}
	l.listened()
	defer l.wake.Stop()
	defer l.watching.timer.Stop()
	defer l.stopSampling()
	facts, resume, totals := time.NewTicker(t.Facts), time.NewTicker(t.ResumeSave), time.NewTicker(t.TotalsReport)
	defer facts.Stop()
	defer resume.Stop()
	defer totals.Stop()
	events := l.eng.Events()
	for {
		select {
		case ev, ok := <-events:
			if !ok {
				return nil
			}
			l.event(ev)
			for drained := false; !drained; {
				select {
				case ev, ok := <-events:
					if !ok {
						return nil
					}
					l.event(ev)
				default:
					drained = true
				}
			}
		case f := <-c.in:
			f(l)
		case <-facts.C:
			l.tick()
		case <-resume.C:
			l.saveResume(func(t *torrent) bool { return t.status.NeedSave })
		case <-totals.C:
			l.sendTotals(time.Now())
		case <-l.watching.timer.C:
			l.takeSample()
		case <-l.disk.tick:
			l.sampleVolume()
		case <-l.wake.C:
		case <-ctx.Done():
			return nil
		}
		l.settle(time.Now())
	}
}

func (l *loop) facts() *dlv1.Facts {
	f := &dlv1.Facts{
		Libtorrent: l.version.Libtorrent, PeerIdPrefix: l.version.PeerIDPrefix, UserAgent: l.version.UserAgent,
		Listen: l.c.cfg.Listen.String(), ListenError: l.listen.err,
	}
	if l.listen.bound.IsValid() {
		f.Bound = l.listen.bound.String()
	}
	if !l.listen.incomingAt.IsZero() {
		f.IncomingAtUnixMs = l.listen.incomingAt.UnixMilli()
	}
	if v := l.disk.volume; v != nil {
		f.Downloads = &dlv1.Volume{Mount: v.Mount, Name: v.Name, Total: v.Total, Free: v.Free, SampledAtUnixMs: v.SampledAt.UnixMilli()}
	}
	return f
}

func (l *loop) sendFacts() {
	if f := l.facts(); l.run != nil && !proto.Equal(f, l.sentFacts) {
		l.run.h.SetFacts(f)
		l.sentFacts = f
	}
}

// cadence samples the downloads volume at once and then every d.
func (l *loop) cadence(d time.Duration) {
	if d == l.disk.every {
		return
	}
	l.stopSampling()
	l.disk.every, l.disk.ticker = d, time.NewTicker(d)
	l.disk.tick = l.disk.ticker.C
	l.sampleVolume()
}

func (l *loop) stopSampling() {
	if l.disk.ticker != nil {
		l.disk.ticker.Stop()
	}
	l.disk.every, l.disk.ticker, l.disk.tick = 0, nil, nil
}

// sampleVolume reads the downloads folder's volume off Loop, one read at
// a time.
func (l *loop) sampleVolume() {
	if l.disk.sampling {
		return
	}
	l.disk.sampling = true
	c := l.c
	go func() {
		v, err := c.volume(context.Background())
		c.send(func(l *loop) {
			l.disk.sampling = false
			if err != nil {
				c.cfg.Log.Warn("sample the downloads folder's volume", "err", err.Error())
				return
			}
			l.sampled(v)
		})
	}()
}

// sampled keeps v unless an earlier read is late, and sends the facts.
func (l *loop) sampled(v storing.Volume) {
	if l.disk.volume != nil && v.SampledAt.Before(l.disk.volume.SampledAt) {
		return
	}
	l.disk.volume = &v
	if f := l.disk.full; f != nil && !f.sampled && !v.SampledAt.Before(f.at) {
		f.free, f.sampled = v.Free, true
	}
	l.sendFacts()
}

func (l *loop) diskRecovered() bool {
	f := l.disk.full
	return f != nil && f.sampled && l.disk.volume.Free > f.free
}

// listened reads where the engine listens. A listener that moved, as one
// on an unspecified address does with the default route, proves nothing
// until a peer connects in to it.
func (l *loop) listened() {
	addr, err := l.eng.ListenAddr()
	switch {
	case err == nil:
		moved := addr != l.listen.last
		l.listen.bound, l.listen.last, l.listen.err = addr, addr, ""
		if moved {
			l.listen.incomingAt = time.Time{}
			l.configure()
		}
	case errors.Is(err, engine.ErrNotListening):
		l.listen.bound = netip.AddrPort{}
	case !errors.Is(err, engine.ErrClosed):
		l.c.cfg.Log.Warn("read where the torrent engine listens", "err", err.Error())
	}
}

// incoming notes a peer that connected in. The first that proves the port
// reachable ends the watch for incoming peers while the engine listens
// where it does.
func (l *loop) incoming(from netip.Addr) {
	if !l.listen.incomingAt.IsZero() || !l.c.cfg.ProvesPort(from) {
		return
	}
	l.listen.incomingAt = time.Now()
	l.c.cfg.Log.Info("A peer from the internet connected to the torrent listen port, so the port is reachable", "listen", l.listen.bound.String())
	l.configure()
}

func (l *loop) attach(run *attached, local *storage.DB[storage.Local]) {
	l.run, l.local = run, local
	if l.rows == nil {
		rows, err := db.New(local).ListTorrents(run.ctx)
		if err != nil {
			l.c.cfg.Log.Error("read the torrents this Node holds", "err", err.Error())
		}
		l.rows = map[bencode.InfoHash]db.DownloadingTorrent{}
		for _, r := range rows {
			l.rows[bencode.InfoHash(r.InfoHash)] = r
		}
	}
	l.sentFacts = l.facts()
	run.h.SetFacts(l.sentFacts)
}

func (l *loop) detach(run *attached) {
	if l.run == run {
		l.run = nil
	}
}

// snapshot brings the torrents in line with s's lists: each listed one is
// held, added back from its resume data when the Node has any; each held
// one neither lists is discarded with its files kept. Under keep_all every
// torrent is kept and each one the Node holds resume data for is added
// back, and the discards are ignored; keep_hashes keeps its torrents the
// same way. pause_all keeps and pauses every torrent.
func (l *loop) snapshot(s role.Snapshot[*dlv1.Intent]) {
	l.intent, l.intended = s, true
	l.configure()
	l.cadence(time.Duration(s.Intent.GetSampleEverySeconds()) * time.Second)
	in := s.Intent
	keepAll, pauseAll := in.GetKeepAll() || in.GetPauseAll(), in.GetPauseAll()
	for _, t := range l.torrents {
		t.listed = false
	}
	now := time.Now()
	for _, it := range in.GetTorrents() {
		t := l.list(it.GetId(), it.GetInfoHash(), it)
		t.Order, t.Paused, t.Discard = it.GetOrder(), it.GetWanted() == dlv1.Wanted_WANTED_PAUSED, plan.Kept
		t.ask, t.watch = arrival.Of(t.ask, it, l.c.cfg.Timings.ReplyWait, now), it.GetWatchAnnounce()
		if at := it.GetRetryAtUnixMs(); at > t.retried {
			l.retry(t, at)
		}
	}
	if !keepAll {
		l.discards(in.GetDiscards())
	}
	kept := l.kept(in, keepAll)
	for _, t := range l.torrents {
		switch {
		case t.listed && t.Discard != plan.Kept:
		case t.listed, keepAll || kept[t.Hash]:
			if t.Phase != plan.Parting {
				t.Discard = plan.Kept
			}
			t.Paused = pauseAll || t.listed && t.Paused
		case t.Discard == plan.Kept:
			t.Discard = plan.KeepFiles
		}
	}
}

func (l *loop) discards(ds []*dlv1.Discard) {
	for _, d := range ds {
		t := l.list(d.GetId(), d.GetInfoHash(), nil)
		t.Discard = plan.KeepFiles
		if d.GetDeleteFiles() {
			t.Discard = plan.DeleteFiles
		}
	}
}

// kept is every hash in's keep_hashes names, and under keep_all every one
// the Node keeps a row for, each added back from its resume data.
func (l *loop) kept(in *dlv1.Intent, keepAll bool) map[bencode.InfoHash]bool {
	kept := map[bencode.InfoHash]bool{}
	for _, h := range in.GetKeepHashes() {
		kept[bencode.InfoHash(h)] = true
	}
	if keepAll {
		for h := range l.rows {
			kept[h] = true
		}
	}
	for h := range kept {
		l.keep(h)
	}
	return kept
}

// keep adds h back from its resume data when no list names it, so a
// torrent the Node keeps seeds. A torrent it holds no resume data for
// stays a row only.
func (l *loop) keep(h bencode.InfoHash) {
	if l.torrents[h] != nil {
		return
	}
	t := &torrent{Torrent: plan.Torrent{Hash: h, Phase: plan.Fetching}, replied: map[int]time.Time{}}
	if l.addFromResume(t) {
		l.torrents[h] = t
	}
}

// configure applies the intent's settings to the engine when they changed,
// and watches incoming peers until one proves the listen port.
func (l *loop) configure() {
	if l.intent.Intent == nil {
		return
	}
	s := l.intent.Intent.GetSettings()
	limits := engine.Limits{
		DownloadLimit: s.GetDownloadLimit(), UploadLimit: s.GetUploadLimit(),
		Connections: int(s.GetConnections()), UTP: s.GetUtp(), DHT: s.GetDht() && l.discovering(),
		WatchIncoming: l.listen.incomingAt.IsZero(),
	}
	if l.limits != nil && *l.limits == limits {
		return
	}
	if err := l.eng.Configure(limits); err != nil {
		l.c.cfg.Log.Warn("apply the client's settings", "err", err.Error())
		return
	}
	l.limits = &limits
}

// discovering reports whether the engine holds a torrent or a search
// that may use the DHT, which runs only then.
func (l *loop) discovering() bool {
	for _, t := range l.torrents {
		if t.handle != 0 && mayDiscover(withInfo{private: t.Private}) {
			return true
		}
	}
	for _, s := range l.searches {
		if s.handle != 0 && s.discover {
			return true
		}
	}
	return false
}

// privacy is what the client knows of whether a torrent is private.
type privacy interface{ privacy() }

type (
	// withInfo is a torrent whose info dictionary the client has.
	withInfo struct{ private bool }
	// fromLink is a magnet link's torrent before its metadata arrives.
	fromLink struct{ link magnet.Link }
)

func (withInfo) privacy() {}
func (fromLink) privacy() {}

// mayDiscover is the one privacy rule: whether a torrent may find peers
// through the DHT and peer exchange. A torrent whose info dictionary the
// client has may unless it's private. A magnet link's torrent before its
// metadata arrives may only when the link names no tracker, as a private
// tracker's magnet link names its tracker.
func mayDiscover(p privacy) bool {
	switch p := p.(type) {
	case withInfo:
		return !p.private
	case fromLink:
		return len(p.link.Trackers) == 0
	}
	panic("downloading: unknown privacy")
}

func (l *loop) list(id, hash []byte, it *dlv1.Torrent) *torrent {
	h := bencode.InfoHash(hash)
	t := l.torrents[h]
	if t == nil {
		t = &torrent{Torrent: plan.Torrent{Hash: h, Phase: plan.Fetching}, replied: map[int]time.Time{}}
		if f := l.rows[h].Failed; f != nil {
			t.failed = *f
		}
		l.torrents[h] = t
		t.ask = arrival.Of(nil, it, l.c.cfg.Timings.ReplyWait, time.Now())
		l.addFromResume(t)
	}
	t.listed = true
	if u, err := storage.UUIDFromBytes(id); err == nil && u != t.id {
		t.id, t.sent, t.sentFolder, t.sentCompletion, t.sentTotals, t.fault = u, nil, false, false, nil, nil
	}
	return t
}

// addFromResume adds t back from the resume data the Node holds, its
// start spread over Timings.StartSpread unless it carries a start ask, and
// reports whether it did.
func (l *loop) addFromResume(t *torrent) bool {
	row, ok := l.rows[t.Hash]
	if !ok || row.Resume == nil {
		return false
	}
	handle, err := l.eng.Add(engine.AddParams{Resume: row.Resume, SavePath: row.SaveFolder, Discover: mayDiscover(withInfo{private: row.Private})})
	if err != nil {
		l.c.cfg.Log.Warn("can't add a torrent from its resume data, so the Node fetches it again", "info_hash", t.Hash.String(), "err", err.Error())
		return false
	}
	// A start ask is due inside its window, which the spread could outlast.
	if t.ask == nil {
		spread := l.c.cfg.Timings.StartSpread
		t.NotBefore = time.Now().Add(time.Duration(l.c.cfg.Rand.Int64N(int64(spread) + 1)))
	}
	t.Private, t.folder, t.announced = row.Private, row.SaveFolder, time.Duration(row.AnnouncedSeconds)*time.Second
	l.added(t, handle)
	return true
}

func (l *loop) added(t *torrent, handle engine.Handle) {
	t.handle, t.Phase = handle, plan.Added
	l.byHandle[handle] = t
	l.call(t, "list a torrent's trackers", l.eng.PostTrackers(handle))
}

func (l *loop) fetched(t *torrent, res *dlv1.TorrentResponse, err error) {
	t.fetching = false
	if l.torrents[t.Hash] != t || t.Phase != plan.Fetching {
		return
	}
	if err != nil {
		t.retryAt = time.Now().Add(backoff.Delay(l.c.cfg.RetryMin, l.c.cfg.RetryMax, t.fetches, l.c.cfg.Rand))
		t.fetches++
		return
	}
	t.fetches = 0
	m, err := bencode.DecodeMetainfo(res.GetMetainfo())
	if err != nil {
		l.fail(t, err, time.Now())
		return
	}
	t.Private, t.folder = m.Info.Private, res.GetSaveFolder()
	seed := res.GetSeedMode()
	if t.folder == "" {
		t.folder = builtinFolder(l.c.cfg.Dir, res.GetContentType(), t.Hash)
	}
	b := res.GetBaseline()
	var announced int64
	err = l.local.Write(context.Background(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		var err error
		announced, err = db.New(tx).PutTorrent(ctx, db.PutTorrentParams{
			InfoHash: t.Hash[:], SaveFolder: t.folder, Private: t.Private, AnnouncedSeconds: b.GetAnnouncedSeconds(),
		})
		return err
	})
	if err != nil {
		l.c.cfg.Log.Error("record a torrent the Node holds", "info_hash", t.Hash.String(), "err", err.Error())
		return
	}
	t.announced = time.Duration(announced) * time.Second
	handle, err := l.eng.Add(engine.AddParams{
		Metainfo: res.GetMetainfo(), SavePath: t.folder, Discover: mayDiscover(withInfo{private: t.Private}), SeedMode: seed,
		Baseline: engine.Totals{
			Uploaded: b.GetUploaded(), Downloaded: b.GetDownloaded(),
			Active: time.Duration(b.GetActiveSeconds()) * time.Second, Seeding: time.Duration(b.GetSeedingSeconds()) * time.Second,
		},
	})
	if err != nil {
		l.fail(t, err, time.Now())
		return
	}
	t.NeedsCheck = !seed
	t.sentTotals = &dlv1.TotalsRow{
		Id: t.id.Bytes(), Uploaded: b.GetUploaded(), Downloaded: b.GetDownloaded(),
		ActiveSeconds: b.GetActiveSeconds(), SeedingSeconds: b.GetSeedingSeconds(), AnnouncedSeconds: b.GetAnnouncedSeconds(),
	}
	l.added(t, handle)
	l.call(t, "save a torrent's resume data", l.eng.SaveResume(handle))
}

func (l *loop) settle(now time.Time) {
	if l.intent.Intent != nil {
		l.decide(now)
		l.noPayload(now)
		l.settleSearches(now)
		l.configure()
	}
	l.report(now)
	l.publish()
}

func (l *loop) decide(now time.Time) {
	settings := l.intent.Intent.GetSettings()
	node := plan.Node{
		ActiveDownloads: int(settings.GetActiveDownloads()),
		ActiveChecks:    int(settings.GetActiveChecks()),
		StalledAfter:    time.Duration(settings.GetStalledAfterSeconds()) * time.Second,
		Live:            l.intent.Standing == role.Live,
		Draining:        l.intent.Draining || l.intent.Held,
		HoldDownloads:   l.intent.Intent.GetHoldDownloads(),
		DiskRecovered:   l.diskRecovered(),
	}
	var wake time.Time
	ts := make([]plan.Torrent, 0, len(l.torrents))
	for _, t := range l.torrents {
		wake = earliest(wake, t.ask.Tick(now))
		t.Paused = t.Paused || t.ask.Held()
		if t.failed == "" || t.Discard != plan.Kept {
			ts = append(ts, t.Torrent)
		}
	}
	p := plan.Decide(ts, node, l.ledger, now)
	for _, t := range l.torrents {
		t.state = p.States[t.Hash]
	}
	wake = earliest(wake, p.Wake)
	for _, cmd := range p.Commands {
		wake = earliest(wake, l.do(cmd, now))
	}
	if !wake.IsZero() {
		l.wake.Reset(max(wake.Sub(now), 0))
	}
}

// do runs one command, and answers when to decide again for a fetch that
// backs off.
func (l *loop) do(cmd plan.Command, now time.Time) time.Time {
	switch cmd := cmd.(type) {
	case plan.Fetch:
		return l.fetch(l.torrents[cmd.Hash], now)
	case plan.Resume:
		t := l.torrents[cmd.Hash]
		t.Phase, t.Resumed, t.DiskFull, t.resuming = plan.Running, now, false, true
		t.ask.Start(now)
		l.call(t, "resume a torrent", l.eng.Resume(t.handle))
	case plan.Pause:
		t := l.torrents[cmd.Hash]
		t.Phase = plan.Pausing
		l.call(t, "pause a torrent", l.eng.Pause(t.handle))
	case plan.Recheck:
		t := l.torrents[cmd.Hash]
		t.Phase = plan.Checking
		l.call(t, "check a torrent's files", l.eng.Recheck(t.handle))
	case plan.Remove:
		t := l.torrents[cmd.Hash]
		t.Phase = plan.Parting
		if cmd.DeleteFiles {
			t.freed = l.copyOf(t, t.id.Bytes()).frees().GetBytes()
		}
		l.publish()
		l.call(t, "remove a torrent", l.eng.Remove(t.handle, cmd.DeleteFiles))
	case plan.Parted:
		l.part(l.torrents[cmd.Hash])
	}
	return time.Time{}
}

func (l *loop) fetch(t *torrent, now time.Time) time.Time {
	if t.fetching || l.run == nil || l.yield(t.Hash) {
		return time.Time{}
	}
	if now.Before(t.retryAt) {
		return t.retryAt
	}
	t.fetching = true
	run, id := l.run, t.id
	go func() {
		res, err := run.ctl.Torrent(run.ctx, &dlv1.TorrentRequest{Id: id.Bytes()})
		l.c.send(func(l *loop) { l.fetched(t, res, err) })
	}()
	return time.Time{}
}

func (l *loop) part(t *torrent) {
	if t.listed {
		l.parted = append(l.parted, &dlv1.Parted{Id: t.id.Bytes(), Freed: t.freed})
	}
	delete(l.torrents, t.Hash)
	delete(l.byHandle, t.handle)
	delete(l.rows, t.Hash)
	l.ledger.Forget(t.Hash)
	err := l.local.Write(context.Background(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).DeleteTorrent(ctx, t.Hash[:])
	})
	if err != nil {
		l.c.cfg.Log.Error("forget a torrent the Node let go", "info_hash", t.Hash.String(), "err", err.Error())
	}
}

func (l *loop) call(t *torrent, what string, err error) {
	if err != nil {
		l.c.cfg.Log.Warn(what, "info_hash", t.Hash.String(), "err", err.Error())
	}
}

func (l *loop) release() error {
	held := slices.Collect(maps.Values(l.torrents))
	clear(l.torrents)
	clear(l.byHandle)
	clear(l.rows)
	l.parted, l.intent = nil, role.Snapshot[*dlv1.Intent]{}
	l.releaseSearches()
	l.stopSampling()
	l.publish()
	for _, t := range held {
		if t.handle != 0 && t.Phase != plan.Parting {
			l.call(t, "remove a torrent", l.eng.Remove(t.handle, false))
		}
		l.ledger.Forget(t.Hash)
	}
	if l.local == nil {
		return nil
	}
	return l.local.Write(context.Background(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).DeleteTorrents(ctx)
	})
}

func (l *loop) shutdown(local *storage.DB[storage.Local], saved chan struct{}) {
	l.local = local
	l.saving, l.saved = map[engine.Handle]bool{}, saved
	l.saveResume(func(t *torrent) bool { return t.status.NeedSave || t.Phase == plan.Running })
	l.doneSaving()
}

func (l *loop) saveResume(due func(*torrent) bool) {
	for _, t := range l.torrents {
		if t.handle == 0 || t.Phase == plan.Parting || !due(t) {
			continue
		}
		if err := l.eng.SaveResume(t.handle); err != nil {
			l.call(t, "save a torrent's resume data", err)
			continue
		}
		if l.saving != nil {
			l.saving[t.handle] = true
		}
	}
}

func (l *loop) doneSaving() {
	if l.saving != nil && len(l.saving) == 0 {
		close(l.saved)
		l.saving = nil
	}
}

func (l *loop) tick() {
	if err := l.eng.PostUpdates(); err != nil && !errors.Is(err, engine.ErrClosed) {
		l.c.cfg.Log.Warn("read the torrents' status", "err", err.Error())
	}
	l.listened()
	l.sendFacts()
}

// publish stores each torrent's state and the save folders for Path,
// Open, Seeding and Folders. Loop publishes before it asks the engine to
// remove a torrent, as the engine forgets the handle Path would use at
// once.
func (l *loop) publish() {
	p := &published{intended: l.intended, torrents: make(map[bencode.InfoHash]held, len(l.torrents)), folders: []string{l.c.cfg.Dir}}
	for _, t := range l.torrents {
		h := held{live: t.Discard == plan.Kept, folder: t.folder, complete: t.Complete, checking: t.checking(), failed: t.failed}
		if t.Phase != plan.Parting {
			h.handle = t.handle
		}
		p.torrents[t.Hash] = h
		if h.finished() {
			p.seeding++
		}
		if t.folder != "" && !inside(l.c.cfg.Dir, t.folder) && !slices.Contains(p.folders, t.folder) {
			p.folders = append(p.folders, t.folder)
		}
	}
	slices.Sort(p.folders[1:])
	l.c.held.Store(p)
}

func inside(dir, path string) bool {
	rel, err := filepath.Rel(dir, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

func (l *loop) event(ev engine.Event) {
	switch ev := ev.(type) {
	case engine.ListenFailed:
		l.c.cfg.Log.Warn("The torrent engine isn't listening", "error", ev.Err)
		l.listen.err = ev.Err.Text
	case engine.IncomingPeer:
		l.incoming(ev.Addr)
	case engine.Dropped:
		l.resync = true
		if err := l.eng.PostUpdates(); err != nil {
			l.c.cfg.Log.Warn("read the torrents' status", "err", err.Error())
		}
		if l.watching.sampling {
			l.postStats()
		}
		l.saveResume(func(t *torrent) bool { return l.saving[t.handle] })
	case engine.Updates:
		l.updates(ev.Statuses)
	case engine.Stats:
		l.stats(ev)
	default:
		h := handleOf(ev)
		if t := l.byHandle[h]; t != nil {
			l.torrentEvent(t, ev)
		} else if s := l.searchOf[h]; s != nil {
			l.searchEvent(s, ev)
		}
	}
}

func (l *loop) torrentEvent(t *torrent, ev engine.Event) {
	switch ev := ev.(type) {
	case engine.StateChanged:
		t.observe(ev.State)
	case engine.Finished:
		t.Complete = true
	case engine.Checked:
		t.NeedsCheck = false
		if t.retried != 0 {
			l.found(t)
		}
	case engine.Resumed:
		t.resuming = false
	case engine.Paused:
		if !t.statusAt.IsZero() {
			now := time.Now()
			t.status.Totals, t.statusAt = t.counters(now), now
		}
		switch {
		case t.Phase == plan.Checking && !t.NeedsCheck, t.Phase == plan.Pausing, t.Phase == plan.Running:
			t.Phase = plan.Added
		}
	case engine.Removed:
		l.part(t)
	case engine.TorrentFailed:
		if !errors.Is(ev.Err, engine.ErrDiskFull) {
			l.fail(t, ev.Err, time.Now())
		}
	case engine.FileError:
		if errors.Is(ev.Err, engine.ErrDiskFull) {
			t.DiskFull = true
			l.disk.full = &outOfSpace{at: time.Now()}
			l.sampleVolume()
		} else {
			l.fail(t, ev.Err, time.Now())
		}
	case engine.ResumeSaved:
		l.resumeSaved(t, ev.Data)
	case engine.ResumeFailed:
		l.call(t, "save a torrent's resume data", ev.Err)
		l.resumeDone(t)
	case engine.TrackerAnnounced:
		l.ledger.Sent(t.Hash, l.tracker(t, ev.Tracker), announce.Event(ev.Event), ev.At, t.Complete)
	case engine.TrackerReplied:
		t.announced += l.ledger.Answered(t.Hash, l.tracker(t, ev.Tracker), ev.At)
		t.ask.Replied(ev.At)
		t.replied[ev.Tracker] = ev.At
		l.call(t, "list a torrent's trackers", l.eng.PostTrackers(t.handle))
	case engine.TrackerFailed:
		t.ask.Failed(ev.At, ev.Reason)
		if l.ledger.Failed(t.Hash, l.tracker(t, ev.Tracker), ev.Reason, l.unregisteredGap(), ev.At) {
			t.recordFault(dlv1.FaultKind_FAULT_KIND_UNREGISTERED, ev.At)
		}
		l.call(t, "list a torrent's trackers", l.eng.PostTrackers(t.handle))
	case engine.TrackerList:
		l.trackerList(t, ev.Trackers)
	}
}

// trackerList records t's trackers, then the intervals of each that
// answered and schedules its next announce, in that order, since a
// reannounce moves libtorrent's min announce.
func (l *loop) trackerList(t *torrent, trackers []engine.Tracker) {
	t.trackers = trackers
	now := time.Now()
	for i, tr := range trackers {
		at, ok := t.replied[tr.Index]
		if !ok {
			continue
		}
		delete(t.replied, tr.Index)
		delay := l.ledger.Replied(t.Hash, l.tracker(t, tr.Index), announce.Reply{At: at, NextAnnounce: tr.NextAnnounce, MinAnnounce: tr.MinAnnounce})
		wait := max(at.Add(delay).Sub(now), 0)
		l.call(t, "schedule a tracker's next announce", l.eng.Reannounce(t.handle, tr.Index, wait, false))
		t.trackers[i].NextAnnounce = now.Add(wait)
	}
}

func (l *loop) tracker(t *torrent, index int) announce.Tracker {
	tr := announce.Tracker{Index: index}
	if i := slices.IndexFunc(t.trackers, func(tr engine.Tracker) bool { return tr.Index == index }); i >= 0 {
		tr.Host = hostOf(t.trackers[i].URL)
	}
	return tr
}

func (l *loop) unregisteredGap() time.Duration {
	return time.Duration(l.intent.Intent.GetThresholds().GetUnregisteredGapSeconds()) * time.Second
}

func hostOf(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

func (l *loop) resumeSaved(t *torrent, data []byte) {
	defer l.resumeDone(t)
	err := l.local.Write(context.Background(), func(ctx context.Context, tx *storage.Tx[storage.Local]) error {
		return db.New(tx).SetResume(ctx, db.SetResumeParams{Resume: data, InfoHash: t.Hash[:]})
	})
	if err != nil {
		l.c.cfg.Log.Error("save a torrent's resume data", "info_hash", t.Hash.String(), "err", err.Error())
	}
}

func (l *loop) resumeDone(t *torrent) {
	if l.saving != nil {
		delete(l.saving, t.handle)
		l.doneSaving()
	}
}

// updates folds a status batch into the cache. After the engine dropped
// events the batch carries every torrent, so the phases the lost events
// would have moved are read from it.
func (l *loop) updates(statuses []engine.Status) {
	now := time.Now()
	seen := map[engine.Handle]bool{}
	for _, s := range statuses {
		seen[s.Torrent] = true
		if r := l.searchOf[s.Torrent]; r != nil {
			r.peers, r.most = s.Peers, max(r.most, s.Peers)
			continue
		}
		t := l.byHandle[s.Torrent]
		if t == nil {
			continue
		}
		t.status, t.statusAt = s, now
		t.resuming = t.resuming && s.Paused
		t.observe(s.State)
		if s.LastPayload.After(t.LastPayload) {
			t.LastPayload = s.LastPayload
		}
		if l.resync {
			t.resynced(s)
		}
	}
	if l.resync {
		for _, t := range l.torrents {
			if t.Phase == plan.Parting && !seen[t.handle] {
				l.part(t)
			}
		}
		l.resyncSearches(seen, now)
		l.resync = false
	}
}

// resynced moves t's phase as the Paused the engine dropped would have,
// by s from the batch after the drop.
func (t *torrent) resynced(s engine.Status) {
	if !s.Paused {
		return
	}
	switch {
	case t.Phase == plan.Running && !t.resuming, t.Phase == plan.Pausing:
		t.Phase = plan.Added
	case t.Phase == plan.Checking && !checking(s.State):
		t.Phase, t.NeedsCheck = plan.Added, false
	}
}

// observe takes in the engine's state of t. Its files are in question
// while a check runs, so it is complete again only once a check ends with
// every piece.
func (t *torrent) observe(s engine.State) {
	t.status.State = s
	switch {
	case complete(s):
		t.Complete = true
	case checking(s):
		t.Complete = false
	}
}

// earliest is the earlier of two wake times, zero being none.
func earliest(a, b time.Time) time.Time {
	if a.IsZero() || !b.IsZero() && b.Before(a) {
		return b
	}
	return a
}

func complete(s engine.State) bool { return s == engine.StateSeeding || s == engine.StateFinished }

func checking(s engine.State) bool {
	return s == engine.StateCheckingFiles || s == engine.StateCheckingResumeData
}

func handleOf(ev engine.Event) engine.Handle {
	switch ev := ev.(type) {
	case engine.Added:
		return ev.Torrent
	case engine.StateChanged:
		return ev.Torrent
	case engine.Finished:
		return ev.Torrent
	case engine.Removed:
		return ev.Torrent
	case engine.TorrentFailed:
		return ev.Torrent
	case engine.TrackerAnnounced:
		return ev.Torrent
	case engine.TrackerReplied:
		return ev.Torrent
	case engine.TrackerWarned:
		return ev.Torrent
	case engine.TrackerFailed:
		return ev.Torrent
	case engine.TrackerList:
		return ev.Torrent
	case engine.Paused:
		return ev.Torrent
	case engine.Resumed:
		return ev.Torrent
	case engine.ResumeSaved:
		return ev.Torrent
	case engine.ResumeFailed:
		return ev.Torrent
	case engine.FilesDeleted:
		return ev.Torrent
	case engine.Checked:
		return ev.Torrent
	case engine.FileError:
		return ev.Torrent
	case engine.MetadataReceived:
		return ev.Torrent
	case engine.MetadataTooLarge:
		return ev.Torrent
	}
	return 0
}
