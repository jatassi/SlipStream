package node

import (
	"testing"

	"github.com/jatassi/slipstream/internal/lifecycle"

	"github.com/jatassi/slipstream/internal/system"
)

func claimed(c system.Claim) *system.Claim { return &c }

func TestTrayLine(t *testing.T) {
	for _, c := range []struct {
		reply StatusReply
		want  string
	}{
		{StatusReply{Claim: claimed(system.Unclaimed)}, "Not set up · open SlipStream to set it up"},
		{StatusReply{Claim: claimed(system.Controller)}, "Controller · running"},
		{StatusReply{Claim: claimed(system.Worker), Controller: &ControllerStatus{Name: "home", Reachable: true}}, "Worker of home · running"},
		{StatusReply{Claim: claimed(system.Worker), Controller: &ControllerStatus{Name: "home"}}, "Worker of home · Controller unreachable"},
		{StatusReply{Claim: claimed(system.Worker)}, "Worker · joining"},
		{StatusReply{Claim: claimed(system.Controller), Update: &UpdateStatus{Available: "2.5.1"}}, "Controller · Update available: 2.5.1"},
		{StatusReply{Claim: claimed(system.Controller), Update: &UpdateStatus{Stage: lifecycle.Quiescing, From: "2.5.0", To: "2.5.1", Available: "2.5.1"}}, "Controller · Updating to 2.5.1"},
		{StatusReply{Claim: claimed(system.Worker), Controller: &ControllerStatus{Name: "home"}, Update: &UpdateStatus{Stage: lifecycle.Trial, From: "2.5.0", To: "2.5.1"}}, "Worker of home · Updating to 2.5.1"},
		{StatusReply{Claim: claimed(system.Controller), Handover: "nas"}, "Making nas the Controller"},
		{StatusReply{Claim: claimed(system.Worker), Controller: &ControllerStatus{Name: "home", Reachable: true}, Handover: "nas"}, "Making nas the Controller"},
	} {
		if got := trayLine(c.reply); got != c.want {
			t.Errorf("trayLine(%+v) = %q, want %q", c.reply, got, c.want)
		}
	}
}
