package rpc_test

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/link/linktest"
	msv1 "github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/mediaserver/v1/mediaserverv1connect"
	networkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/network/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/network/v1/networkv1connect"
	notifyv1 "github.com/jatassi/slipstream/internal/pb/slipstream/notify/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/notify/v1/notifyv1connect"
	rpctestv1 "github.com/jatassi/slipstream/internal/pb/slipstream/rpctest/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/rpctest/v1/rpctestv1connect"
	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1/storagev1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

var errSentinel = errors.New("the handler's own error")

// recorder records who called, mutates the request it was handed, keeps
// the response it returned, and fails on demand.
type recorder struct {
	calls atomic.Int32
	last  *rpctestv1.RecordResponse
	// cluster and offline are what a forwarding recorder calls: a Node in
	// the roster with no session.
	cluster *rpc.Cluster
	offline role.NodeID
}

func (r *recorder) Record(ctx context.Context, req *rpctestv1.RecordRequest) (*rpctestv1.RecordResponse, error) {
	r.calls.Add(1)
	caller, _ := rpc.CallerOf(ctx)
	text := req.GetText()
	req.Text = "mutated by the handler"
	switch req.GetFail() {
	case rpctestv1.Fail_FAIL_UNSPECIFIED:
	case rpctestv1.Fail_FAIL_CODED:
		return nil, fmt.Errorf("%w: %w", errSentinel, rpc.Errorf(rpc.CodeFailedPrecondition, "x"))
	case rpctestv1.Fail_FAIL_FORWARD:
		_, err := rpctestv1connect.PingService.On(r.cluster, r.offline).Ping(ctx, &rpctestv1.PingRequest{})
		return nil, err
	}
	r.last = &rpctestv1.RecordResponse{Text: text, Caller: caller[:]}
	return r.last, nil
}

// pinger answers with its caller's key once release allows it.
type pinger struct {
	calls   atomic.Int32
	release chan struct{}
}

func (p *pinger) Ping(ctx context.Context, _ *rpctestv1.PingRequest) (*rpctestv1.PingResponse, error) {
	p.calls.Add(1)
	if p.release != nil {
		<-p.release
	}
	caller, _ := rpc.CallerOf(ctx)
	return &rpctestv1.PingResponse{Caller: caller[:]}, nil
}

type searcher struct{ calls atomic.Int32 }

func (s *searcher) Search(ctx context.Context, _ *rpctestv1.SearchRequest) (*rpctestv1.SearchResponse, error) {
	s.calls.Add(1)
	caller, _ := rpc.CallerOf(ctx)
	return &rpctestv1.SearchResponse{Caller: caller[:]}, nil
}

type roster struct {
	keys    map[role.NodeID]link.Key
	holders map[role.Name][]role.NodeID
}

func (r roster) Key(node role.NodeID) (link.Key, bool) {
	k, ok := r.keys[node]
	return k, ok
}

func (r roster) Serves(n role.Name, node role.NodeID) bool {
	return slices.Contains(r.holders[n], node)
}

// cluster is a Controller and a Worker over linktest, each with every test
// service mounted.
type cluster struct {
	*linktest.Pair
	controller, worker     *rpc.Dispatch
	cluster                *rpc.Cluster
	controllerID, workerID role.NodeID
	roster                 roster
	recorder               *recorder
	pingers                map[role.NodeID]*pinger
	searchers              map[role.NodeID]*searcher
	workerHolds            atomic.Bool
}

func newCluster(t *testing.T, controllerVersion, workerVersion string) *cluster {
	t.Helper()
	cm, wm := http.NewServeMux(), http.NewServeMux()
	c := &cluster{
		Pair:         linktest.New(t, linktest.Side{Version: controllerVersion, Lockstep: cm}, linktest.Side{Version: workerVersion, Lockstep: wm}),
		controllerID: role.NodeID{UUID: storage.NewUUID()},
		workerID:     role.NodeID{UUID: storage.NewUUID()},
	}
	offline := role.NodeID{UUID: storage.NewUUID()}
	c.workerHolds.Store(true)
	c.roster = roster{
		keys:    map[role.NodeID]link.Key{c.controllerID: c.Controller.Key, c.workerID: c.Worker.Key, offline: {1}},
		holders: map[role.Name][]role.NodeID{role.Searching: {c.controllerID, c.workerID}},
	}
	c.controller = rpc.NewDispatch(c.Controller.Link, c.Controller.Key, c.Controller.Key, func(role.Name) bool { return true })
	c.worker = rpc.NewDispatch(c.Worker.Link, c.Worker.Key, c.Controller.Key, func(role.Name) bool { return c.workerHolds.Load() })
	cm.Handle("/", c.controller)
	wm.Handle("/", c.worker)
	c.cluster = rpc.NewCluster(c.controller, c.roster)
	c.recorder = &recorder{cluster: c.cluster, offline: offline}

	rpctestv1connect.RecordService.Mount(c.cluster, c.recorder)
	c.pingers = map[role.NodeID]*pinger{c.controllerID: {}, c.workerID: {}}
	c.searchers = map[role.NodeID]*searcher{c.controllerID: {}, c.workerID: {}}
	for id, d := range map[role.NodeID]*rpc.Dispatch{c.controllerID: c.controller, c.workerID: c.worker} {
		rpctestv1connect.PingService.Mount(d, c.pingers[id])
		rpctestv1connect.SearchService.Mount(d, c.searchers[id])
	}
	return c
}

