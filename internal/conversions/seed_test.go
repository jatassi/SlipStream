package conversions

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/conversions/internal/plan"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/role"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/transfers/source"
)

// seeding is Seeds holding every file's download on the Node at, none
// while at is nil.
type seeding struct {
	at   *role.NodeID
	hash bencode.InfoHash
}

func (s seeding) Of(_ context.Context, _ storage.Reader[storage.Library], fs []files.ID) (map[files.ID]Seed, error) {
	out := map[files.ID]Seed{}
	for _, f := range fs {
		if s.at != nil {
			out[f] = Seed{Ref: source.Torrent{Hash: s.hash, File: 2}, Node: *s.at, Size: 60 << 30}
		}
	}
	return out, nil
}

// TestAnAdjustedFileIsAdjustedFromItsSeed: an adjustment of a file an
// adjustment made reads its Grab's download while it is held: in place on
// the seed's Node, copied by its torrent's file to another, and the
// library file once it is gone. A file never adjusted reads the library
// file however its download is held.
func TestAnAdjustedFileIsAdjustedFromItsSeed(t *testing.T) {
	hash := bencode.InfoHash{1, 2, 3}
	for _, tc := range []struct {
		name     string
		adjusted bool
		seedOn   string
		input    string
	}{
		{"seeded on the running Node", true, "den", "seed"},
		{"seeded on another Node", true, "attic", "in/g-"},
		{"its download gone", true, "", "in/s-"},
		{"never adjusted", false, "den", "in/s-"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := newController(t)
			w.hold(w.attic, w.den)
			on := map[string]*role.NodeID{"den": &w.den, "attic": &w.attic}[tc.seedOn]
			w.c.cfg.Seeds = seeding{at: on, hash: hash}
			adj := w.adjustment(t, w.stepsTarget(t, "2160p HDR", stereo()), seed{Stage: StageQueued})
			w.downloads(files.Downloaded{Work: w.work, File: files.File{ID: *adj.SourceFile}})
			grab := w.grab(t)
			w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET grab_id = ? WHERE id = ?`, grab, adj.ID)
				return err
			})
			if tc.adjusted {
				w.files.mu.Lock()
				f := w.files.at[*adj.SourceFile]
				f.Steps = &files.Stepped{}
				w.files.at[*adj.SourceFile] = f
				w.files.mu.Unlock()
			}
			copied := tc.input != "seed"
			proof := &plan.Proof{Pipeline: encode.Pipeline{Path: encode.CopyPath}}
			if err := w.advance(t, adj.ID, Event{On: Placed, Node: w.den, Proof: proof, Copy: copied, Basis: Basis{Stage: StageQueued}}); err != nil {
				t.Fatal(err)
			}
			job, from, ref := sourceJob(w.den, *adj.SourceFile), w.attic, source.Ref(source.Library{})
			if tc.input == "in/g-" {
				job, ref = seedJob(w.den, grab), source.Torrent{Hash: hash, File: 2}
			}
			r, asked := w.transfers.request(job)
			if asked != copied || asked && (r.Source != from || r.Files[0].Source.Kind() != ref.Kind()) {
				t.Errorf("copy %s asked %t (%+v), want %t from %s by %s", job, asked, r, copied, from, ref.Kind())
			}
			w.write(t, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := tx.ExecContext(ctx, `UPDATE conversions_conversion SET stage = 'ready' WHERE id = ?`, adj.ID)
				return err
			})
			got := w.input(t, w.den, hash)
			if !strings.HasPrefix(got, tc.input) {
				t.Errorf("the job reads %q, want %s", got, tc.input)
			}
		})
	}
}

func (w *wanted) request(job string) (transfers.Request, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	r, ok := w.last[job]
	return r, ok
}

// input is what node's first job reads: "seed" for hash's download, else
// its scratch name.
func (w *controller) input(t *testing.T, node role.NodeID, hash bencode.InfoHash) string {
	t.Helper()
	var in *cv1.Intent
	err := w.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		in, err = w.c.Derive(ctx, r, node)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	j := in.GetJobs()[0]
	if s := j.GetSeed(); s != nil && bytes.Equal(s.GetTorrent().GetInfoHash(), hash[:]) {
		return "seed"
	}
	return j.GetScratch()
}
