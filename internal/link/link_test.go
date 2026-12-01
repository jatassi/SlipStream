package link_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"net/netip"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/linktest"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/link/v1/linkv1connect"
	nodev1 "github.com/jatassi/slipstream/internal/pb/slipstream/node/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/node/v1/nodev1connect"
	"github.com/jatassi/slipstream/internal/rpc"
)

// syncer is a lockstep SyncService that acks one frame with the caller's
// key in its scope, so a test sees whom the link said called.
type syncer struct {
	calls chan link.Key
}

func (s syncer) Sync(ctx context.Context, stream nodev1connect.SyncServiceSyncServerStream) error {
	caller, _ := link.PeerOf(ctx)
	s.calls <- caller
	if _, err := stream.Receive(); err != nil {
		return err
	}
	return stream.Send(&nodev1.Down{Frame: &nodev1.Down_Ack{Ack: &nodev1.Ack{Seq: 1}}})
}

func lockstep(calls chan link.Key) http.Handler {
	srv := connect.NewServer()
	nodev1connect.RegisterSyncServiceHandler(srv, syncer{calls})
	m := http.NewServeMux()
	connecthttp.Mount(m, srv)
	return m
}

// syncOnce opens Sync to key over l, sends one frame and reads the ack.
func syncOnce(ctx context.Context, l *link.Link, key link.Key) (uint64, error) {
	stream, err := nodev1connect.NewSyncServiceClient(l.Client(key)).Sync(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = stream.Close() }()
	if err := stream.Send(&nodev1.Up{Frame: &nodev1.Up_Open{Open: &nodev1.Open{}}}); err != nil {
		return 0, err
	}
	down, err := stream.Receive()
	if err != nil {
		return 0, err
	}
	return down.GetAck().GetSeq(), nil
}

func TestLockstepCallsRunBothWays(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		atController, atWorker := make(chan link.Key, 1), make(chan link.Key, 1)
		p := linktest.New(t, linktest.Side{Lockstep: lockstep(atController)}, linktest.Side{Lockstep: lockstep(atWorker)})
		p.Connect(t)

		want := link.Live{
			Peer: link.NodeInfo{
				Version: "0.0.0-test", OS: "linux", Arch: "amd64",
				InstallKind: linkv1.InstallKind_INSTALL_KIND_DEV,
				Addresses:   addresses(t, "127.0.0.2:8485"),
			},
			Matched: true,
			Local:   netip.MustParseAddrPort("127.0.0.3:49152"),
			Remote:  netip.MustParseAddrPort("127.0.0.2:8485"),
			Dialed:  true,
		}
		if got := p.Worker.State(p.Controller.Key); got != want {
			t.Fatalf("the Worker's state of the Controller is %+v, want %+v", got, want)
		}
		if got, ok := p.Controller.State(p.Worker.Key).(link.Live); !ok || got.Dialed {
			t.Fatalf("the Controller's state of the Worker is %+v, want live and not dialed by the Controller", got)
		}

		if seq, err := syncOnce(t.Context(), p.Worker.Link, p.Controller.Key); seq != 1 || err != nil {
			t.Fatalf("Worker to Controller: %d, %v", seq, err)
		}
		if caller := <-atController; caller != p.Worker.Key {
			t.Fatalf("the Controller saw the call from %s, want the Worker", caller.Fingerprint())
		}
		if seq, err := syncOnce(t.Context(), p.Controller.Link, p.Worker.Key); seq != 1 || err != nil {
			t.Fatalf("Controller to Worker: %d, %v", seq, err)
		}
		if caller := <-atWorker; caller != p.Controller.Key {
			t.Fatalf("the Worker saw the call from %s, want the Controller", caller.Fingerprint())
		}
	})
}

// slowSyncer is a lockstep SyncService whose handler outlasts the call
// that started it.
type slowSyncer struct {
	started chan struct{}
	done    *atomic.Bool
}

