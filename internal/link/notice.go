package link

import (
	"crypto/ed25519"
	"errors"
	"time"

	"google.golang.org/protobuf/proto"

	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

// Notice is a Controller's word that NewKey now controls its Nodes, signed
// by the key it replaces.
type Notice struct {
	NewKey     Key
	Name       string
	Addresses  Addresses
	Generation uint64
	// IssuedAt is for display only.
	IssuedAt time.Time
}

// noticeDomain prefixes every signed notice, so a notice signature can't be
// replayed as anything else this key signs.
const noticeDomain = "slipstream handover notice v1\x00"

var ErrBadNotice = errors.New("link: the notice doesn't verify")

// SignNotice signs n under k over noticeDomain and the serialized notice.
func SignNotice(k PrivateKey, n Notice) Redirect {
	b, err := proto.MarshalOptions{Deterministic: true}.Marshal(&linkv1.HandoverNotice{
		NewKey:            n.NewKey[:],
		Addresses:         n.Addresses.Proto(),
		IssuedAtUnixMicro: n.IssuedAt.UnixMicro(),
		Name:              n.Name,
		Generation:        n.Generation,
	})
	if err != nil {
		panic(err)
	}
	return Redirect{Notice: b, Signature: ed25519.Sign(k.key, append([]byte(noticeDomain), b...))}
}

// ReadNotice verifies r under signer over noticeDomain and the notice, and
// parses it. A bad signature, a short key, a malformed notice or a zero
// generation is ErrBadNotice.
func ReadNotice(signer Key, r Redirect) (Notice, error) {
	if !ed25519.Verify(signer[:], append([]byte(noticeDomain), r.Notice...), r.Signature) {
		return Notice{}, ErrBadNotice
	}
	var p linkv1.HandoverNotice
	if err := proto.Unmarshal(r.Notice, &p); err != nil {
		return Notice{}, ErrBadNotice
	}
	key, err := KeyFromBytes(p.GetNewKey())
	if err != nil {
		return Notice{}, ErrBadNotice
	}
	addrs, err := AddressesFromProto(p.GetAddresses())
	if err != nil || p.GetGeneration() == 0 {
		return Notice{}, ErrBadNotice
	}
	return Notice{
		NewKey:     key,
		Name:       p.GetName(),
		Addresses:  addrs,
		Generation: p.GetGeneration(),
		IssuedAt:   time.UnixMicro(p.GetIssuedAtUnixMicro()),
	}, nil
}
