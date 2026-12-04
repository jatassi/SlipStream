package files_test

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/contenttype/contenttypetest"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/formats"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/naming"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/setting"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// titledFormat is a format named name matching a release title with word,
// printed in file names when include.
func titledFormat(name, word string, include bool) formats.Format {
	fields, err := json.Marshal(map[string]string{"value": `\b` + word + `\b`})
	if err != nil {
		panic(err)
	}
	return formats.Format{ID: targets.NewFormatID(), Name: name, IncludeWhenRenaming: include, Conditions: []formats.Condition{{Name: name, Kind: formats.ReleaseTitle, Fields: fields}}}
}

// printing names the fixture type's files with {Custom Formats} after the
// Target.
func (l *library) printing(t *testing.T) {
	t.Helper()
	err := naming.New(naming.Config{Library: l.lib, Facets: map[works.TypeID]naming.Facet{contenttypetest.ID: l.fx}, Describe: l.works.Describe, Budget: roots.SmallestBudget, Changed: discard[naming.Changed]{}}).
		Panel(contenttypetest.ID).Apply(t.Context(), setting.Patch{string(contenttypetest.ID) + ".naming.file.standard": json.RawMessage(`"{Shelf} - {Thing} - {Edition Tag} {Target} {Custom Formats}"`)})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAFilesNameListsEveryMatchingFormatMarkedForRenamingOfItsAppScoredOrNot(t *testing.T) {
	l := open(t)
	l.printing(t)
	svc := l.files(files.NoGrabs{})
	amzn, hdr, atmos := titledFormat("AMZN", "AMZN", true), titledFormat("HDR", "HDR", true), titledFormat("Atmos", "Atmos", false)
	for _, add := range []targets.AddFormats{
		{Dialect: formats.Radarr, Add: []formats.Format{amzn, titledFormat("hdr", "HDR", true)}},
		{Dialect: formats.Sonarr, Add: []formats.Format{titledFormat("DSNP", "DSNP", true)}},
		{Dialect: formats.SlipStream, Add: []formats.Format{hdr, atmos}},
	} {
		l.change(t, svc, add, deleting)
	}
	web := must[targets.Target](t)(l.targets.CreateTarget(t.Context(), admin, targets.Spec{
		Name: "Web", Tiers: [][]release.Quality{{release.WEBDL1080p}}, Cutoff: release.WEBDL1080p, Scores: targets.Scores{Formats: map[formats.ID]int{hdr.ID: 10}, Increment: 1},
	}))
	tree := l.work(t, "w1", true, new(l.profile(t, "Films", web)))

	holding := files.HoldingOf(storage.NewUUID(), ".mkv")
	l.put(t, holding, "payload")
	c := holdingOf(tree, 0, holding, 7, media.Record{Video: media.Video{Width: 1920, Height: 1080}}, release.WEBDL1080p)
	c.ReleaseName = "Scarf.2020.1080p.AMZN.WEB-DL.DSNP.Atmos.HDR-GRP"
	err := l.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := l.land(ctx, tx, svc, tree.ID, c)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	l.settle(t, svc)
	if got, want := slices.Collect(maps.Keys(l.onDisk(t))), []string{"Shelf w1/Shelf w1 - Scarf - Web AMZN HDR.mkv"}; !slices.Equal(got, want) {
		t.Fatalf("the root holds %q, want the Radarr and SlipStream formats marked for renaming, HDR once, in name order: %q", got, want)
	}

	atmos.IncludeWhenRenaming = true
	for _, step := range []struct {
		name   string
		change targets.Change
		want   string
	}{
		{"marking Atmos for renaming", targets.UpdateFormat{ID: atmos.ID, Format: atmos}, "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=0 downloading=0\n" +
			"Shelf w1: Shelf w1/Shelf w1 - Scarf - Web AMZN HDR.mkv -> Shelf w1/Shelf w1 - Scarf - Web AMZN Atmos HDR.mkv"},
		{"AMZN matching no more", targets.UpdateFormat{ID: amzn.ID, Format: titledFormat("AMZN", "NF", true)}, "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=0 downloading=0\n" +
			"Shelf w1: Shelf w1/Shelf w1 - Scarf - Web AMZN Atmos HDR.mkv -> Shelf w1/Shelf w1 - Scarf - Web Atmos HDR.mkv"},
	} {
		preview, err := svc.Change(t.Context(), admin, step.change, files.Mode{Unwanted: files.Delete, Preview: true})
		if err != nil {
			t.Fatal(err)
		}
		if saved := l.change(t, svc, step.change, deleting); shown(preview) != step.want || shown(saved) != step.want {
			t.Fatalf("%s: preview\n%s\nand save\n%s\nwant both\n%s", step.name, shown(preview), shown(saved), step.want)
		}
	}
	if got, want := slices.Collect(maps.Keys(l.onDisk(t))), []string{"Shelf w1/Shelf w1 - Scarf - Web Atmos HDR.mkv"}; !slices.Equal(got, want) {
		t.Fatalf("the root holds %q, want %q", got, want)
	}
}
