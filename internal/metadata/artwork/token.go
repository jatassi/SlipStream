package artwork

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"strings"

	"github.com/jatassi/slipstream/internal/storage"
)

// Route is where the artwork route answers a token, under the API.
const Route = "/api/v1/artwork/"

var ErrForged = errors.New("SlipStream didn't issue that artwork token")

// Minter makes and opens artwork tokens: the reference in URL-safe base64,
// a dot, then the first 16 bytes of its HMAC-SHA256 under the install's
// artwork key. A new upstream path is a new token, so the image a token
// names never changes.
type Minter struct{ key []byte }

func NewMinter(key []byte) Minter { return Minter{key: key} }

const (
	tokenVersion = 1
	// boundVersion leads a bound token's payload. The MAC covers it, so a
	// plain token never opens as a bound one, nor a bound one as plain.
	boundVersion = 2
	macBytes     = 16
	uuidBytes    = 16
)

var encoding = base64.RawURLEncoding.Strict()

// URL is the artwork route's address for r, without a size.
func (m Minter) URL(r Ref) string { return Route + m.Token(r) }

func (m Minter) Token(r Ref) string {
	return m.seal(append([]byte{tokenVersion}, refBytes(r)...))
}

// Bound mints a token for r that names to, a link's id. Its MAC is
// domain-separated from Token's, so neither opens as the other.
func (m Minter) Bound(to storage.UUID, r Ref) string {
	payload := append([]byte{boundVersion}, to.Bytes()...)
	return m.seal(append(payload, refBytes(r)...))
}

// Open is the reference token names, ErrForged for any token m didn't
// make.
func (m Minter) Open(token string) (Ref, error) {
	payload, err := m.unseal(token, tokenVersion)
	if err != nil {
		return Ref{}, err
	}
	return refOf(payload)
}

// OpenBound is the id and reference a Bound token names, ErrForged for any
// other token.
func (m Minter) OpenBound(token string) (storage.UUID, Ref, error) {
	payload, err := m.unseal(token, boundVersion)
	if err != nil || len(payload) < uuidBytes {
		return storage.UUID{}, Ref{}, ErrForged
	}
	to, err := storage.UUIDFromBytes(payload[:uuidBytes])
	if err != nil {
		return storage.UUID{}, Ref{}, ErrForged
	}
	r, err := refOf(payload[uuidBytes:])
	return to, r, err
}

func refBytes(r Ref) []byte {
	return []byte(string(r.Source) + "\x00" + string(r.Shape) + "\x00" + r.Path)
}

func (m Minter) seal(payload []byte) string {
	return encoding.EncodeToString(payload) + "." + encoding.EncodeToString(m.mac(payload))
}

// unseal is token's payload after its version, ErrForged unless m made it
// with version.
func (m Minter) unseal(token string, version byte) ([]byte, error) {
	p, s, ok := strings.Cut(token, ".")
	payload, perr := encoding.DecodeString(p)
	sum, serr := encoding.DecodeString(s)
	if !ok || perr != nil || serr != nil || !hmac.Equal(sum, m.mac(payload)) || len(payload) == 0 || payload[0] != version {
		return nil, ErrForged
	}
	return payload[1:], nil
}

func refOf(payload []byte) (Ref, error) {
	parts := strings.SplitN(string(payload), "\x00", 3)
	if len(parts) != 3 {
		return Ref{}, ErrForged
	}
	shape, err := ParseShape(parts[1])
	if err != nil {
		return Ref{}, ErrForged
	}
	return Ref{Source: SourceID(parts[0]), Shape: shape, Path: parts[2]}, nil
}

func (m Minter) mac(payload []byte) []byte {
	h := hmac.New(sha256.New, m.key)
	h.Write(payload)
	return h.Sum(nil)[:macBytes]
}