func TestCallsLookTheSameInProcessAndOverTheLink(t *testing.T) {
	for _, row := range []struct {
		name   string
		caller func(*cluster) (*rpc.Dispatch, link.Key)
	}{
		{"the Controller calls itself", func(c *cluster) (*rpc.Dispatch, link.Key) { return c.controller, c.Controller.Key }},
		{"a Worker calls the Controller", func(c *cluster) (*rpc.Dispatch, link.Key) { return c.worker, c.Worker.Key }},
	} {
		t.Run(row.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				c := newCluster(t, "", "")
				c.Connect(t)
				d, key := row.caller(c)
				svc := rpctestv1connect.RecordService.Call(d)
				checkCopies(t, c.recorder, svc, key)
				checkErrors(t, svc)
			})
		})
	}
}

// checkCopies calls svc and checks neither side sees the other's later
// changes to the messages.
func checkCopies(t *testing.T, r *recorder, svc rpctestv1connect.RecordServiceHandler, caller link.Key) {
	t.Helper()
	req := &rpctestv1.RecordRequest{Text: "hello"}
	res, err := svc.Record(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	if want := (&rpctestv1.RecordResponse{Text: "hello", Caller: caller[:]}); !proto.Equal(res, want) {
		t.Errorf("response = %v, want %v", res, want)
	}
	if req.GetText() != "hello" {
		t.Errorf("the caller's request reads %q after the call", req.GetText())
	}
	r.last.Text = "changed by the handler later"
	if res.GetText() != "hello" {
		t.Errorf("the caller's response reads %q after the handler changed its own", res.GetText())
	}
}

// checkErrors checks a handler's error reaches the caller as its code and
// message only.
func checkErrors(t *testing.T, svc rpctestv1connect.RecordServiceHandler) {
	t.Helper()
	_, err := svc.Record(t.Context(), &rpctestv1.RecordRequest{Fail: rpctestv1.Fail_FAIL_CODED})
	if rpc.CodeOf(err) != rpc.CodeFailedPrecondition || err.Error() != "failed_precondition: x" {
		t.Errorf("the handler's error arrived as %v (code %v)", err, rpc.CodeOf(err))
	}
	if errors.Is(err, errSentinel) {
		t.Error("the handler's sentinel reached the caller")
	}
	if why, ok := rpc.NotSent(err); ok || rpc.Lost(err) || !rpc.Answered(err) {
		t.Errorf("a call that ran reads as not sent (%v, %v), lost (%v) or unanswered", why, ok, rpc.Lost(err))
	}

	_, err = svc.Record(t.Context(), &rpctestv1.RecordRequest{Fail: rpctestv1.Fail_FAIL_FORWARD})
	if why, ok := rpc.NotSent(err); ok || !rpc.Lost(err) || err.Error() != "unavailable: no live link session to the peer" {
		t.Errorf("a handler passing on a call that never ran = %v, NotSent %v %v; want Lost", err, why, ok)
	}
}

func TestTheControllerCallsNodesItPicks(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		for _, node := range []role.NodeID{c.controllerID, c.workerID} {
			res, err := rpctestv1connect.PingService.On(c.cluster, node).Ping(t.Context(), &rpctestv1.PingRequest{})
			if err != nil || link.Key(res.GetCaller()) != c.Controller.Key {
				t.Errorf("Ping on %v = %v, %v; want the Controller as caller", node, res, err)
			}
			if got := c.pingers[node].calls.Load(); got != 1 {
				t.Errorf("node %v's pinger ran %d times, want 1", node, got)
			}
		}
		res, err := rpctestv1connect.SearchService.On(c.cluster, c.workerID).Search(t.Context(), &rpctestv1.SearchRequest{})
		if err != nil || link.Key(res.GetCaller()) != c.Controller.Key || c.searchers[c.workerID].calls.Load() != 1 {
			t.Errorf("Search on the Worker = %v, %v", res, err)
		}
	})
}

