package files_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/encode"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// heard is the probe of a 2160p file with an audio track in each of langs.
func heard(langs ...release.Language) media.Record {
	rec := media.Record{Version: media.Version, Video: media.Video{Width: 3840, Height: 2160}}
	for _, l := range langs {
		rec.Audio = append(rec.Audio, media.Audio{Codec: "ac3", Channels: 6, Language: l})
	}
	return rec
}

// swapping is a made library whose Profile downloads UHD, makes Mobile
// from it and, with dub, downloads Dub, which takes only French audio.
type swapping struct {
	made
	dub  *targets.Target
	tree works.Tree
	svc  *files.Files
}

func newSwapping(t *testing.T, dub bool) swapping {
	t.Helper()
	s := swapping{made: newMade(t)}
	entries := s.entries(targets.Derive)
	if dub {
		var french targets.Filters
		if err := french.Set(targets.Language, targets.Only, []string{"fr"}); err != nil {
			t.Fatal(err)
		}
		d := must[targets.Target](t)(s.targets.CreateTarget(t.Context(), admin, targets.Spec{
			Name: "Dub", Tiers: [][]release.Quality{{release.WEBDL2160p}}, Cutoff: release.WEBDL2160p, Scores: targets.Scores{Increment: 1}, Filters: french,
		}))
		s.dub = &d
		entries = append(entries, targets.Entry{Target: d.ID, Sourcing: targets.Download})
	}
	p := must[targets.Profile](t)(s.targets.CreateProfile(t.Context(), admin, targets.ProfileSpec{Name: "Movies", ContentType: contenttypetest.ID, Entries: entries}))
	s.tree = s.work(t, "w1", true, &p.ID)
	s.svc = s.files(files.NoGrabs{})
	return s
}

// adjust lands an adjusted file of original whose probe is probe, as a
// conversion Import does, from holding.
func (s swapping) adjust(t *testing.T, original files.File, holding string, probe media.Record, steps files.Stepped) files.Landed {
	t.Helper()
	conversion := storage.NewUUID()
	s.put(t, holding, "adjusted")
	var landed files.Landed
	err := s.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		c := holdingOf(s.tree, 0, holding, 8, probe, original.Quality)
		c.Items, c.SourceName, c.Replaces, c.Steps = original.Items, "uhd.mkv", original.ID, &steps
		var err error
		landed, err = s.svc.Import(ctx, tx, files.Landing{
			Batch: files.Batch{Work: s.tree.ID, Root: s.root.ID, Import: conversion, Candidates: []files.Candidate{c}},
			Grab:  original.GrabID, PlacedBy: "converted", Arrival: files.ArrivalAdjusted,
		})
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return landed
}

// adjustedHolding is a fresh holding path of an adjustment's output.
func adjustedHolding() string { return files.HoldingOf(storage.NewUUID(), ".mkv") }

