package handover_test

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"testing"
	"testing/synctest"
	"time"
	_ "time/tzdata"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/internal/handover"
	"github.com/jatassi/slipstream/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/link/linktest"
	handoverv1 "github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1"
	"github.com/jatassi/slipstream/internal/pb/slipstream/handover/v1/handoverv1connect"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestTheServicesCheckTheCaller holds design.md's deviation 5:
// HandoverPeerService on a running Controller admits its own Nodes only,
// and on a paused half answers the record's peer.
func TestTheServicesCheckTheCaller(t *testing.T) {
	status := func(ctx context.Context, c handoverv1connect.HandoverPeerServiceClient) (handoverv1.Answer, error) {
		res, err := c.Status(ctx, &handoverv1.StatusRequest{Id: "a"})
		return res.GetAnswer(), err
	}
	goes := func(ctx context.Context, c handoverv1connect.HandoverPeerServiceClient) (handoverv1.Answer, error) {
		_, err := c.Go(ctx, &handoverv1.GoRequest{Id: "a"})
		return 0, err
	}
	for _, row := range []struct {
		name   string
		paused bool
		roster bool
		call   func(context.Context, handoverv1connect.HandoverPeerServiceClient) (handoverv1.Answer, error)
		answer handoverv1.Answer
		code   rpc.Code
	}{
		{name: "a roster Node asks a running Controller for Status", roster: true, call: status, answer: handoverv1.Answer_ANSWER_TOOK_OVER},
		{name: "a roster Node sends a running Controller Go", roster: true, call: goes},
		{name: "another key asks a running Controller for Status", call: status, code: rpc.CodePermissionDenied},
		{name: "another key sends a running Controller Go", call: goes, code: rpc.CodePermissionDenied},
		{name: "the peer asks a paused half for Status", paused: true, call: status, answer: handoverv1.Answer_ANSWER_SWAPPED},
	} {
		t.Run(row.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				served := http.NewServeMux()
				p := linktest.New(t, linktest.Side{Lockstep: served}, linktest.Side{})
				p.Connect(t)
				svc := peerService(t, p, row.paused, row.roster)
				served.Handle("/", mountPeer(p.Controller, svc))
				client := handoverv1connect.HandoverPeerService.Call(rpc.NewDispatch(p.Worker.Link, p.Worker.Key, p.Controller.Key, func(role.Name) bool { return false }))
				answer, err := row.call(t.Context(), client)
				if rpc.CodeOf(err) != row.code && (row.code != 0 || err != nil) {
					t.Fatalf("the call failed with %v, want code %v", err, row.code)
				}
				if answer != row.answer {
					t.Errorf("the answer is %v, want %v", answer, row.answer)
				}
			})
		})
	}
}

// peerService is the Controller side's Service: paused with a swapped
// record whose peer is the Worker, or a running Controller stamped with
// change a whose roster lists the Worker when roster is set.
func peerService(t *testing.T, p *linktest.Pair, paused, roster bool) *handover.Service {
	t.Helper()
	dir := lifecycle.Dir{Path: t.TempDir()}
	cfg := handover.Config{Dir: dir, Clock: time.Now, Log: slog.New(slog.DiscardHandler)}
	if paused {
		op := &lifecycle.Handover{ID: "a", Peer: lifecycle.Peer{Key: p.Worker.Key[:]}, Receive: &lifecycle.Receive{Stage: lifecycle.ReceiveSwapped, Generation: 1}}
		if err := dir.Begin(op); err != nil {
			t.Fatal(err)
		}
	} else {
		cfg.Stamp = func(context.Context) (handover.Stamp, error) {
			return handover.Stamp{ID: "a", Outcome: handover.OutcomeChanged}, nil
		}
		cfg.Gather.Members = func(context.Context) ([]handover.Member, error) {
			members := []handover.Member{{Key: p.Controller.Key}}
			if roster {
				members = append(members, handover.Member{Key: p.Worker.Key})
			}
			return members, nil
		}
	}
	return handover.New(cfg)
}

// mountPeer is the Controller side's dispatch with svc's peer service on
// it, as node mounts it on a half.
func mountPeer(n *linktest.Node, svc *handover.Service) *rpc.Dispatch {
	d := rpc.NewDispatch(n.Link, n.Key, n.Key, func(role.Name) bool { return false })
	handoverv1connect.HandoverPeerService.Mount(rpc.NewCluster(d, handover.OneRow{}), svc.Peer())
	return d
}