func TestOnlyTheControllerCallsNodeAndRoleServices(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		own, err := rpctestv1connect.SearchService.On(c.cluster, c.controllerID).Search(t.Context(), &rpctestv1.SearchRequest{})
		if err != nil || link.Key(own.GetCaller()) != c.Controller.Key {
			t.Errorf("the Controller's Search on itself = %v, %v", own, err)
		}

		c.roster.holders[role.Notifying] = []role.NodeID{c.controllerID}
		c.roster.holders[role.MediaServerLink] = []role.NodeID{c.controllerID}
		n, nw, ms := &notifier{}, &networker{}, &mediaServerLinker{}
		notifyv1connect.NotifyingService.Mount(c.controller, n)
		networkv1connect.NodeNetworkService.Mount(c.controller, nw)
		mediaserverv1connect.MediaServerLinkService.Mount(c.controller, ms)
		forged := rpc.NewCluster(c.worker, c.roster)
		for name, call := range map[string]func() error{
			"Ping": func() error {
				_, err := rpctestv1connect.PingService.On(forged, c.controllerID).Ping(t.Context(), &rpctestv1.PingRequest{})
				return err
			},
			"Search": func() error {
				_, err := rpctestv1connect.SearchService.On(forged, c.controllerID).Search(t.Context(), &rpctestv1.SearchRequest{})
				return err
			},
			"Post": func() error {
				_, err := notifyv1connect.NotifyingService.On(forged, c.controllerID).Post(t.Context(), &notifyv1.PostRequest{Method: http.MethodPost, Url: "https://discord.com/api/webhooks/1/secret"})
				return err
			},
			"Run": func() error {
				_, err := notifyv1connect.NotifyingService.On(forged, c.controllerID).Run(t.Context(), &notifyv1.RunRequest{Path: "/opt/notify.sh"})
				return err
			},
			"Dial": func() error {
				_, err := networkv1connect.NodeNetworkService.On(forged, c.controllerID).Dial(t.Context(), &networkv1.DialRequest{Target: &networkv1.DialRequest_Host{Host: "plex.example.org"}, Port: 32400})
				return err
			},
			"Members": func() error {
				_, err := mediaserverv1connect.MediaServerLinkService.On(forged, c.controllerID).Members(t.Context(), &msv1.MembersRequest{Op: &msv1.MembersRequest_ListUsers{ListUsers: &msv1.ListUsers{}}})
				return err
			},
		} {
			if err := call(); rpc.CodeOf(err) != rpc.CodePermissionDenied {
				t.Errorf("a Worker's %s on the Controller = %v (code %v), want permission denied", name, err, rpc.CodeOf(err))
			}
		}
		if _, err := networkv1connect.NodeNetworkService.On(c.cluster, c.controllerID).Dial(t.Context(), &networkv1.DialRequest{}); err != nil {
			t.Errorf("the Controller's Dial on itself: %v", err)
		}
		if p, s, ns, nws := c.pingers[c.controllerID].calls.Load(), c.searchers[c.controllerID].calls.Load(), n.calls.Load(), nw.calls.Load(); p != 0 || s != 1 || ns != 0 || nws != 1 {
			t.Errorf("the Controller's pinger, searcher, Notifying and network services ran %d, %d, %d and %d times, want 0, 1, 0 and 1", p, s, ns, nws)
		}
		if _, err := mediaserverv1connect.MediaServerLinkService.On(c.cluster, c.controllerID).Members(t.Context(), &msv1.MembersRequest{}); err != nil {
			t.Errorf("the Controller's Members on itself: %v", err)
		}
		if got := ms.calls.Load(); got != 1 {
			t.Errorf("the Controller's Media Server link service ran %d times, want once", got)
		}
	})
}

type mediaServerLinker struct {
	mediaserverv1connect.UnimplementedMediaServerLinkServiceHandler
	calls atomic.Int32
}

func (m *mediaServerLinker) Members(context.Context, *msv1.MembersRequest) (*msv1.MembersResponse, error) {
	m.calls.Add(1)
	return &msv1.MembersResponse{}, nil
}

type networker struct {
	networkv1connect.UnimplementedNodeNetworkServiceHandler
	calls atomic.Int32
}

