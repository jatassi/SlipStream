package trash_test

import (
	"testing"
	"testing/synctest"

	conformance "github.com/jatassi/slipstream/conformance/trash"
	"github.com/jatassi/slipstream/fakes/fake/faketest"
	"github.com/jatassi/slipstream/fakes/scenario"
	faketrash "github.com/jatassi/slipstream/fakes/trash"
)

func TestFakeTrashConforms(t *testing.T) {
	for _, s := range []scenario.Scenario{{}, {Trash: &scenario.Trash{Snapshot: "b"}}} {
		t.Run("loopback", func(t *testing.T) {
			f := faketest.Loopback(t, faketrash.Fake, s)
			conformance.Run(t, conformance.Target{Endpoints: faketrash.Endpoints(f.Address), Client: f.Client})
		})
		t.Run("in memory", func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				f := faketest.InMemory(t, faketrash.Fake, s)
				conformance.Run(t, conformance.Target{Endpoints: faketrash.Endpoints(f.Address), Client: f.Client})
			})
		})
	}
}
