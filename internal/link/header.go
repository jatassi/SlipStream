package link

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net/netip"
	"time"

	"google.golang.org/protobuf/proto"

	linkv1 "github.com/jatassi/slipstream/internal/pb/slipstream/link/v1"
)

// maxHeader bounds the frozen header framing: after the kind byte, a
// big-endian uint16 length, then that many bytes of the marshaled header.
const maxHeader = 1 << 10

var ErrHeader = errors.New("link: malformed stream header")

type Transport uint8

const (
	TCP Transport = iota + 1
	UDP
)

// Forward is a parsed Forward header. Client and Public are never
// ::ffff:-mapped. ID is the forward's Exposure id.
type Forward struct {
	ID        [16]byte
	Client    netip.AddrPort
	Public    netip.AddrPort
	Transport Transport
}

// OpenForward opens a Forward stream to key's live session, on any
// version, and writes f as its header.
func (l *Link) OpenForward(ctx context.Context, to Key, f Forward) (Stream, error) {
	st, err := l.OpenStream(ctx, to, KindForward)
	if err != nil {
		return nil, err
	}
	h := &linkv1.Forward{
		ForwardId: f.ID[:],
		Client:    addressProto(f.Client),
		Public:    addressProto(f.Public),
		Transport: linkv1.Transport(f.Transport),
	}
	if err := writeHeader(st, h); err != nil {
		_ = st.Reset()
		return nil, err
	}
	return st, nil
}

// ReadForward reads the header within Timings.Handshake, which the link
// set as s's read deadline before its handler saw it. A missing or
// unknown transport, an id of another length or an unparsable address is
// ErrHeader.
func ReadForward(s Stream) (Forward, error) {
	var h linkv1.Forward
	if err := readHeader(s, &h); err != nil {
		return Forward{}, err
	}
	var f Forward
	switch h.GetTransport() {
	case linkv1.Transport_TRANSPORT_TCP:
		f.Transport = TCP
	case linkv1.Transport_TRANSPORT_UDP:
		f.Transport = UDP
	case linkv1.Transport_TRANSPORT_UNSPECIFIED:
		return Forward{}, fmt.Errorf("%w: no transport", ErrHeader)
	default:
		return Forward{}, fmt.Errorf("%w: transport %d", ErrHeader, h.GetTransport())
	}
	if len(h.GetForwardId()) != len(f.ID) {
		return Forward{}, fmt.Errorf("%w: a forward id of %d bytes", ErrHeader, len(h.GetForwardId()))
	}
	copy(f.ID[:], h.GetForwardId())
	var err error
	if f.Client, err = addressFromProto(h.GetClient()); err != nil {
		return Forward{}, err
	}
	if f.Public, err = addressFromProto(h.GetPublic()); err != nil {
		return Forward{}, err
	}
	return f, nil
}

func addressProto(ap netip.AddrPort) *linkv1.Address {
	return &linkv1.Address{Ip: ap.Addr().Unmap().AsSlice(), Port: uint32(ap.Port())}
}

func addressFromProto(a *linkv1.Address) (netip.AddrPort, error) {
	ip, ok := netip.AddrFromSlice(a.GetIp())
	if !ok || a.GetPort() > 0xffff {
		return netip.AddrPort{}, fmt.Errorf("%w: an address of %d bytes and port %d", ErrHeader, len(a.GetIp()), a.GetPort())
	}
	return netip.AddrPortFrom(ip.Unmap(), uint16(a.GetPort())), nil //nolint:gosec // checked against 0xffff above
}

func writeHeader(s Stream, m proto.Message) error {
	b, err := proto.Marshal(m)
	if err != nil {
		return fmt.Errorf("marshal stream header: %w", err)
	}
	if len(b) > maxHeader {
		return fmt.Errorf("a stream header of %d bytes, over %d", len(b), maxHeader)
	}
	if _, err := s.Write(binary.BigEndian.AppendUint16(nil, uint16(len(b)))); err != nil { //nolint:gosec // checked against maxHeader above
		return fmt.Errorf("write stream header: %w", err)
	}
	if _, err := s.Write(b); err != nil {
		return fmt.Errorf("write stream header: %w", err)
	}
	return nil
}

// readHeader reads one framed header into m and clears s's read deadline.
func readHeader(s Stream, m proto.Message) error {
	var n [2]byte
	if _, err := io.ReadFull(s, n[:]); err != nil {
		return fmt.Errorf("read stream header: %w", err)
	}
	size := binary.BigEndian.Uint16(n[:])
	if size > maxHeader {
		return fmt.Errorf("%w: %d bytes, over %d", ErrHeader, size, maxHeader)
	}
	b := make([]byte, size)
	if _, err := io.ReadFull(s, b); err != nil {
		return fmt.Errorf("read stream header: %w", err)
	}
	if err := proto.Unmarshal(b, m); err != nil {
		return fmt.Errorf("%w: %w", ErrHeader, err)
	}
	if err := s.SetReadDeadline(time.Time{}); err != nil {
		return fmt.Errorf("read stream header: %w", err)
	}
	return nil
}