func (s slowSyncer) Sync(context.Context, nodev1connect.SyncServiceSyncServerStream) error {
	close(s.started)
	time.Sleep(time.Minute)
	s.done.Store(true)
	return nil
}

func TestCloseWaitsForAnInFlightCall(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		started, done := make(chan struct{}), &atomic.Bool{}
		srv := connect.NewServer()
		nodev1connect.RegisterSyncServiceHandler(srv, slowSyncer{started, done})
		m := http.NewServeMux()
		connecthttp.Mount(m, srv)
		p := linktest.New(t, linktest.Side{Lockstep: m}, linktest.Side{})
		p.Connect(t)

		go func() { _, _ = syncOnce(t.Context(), p.Worker.Link, p.Controller.Key) }()
		<-started
		_ = p.Controller.Close()
		if !done.Load() {
			t.Fatal("Close returned while a call's handler still ran")
		}
	})
}

func TestHelloAndWelcomeCarryTheAdvertisedRecord(t *testing.T) {
	for _, tc := range []struct {
		name                   string
		controller, worker     []netip.AddrPort
		atWorker, atController string
	}{
		{"link.advertise", []netip.AddrPort{netip.MustParseAddrPort("192.0.2.2:443")}, []netip.AddrPort{netip.MustParseAddrPort("192.0.2.3:443")}, "192.0.2.2:443", "192.0.2.3:443"},
		{"empty", nil, nil, "127.0.0.2:8485", "127.0.0.3:8485"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				p := linktest.New(t, linktest.Side{Advertise: tc.controller}, linktest.Side{Advertise: tc.worker})
				synctest.Wait()
				p.Connect(t)
				welcome, _ := p.Worker.State(p.Controller.Key).(link.Live)
				if want := addresses(t, tc.atWorker); welcome.Peer.Addresses != want {
					t.Errorf("the Controller's Welcome carried %v, want %v", welcome.Peer.Addresses.All(), want.All())
				}
				hello, _ := p.Controller.State(p.Worker.Key).(link.Live)
				if want := addresses(t, tc.atController); hello.Peer.Addresses != want {
					t.Errorf("the Worker's Hello carried %v, want %v", hello.Peer.Addresses.All(), want.All())
				}
			})
		})
	}
}

// manifests is an UpdateService that answers GetManifest with the
// caller's platform as the link reported it.
type manifests struct {
	linkv1connect.UnimplementedUpdateServiceHandler
}

func (manifests) GetManifest(ctx context.Context, _ *linkv1.GetManifestRequest) (*linkv1.GetManifestResponse, error) {
	peer, _ := link.PeerInfoOf(ctx)
	return &linkv1.GetManifestResponse{Manifest: []byte(peer.Version + " " + peer.OS + "/" + peer.Arch + " " + peer.InstallKind.String())}, nil
}

func TestMismatchedPeersServeOnlyTheFrozenPackage(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		calls := make(chan link.Key, 1)
		p := linktest.New(t,
			linktest.Side{Version: "0.0.0-a", Lockstep: lockstep(calls), Update: manifests{}},
			linktest.Side{Version: "0.0.0-b", OS: "windows", Arch: "arm64", InstallKind: linkv1.InstallKind_INSTALL_KIND_MSI},
		)
		p.Connect(t)

		live, ok := p.Worker.State(p.Controller.Key).(link.Live)
		if !ok || live.Matched || live.Peer.Version != "0.0.0-a" {
			t.Fatalf("the Worker's state of the Controller is %+v", p.Worker.State(p.Controller.Key))
		}
		_, err := syncOnce(t.Context(), p.Worker.Link, p.Controller.Key)
		if !errors.Is(err, link.ErrMismatched) || err.Error() != "failed_precondition: the peer runs another version of SlipStream, and calls between versions are off until both match" {
			t.Fatalf("a lockstep call between versions = %v", err)
		}
		select {
		case <-calls:
			t.Fatal("the lockstep call reached the Controller")
		default:
		}

		if res := rawHello(t, p.Worker.Link, p.Controller.Key, "0.0.0-b"); res.GetWelcome().GetNode().GetVersion() != "0.0.0-a" {
			t.Fatalf("Hello between versions = %v, want the Controller's Welcome", res)
		}
		res, err := p.Worker.UpdateClient(p.Controller.Key).GetManifest(t.Context(), &linkv1.GetManifestRequest{})
		if want := "0.0.0-b windows/arm64 INSTALL_KIND_MSI"; err != nil || string(res.GetManifest()) != want {
			t.Fatalf("GetManifest between versions = %q, %v; want the handler to see the caller as %q", res.GetManifest(), err, want)
		}
		_, err = p.Controller.UpdateClient(p.Worker.Key).GetManifest(t.Context(), &linkv1.GetManifestRequest{})
		if connect.CodeOf(err) != connect.CodeUnimplemented {
			t.Fatalf("GetManifest to a Node with no UpdateService = %v, want it sent and unimplemented", err)
		}
	})
}

