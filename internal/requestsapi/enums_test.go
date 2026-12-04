package requestsapi

import (
	"reflect"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/requests"
)

func enumOf[T any](t *testing.T, field string) string {
	t.Helper()
	f, ok := reflect.TypeFor[T]().FieldByName(field)
	if !ok {
		t.Fatalf("%s has no field %s", reflect.TypeFor[T](), field)
	}
	return f.Tag.Get("enum")
}

func wordsOf[V any](values []V, word func(V) string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = word(v)
	}
	return strings.Join(out, ",")
}

func TestEveryEnumNamesEveryRequestsValueInOrder(t *testing.T) {
	stages := wordsOf([]requests.Stage{
		requests.StagePending, requests.StageApproved, requests.StageSearching, requests.StageDownloading,
		requests.StageProcessing, requests.StageAvailable, requests.StageDenied,
	}, stageWord)
	delayed := strings.Join(delayedOf(requests.DelayedNoFile|requests.DelayedFailed|requests.DelayedUnmonitored), ",")
	outcomes := wordsOf([]requests.OutcomeKind{
		requests.OutcomeApproved, requests.OutcomeDenied, requests.OutcomeDeleted, requests.OutcomeNotPending,
		requests.OutcomeNotFound, requests.OutcomeTypeOff, requests.OutcomeNoRoot, requests.OutcomeCatalogUnreachable,
	}, outcomeWord)
	approvals := wordsOf([]requests.Approval{requests.ByAdmin, requests.ByAuto, requests.ByOwn, requests.ByLibrary},
		func(a requests.Approval) string { return *approvalWord(a) })
	blocked := wordsOf([]requests.Blocked{requests.BlockedTypeOff, requests.BlockedNoRoot},
		func(b requests.Blocked) string { return *blockedWord(b) })
	availability := wordsOf([]requests.Availability{
		requests.AvailabilityNone, requests.AvailabilityPartly, requests.AvailabilityRequested, requests.AvailabilityPlayable,
	}, availabilityWord)
	for _, c := range []struct{ name, got, want string }{
		{"followable.Stage", enumOf[followable](t, "Stage"), stages},
		{"levelStage.Stage", enumOf[levelStage](t, "Stage"), stages},
		{"Request.Stage", enumOf[Request](t, "Stage"), stages},
		{"brief.Stage", enumOf[brief](t, "Stage"), stages},
		{"AdminRequest.DelayedWhy", enumOf[AdminRequest](t, "DelayedWhy"), delayed},
		{"outcome.Outcome", enumOf[outcome](t, "Outcome"), outcomes},
		{"AdminRequest.Approval", enumOf[AdminRequest](t, "Approval"), approvals},
		{"AdminRequest.Blocked", enumOf[AdminRequest](t, "Blocked"), blocked},
		{"standing.Availability", enumOf[standing](t, "Availability"), availability},
	} {
		if c.got != c.want {
			t.Errorf("%s enum = %q, want %q", c.name, c.got, c.want)
		}
	}
	if got := approvalWord(requests.NotApproved); got != nil {
		t.Errorf("a Request that isn't approved words its approval %q, want null", *got)
	}
	if got := blockedWord(requests.NotBlocked); got != nil {
		t.Errorf("a Request nothing blocked words its block %q, want null", *got)
	}
}
