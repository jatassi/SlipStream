package link_test

import (
	"crypto/ed25519"
	"errors"
	"net/netip"
	"testing"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/jatassi/slipstream/internal/link"
	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

const domain = "slipstream handover notice v1\x00"

var homeSeed = [ed25519.SeedSize]byte{1}

func notice(t testing.TB) link.Notice {
	t.Helper()
	addrs, err := link.ParseAddresses([]netip.AddrPort{netip.MustParseAddrPort("127.0.0.9:8485")})
	if err != nil {
		t.Fatal(err)
	}
	return link.Notice{
		NewKey:     link.NewPrivateKey([32]byte{2}).Public(),
		Name:       "nas",
		Addresses:  addrs,
		Generation: 1,
		IssuedAt:   time.UnixMicro(1_700_000_000_000_000),
	}
}

// signed is p serialized and signed by homeSeed's key over prefix and the
// bytes.
func signed(t testing.TB, prefix string, p *linkv1.HandoverNotice) link.Redirect {
	t.Helper()
	b, err := proto.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	return link.Redirect{Notice: b, Signature: ed25519.Sign(ed25519.NewKeyFromSeed(homeSeed[:]), append([]byte(prefix), b...))}
}

func TestReadNotice(t *testing.T) {
	home := link.NewPrivateKey(homeSeed)
	good := notice(t)
	key := good.NewKey
	for _, c := range []struct {
		name string
		r    link.Redirect
		ok   bool
	}{
		{name: "a notice SignNotice signed", r: link.SignNotice(home, good), ok: true},
		{name: "another key's signature", r: link.SignNotice(link.NewPrivateKey([32]byte{3}), good)},
		{name: "signed without the domain", r: signed(t, "", &linkv1.HandoverNotice{NewKey: key[:], Name: "nas", Generation: 1})},
		{name: "a short key", r: signed(t, domain, &linkv1.HandoverNotice{NewKey: key[:31], Generation: 1})},
		{name: "a malformed notice", r: link.Redirect{Notice: []byte{0xff}, Signature: ed25519.Sign(ed25519.NewKeyFromSeed(homeSeed[:]), []byte(domain+"\xff"))}},
		{name: "a zero generation", r: signed(t, domain, &linkv1.HandoverNotice{NewKey: key[:], Name: "nas"})},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := link.ReadNotice(home.Public(), c.r)
			switch {
			case c.ok && (err != nil || got.NewKey != good.NewKey || got.Name != good.Name || got.Addresses != good.Addresses || got.Generation != good.Generation || !got.IssuedAt.Equal(good.IssuedAt)):
				t.Fatalf("ReadNotice = %+v, %v, want %+v", got, err, good)
			case !c.ok && !errors.Is(err, link.ErrBadNotice):
				t.Fatalf("ReadNotice = %+v, %v, want ErrBadNotice", got, err)
			}
		})
	}
}

// Whatever bytes arrive, ReadNotice accepts only a notice home's key
// signed over the domain, with a generation, and refuses the rest with
// ErrBadNotice.
func FuzzReadNotice(f *testing.F) {
	home := link.NewPrivateKey(homeSeed)
	good := link.SignNotice(home, notice(f))
	tampered := link.Redirect{Notice: append([]byte(nil), good.Notice...), Signature: good.Signature}
	tampered.Notice[len(tampered.Notice)-1] ^= 1
	key := notice(f).NewKey
	bare := signed(f, "", &linkv1.HandoverNotice{NewKey: key[:], Generation: 1})
	for _, r := range []link.Redirect{good, tampered, bare} {
		f.Add(r.Notice, r.Signature)
	}
	pub := home.Public()
	f.Fuzz(func(t *testing.T, b, sig []byte) {
		n, err := link.ReadNotice(home.Public(), link.Redirect{Notice: b, Signature: sig})
		if err != nil {
			if !errors.Is(err, link.ErrBadNotice) {
				t.Fatalf("ReadNotice refused with %v, not ErrBadNotice", err)
			}
			return
		}
		if !ed25519.Verify(pub[:], append([]byte(domain), b...), sig) || n.Generation == 0 {
			t.Fatalf("ReadNotice accepted %+v without home's signature over the domain or a generation", n)
		}
	})
}