// rawHello POSTs a Hello from version to key as plain application/proto
// over the session, with no connect client.
func rawHello(t *testing.T, l *link.Link, key link.Key, version string) *linkv1.HelloResponse {
	t.Helper()
	body, err := proto.Marshal(&linkv1.HelloRequest{Node: &linkv1.NodeInfo{Version: version}})
	if err != nil {
		t.Fatal(err)
	}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, "http://"+key.String()+"/slipstream.link.v1.LinkService/Hello", bytes.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/proto")
	resp, err := l.HTTPClient(key).Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = resp.Body.Close() }()
	out, err := io.ReadAll(resp.Body)
	if err != nil || resp.StatusCode != http.StatusOK {
		t.Fatalf("POST Hello = %d %q, %v; want 200", resp.StatusCode, out, err)
	}
	var res linkv1.HelloResponse
	if err := proto.Unmarshal(out, &res); err != nil {
		t.Fatal(err)
	}
	return &res
}

func TestACallWithNoSessionIsNotSent(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{}, linktest.Side{Streams: record(make(chan link.Key, 1))})
		_, err := syncOnce(t.Context(), p.Worker.Link, p.Controller.Key)
		if !errors.Is(err, link.ErrDisconnected) || err.Error() != "unavailable: no live link session to the peer" {
			t.Fatalf("a call with no session = %v", err)
		}
		_, err = p.Controller.OpenStream(t.Context(), p.Worker.Key, link.KindTransfer)
		if why, ok := rpc.NotSent(err); !ok || why != rpc.Disconnected {
			t.Fatalf("opening a stream with no session = %v, want it not sent as disconnected", err)
		}
	})
}

func addresses(t *testing.T, list ...string) link.Addresses {
	t.Helper()
	var aps []netip.AddrPort
	for _, s := range list {
		aps = append(aps, netip.MustParseAddrPort(s))
	}
	a, err := link.ParseAddresses(aps)
	if err != nil {
		t.Fatal(err)
	}
	return a
}

// The reset ends only that stream: the session still carries calls.
func TestAStreamOfAnUnknownKindIsReset(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p := linktest.New(t, linktest.Side{Lockstep: lockstep(make(chan link.Key, 1))}, linktest.Side{})
		p.Connect(t)
		st, err := p.Worker.OpenStream(t.Context(), p.Controller.Key, 3)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Read(make([]byte, 1)); err == nil || err.Error() != "stream reset by remote, error code: 0" {
			t.Fatalf("reading a kind-3 stream = %v", err)
		}
		if seq, err := syncOnce(t.Context(), p.Worker.Link, p.Controller.Key); err != nil || seq != 1 {
			t.Fatalf("a call after the reset = %d, %v", seq, err)
		}
	})
}

// record serves a stream by reporting its peer and closing it.
func record(peers chan link.Key) map[link.Kind]func(link.Key, link.Stream) {
	return map[link.Kind]func(link.Key, link.Stream){
		link.KindTransfer: func(peer link.Key, s link.Stream) {
			peers <- peer
			_ = s.Close()
		},
	}
}

