package setup

import (
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/netip"

	"github.com/jatassi/slipstream/fakes/internal/releases"
	"github.com/jatassi/slipstream/fakes/scenario"
	"github.com/jatassi/slipstream/fakes/world/internal/lifecycle"
	"github.com/jatassi/slipstream/internal/node"
	"github.com/jatassi/slipstream/internal/system"
)

type Node struct {
	Name       string            `json:"name"`
	Setup      scenario.Setup    `json:"setup"`
	Claim      Claim             `json:"claim"`
	Address    string            `json:"address"`
	Host       string            `json:"host"`
	URL        string            `json:"url"`
	BrowserURL string            `json:"browserUrl"`
	Listeners  map[string]string `json:"listeners"`
	DataDir    string            `json:"dataDir"`
	State      lifecycle.State   `json:"state"`
	// PID is the running Node's process, 0 while none runs.
	PID       int        `json:"pid"`
	Seed      string     `json:"seed"`
	Log       string     `json:"log"`
	Overrides []node.Key `json:"overrides"`
	// NodeKey is node.key's fingerprint. NodeID and Roles are the Node's
	// row on the Controller, absent while it is Unclaimed.
	NodeKey string   `json:"nodeKey"`
	NodeID  string   `json:"nodeId,omitempty"`
	Roles   []string `json:"roles,omitempty"`
}

// Release is a catalog release: its torrent's info hash, and the size and
// BLAKE3 of its payload, its files back to back, and of each file, hashes
// in hex.
type Release struct {
	Name     string        `json:"name"`
	InfoHash string        `json:"infoHash"`
	Size     int64         `json:"size"`
	BLAKE3   string        `json:"blake3"`
	Files    []ReleaseFile `json:"files"`
}

// ReleaseFile is one file of a catalog release's payload, at its path in
// the torrent.
type ReleaseFile struct {
	Path   string `json:"path"`
	Size   int64  `json:"size"`
	BLAKE3 string `json:"blake3"`
}

// ReleaseEntry is rel's manifest entry.
func ReleaseEntry(rel releases.Release) Release {
	out := Release{Name: rel.Name, InfoHash: rel.InfoHash.String(), Size: rel.Size, BLAKE3: hex.EncodeToString(rel.BLAKE3[:]), Files: []ReleaseFile{}}
	for _, f := range rel.Files {
		out.Files = append(out.Files, ReleaseFile{Path: f.Path, Size: f.Size, BLAKE3: hex.EncodeToString(f.BLAKE3[:])})
	}
	return out
}

// Claim is what a Node is now.
type Claim string

const (
	ClaimUnclaimed  Claim = "unclaimed"
	ClaimController Claim = "controller"
	ClaimWorker     Claim = "worker"
)

var (
	claimAfter = [...]Claim{scenario.SetupNone: ClaimUnclaimed, scenario.SetupController: ClaimController, scenario.SetupJoin: ClaimWorker}
	claimOf    = [...]Claim{system.Unclaimed: ClaimUnclaimed, system.Controller: ClaimController, system.Worker: ClaimWorker}
)

// claim is what n is as its latest readiness record says. A Node claims in
// place, so the process the setup steps claimed still reads Unclaimed and
// is what its setup made it.
func claim(n Ran, m Member) Claim {
	if n.Ready.Claim == system.Unclaimed && m.ID != "" {
		return claimAfter[n.Spec.Setup]
	}
	return claimOf[n.Ready.Claim]
}

// Ran is one ready Node as its world ran it.
type Ran struct {
	Spec    scenario.Node
	Address netip.Addr
	State   lifecycle.State
	Ready   node.Ready
	DataDir string
	Log     string
}

// Entry is n's manifest entry, as the setup steps left it in m.
func Entry(n Ran, m Member) (Node, error) {
	listeners, err := Listeners(n.Ready.Listeners)
	if err != nil {
		return Node{}, err
	}
	return Node{
		Name:       n.Spec.Name,
		Setup:      n.Spec.Setup,
		Claim:      claim(n, m),
		Address:    n.Address.String(),
		Host:       Host(n.Spec.Name),
		URL:        url(n.Ready),
		BrowserURL: BrowserURL(n.Spec.Name, n.Ready),
		Listeners:  listeners,
		DataDir:    n.DataDir,
		State:      n.State,
		PID:        n.Ready.PID,
		Seed:       n.Ready.Seed,
		Log:        n.Log,
		Overrides:  append([]node.Key{}, n.Ready.Overrides...),
		NodeKey:    n.Ready.NodeKey,
		NodeID:     m.ID,
		Roles:      m.Roles,
	}, nil
}

// Host is the name a browser reaches Node name by.
func Host(name string) string { return name + ".localhost" }

// BrowserURL is where a browser reaches Node name, by its Host.
func BrowserURL(name string, ready node.Ready) string {
	return fmt.Sprintf("http://%s:%d", Host(name), ready.Listeners.HTTP.Port())
}

func Listeners(l node.Listeners) (map[string]string, error) {
	data, err := json.Marshal(l)
	if err != nil {
		return nil, fmt.Errorf("listeners: %w", err)
	}
	var m map[string]string
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("listeners: %w", err)
	}
	return m, nil
}
