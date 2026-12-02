package relaying

import (
	"github.com/jatassi/slipstream/internal/link"
	"github.com/jatassi/slipstream/internal/netmodel"
)

type Listener struct {
	Transport link.Transport
	Public    uint16
	Family    netmodel.Family
	// Err is why the listener didn't bind, empty when it is bound.
	Err string
}
