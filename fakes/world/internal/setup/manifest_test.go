package setup

import (
	"testing"

	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/system"
)

func TestAManifestClaimFollowsTheReadinessRecord(t *testing.T) {
	cases := []struct {
		name  string
		setup scenario.Setup
		id    string
		ready system.Claim
		want  Claim
	}{
		{"a Controller the setup steps claimed in place", scenario.SetupController, "home", system.Unclaimed, ClaimController},
		{"a Worker the setup steps joined in place", scenario.SetupJoin, "nas", system.Unclaimed, ClaimWorker},
		{"a Node left Unclaimed", scenario.SetupNone, "", system.Unclaimed, ClaimUnclaimed},
		{"a spare that restored a Backup", scenario.SetupNone, "", system.Controller, ClaimController},
		{"home after it stepped down", scenario.SetupController, "home", system.Worker, ClaimWorker},
		{"nas after it took over", scenario.SetupJoin, "nas", system.Controller, ClaimController},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			n := Ran{Spec: scenario.Node{Name: "n", Setup: c.setup}, Ready: node.Ready{Claim: c.ready}}
			got, err := Entry(n, Member{ID: c.id})
			if err != nil {
				t.Fatal(err)
			}
			if got.Claim != c.want {
				t.Errorf("claim = %s, want %s", got.Claim, c.want)
			}
		})
	}
}
