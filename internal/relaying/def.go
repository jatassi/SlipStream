package relaying

import (
	"google.golang.org/protobuf/proto"

	relayingv1 "github.com/jatassi/slipstream/internal/pb/slipstream/relaying/v1"
	"github.com/jatassi/slipstream/internal/role"
)

// Def is the Relaying Role. The Controller derives the Relay Node's intent
// from reachability's table. The Relay Node reports its listeners and live
// figures as facts and its bytes per UTC day as results.
var Def = role.Def[*relayingv1.Intent, *relayingv1.Facts, *relayingv1.Result]{Name: role.Relaying, Notable: notable}

func notable(last, next *relayingv1.Facts) bool { return !proto.Equal(last, next) }

// Holder is the Relaying holder half as Relay.Run sees it.
type Holder = role.Holder[*relayingv1.Intent, *relayingv1.Facts, *relayingv1.Result]
