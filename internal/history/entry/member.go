package entry

import "fmt"

// Hearing is how a Member hears a kind. Exactly one of Label, Shares and
// BellOnly is set, and On only with Label: Catalog.Seal panics otherwise.
type Hearing struct {
	// Label is the kind's switch on Your Account: "Ready to watch".
	Label string
	// On is on for a new Email and a new connection.
	On bool
	// Shares is the kind whose switch this kind follows.
	Shares Kind
	// BellOnly: only the list gets it, and it has no switch.
	BellOnly bool
}

// Member is the half of a row a Member hears: how and in which words.
type Member[F Facts] struct {
	Hearing
	// Render is never given a nil Context.Member.
	Render func(f F, c Context) Message
}

// Switch is one Member switch with every kind it turns on.
type Switch struct {
	Kind  Kind
	Label string
	On    bool
	// Kinds is Kind, then each kind whose Shares is Kind.
	Kinds []Kind
}

// UnknownSwitchError is a kind that isn't one of the catalog's switches.
type UnknownSwitchError struct{ Kind Kind }

func (e *UnknownSwitchError) Error() string { return fmt.Sprintf("%s isn't a Member switch", e.Kind) }

func (h Hearing) valid() bool {
	set := 0
	for _, on := range []bool{h.Label != "", h.Shares != "", h.BellOnly} {
		if on {
			set++
		}
	}
	return set == 1 && (!h.On || h.Label != "")
}
