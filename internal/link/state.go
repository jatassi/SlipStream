package link

import (
	"errors"
	"fmt"
	"net/netip"

	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

// Trust is what this Node admits a peer key as. The link never sees Node
// records or pairing files, only this answer.
type Trust interface {
	Admit(key Key) Admission
}

// Admission is one of Refused, Pinned, Pairing, Superseded, Removed or
// Redirect.
type Admission interface{ admission() }

type (
	// Refused fails the TLS handshake.
	Refused struct{}
	// Pinned may say Hello and, once in step, call everything. A
	// Controller fills Generation, which its Welcome carries.
	Pinned struct{ Generation uint64 }
	// Pairing comes only from a Controller, and the session may call only
	// Pair.
	Pairing struct{}
	// Superseded is an old Controller's key: its Hello is answered with
	// the key that replaced it, and the proof that fences it when this
	// Node holds one.
	Superseded struct {
		By        Key
		Addresses Addresses
		Proof     []byte
	}
	// Removed is a key a Controller removed: its Hello is refused as
	// removed, and it may Pair again.
	Removed struct{}
	// Redirect is a Worker's key after this Node stopped being its
	// Controller: its Hello is answered with this signed notice of the
	// new Controller.
	Redirect struct{ Notice, Signature []byte }
)

func (Refused) admission()    {}
func (Pinned) admission()     {}
func (Pairing) admission()    {}
func (Superseded) admission() {}
func (Removed) admission()    {}
func (Redirect) admission()   {}

// State is Down or Live.
type State interface{ state() }

type (
	// Down is no live session. Refused is a kept peer's refusal of the
	// last Hello this Node sent it, zero when it answered otherwise or
	// was never reached.
	Down struct {
		Refused linkv1.RefusedReason
	}
	Live struct {
		Peer NodeInfo
		// Matched is false when the peer runs another version, so only
		// slipstream.link.v1 is served either way.
		Matched       bool
		Local, Remote netip.AddrPort
		// Dialed is true on the side that dialed the session.
		Dialed bool
		// Via is the relay a spliced session runs through, zero when
		// direct.
		Via Key
		// Generation is the peer's Welcome's controller_generation, 0
		// on the side that accepted the session.
		Generation uint64
	}
)

func (Down) state() {}
func (Live) state() {}

type Change struct {
	Key   Key
	State State
}

type Target struct {
	Key       Key
	Addresses Addresses
	// Spliceable: once direct attempts have failed for Config.DirectAfter
	// and a relay session is live, the keeper opens the session through the
	// relay, and keeps trying direct.
	Spliceable bool
	// Redirect rides every Hello to this target, nil for none.
	Redirect *Redirect
}

// NodeInfo is a Node's build and advertised addresses, as Hello carries it.
type NodeInfo struct {
	Version     string
	OS          string
	Arch        string
	InstallKind linkv1.InstallKind
	// Addresses is zero when the Node advertises none.
	Addresses Addresses
}

func (n NodeInfo) proto() *linkv1.NodeInfo {
	return &linkv1.NodeInfo{
		Version:     n.Version,
		Os:          n.OS,
		Arch:        n.Arch,
		InstallKind: n.InstallKind,
		Addresses:   n.Addresses.Proto(),
	}
}

func parseNodeInfo(p *linkv1.NodeInfo) (NodeInfo, error) {
	addrs, err := AddressesFromProto(p.GetAddresses())
	if err != nil {
		return NodeInfo{}, fmt.Errorf("peer's addresses: %w", err)
	}
	return NodeInfo{
		Version:     p.GetVersion(),
		OS:          p.GetOs(),
		Arch:        p.GetArch(),
		InstallKind: p.GetInstallKind(),
		Addresses:   addrs,
	}, nil
}

var (
	// ErrDisconnected is a call refused before sending: no live session.
	ErrDisconnected = errors.New("no live link session to the peer")
	// ErrMismatched is a lockstep call refused before sending: the peer
	// runs another version.
	ErrMismatched = errors.New("the peer runs another version of SlipStream, and calls between versions are off until both match")
	// ErrKeyMismatch is a Pair whose peer's key is not the Join Code's.
	ErrKeyMismatch = errors.New("the Controller's key doesn't match the Join Code")
)

// RefusedError is a peer's Refused answer to Pair or Hello.
type RefusedError struct {
	Reason linkv1.RefusedReason
}

func (e *RefusedError) Error() string { return "the peer refused: " + e.Reason.String() }

// RedirectError is a Hello answered with the notice of this Node's new
// Controller.
type RedirectError struct{ Redirect Redirect }

func (e *RedirectError) Error() string {
	return "the peer reported that this Node's Controller changed"
}

func (r Redirect) proto() *linkv1.Redirect {
	return &linkv1.Redirect{Notice: r.Notice, Signature: r.Signature}
}

func parseRedirect(p *linkv1.Redirect) Redirect {
	return Redirect{Notice: p.GetNotice(), Signature: p.GetSignature()}
}

// SupersededError is a Hello answered with the key that replaced this
// Node's.
type SupersededError struct {
	By        Key
	Addresses Addresses
	Proof     []byte
}

func (e *SupersededError) Error() string {
	return "the peer reported that key " + e.By.Fingerprint() + " superseded this Node"
}

func (s Superseded) proto() *linkv1.Superseded {
	return &linkv1.Superseded{ByKey: s.By[:], Addresses: s.Addresses.Proto(), Proof: s.Proof}
}

func parseSuperseded(p *linkv1.Superseded) (Superseded, error) {
	by, err := KeyFromBytes(p.GetByKey())
	if err != nil {
		return Superseded{}, fmt.Errorf("superseded: %w", err)
	}
	addrs, err := AddressesFromProto(p.GetAddresses())
	if err != nil {
		return Superseded{}, fmt.Errorf("superseded: %w", err)
	}
	return Superseded{By: by, Addresses: addrs, Proof: p.GetProof()}, nil
}

// SupersededProof is an old Controller key that a Controller replaced at
// a restore, with the proof that fences it.
type SupersededProof struct {
	Key   Key
	Proof []byte
}

func parseSupersededProofs(ps []*linkv1.SupersededProof) ([]SupersededProof, error) {
	out := make([]SupersededProof, 0, len(ps))
	for _, p := range ps {
		key, err := KeyFromBytes(p.GetOldKey())
		if err != nil {
			return nil, fmt.Errorf("superseded key: %w", err)
		}
		out = append(out, SupersededProof{Key: key, Proof: p.GetProof()})
	}
	return out, nil
}