// TestCheckAnswers holds the target's half of the preview: Check answers
// the Checks' facts, the zone's offsets, and only bytes to time when
// probing.
func TestCheckAnswers(t *testing.T) {
	newYork, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 1, 10, 12, 0, 0, 0, time.UTC)
	errFiles := errors.New("open /etc/ssl/home.pem: no such file")
	errMail := errors.New("dial tcp smtp.example.com:587: connection refused")
	server := &handoverv1.MailServer{Host: "smtp.example.com", Port: 587, Security: "starttls"}
	for _, row := range []struct {
		name string
		req  *handoverv1.CheckRequest
		mail error
		cert error
		zone *time.Location
		want *handoverv1.CheckResponse
	}{
		{
			name: "no mail, no certificate files, a zone with no transitions",
			req:  &handoverv1.CheckRequest{},
			zone: time.UTC,
			want: &handoverv1.CheckResponse{FreeBytes: 5 << 30, Record: "update", Version: "2.0.0", Offsets: &handoverv1.Offsets{},
				Mail: handoverv1.MailReach_MAIL_REACH_NONE, Certificate: handoverv1.CertificateFiles_CERTIFICATE_FILES_NOT_FILES},
		},
		{
			name: "mail reached, certificate files that open, a zone with transitions",
			req:  &handoverv1.CheckRequest{Certificate: &handoverv1.CertificatePaths{Cert: "/etc/ssl/home.pem", Key: "/etc/ssl/home.key", Name: "home.example.com"}, Mail: server},
			zone: newYork,
			want: &handoverv1.CheckResponse{FreeBytes: 5 << 30, Record: "update", Version: "2.0.0",
				Offsets: &handoverv1.Offsets{Now: -5 * 3600, Next: []*handoverv1.Transition{
					{AtUnix: time.Date(2026, 3, 8, 7, 0, 0, 0, time.UTC).Unix(), Offset: -4 * 3600},
					{AtUnix: time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC).Unix(), Offset: -5 * 3600},
				}},
				Mail: handoverv1.MailReach_MAIL_REACH_REACHED, Certificate: handoverv1.CertificateFiles_CERTIFICATE_FILES_OK},
		},
		{
			name: "mail failed, certificate files that don't open",
			req:  &handoverv1.CheckRequest{Certificate: &handoverv1.CertificatePaths{Cert: "/etc/ssl/home.pem", Key: "/etc/ssl/home.key"}, Mail: server},
			mail: errMail,
			cert: errFiles,
			zone: time.UTC,
			want: &handoverv1.CheckResponse{FreeBytes: 5 << 30, Record: "update", Version: "2.0.0", Offsets: &handoverv1.Offsets{},
				Mail: handoverv1.MailReach_MAIL_REACH_FAILED, MailHost: "smtp.example.com", MailPort: 587,
				Certificate: handoverv1.CertificateFiles_CERTIFICATE_FILES_FAILED},
		},
		{
			name: "a probe",
			req:  &handoverv1.CheckRequest{ProbeOffset: handover.ChunkSize},
			zone: time.UTC,
			want: &handoverv1.CheckResponse{Probe: make([]byte, handover.ChunkSize)},
		},
	} {
		t.Run(row.name, func(t *testing.T) {
			svc := handover.New(handover.Config{
				Clock:   func() time.Time { return now },
				Version: "2.0.0",
				Self:    role.NodeID{UUID: storage.NewUUID()},
				Log:     slog.New(slog.DiscardHandler),
				Checks: handover.Checks{
					Free:   func(context.Context) (int64, error) { return 5 << 30, nil },
					Record: func() (string, error) { return "update", nil },
					Mail: func(_ context.Context, host string, port uint16, security string) error {
						if host != server.GetHost() || uint32(port) != server.GetPort() || security != server.GetSecurity() {
							t.Errorf("dialed %s:%d with %s, want home's %v", host, port, security, server)
						}
						return row.mail
					},
					Certificate: func(context.Context, string, string, string) error { return row.cert },
					Zone:        func() *time.Location { return row.zone },
				},
			})
			got, err := svc.Node().Check(t.Context(), row.req)
			if err != nil {
				t.Fatal(err)
			}
			if !proto.Equal(got, row.want) {
				t.Errorf("Check answered %v, want %v", got, row.want)
			}
		})
	}
}