func (n *networker) Dial(context.Context, *networkv1.DialRequest) (*networkv1.DialResponse, error) {
	n.calls.Add(1)
	return &networkv1.DialResponse{}, nil
}

type notifier struct {
	notifyv1connect.UnimplementedNotifyingServiceHandler
	calls atomic.Int32
}

func (n *notifier) Post(context.Context, *notifyv1.PostRequest) (*notifyv1.PostResponse, error) {
	n.calls.Add(1)
	return &notifyv1.PostResponse{Status: http.StatusNoContent}, nil
}

func (n *notifier) Run(context.Context, *notifyv1.RunRequest) (*notifyv1.RunResponse, error) {
	n.calls.Add(1)
	return &notifyv1.RunResponse{}, nil
}

func TestWorkerKeyRefused(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		c.roster.holders[role.Storage] = []role.NodeID{c.controllerID}
		s := &sidecars{}
		storagev1connect.SidecarService.Mount(c.controller, s)
		forged := rpc.NewCluster(c.worker, c.roster)
		_, err := storagev1connect.SidecarService.On(forged, c.controllerID).WriteSidecar(t.Context(), &storagev1.WriteSidecarRequest{Video: "Heat (1995)/Heat (1995).mkv", Tail: "en.srt", Data: []byte("1\n")})
		if rpc.CodeOf(err) != rpc.CodePermissionDenied {
			t.Errorf("a Worker's WriteSidecar on the Controller = %v (code %v), want permission denied", err, rpc.CodeOf(err))
		}
		_, err = storagev1connect.SidecarService.On(forged, c.controllerID).RemoveSidecar(t.Context(), &storagev1.RemoveSidecarRequest{Path: "Heat (1995)/Heat (1995).en.srt"})
		if rpc.CodeOf(err) != rpc.CodePermissionDenied {
			t.Errorf("a Worker's RemoveSidecar on the Controller = %v (code %v), want permission denied", err, rpc.CodeOf(err))
		}
		if got := s.calls.Load(); got != 0 {
			t.Errorf("the Controller's SidecarService ran %d times for a Worker, want 0", got)
		}
		if _, err := storagev1connect.SidecarService.On(c.cluster, c.controllerID).RemoveSidecar(t.Context(), &storagev1.RemoveSidecarRequest{}); err != nil || s.calls.Load() != 1 {
			t.Errorf("the Controller's own RemoveSidecar = %v after %d calls, want it to run", err, s.calls.Load())
		}
	})
}

type sidecars struct {
	storagev1connect.UnimplementedSidecarServiceHandler
	calls atomic.Int32
}

func (s *sidecars) WriteSidecar(context.Context, *storagev1.WriteSidecarRequest) (*storagev1.WriteSidecarResponse, error) {
	s.calls.Add(1)
	return &storagev1.WriteSidecarResponse{State: storagev1.WriteSidecarState_WRITE_SIDECAR_STATE_WRITTEN}, nil
}

func (s *sidecars) RemoveSidecar(context.Context, *storagev1.RemoveSidecarRequest) (*storagev1.RemoveSidecarResponse, error) {
	s.calls.Add(1)
	return &storagev1.RemoveSidecarResponse{State: storagev1.RemoveSidecarState_REMOVE_SIDECAR_STATE_REMOVED}, nil
}

