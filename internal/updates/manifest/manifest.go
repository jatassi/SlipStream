// Package manifest is the signed list of files a release publishes for each
// platform, and Verify, which turns its signed bytes into a Manifest.
//
// It is a frozen format: fields are only added, unknown fields are ignored
// and Format stays 1, so every older binary reads every newer manifest.
package manifest

import (
	"bytes"
	"crypto"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"strings"
	"time"

	"aead.dev/minisign"
)

const Format = 1

type Manifest struct {
	Format    int        `json:"format"`
	Version   string     `json:"version"`
	Channel   Channel    `json:"channel"`
	Published time.Time  `json:"published"`
	Notes     string     `json:"notes"`
	Platforms []Platform `json:"platforms"`
	Cues      []string   `json:"cues,omitempty"`
}

type Channel string

const (
	Stable Channel = "stable"
	Beta   Channel = "beta"
)

func (c *Channel) UnmarshalText(text []byte) error {
	switch v := Channel(text); v {
	case Stable, Beta:
		*c = v
		return nil
	default:
		return fmt.Errorf("channel %q is neither stable nor beta", text)
	}
}

type Platform struct {
	OS     string  `json:"os"`
	Arch   string  `json:"arch"`
	Files  []File  `json:"files"`
	Wholes []Whole `json:"wholes,omitempty"`
}

// File is one file of the program folder. Name is its slash path inside
// that folder and Asset the release asset that holds its bytes.
type File struct {
	Name   string `json:"name"`
	Asset  string `json:"asset"`
	Size   int64  `json:"size"`
	SHA256 string `json:"sha256"`
	Exec   bool   `json:"exec"`
}

// Whole is an install kind's single download that replaces the whole
// program at once, such as the macOS bundle or the AppImage.
type Whole struct {
	Kind   WholeKind `json:"kind"`
	Asset  string    `json:"asset"`
	Size   int64     `json:"size"`
	SHA256 string    `json:"sha256"`
}

type WholeKind string

const (
	App      WholeKind = "app"
	AppImage WholeKind = "appimage"
)

// Set is the bytes as published: manifest.json and each signature file.
type Set struct {
	Manifest   []byte
	Signatures [][]byte
}

// KeyID is minisign's key id, in the byte order minisign prints it.
type KeyID [8]byte

type Key struct {
	ID  KeyID
	pub minisign.PublicKey
}

// ParseKey reads a minisign public key, with or without its untrusted
// comment line.
func ParseKey(text string) (Key, error) {
	var pub minisign.PublicKey
	if err := pub.UnmarshalText([]byte(strings.TrimSpace(text))); err != nil {
		return Key{}, fmt.Errorf("read the minisign public key: %w", err)
	}
	return Key{ID: idOf(pub.ID()), pub: pub}, nil
}

func idOf(id uint64) KeyID {
	var k KeyID
	binary.BigEndian.PutUint64(k[:], id)
	return k
}

// Want is what the caller expects: the tag it came from (a feed release)
// or the version it was told (a Worker), and the platform it runs on.
// Empty fields aren't checked.
type Want struct {
	Tag      string
	Version  string
	OS, Arch string
}

var (
	ErrUnsigned   = errors.New("no signature by a known key")
	ErrBadVersion = errors.New("manifest version differs from the release")
	ErrNoPlatform = errors.New("no line for this platform")
	ErrFormat     = errors.New("manifest format above this binary's")
	ErrMalformed  = errors.New("a file line is malformed")
)

// Verify checks at least one signature against a key picked by its id,
// then parses the manifest, then checks Want, then checks that every File
// and Whole of every platform is well formed. It answers the key that
// verified. A signature by an unknown key is skipped, so a rotation that
// signs with two keys verifies on a Node that knows either.
func Verify(s Set, keys []Key, w Want) (Manifest, KeyID, error) {
	by, ok := signedBy(s, keys)
	if !ok {
		return Manifest{}, KeyID{}, ErrUnsigned
	}
	m, err := parse(s.Manifest)
	if err != nil {
		return Manifest{}, KeyID{}, err
	}
	if err := m.check(w); err != nil {
		return Manifest{}, KeyID{}, err
	}
	if err := m.wellFormed(); err != nil {
		return Manifest{}, KeyID{}, err
	}
	return m, by, nil
}

