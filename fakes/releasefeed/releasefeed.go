// Package releasefeed is fake-releasefeed: GitHub's release API for the
// SlipStream repository, which the Node's updates client reads. It plays
// in every Scenario, so endpoints.updates.feed never names GitHub, and
// lists the releases Publish put in its world's Shared, none until then.
package releasefeed

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/fault"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
	"github.com/jatassi/slipstream/internal/semver"
	"github.com/jatassi/slipstream/internal/updates/manifest"
)

var Fake = fake.Spec{
	Name: "releasefeed",
	TLS:  fake.FrontTLS,
	New:  newServer,
	Endpoints: func(e *node.EndpointsBlock, at fake.Address) {
		e.Updates.Feed = endpoint.MustParseURL(at.URL(""))
	},
	Online: fake.NoOnlineRun("GitHub's release API is read only by the Node's updates client; the conformance is its JSON shape, pinned by the fake's own test"),
	Cues:   []fake.CueSpec{BadSignature, UnknownKey, HashMismatch, CutDownload, SlowDownload, RateLimit, DowngradeOffer, Pulled},
}

// Each cue plays from now on, and stops with {"off": true}.
var (
	// BadSignature serves each manifest changed after it was signed.
	BadSignature = fake.CueSpec{Name: "bad-signature"}
	// UnknownKey serves each manifest signed only by a key no Node trusts.
	UnknownKey = fake.CueSpec{Name: "unknown-key"}
	// HashMismatch serves each program file with its last byte changed.
	HashMismatch = fake.CueSpec{Name: "hash-mismatch"}
	// CutDownload sends half of each program file, then closes.
	CutDownload = fake.CueSpec{Name: "cut-download"}
	// SlowDownload sends each program file at 64 KiB a second.
	SlowDownload = fake.CueSpec{Name: "slow-download"}
	// RateLimit answers the release list 403 for an hour, as GitHub does
	// for a network over its limit.
	RateLimit = fake.CueSpec{Name: "rate-limit"}
	// DowngradeOffer serves, under every release, the signed manifest of
	// the oldest one published.
	DowngradeOffer = fake.CueSpec{Name: "downgrade-offer"}
	// Pulled takes {"version": "9.0.1"} off the list, and its tag and
	// assets answer 404.
	Pulled = fake.CueSpec{Name: "pulled"}
)

// faultCues are the cues that play as a fault rule on one route.
var faultCues = map[string]fault.Rule{
	CutDownload.Name:  {Route: "asset", Fault: fault.Truncate{}},
	SlowDownload.Name: {Route: "asset", Fault: fault.SlowBody(64 << 10)},
	RateLimit.Name:    {Route: "releases", Fault: fault.Status{Code: http.StatusForbidden, RetryAfter: time.Hour, ResetHeader: "X-RateLimit-Reset"}},
}

type Toggle struct {
	Off bool `json:"off"`
}

type PulledArgs struct {
	Version string `json:"version"`
	Off     bool   `json:"off"`
}

type was struct {
	Was bool `json:"was"`
}

// Release is one published release: its tag and its assets by name.
type Release struct {
	Tag       string
	Published time.Time
	Assets    map[string][]byte
}

const sharedReleases = "releasefeed-releases"

// Publish replaces the releases the fake lists, newest first.
func Publish(s *fake.Shared, releases []Release) { s.Put(sharedReleases, slices.Clone(releases)) }

type server struct {
	env     fake.Env
	unknown minisign.PrivateKey

	mu     sync.Mutex
	on     map[string]bool
	pulled map[string]bool
}

func newServer(_ scenario.Scenario, env fake.Env) (fake.Server, error) {
	_, unknown, err := minisign.GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("releasefeed: %w", err)
	}
	s := &server{env: env, unknown: unknown, on: map[string]bool{}, pulled: map[string]bool{}}
	for _, cue := range []fake.CueSpec{BadSignature, UnknownKey, HashMismatch, DowngradeOffer} {
		if err := fake.OnCue(env, cue.Name, func(_ context.Context, a Toggle) (any, error) { return s.set(cue.Name, !a.Off), nil }); err != nil {
			return nil, err
		}
	}
	for name, rule := range faultCues {
		if err := fake.OnCue(env, name, func(_ context.Context, a Toggle) (any, error) { return s.fault(name, rule, !a.Off) }); err != nil {
			return nil, err
		}
	}
	if err := fake.OnCue(env, Pulled.Name, s.pull); err != nil {
		return nil, err
	}
	return fake.HTTP(env, fake.Routes{
		"releases":  {Pattern: "GET /releases", Handler: s.list},
		"tag":       {Pattern: "GET /releases/tags/{tag}", Handler: s.tag},
		"download":  {Pattern: "GET /releases/download/{tag}/{name}", Handler: s.download},
		"asset":     {Pattern: "GET /assets/{tag}/{name}", Handler: s.asset},
		"not-found": {Pattern: "/", Handler: http.NotFound},
	}), nil
}

