package gateway

import (
	"testing"
	"time"

	"github.com/jatassi/slipstream/internal/netmodel"
)

// Each PCP result code (RFC 6887 section 7.4) answers what the spec's
// outcome table records for it, the ones fake-gateway doesn't play among
// them.
func TestEachPCPCodeIsItsAnswer(t *testing.T) {
	life := 30 * time.Second
	for _, c := range []struct {
		code byte
		want Answer
	}{
		{0, Answer{Kind: Granted, Lifetime: life}},                               // SUCCESS
		{2, Answer{Kind: Refused, Refused: netmodel.NotAuthorized, Code: 2}},     // NOT_AUTHORIZED
		{4, Answer{Kind: Refused, Refused: netmodel.NoAnswer, Code: 4}},          // UNSUPP_OPCODE
		{7, Answer{Kind: Retry, After: life, Code: 7}},                           // NETWORK_FAILURE
		{8, Answer{Kind: Retry, After: life, Code: 8}},                           // NO_RESOURCES
		{9, Answer{Kind: Refused, Refused: netmodel.NoAnswer, Code: 9}},          // UNSUPP_PROTOCOL
		{12, Answer{Kind: Refused, Refused: netmodel.AddressMismatch, Code: 12}}, // ADDRESS_MISMATCH
		{13, Answer{Kind: Refused, Refused: netmodel.NoAnswer, Code: 13}},        // EXCESSIVE_REMOTE_PEERS
	} {
		if got := pcpAnswer(c.code, life); got != c.want {
			t.Errorf("PCP result %d answers %+v, want %+v", c.code, got, c.want)
		}
	}
}
