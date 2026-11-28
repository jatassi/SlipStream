package files_test

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

func TestReadinessReadsEachItemsPlayableFileAndWhatItsCellsDo(t *testing.T) {
	type shelf struct {
		*library
		conv    *converting
		tree    works.Tree
		hd, uhd targets.Target
	}
	add := func(t *testing.T, s shelf, f files.File, fills ...targets.TargetID) {
		t.Helper()
		f.WorkID, f.Cut, f.RootID, f.Size, f.Quality = s.tree.ID, release.Standard, s.root.ID, 1024, release.WEBDL1080p
		f.Media = media.Record{Video: media.Video{Width: 1920, Height: 1080}}
		err := s.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			_, err := files.Add(ctx, tx, f, fills)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	scarf := func(s shelf, p string) files.File {
		return files.File{Items: []works.ItemID{s.tree.Items[0].ID}, Path: p}
	}
	inFlight := func(s shelf, steps ...files.Step) grabbing {
		out := grabbing{}
		for i, step := range steps {
			target := []targets.TargetID{s.hd.ID, s.uhd.ID}[i]
			out[files.CellKey{Item: s.tree.Items[0].ID, Edition: targets.AnyEdition, Target: target}] = files.GrabCell{
				State: files.GrabInFlight, Grab: storage.NewUUID(), Doing: files.Doing{Step: step},
			}
		}
		return out
	}
	for _, c := range []struct {
		name  string
		setup func(*testing.T, shelf) files.Inflight
		want  string
	}{
		{"an imported file", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, scarf(s, "Shelf w1/Scarf.mkv"), s.hd.ID)
			return files.NoGrabs{}
		}, "Scarf playable\nMittens\n"},
		{"a Kept-only file", func(t *testing.T, s shelf) files.Inflight {
			f := scarf(s, "Shelf w1/Scarf (extra 1).mkv")
			f.Extra = 1
			add(t, s, f)
			return files.NoGrabs{}
		}, "Scarf playable\nMittens\n"},
		{"a file in the holding folder", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, scarf(s, storing.HoldingDir+"/scarf.mkv"), s.hd.ID)
			return files.NoGrabs{}
		}, "Scarf\nMittens\n"},
		{"a gone file", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, scarf(s, "Shelf w1/Scarf.mkv"), s.hd.ID)
			s.exec(t, `UPDATE files_file SET gone_at = 1`)
			return files.NoGrabs{}
		}, "Scarf\nMittens\n"},
		{"a file with a probe error", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, scarf(s, "Shelf w1/Scarf.mkv"), s.hd.ID)
			s.exec(t, `UPDATE files_file SET probe_error = 'Invalid data found when processing input'`)
			return files.NoGrabs{}
		}, "Scarf\nMittens\n"},
		{"a file in a lost root", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, scarf(s, "Shelf w1/Scarf.mkv"), s.hd.ID)
			s.writeOff(t)
			return files.NoGrabs{}
		}, "Scarf\nMittens\n"},
		{"a file of both Items", func(t *testing.T, s shelf) files.Inflight {
			add(t, s, files.File{Items: []works.ItemID{s.tree.Items[0].ID, s.tree.Items[1].ID}, Path: "Shelf w1/Pair.mkv"}, s.hd.ID)
			return files.NoGrabs{}
		}, "Scarf playable\nMittens playable\n"},
		{"a Grab fetching", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepFetching)
		}, "Scarf step=fetching grabs=1\nMittens\n"},
		{"a Grab downloading", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepDownloading)
		}, "Scarf step=downloading grabs=1\nMittens\n"},
		{"a Grab whose import reads", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepReading)
		}, "Scarf step=reading grabs=1\nMittens\n"},
		{"a Grab whose import waits", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepWaiting)
		}, "Scarf step=waiting grabs=1\nMittens\n"},
		{"a Grab whose import sends", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepSending)
		}, "Scarf step=sending grabs=1\nMittens\n"},
		{"a Grab whose import places", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepPlacing)
		}, "Scarf step=placing grabs=1\nMittens\n"},
		{"two Grabs, the furthest step wins", func(_ *testing.T, s shelf) files.Inflight {
			return inFlight(s, files.StepSending, files.StepDownloading)
		}, "Scarf step=sending grabs=2\nMittens\n"},
		{"a converting cell", func(_ *testing.T, s shelf) files.Inflight {
			s.conv.cells = map[files.CellKey]files.ConversionCell{
				{Item: s.tree.Items[1].ID, Edition: targets.AnyEdition, Target: s.uhd.ID}: {ID: storage.NewUUID(), Unfinished: true, Due: true},
			}
			return files.NoGrabs{}
		}, "Scarf\nMittens converting\n"},
		{"a failed cell", func(_ *testing.T, s shelf) files.Inflight {
			return grabbing{{Item: s.tree.Items[1].ID, Edition: targets.AnyEdition, Target: s.hd.ID}: {State: files.GrabFailed, Grab: storage.NewUUID(), FailedAt: "importing"}}
		}, "Scarf\nMittens failed\n"},
	} {
		t.Run(c.name, func(t *testing.T) {
			l, conv := open(t), &converting{}
			l.conversions = conv
			hd := l.target(t, "HD", []release.Quality{release.WEBDL1080p})
			uhd := l.target(t, "UHD", []release.Quality{release.WEBDL2160p})
			profile := l.profile(t, "Both", hd, uhd)
			s := shelf{library: l, conv: conv, tree: l.work(t, "w1", true, &profile), hd: hd, uhd: uhd}
			svc := l.files(c.setup(t, s))
			var got map[works.WorkID]files.WorkReadiness
			err := l.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
				var err error
				got, err = svc.Readiness(ctx, r, works.Only([]works.WorkID{s.tree.ID}))
				return err
			})
			if err != nil {
				t.Fatal(err)
			}
			if g := readiness(got[s.tree.ID]); g != c.want {
				t.Fatalf("Readiness =\n%swant\n%s", g, c.want)
			}
		})
	}
}

// readiness is a line for each Item of w, in tree order, naming the facts
// that hold for it.
func readiness(w files.WorkReadiness) string {
	var b strings.Builder
	for _, it := range w.Tree.Items {
		ready := w.Items[it.ID]
		b.WriteString(it.Label)
		if ready.Playable {
			b.WriteString(" playable")
		}
		if ready.Step != "" || len(ready.Grabs) > 0 {
			fmt.Fprintf(&b, " step=%s grabs=%d", ready.Step, len(ready.Grabs))
		}
		if ready.Converting {
			b.WriteString(" converting")
		}
		if ready.Failed {
			b.WriteString(" failed")
		}
		if !ready.Released {
			b.WriteString(" unreleased")
		}
		b.WriteString("\n")
	}
	return b.String()
}