func (s *server) set(cue string, on bool) was {
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.on[cue]
	s.on[cue] = on
	return was{before}
}

func (s *server) fault(cue string, rule fault.Rule, on bool) (any, error) {
	before := s.set(cue, on)
	rule.ID, rule.Target = s.env.Name+"-"+cue, fault.Target(s.env.Name)
	if !on {
		s.env.Faults.Clear(rule.ID)
		return before, nil
	}
	if before.Was {
		return before, nil
	}
	if _, err := s.env.Faults.Set(rule); err != nil {
		return nil, fmt.Errorf("cue %s: %w", cue, err)
	}
	return before, nil
}

func (s *server) pull(_ context.Context, a PulledArgs) (any, error) {
	v, err := semver.Parse(a.Version)
	if err != nil {
		return nil, fmt.Errorf("cue %s: %w", Pulled.Name, err)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	before := s.pulled[v.Tag()]
	s.pulled[v.Tag()] = !a.Off
	return was{before}, nil
}

// releases are the published releases as the cues playing now show them.
func (s *server) releases() []Release {
	v, _ := s.env.Shared.Get(sharedReleases)
	published, _ := v.([]Release)
	s.mu.Lock()
	on, pulled := maps.Clone(s.on), maps.Clone(s.pulled)
	s.mu.Unlock()
	var out []Release
	for _, r := range published {
		if !pulled[r.Tag] {
			out = append(out, s.shown(r, on, published[len(published)-1]))
		}
	}
	return out
}

// shown is r as the cues on show it, oldest the oldest release published.
func (s *server) shown(r Release, on map[string]bool, oldest Release) Release {
	r.Assets = maps.Clone(r.Assets)
	if on[DowngradeOffer.Name] {
		replay(r.Assets, oldest.Assets)
	}
	if on[BadSignature.Name] {
		r.Assets[manifestAsset] = append(slices.Clip(r.Assets[manifestAsset]), '\n')
	}
	if on[UnknownKey.Name] {
		if err := sealOnly(r.Assets, r.Assets[manifestAsset], s.unknown); err != nil {
			s.env.Log.Error("sign with the unknown key", "err", err.Error())
		}
	}
	if on[HashMismatch.Name] {
		for name, data := range r.Assets {
			if !isManifestAsset(name) && len(data) > 0 {
				changed := slices.Clone(data)
				changed[len(changed)-1] ^= 0xff
				r.Assets[name] = changed
			}
		}
	}
	return r
}

// replay puts the manifest and signatures of old in place of assets'.
func replay(assets, old map[string][]byte) {
	maps.DeleteFunc(assets, func(name string, _ []byte) bool { return isManifestAsset(name) })
	for name, data := range old {
		if isManifestAsset(name) {
			assets[name] = data
		}
	}
}

const manifestAsset = "manifest.json"

func isManifestAsset(name string) bool { return strings.HasPrefix(name, manifestAsset) }

func (s *server) release(tag string) (Release, bool) {
	rs := s.releases()
	i := slices.IndexFunc(rs, func(r Release) bool { return r.Tag == tag })
	if i < 0 {
		return Release{}, false
	}
	return rs[i], true
}

// wireRelease is the part of GitHub's release object the updates client
// reads. An asset's URL is the download path, which redirects as
// github.com's does.
type wireRelease struct {
	Tag       string      `json:"tag_name"`
	Draft     bool        `json:"draft"`
	Published time.Time   `json:"published_at"`
	Assets    []wireAsset `json:"assets"`
}

type wireAsset struct {
	Name string `json:"name"`
	Size int    `json:"size"`
	URL  string `json:"browser_download_url"`
}

func wireOf(r Release) wireRelease {
	w := wireRelease{Tag: r.Tag, Published: r.Published, Assets: []wireAsset{}}
	for _, name := range slices.Sorted(maps.Keys(r.Assets)) {
		w.Assets = append(w.Assets, wireAsset{Name: name, Size: len(r.Assets[name]), URL: "/releases/download/" + r.Tag + "/" + name})
	}
	return w
}

// list answers the releases with a strong ETag of the body, and a 304 to
// an If-None-Match that names it.
func (s *server) list(w http.ResponseWriter, r *http.Request) {
	out := []wireRelease{}
	for _, rel := range s.releases() {
		out = append(out, wireOf(rel))
	}
	body, err := json.Marshal(out)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	sum := sha256.Sum256(body)
	etag := `"` + hex.EncodeToString(sum[:8]) + `"`
	w.Header().Set("ETag", etag)
	if r.Header.Get("If-None-Match") == etag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func (s *server) tag(w http.ResponseWriter, r *http.Request) {
	rel, ok := s.release(r.PathValue("tag"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	body, err := json.Marshal(wireOf(rel))
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write(body)
}

func (s *server) download(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/assets/"+url.PathEscape(r.PathValue("tag"))+"/"+url.PathEscape(r.PathValue("name")), http.StatusFound)
}

// asset serves the bytes with Range support, as GitHub's asset host does.
func (s *server) asset(w http.ResponseWriter, r *http.Request) {
	rel, ok := s.release(r.PathValue("tag"))
	data, has := rel.Assets[r.PathValue("name")]
	if !ok || !has {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	http.ServeContent(w, r, "", rel.Published, bytes.NewReader(data))
}

// Signed is the release of version, tagged v<version>, whose manifest
// lists each of files for goos/arch and is signed by key. The channel
// follows the tag: beta for a pre-release.
func Signed(key minisign.PrivateKey, version string, published time.Time, notes, goos, arch string, files map[string][]byte) (Release, error) {
	channel := manifest.Stable
	if strings.Contains(version, "-") {
		channel = manifest.Beta
	}
	m := manifest.Manifest{Format: manifest.Format, Version: version, Channel: channel, Published: published, Notes: notes}
	line := manifest.Platform{OS: goos, Arch: arch, Files: []manifest.File{}}
	r := Release{Tag: "v" + version, Published: published, Assets: map[string][]byte{}}
	for _, name := range slices.Sorted(maps.Keys(files)) {
		sum := sha256.Sum256(files[name])
		f := manifest.File{Name: name, Asset: manifest.AssetName(version, goos, arch, name), Size: int64(len(files[name])), SHA256: hex.EncodeToString(sum[:]), Exec: true}
		line.Files = append(line.Files, f)
		r.Assets[f.Asset] = files[name]
	}
	m.Platforms = []manifest.Platform{line}
	return r, seal(r.Assets, m, key)
}

// Cued is r with cues in its manifest, such as trial-exits:seedbox,
// signed again by key.
func (r Release) Cued(key minisign.PrivateKey, cues ...string) (Release, error) {
	var m manifest.Manifest
	if err := json.Unmarshal(r.Assets[manifestAsset], &m); err != nil {
		return Release{}, fmt.Errorf("releasefeed: read the manifest of %s: %w", r.Tag, err)
	}
	m.Cues = cues
	r.Assets = maps.Clone(r.Assets)
	return r, seal(r.Assets, m, key)
}

// WithWhole is r with data as its one platform's Whole of kind, published
// as the asset name names, signed again by key.
func (r Release) WithWhole(key minisign.PrivateKey, kind manifest.WholeKind, name string, data []byte) (Release, error) {
	var m manifest.Manifest
	if err := json.Unmarshal(r.Assets[manifestAsset], &m); err != nil {
		return Release{}, fmt.Errorf("releasefeed: read the manifest of %s: %w", r.Tag, err)
	}
	line := &m.Platforms[0]
	sum := sha256.Sum256(data)
	w := manifest.Whole{Kind: kind, Asset: manifest.AssetName(m.Version, line.OS, line.Arch, name), Size: int64(len(data)), SHA256: hex.EncodeToString(sum[:])}
	line.Wholes = append(line.Wholes, w)
	r.Assets = maps.Clone(r.Assets)
	r.Assets[w.Asset] = data
	return r, seal(r.Assets, m, key)
}

// seal writes m into assets with key's signature as its only one.
func seal(assets map[string][]byte, m manifest.Manifest, key minisign.PrivateKey) error {
	body, err := manifest.Encode(m)
	if err != nil {
		return err
	}
	return sealOnly(assets, body, key)
}

func sealOnly(assets map[string][]byte, body []byte, key minisign.PrivateKey) error {
	sig, err := manifest.Sign(body, key)
	if err != nil {
		return err
	}
	pub, ok := key.Public().(minisign.PublicKey)
	if !ok {
		return errors.New("releasefeed: the key has no minisign public key")
	}
	maps.DeleteFunc(assets, func(name string, _ []byte) bool { return isManifestAsset(name) })
	assets[manifestAsset] = body
	assets[manifest.SignatureName(idOf(pub.ID()))] = sig
	return nil
}

func idOf(id uint64) manifest.KeyID {
	var k manifest.KeyID
	binary.BigEndian.PutUint64(k[:], id)
	return k
}
