package node

import (
	"context"
	"net/netip"
	"os"
	"time"

	"github.com/jatassi/slipstream/internal/install"
	"github.com/jatassi/slipstream/internal/node/internal/host"
	"github.com/jatassi/slipstream/internal/relaying"
	"github.com/jatassi/slipstream/internal/role"
)

// probeChecks is the check each probe the Role table names runs on this
// Node: its verdict, and why it doesn't fit.
var probeChecks = map[role.Probe]func(*Node) (role.Fit, role.ProbeReason){
	role.EngineStarts: (*Node).engineStarts,
	role.DataWritable: (*Node).dataWritable,
	role.ListenerUp:   (*Node).listenerUp,
	role.FFmpegRuns:   (*Node).ffmpegRuns,
	role.PublicPort:   (*Node).publicPort,
}

// probe runs every probe the Role table names.
func (n *Node) probe() []role.ProbeResult {
	now := time.Now()
	out := make([]role.ProbeResult, 0, len(probeChecks))
	for _, p := range role.Probes() {
		fit, why := probeChecks[p](n)
		out = append(out, role.ProbeResult{Probe: p, Fit: fit, Reason: why, At: now})
	}
	return out
}

// reprobe reports the probes again every timings.role.probe until ctx
// ends.
func (n *Node) reprobe(ctx context.Context) error {
	tick := time.NewTicker(n.cfg.Timings.Role.Probe)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-tick.C:
			n.reportHost()
		}
	}
}

func (n *Node) engineStarts() (role.Fit, role.ProbeReason) {
	if _, err := n.torrent.ListenAddr(); err != nil {
		return role.Fails, role.EngineNotListening
	}
	dir := n.downloads.Dir()
	if !writable(dir) {
		return role.Fails, role.DownloadsNotWritable
	}
	if remote, err := host.OnNetworkShare(dir); err == nil && remote {
		return role.Weak, role.DownloadsOnNetworkShare
	}
	return role.Fits, ""
}

func (n *Node) dataWritable() (role.Fit, role.ProbeReason) {
	if !writable(n.env.DataDir.Path()) {
		return role.Fails, role.DataNotWritable
	}
	return role.Fits, ""
}

func (n *Node) listenerUp() (role.Fit, role.ProbeReason) {
	if f := n.host.facts.Load(); f == nil || !f.Listeners.HTTP.IsValid() {
		return role.Fails, role.HTTPNotListening
	}
	return role.Fits, ""
}

func (n *Node) ffmpegRuns() (role.Fit, role.ProbeReason) { return n.proofs.Runs() }

func (n *Node) publicPort() (role.Fit, role.ProbeReason) {
	var public, ifaces []netip.Addr
	if n.env.Install == install.Docker {
		public, ifaces = n.addresses()
	}
	return relaying.ProbePublicPort(n.env.Net, n.cfg.Relaying, n.relay.Bound(), n.env.Install, public, ifaces)
}

// addresses is what STUN last reported of this Node and every address
// its interfaces hold, read without leaving the machine.
func (n *Node) addresses() (public, ifaces []netip.Addr) {
	f, err := n.network.Facts(context.Background(), nil, 0, true)
	if err != nil {
		n.log.Warn("couldn't read this Node's addresses for the public-port probe", "err", err.Error())
		return nil, nil
	}
	for _, a := range f.STUN {
		if a.Mapped.IsValid() {
			public = append(public, a.Mapped.Addr().Unmap())
		}
	}
	for _, i := range f.Interfaces {
		for _, a := range i.Addrs {
			ifaces = append(ifaces, a.Prefix.Addr().Unmap())
		}
	}
	return public, ifaces
}

// writable creates dir when it is missing, then writes a file in it and
// removes it.
func writable(dir string) bool {
	if os.MkdirAll(dir, 0o750) != nil {
		return false
	}
	f, err := os.CreateTemp(dir, ".probe-*")
	if err != nil {
		return false
	}
	_, werr := f.WriteString("slipstream")
	cerr := f.Close()
	rerr := os.Remove(f.Name())
	return werr == nil && cerr == nil && rerr == nil
}