func TestATransferStreamReachesItsHandler(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		peers := make(chan link.Key, 1)
		p := linktest.New(t, linktest.Side{}, linktest.Side{Streams: record(peers)})
		p.Connect(t)
		st, err := p.Controller.OpenStream(t.Context(), p.Worker.Key, link.KindTransfer)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
			t.Fatalf("reading a stream its handler closed = %v", err)
		}
		if peer := <-peers; peer != p.Controller.Key {
			t.Fatalf("the handler saw %s, want the Controller", peer.Fingerprint())
		}
	})
}

// Each side refuses: the opener before sending, and the acceptor for a
// peer that opened anyway.
func TestATransferStreamBetweenVersionsIsRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		peers := make(chan link.Key, 1)
		p := linktest.New(t, linktest.Side{Version: "0.0.0-a"}, linktest.Side{Version: "0.0.0-b", Streams: record(peers)})
		p.Connect(t)
		_, err := p.Controller.OpenStream(t.Context(), p.Worker.Key, link.KindTransfer)
		if why, ok := rpc.NotSent(err); !ok || why != rpc.Mismatched {
			t.Fatalf("opening between versions = %v, want it not sent as mismatched", err)
		}
		st, err := p.Controller.RawStream(t.Context(), p.Worker.Key, link.KindTransfer)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := st.Read(make([]byte, 1)); err == nil || err.Error() != "stream reset by remote, error code: 0" {
			t.Fatalf("reading a stream opened between versions = %v", err)
		}
		expectNoPeer(t, peers)
	})
}

// A Serving Worker keeps serving through an update, so a Serve stream
// opens and reaches its handler between versions, while the other kinds
// stay refused on the same session.
func TestAServeStreamCrossesVersions(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		peers := make(chan link.Key, 2)
		served := map[link.Kind]func(link.Key, link.Stream){
			link.KindServe:    record(peers)[link.KindTransfer],
			link.KindTransfer: record(peers)[link.KindTransfer],
		}
		p := linktest.New(t, linktest.Side{Version: "0.0.0-a", Streams: served}, linktest.Side{Version: "0.0.0-b"})
		p.Connect(t)
		st, err := p.Worker.OpenStream(t.Context(), p.Controller.Key, link.KindServe)
		if err != nil {
			t.Fatalf("opening a Serve stream between versions = %v", err)
		}
		if _, err := st.Read(make([]byte, 1)); !errors.Is(err, io.EOF) {
			t.Fatalf("reading a Serve stream its handler closed = %v", err)
		}
		if peer := <-peers; peer != p.Worker.Key {
			t.Fatalf("the handler saw %s, want the Worker", peer.Fingerprint())
		}
		raw, err := p.Worker.RawStream(t.Context(), p.Controller.Key, link.KindTransfer)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := raw.Read(make([]byte, 1)); err == nil || err.Error() != "stream reset by remote, error code: 0" {
			t.Fatalf("reading a Transfer stream opened between versions = %v", err)
		}
		expectNoPeer(t, peers)
	})
}

func TestAStreamOnAnUnwelcomedSessionIsRefused(t *testing.T) {
	for _, kind := range []link.Kind{link.KindServe, link.KindTransfer} {
		synctest.Test(t, func(t *testing.T) {
			peers := make(chan link.Key, 1)
			p := linktest.New(t, linktest.Side{}, linktest.Side{Streams: map[link.Kind]func(link.Key, link.Stream){kind: record(peers)[link.KindTransfer]}})
			st, err := p.Controller.UnwelcomedStream(t.Context(), p.Worker.Target(), kind)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := st.Read(make([]byte, 1)); err == nil {
				t.Fatalf("a kind-%d stream on a session with no Hello was served", kind)
			}
			expectNoPeer(t, peers)
		})
	}
}

func expectNoPeer(t *testing.T, peers chan link.Key) {
	t.Helper()
	synctest.Wait()
	select {
	case peer := <-peers:
		t.Fatalf("the handler served %s", peer.Fingerprint())
	default:
	}
}
