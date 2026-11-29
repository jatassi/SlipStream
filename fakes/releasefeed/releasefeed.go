// Package releasefeed is fake-releasefeed: GitHub's release API for the
// SlipStream repository, which the Node's updates client reads. It plays
// in every Scenario, so endpoints.updates.feed never names GitHub, and
// lists the releases Publish put in its world's Shared, none until then.
package releasefeed

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"maps"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"aead.dev/minisign"

	"github.com/jatassi/slipstream/fakes/fake"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/node/endpoint"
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

type server struct{ env fake.Env }

func newServer(_ scenario.Scenario, env fake.Env) (fake.Server, error) {
	s := server{env: env}
	return fake.HTTP(env, fake.Routes{
		"releases":  {Pattern: "GET /releases", Handler: http.HandlerFunc(s.list)},
		"tag":       {Pattern: "GET /releases/tags/{tag}", Handler: http.HandlerFunc(s.tag)},
		"download":  {Pattern: "GET /releases/download/{tag}/{name}", Handler: http.HandlerFunc(s.download)},
		"asset":     {Pattern: "GET /assets/{tag}/{name}", Handler: http.HandlerFunc(s.asset)},
		"not-found": {Pattern: "/", Handler: http.NotFound},
	}), nil
}

func (s server) releases() []Release {
	v, _ := s.env.Shared.Get(sharedReleases)
	rs, _ := v.([]Release)
	return rs
}

func (s server) release(tag string) (Release, bool) {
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
func (s server) list(w http.ResponseWriter, r *http.Request) {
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

func (s server) tag(w http.ResponseWriter, r *http.Request) {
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

func (s server) download(w http.ResponseWriter, r *http.Request) {
	http.Redirect(w, r, "/assets/"+url.PathEscape(r.PathValue("tag"))+"/"+url.PathEscape(r.PathValue("name")), http.StatusFound)
}

// asset serves the bytes with Range support, as GitHub's asset host does.
func (s server) asset(w http.ResponseWriter, r *http.Request) {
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
	body, err := manifest.Encode(m)
	if err != nil {
		return Release{}, err
	}
	sig, err := manifest.Sign(body, key)
	if err != nil {
		return Release{}, err
	}
	pub, ok := key.Public().(minisign.PublicKey)
	if !ok {
		return Release{}, errors.New("releasefeed: the key has no minisign public key")
	}
	r.Assets["manifest.json"] = body
	r.Assets[manifest.SignatureName(idOf(pub.ID()))] = sig
	return r, nil
}

func idOf(id uint64) manifest.KeyID {
	var k manifest.KeyID
	binary.BigEndian.PutUint64(k[:], id)
	return k
}