func (s swapping) downloaded(t *testing.T) []files.Downloaded {
	t.Helper()
	var out map[works.WorkID][]files.Downloaded
	err := s.lib.Read(t.Context(), func(ctx context.Context, r storage.Reader[storage.Library]) error {
		var err error
		out, err = s.svc.Downloaded(ctx, r, works.Only([]works.WorkID{s.tree.ID}))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return out[s.tree.ID]
}

func TestTheSwapMovesTheOriginalsCellsItsConversionsAndMadeFilesInOneWrite(t *testing.T) {
	for _, c := range []struct {
		name   string
		dub    bool
		doomed bool
	}{
		{"no other cell keeps the original", false, true},
		{"Dub keeps the original", true, false},
	} {
		t.Run(c.name, func(t *testing.T) {
			s := newSwapping(t, c.dub)
			original := s.downloadProbed(t, s.svc, s.tree, 0, release.WEBDL2160p, "original", heard("en", "fr"))
			made := s.add(t, s.tree, 0, "Shelf w1/mobile.mkv", release.Bluray1080p, &files.Derived{From: original.ID, Target: s.mobile.ID, Version: s.version()}, s.mobile.ID)
			s.conv.told = nil
			steps := files.Stepped{Target: s.uhd.ID, Version: 3, Did: encode.Did{
				Container: encode.MKV, DroppedLanguages: []release.Language{"fr"}, Added: []encode.AddKind{encode.AddStereo}, Stays: []encode.Stay{},
			}}

			adjusted := s.adjust(t, original, adjustedHolding(), heard("en"), steps).File

			s.checkSwapped(t, original.ID, adjusted.ID, made.ID, steps)
			told := []string{"replaced " + original.ID.String() + " by " + adjusted.ID.String()}
			if c.doomed {
				told = append(told, "leaving "+original.ID.String())
			}
			if !slices.Equal(s.conv.told, told) {
				t.Fatalf("Conversions heard %v, want %v: made-from rows move before the original's doom cancels them", s.conv.told, told)
			}

			want := []downloadedRow{{file: adjusted.ID, fills: []targets.TargetID{s.uhd.ID}, replaced: c.doomed, adjusted: true}}
			if c.dub {
				want = []downloadedRow{{file: original.ID, fills: []targets.TargetID{s.dub.ID}}, want[0]}
			}
			s.checkDownloaded(t, want)
		})
	}
}

// checkSwapped checks the cells after adjusted, adjusted with steps,
// replaced original: UHD's is adjusted's, Dub's, when there is Dub, still
// original's, and Mobile's made file is made from adjusted.
func (s swapping) checkSwapped(t *testing.T, original, adjusted, made files.ID, steps files.Stepped) {
	t.Helper()
	if got := s.cellAt(t, s.svc, s.tree, s.uhd.ID).File; got == nil || got.ID != adjusted || got.Steps == nil || !equalSteps(*got.Steps, steps) {
		t.Fatalf("UHD's cell holds %+v, want the adjusted file with its provenance %+v", got, steps)
	}
	if s.dub != nil {
		if got := s.cellAt(t, s.svc, s.tree, s.dub.ID).File; got == nil || got.ID != original {
			t.Fatalf("Dub's cell holds %+v, want the original, which the French-less adjusted file doesn't meet", got)
		}
	}
	if got := s.cellAt(t, s.svc, s.tree, s.mobile.ID).File; got == nil || got.ID != made || got.Derived.From != adjusted {
		t.Fatalf("Mobile's cell holds %+v, want the made file, made from the adjusted file", got)
	}
}

type downloadedRow struct {
	file     files.ID
	fills    []targets.TargetID
	replaced bool
	adjusted bool
}

// checkDownloaded checks the Work's Downloaded rows are want, each landed,
// holding the first Item, and placed as its landing placed it: a download
// by copy, an adjusted file converted.
func (s swapping) checkDownloaded(t *testing.T, want []downloadedRow) {
	t.Helper()
	var rows []downloadedRow
	for _, d := range s.downloaded(t) {
		placed := map[bool]string{false: "copy", true: "converted"}[d.File.Steps != nil]
		if d.LandedAt.IsZero() || !slices.Equal(d.Items, []works.ItemID{s.tree.Items[0].ID}) || d.PlacedBy != placed {
			t.Fatalf("Downloaded row %+v, want its landing time, its Item and placed by %s", d, placed)
		}
		rows = append(rows, downloadedRow{file: d.File.ID, fills: d.Fills, replaced: d.Replaced, adjusted: d.File.Steps != nil})
	}
	if !slices.EqualFunc(rows, want, func(a, b downloadedRow) bool {
		return a.file == b.file && slices.Equal(a.fills, b.fills) && a.replaced == b.replaced && a.adjusted == b.adjusted
	}) {
		t.Fatalf("Downloaded = %+v, want %+v: live downloaded files filling a cell, the made file left out", rows, want)
	}
}

func equalSteps(a, b files.Stepped) bool {
	return a.Target == b.Target && a.Version == b.Version && a.Did.Container == b.Did.Container &&
		slices.Equal(a.Did.DroppedLanguages, b.Did.DroppedLanguages) && slices.Equal(a.Did.Added, b.Did.Added)
}

func TestATargetSaveRaisingItsChoicesAsksToAdjustEachPickedFile(t *testing.T) {
	s := newSwapping(t, false)
	original := s.downloadProbed(t, s.svc, s.tree, 0, release.WEBDL2160p, "original", heard("en", "fr"))
	other := s.downloadProbed(t, s.svc, s.tree, 1, release.WEBDL2160p, "other", heard("en"))
	s.adjust(t, other, adjustedHolding(), heard("en"), files.Stepped{Target: s.uhd.ID, Version: 1 << 62})
	s.conv.adjusts = files.AdjustImpact{Works: []files.AdjustWork{{Work: s.tree.ID}, {Work: s.tree.ID}}}
	spec := s.uhd.Spec()
	steps := encode.DefaultSteps()
	steps.AddStereo = true
	spec.Steps = &steps
	save := targets.UpdateTarget{ID: s.uhd.ID, Spec: spec}

	preview, err := s.svc.Change(t.Context(), admin, save, files.Mode{Unwanted: files.Delete, Preview: true})
	if err != nil {
		t.Fatal(err)
	}
	if len(preview.Adjust.Works) != 2 || len(s.conv.adjusted) != 1 || s.conv.adjusted[0] != nil {
		t.Fatalf("turning the choices on previewed %+v after asking Adjusts of %v, want Adjusts' answer over every Work", preview.Adjust, s.conv.adjusted)
	}
	s.conv.asks = nil
	_, err = s.svc.Change(t.Context(), admin, save, files.Mode{Unwanted: files.Delete, Adjust: []works.WorkID{s.tree.ID}, ConfirmedAdjust: new(1)})
	if e, ok := errors.AsType[*files.ImpactChangedError](err); !ok || !e.Adjust || e.ConfirmedAdjust != 1 {
		t.Fatalf("a save adjusting 2 Works after 1 was confirmed answered %v, want impact_changed naming the adjustment", err)
	}
	s.conv.asks = nil
	if _, err := s.svc.Change(t.Context(), admin, save, files.Mode{Unwanted: files.Delete, Adjust: []works.WorkID{s.tree.ID}, ConfirmedAdjust: new(2)}); err != nil {
		t.Fatal(err)
	}
	var picked []files.ID
	for _, a := range s.conv.asks {
		if a.Why == files.ArrivalAdjust {
			if a.Work != s.tree.ID || !a.Backfill {
				t.Fatalf("the save asked %+v, want a backfill Ask of the picked Work", a)
			}
			picked = append(picked, a.File)
		}
	}
	if !slices.Equal(picked, []files.ID{original.ID}) {
		t.Fatalf("the save asked to adjust %v, want the original alone: the other file is adjusted at a later version", picked)
	}

	s.conv.adjusted = nil
	if _, err := s.svc.Change(t.Context(), admin, save, files.Mode{Unwanted: files.Delete, Preview: true}); err != nil {
		t.Fatal(err)
	}
	if len(s.conv.adjusted) != 0 {
		t.Fatalf("a save leaving the choices as they are asked Adjusts of %v, want nothing", s.conv.adjusted)
	}
}