func TestCallsThatNeverRan(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		_, err := rpctestv1connect.RecordService.Call(c.worker).Record(t.Context(), &rpctestv1.RecordRequest{})
		if why, ok := rpc.NotSent(err); why != rpc.Disconnected || !ok || err.Error() != "unavailable: no live link session to the peer" {
			t.Errorf("a call with no session = %v, NotSent %v %v", err, why, ok)
		}

		c.Connect(t)
		c.roster.holders[role.Searching] = []role.NodeID{c.controllerID}
		_, err = rpctestv1connect.SearchService.On(c.cluster, c.workerID).Search(t.Context(), &rpctestv1.SearchRequest{})
		want := "failed_precondition: node " + c.workerID.String() + " doesn't hold the searching Role"
		if why, ok := rpc.NotSent(err); why != rpc.NotHolder || !ok || err.Error() != want || rpc.Unheld(err) != role.Searching {
			t.Errorf("a Role call the roster refuses = %v, NotSent %v %v, Unheld %q", err, why, ok, rpc.Unheld(err))
		}

		c.roster.holders[role.Searching] = []role.NodeID{c.controllerID, c.workerID}
		c.workerHolds.Store(false)
		_, err = rpctestv1connect.SearchService.On(c.cluster, c.workerID).Search(t.Context(), &rpctestv1.SearchRequest{})
		if why, ok := rpc.NotSent(err); why != rpc.NotHolder || !ok || err.Error() != "failed_precondition: this Node doesn't hold the searching Role" || rpc.Lost(err) || rpc.Unheld(err) != role.Searching {
			t.Errorf("a Role call the target refuses = %v, NotSent %v %v, Unheld %q", err, why, ok, rpc.Unheld(err))
		}
		if got := c.searchers[c.workerID].calls.Load(); got != 0 {
			t.Errorf("the Worker's searcher ran %d times", got)
		}

		detached := rpc.Detached(c.Worker.Key)
		rpctestv1connect.PingService.Mount(detached, c.pingers[c.workerID])
		_, err = rpctestv1connect.RecordService.Call(detached).Record(t.Context(), &rpctestv1.RecordRequest{})
		if why, ok := rpc.NotSent(err); why != rpc.Disconnected || !ok || rpc.CodeOf(err) != rpc.CodeUnavailable {
			t.Errorf("a call through a Detached dispatch with the Controller live = %v, NotSent %v %v", err, why, ok)
		}
		if got := c.recorder.calls.Load(); got != 0 {
			t.Errorf("the Controller's recorder ran %d times", got)
		}

		stranger := role.NodeID{UUID: storage.NewUUID()}
		_, err = rpctestv1connect.PingService.On(c.cluster, stranger).Ping(t.Context(), &rpctestv1.PingRequest{})
		if why, ok := rpc.NotSent(err); why != rpc.NotHolder || !ok || err.Error() != "failed_precondition: node "+stranger.String()+" is not in the roster" || rpc.Unheld(err) != "" {
			t.Errorf("a call to a Node outside the roster = %v, NotSent %v %v, Unheld %q", err, why, ok, rpc.Unheld(err))
		}
	})
}

func TestCallsBetweenVersionsNeverRun(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "0.0.0-a", "0.0.0-b")
		c.Connect(t)
		_, err := rpctestv1connect.RecordService.Call(c.worker).Record(t.Context(), &rpctestv1.RecordRequest{})
		if why, ok := rpc.NotSent(err); why != rpc.Mismatched || !ok {
			t.Errorf("a call between versions = %v, NotSent %v %v", err, why, ok)
		}
		if got := c.recorder.calls.Load(); got != 0 {
			t.Errorf("the Controller's recorder ran %d times", got)
		}
	})
}

func TestACallWhoseLinkDiesIsLost(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		release := make(chan struct{})
		c.pingers[c.workerID].release = release
		done := make(chan error)
		go func() {
			_, err := rpctestv1connect.PingService.On(c.cluster, c.workerID).Ping(context.Background(), &rpctestv1.PingRequest{})
			done <- err
		}()
		synctest.Wait()
		for _, f := range []fault.Fault{fault.Reset{}, fault.Refuse{}} {
			if _, err := c.Net.Path(linktest.ControllerAddr, linktest.WorkerAddr).Set(fault.Rule{ID: f.String(), Fault: f}); err != nil {
				t.Fatal(err)
			}
		}
		err := <-done
		close(release)
		if _, notSent := rpc.NotSent(err); notSent || !rpc.Lost(err) || rpc.Answered(err) {
			t.Errorf("a call whose link died after sending = %v (code %v), want Lost and unanswered", err, rpc.CodeOf(err))
		}
	})
}

func TestACallCarriesAMessageAsLargeAsTheTorrentCap(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		text := strings.Repeat("x", 11<<20)
		res, err := rpctestv1connect.RecordService.Call(c.worker).Record(t.Context(), &rpctestv1.RecordRequest{Text: text})
		if err != nil {
			t.Fatalf("an 11 MiB request and response over the link: %v", err)
		}
		if len(res.GetText()) != len(text) {
			t.Fatalf("the response carried %d bytes, want %d", len(res.GetText()), len(text))
		}
	})
}

func TestAResponseOverTheMessageCapIsNoCallCutShort(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := newCluster(t, "", "")
		c.Connect(t)
		text := strings.Repeat("x", link.MaxMessage-20)
		_, err := rpctestv1connect.RecordService.Call(c.worker).Record(t.Context(), &rpctestv1.RecordRequest{Text: text})
		if rpc.CodeOf(err) != rpc.CodeResourceExhausted || rpc.CutShort(err) {
			t.Errorf("a call whose response is over the link's cap = %v (code %v), want resource exhausted and not cut short", err, rpc.CodeOf(err))
		}
	})
}