func signedBy(s Set, keys []Key) (KeyID, bool) {
	for _, text := range s.Signatures {
		var sig minisign.Signature
		if sig.UnmarshalText(text) != nil {
			continue
		}
		for _, k := range keys {
			if k.pub.ID() == sig.KeyID && minisign.Verify(k.pub, s.Manifest, text) {
				return k.ID, true
			}
		}
	}
	return KeyID{}, false
}

func parse(b []byte) (Manifest, error) {
	var head struct {
		Format int `json:"format"`
	}
	if err := json.Unmarshal(b, &head); err != nil {
		return Manifest{}, fmt.Errorf("read the manifest: %w: %w", ErrMalformed, err)
	}
	if head.Format > Format {
		return Manifest{}, fmt.Errorf("format %d: %w", head.Format, ErrFormat)
	}
	if head.Format < 1 {
		return Manifest{}, fmt.Errorf("format %d: %w", head.Format, ErrMalformed)
	}
	var m Manifest
	if err := json.Unmarshal(b, &m); err != nil {
		return Manifest{}, fmt.Errorf("read the manifest: %w: %w", ErrMalformed, err)
	}
	return m, nil
}

func (m Manifest) check(w Want) error {
	if w.Tag != "" && strings.TrimPrefix(w.Tag, "v") != m.Version {
		return fmt.Errorf("%s for tag %s: %w", m.Version, w.Tag, ErrBadVersion)
	}
	if w.Version != "" && w.Version != m.Version {
		return fmt.Errorf("%s for %s: %w", m.Version, w.Version, ErrBadVersion)
	}
	if w.OS != "" || w.Arch != "" {
		if _, ok := m.Platform(w.OS, w.Arch); !ok {
			return fmt.Errorf("%s/%s: %w", w.OS, w.Arch, ErrNoPlatform)
		}
	}
	return nil
}

func (m Manifest) wellFormed() error {
	for _, p := range m.Platforms {
		for _, f := range p.Files {
			if !nameInside(f.Name) || !blob(f.Size, f.SHA256) || f.Asset != AssetName(m.Version, p.OS, p.Arch, f.Name) {
				return fmt.Errorf("file %q of %s/%s: %w", f.Name, p.OS, p.Arch, ErrMalformed)
			}
		}
		for _, wh := range p.Wholes {
			if !blob(wh.Size, wh.SHA256) || !wholeAsset(wh.Asset, m.Version, p.OS, p.Arch) {
				return fmt.Errorf("%s whole of %s/%s: %w", wh.Kind, p.OS, p.Arch, ErrMalformed)
			}
		}
	}
	return nil
}

func nameInside(name string) bool {
	return name != "." && fs.ValidPath(name) && !strings.ContainsAny(name, `\:`)
}

func blob(size int64, sum string) bool {
	if size <= 0 || len(sum) != 64 {
		return false
	}
	for _, c := range sum {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

func wholeAsset(asset, version, goos, arch string) bool {
	name, ok := strings.CutPrefix(asset, AssetName(version, goos, arch, ""))
	return ok && name != "" && !strings.ContainsAny(name, `/\`) && asset == AssetName(version, goos, arch, name)
}

func (m Manifest) Platform(goos, arch string) (Platform, bool) {
	for _, p := range m.Platforms {
		if p.OS == goos && p.Arch == arch {
			return p, true
		}
	}
	return Platform{}, false
}

// Encode writes m with its keys in field order, which is what CI and the
// harness sign.
func Encode(m Manifest) ([]byte, error) {
	var b bytes.Buffer
	enc := json.NewEncoder(&b)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(m); err != nil {
		return nil, fmt.Errorf("encode the manifest: %w", err)
	}
	return b.Bytes(), nil
}

// Sign answers one .minisig over manifestJSON.
func Sign(manifestJSON []byte, key minisign.PrivateKey) ([]byte, error) {
	sig, err := key.Sign(nil, manifestJSON, crypto.Hash(0))
	if err != nil {
		return nil, fmt.Errorf("sign the manifest: %w", err)
	}
	return sig, nil
}

// SignatureName is the asset name of the signature by key id.
func SignatureName(id KeyID) string {
	return "manifest.json." + hex.EncodeToString(id[:]) + ".minisig"
}

// AssetName is the release asset that holds a program file:
// "slipstream-2.5.1-windows-amd64-ffmpeg.exe".
func AssetName(version, goos, arch, name string) string {
	return strings.ToLower("slipstream-" + version + "-" + goos + "-" + arch + "-" + name)
}
