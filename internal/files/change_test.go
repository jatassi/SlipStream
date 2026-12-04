package files_test

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
	"testing"

	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/release"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/storing"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

func (l *library) change(t *testing.T, svc *files.Files, c targets.Change, m files.Mode) files.Impact {
	t.Helper()
	i, err := svc.Change(t.Context(), admin, c, m)
	if err != nil {
		t.Fatal(err)
	}
	l.settle(t, svc)
	return i
}

func entries(ts ...targets.Target) []targets.Entry {
	var out []targets.Entry
	for _, t := range ts {
		out = append(out, targets.Entry{Target: t.ID, Sourcing: targets.Download})
	}
	return out
}

// holding is Profile Both, the shelf's, holding ts.
func holding(id targets.ProfileID, ts ...targets.Target) targets.UpdateProfile {
	return targets.UpdateProfile{ID: id, Spec: targets.ProfileSpec{Name: "Both", ContentType: "fixture", Entries: entries(ts...)}}
}

var (
	deleting = files.Mode{Unwanted: files.Delete}
	keeping  = files.Mode{Unwanted: files.Keep}
)

type shelf struct {
	*library
	svc     *files.Files
	tree    works.Tree
	both    targets.ProfileID
	hd, web targets.Target
}

// shelved is a Work wanting from Profile Both, of HD and Web, whose first
// Item holds one WEB-DL filling both, named after HD.
func shelved(t *testing.T) shelf {
	t.Helper()
	s := shelf{library: open(t)}
	s.hd = s.target(t, "HD", []release.Quality{release.Bluray1080p}, []release.Quality{release.WEBDL1080p})
	s.web = s.target(t, "Web", []release.Quality{release.WEBDL1080p})
	s.both = s.profile(t, "Both", s.hd, s.web)
	s.tree = s.work(t, "w1", true, &s.both)
	s.svc = s.files(files.NoGrabs{})
	s.download(t, s.svc, s.tree, 0, release.WEBDL1080p, "webdl")
	s.settle(t, s.svc)
	return s
}

func TestTakingEveryTargetAwayKeepsTheFileAsKeptAndPuttingThemBackRestoresIt(t *testing.T) {
	s := shelved(t)
	got := s.change(t, s.svc, holding(s.both), keeping)
	if want := "works=1 ownList=0 unwanted=1 bytes=5 renamed=1 newlyWanted=0 downloading=0\n" +
		"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD.mkv -> Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv"; shown(got) != want {
		t.Fatalf("taking HD and Web away with Keep =\n%s\nwant the Kept file renamed\n%s", shown(got), want)
	}
	kept := map[string]string{"Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv": "webdl"}
	if disk := s.onDisk(t); !maps.Equal(disk, kept) {
		t.Fatalf("the root holds %v, want the WEB-DL Kept under its label", disk)
	}

	got = s.change(t, s.svc, holding(s.both, s.web, s.hd), deleting)
	if want := "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=3 downloading=0\n" +
		"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv -> Shelf w1/Shelf w1 - Scarf - Web.mkv"; shown(got) != want {
		t.Fatalf("putting Web and HD back =\n%s\nwant\n%s", shown(got), want)
	}
	back := map[string]string{"Shelf w1/Shelf w1 - Scarf - Web.mkv": "webdl"}
	if disk := s.onDisk(t); !maps.Equal(disk, back) {
		t.Fatalf("the root holds %v, want the WEB-DL filling again, named after Web", disk)
	}
	_, cells, _, err := s.svc.WorkCells(t.Context(), admin, s.tree.ID)
	if err != nil {
		t.Fatal(err)
	}
	want := "Scarf any Web met wanted=false Shelf w1/Shelf w1 - Scarf - Web.mkv webdl-1080p 1920x1080\n" +
		"Scarf any HD upgradable wanted=true Shelf w1/Shelf w1 - Scarf - Web.mkv webdl-1080p 1920x1080\n" +
		"Mittens any Web missing wanted=true\n" +
		"Mittens any HD missing wanted=true\n"
	if lines(cells) != want {
		t.Fatalf("cells =\n%swant\n%s", lines(cells), want)
	}
}

func TestAKeptFileMeetingNoTargetKeepsItsLabelAndARenamedTargetRenamesItsFiles(t *testing.T) {
	s := shelved(t)
	bluray := s.target(t, "Bluray", []release.Quality{release.Bluray1080p})
	s.change(t, s.svc, holding(s.both, bluray, s.hd), keeping)
	s.change(t, s.svc, targets.UpdateTarget{ID: s.hd.ID, Spec: targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "HD", Tiers: [][]release.Quality{{release.Bluray1080p}}, Cutoff: release.Bluray1080p}}, keeping)
	s.change(t, s.svc, holding(s.both, bluray), keeping)
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL Kept under the label it last filled, meeting no Target", disk)
	}
	stream := s.target(t, "Stream", []release.Quality{release.WEBDL1080p})
	renamed := targets.UpdateTarget{ID: stream.ID, Spec: targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "Streamed", Tiers: [][]release.Quality{{release.WEBDL1080p}}, Cutoff: release.WEBDL1080p}}
	s.change(t, s.svc, holding(s.both, bluray, stream), keeping)
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - Stream.mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL filling Stream", disk)
	}
	if got, want := shown(s.change(t, s.svc, renamed, keeping)), "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=0 downloading=0\n"+
		"Shelf w1: Shelf w1/Shelf w1 - Scarf - Stream.mkv -> Shelf w1/Shelf w1 - Scarf - Streamed.mkv"; got != want {
		t.Fatalf("renaming Stream =\n%s\nwant\n%s", got, want)
	}
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - Streamed.mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL renamed with its Target", disk)
	}
}

// racing is a Disk that runs during once, after its first Move.
type racing struct {
	files.Disk
	once   sync.Once
	during func()
}

func (d *racing) Move(ctx context.Context, root roots.ID, from, to storing.Rel, carry bool) (storing.Placed, error) {
	moved, err := d.Disk.Move(ctx, root, from, to, carry)
	d.once.Do(d.during)
	return moved, err
}

func TestASaveRenamingAFileBackWhileTheQueueMovesItLandsItBack(t *testing.T) {
	s := shelved(t)
	disk := &racing{Disk: s.held}
	svc := s.on(files.NoGrabs{}, disk)
	var back error
	disk.during = func() { _, back = svc.Change(t.Context(), admin, holding(s.both, s.hd, s.web), deleting) }
	s.change(t, svc, holding(s.both), keeping)
	if back != nil {
		t.Fatal(back)
	}
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - HD.mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL back at the name it filled before", disk)
	}
}

func TestDeletingSavesRemoveTheFilesTheyLeaveFillingNothing(t *testing.T) {
	s := shelved(t)
	if got := shown(s.change(t, s.svc, holding(s.both, s.hd), deleting)); got != "works=1 ownList=0 unwanted=0 bytes=0 renamed=0 newlyWanted=0 downloading=0" {
		t.Fatalf("taking Web away = %s, want one Work changed and the WEB-DL kept for HD", got)
	}
	if got := shown(s.change(t, s.svc, holding(s.both), deleting)); got != "works=1 ownList=0 unwanted=1 bytes=5 renamed=0 newlyWanted=0 downloading=0" {
		t.Fatalf("taking HD away = %s, want the WEB-DL unwanted", got)
	}
	if disk := s.onDisk(t); len(disk) != 0 || fileCount(t, s.library) != 0 {
		t.Fatalf("the root holds %v and the library %d files, want neither", disk, fileCount(t, s.library))
	}
}

func TestAChangeCountsEachGrabInFlightForACellThatGoesOnce(t *testing.T) {
	s := shelved(t)
	pack, other := storage.NewUUID(), storage.NewUUID()
	key := func(item int, target targets.Target) files.CellKey {
		return files.CellKey{Item: s.tree.Items[item].ID, Edition: targets.AnyEdition, Target: target.ID}
	}
	svc := s.files(grabbing{
		key(0, s.web): {State: files.GrabInFlight, Grab: pack},
		key(1, s.web): {State: files.GrabInFlight, Grab: pack},
		key(1, s.hd):  {State: files.GrabInFlight, Grab: other},
	})
	if got := s.change(t, svc, holding(s.both, s.hd), files.Mode{Unwanted: files.Delete, Preview: true}); got.Downloading != 1 {
		t.Fatalf("taking Web away counts %d downloads, want the one Grab for both its cells", got.Downloading)
	}
}

// snapshot is everything a user of l can see: what the root holds, each
// file's row and every cell.
func (l *library) snapshot(t *testing.T, svc *files.Files, ws ...works.WorkID) string {
	t.Helper()
	var out strings.Builder
	disk := l.onDisk(t)
	for _, p := range slices.Sorted(maps.Keys(disk)) {
		out.WriteString(p + "=" + disk[p] + "\n")
	}
	for _, w := range ws {
		g, err := l.targets.Goals(t.Context(), admin, w)
		if err != nil {
			t.Fatal(err)
		}
		_, cells, _, err := svc.WorkCells(t.Context(), admin, w)
		if err != nil {
			t.Fatal(err)
		}
		out.WriteString(g.Profile.Name + "\n" + lines(cells))
	}
	return out.String()
}

func TestAPreviewChangesNothingAndItsImpactIsTheSaves(t *testing.T) {
	s := shelved(t)
	other := s.work(t, "w2", true, &s.both)
	s.download(t, s.svc, other, 1, release.Bluray1080p, "bluray")
	s.settle(t, s.svc)
	bluray := s.target(t, "Bluray", []release.Quality{release.Bluray1080p})
	for _, c := range []struct {
		name   string
		change targets.Change
		want   string
	}{
		{"a reordered Profile", holding(s.both, s.web, s.hd), "works=2 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=0 downloading=0\n" +
			"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD.mkv -> Shelf w1/Shelf w1 - Scarf - Web.mkv"},
		{"a tightened Target", targets.UpdateTarget{ID: s.hd.ID, Spec: targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "HD", Tiers: [][]release.Quality{{release.Bluray1080p}}, Cutoff: release.Bluray1080p}},
			"works=1 ownList=0 unwanted=0 bytes=0 renamed=0 newlyWanted=0 downloading=0"},
		{"a Profile of other Targets", holding(s.both, bluray), "works=2 ownList=0 unwanted=1 bytes=5 renamed=1 newlyWanted=3 downloading=0\n" +
			"Shelf w2: Shelf w2/Shelf w2 - Mittens - HD.mkv -> Shelf w2/Shelf w2 - Mittens - Bluray.mkv"},
	} {
		before := s.snapshot(t, s.svc, s.tree.ID, other.ID)
		preview, err := s.svc.Change(t.Context(), admin, c.change, files.Mode{Unwanted: files.Delete, Preview: true})
		if err != nil {
			t.Fatal(err)
		}
		s.settle(t, s.svc)
		if after := s.snapshot(t, s.svc, s.tree.ID, other.ID); after != before {
			t.Fatalf("previewing %s changed\n%s\nto\n%s", c.name, before, after)
		}
		if saved := s.change(t, s.svc, c.change, deleting); shown(preview) != c.want || shown(saved) != c.want {
			t.Fatalf("%s: preview\n%s\nand save\n%s\nwant both\n%s", c.name, shown(preview), shown(saved), c.want)
		}
	}
}

func TestAGuideIsOneChangeTouchingOnlyTheWorksOfTheProfilesItPlacesTargetsIn(t *testing.T) {
	s := shelved(t)
	best := targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "Best", Tiers: [][]release.Quality{{release.WEBDL1080p}}, Cutoff: release.WEBDL1080p}
	unheld, entered := targets.NewTargetID(), targets.NewTargetID()
	for _, c := range []struct {
		name  string
		guide targets.Guide
		want  string
	}{
		{"a Target no Profile holds", targets.Guide{CreateTargets: []targets.GuideTarget{{ID: unheld, Spec: best}}},
			"works=0 ownList=0 unwanted=0 bytes=0 renamed=0 newlyWanted=0 downloading=0"},
		{"a Target swapped in for HD", targets.Guide{
			Leave: []targets.Placement{{Profile: s.both, Target: s.hd.ID}}, DeleteTargets: []targets.TargetID{unheld, s.hd.ID},
			CreateTargets: []targets.GuideTarget{{ID: entered, Spec: best}}, Enter: []targets.Placement{{Profile: s.both, Target: entered}},
		}, "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=1 downloading=0\n" +
			"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD.mkv -> Shelf w1/Shelf w1 - Scarf - Best.mkv"},
	} {
		before := s.snapshot(t, s.svc, s.tree.ID)
		preview, err := s.svc.Change(t.Context(), admin, c.guide, files.Mode{Unwanted: files.Delete, Preview: true})
		if err != nil {
			t.Fatal(err)
		}
		s.settle(t, s.svc)
		if after := s.snapshot(t, s.svc, s.tree.ID); after != before {
			t.Fatalf("previewing %s changed\n%s\nto\n%s", c.name, before, after)
		}
		if saved := s.change(t, s.svc, c.guide, deleting); shown(preview) != c.want || shown(saved) != c.want {
			t.Fatalf("%s: preview\n%s\nand save\n%s\nwant both\n%s", c.name, shown(preview), shown(saved), c.want)
		}
	}
	if disk := s.onDisk(t); !maps.Equal(disk, map[string]string{"Shelf w1/Shelf w1 - Scarf - Best.mkv": "webdl"}) {
		t.Fatalf("the root holds %v, want the WEB-DL named after Best", disk)
	}
}

func TestWhatAChangesCallerWritesAlsoCommitsWithItAndRollsBackWithAPreview(t *testing.T) {
	s := shelved(t)
	reorder := holding(s.both, s.web, s.hd)
	makeBothDefault := func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := targets.MakeDefaultIn(ctx, tx, s.both)
		return err
	}
	isDefault := func() bool {
		p, err := s.targets.GetProfile(t.Context(), admin, s.both)
		if err != nil {
			t.Fatal(err)
		}
		return p.Default
	}
	before := s.snapshot(t, s.svc, s.tree.ID)

	refused := errors.New("refused")
	if _, err := s.svc.Change(t.Context(), admin, reorder, files.Mode{Unwanted: files.Delete, Also: func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		if err := makeBothDefault(ctx, tx); err != nil {
			return err
		}
		return refused
	}}); !errors.Is(err, refused) {
		t.Fatalf("a save whose Also fails = %v, want its error", err)
	}
	if _, err := s.svc.Change(t.Context(), admin, reorder, files.Mode{Unwanted: files.Delete, Preview: true, Also: makeBothDefault}); err != nil {
		t.Fatal(err)
	}
	s.settle(t, s.svc)
	if after := s.snapshot(t, s.svc, s.tree.ID); after != before || isDefault() {
		t.Fatalf("a failed save and a preview left\n%s\nand Both default %t, want\n%s\nand Both not default", after, isDefault(), before)
	}

	s.change(t, s.svc, reorder, files.Mode{Unwanted: files.Delete, Also: makeBothDefault})
	if s.snapshot(t, s.svc, s.tree.ID) == before || !isDefault() {
		t.Fatal("a save left the Profile's order or not its Also's write, want both")
	}
}

func TestMovingAWorkToAnotherProfileRefillsItAndDeletingAProfileMovesItsWorks(t *testing.T) {
	s := shelved(t)
	bluray := s.target(t, "Bluray", []release.Quality{release.Bluray1080p})
	discs := s.profile(t, "Discs", bluray)
	got := s.change(t, s.svc, targets.SetProfiles{Works: []works.WorkID{s.tree.ID}, Profile: discs}, keeping)
	if want := "works=1 ownList=0 unwanted=1 bytes=5 renamed=1 newlyWanted=2 downloading=0\n" +
		"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD.mkv -> Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv"; shown(got) != want {
		t.Fatalf("moving the Work to Discs =\n%s\nwant\n%s", shown(got), want)
	}
	hds := s.profile(t, "HDs", s.hd)
	got = s.change(t, s.svc, targets.DeleteProfile{ID: discs, To: hds}, deleting)
	if want := "works=1 ownList=0 unwanted=0 bytes=0 renamed=1 newlyWanted=2 downloading=0\n" +
		"Shelf w1: Shelf w1/Shelf w1 - Scarf - HD (extra 1).mkv -> Shelf w1/Shelf w1 - Scarf - HD.mkv"; shown(got) != want {
		t.Fatalf("deleting Discs into HDs =\n%s\nwant\n%s\nthe Kept WEB-DL fills HD again", shown(got), want)
	}
	if snap := s.snapshot(t, s.svc, s.tree.ID); snap != "Shelf w1/Shelf w1 - Scarf - HD.mkv=webdl\nHDs\n"+
		"Scarf any HD upgradable wanted=true Shelf w1/Shelf w1 - Scarf - HD.mkv webdl-1080p 1920x1080\n"+
		"Mittens any HD missing wanted=true\n" {
		t.Fatalf("after the delete:\n%s", snap)
	}
	for _, c := range []struct {
		change targets.Change
		want   error
	}{
		{targets.DeleteProfile{ID: s.both, To: s.both}, targets.ErrMovesToItself},
		{targets.DeleteProfile{ID: discs, To: hds}, targets.ErrNoProfile},
		{targets.DeleteProfile{ID: s.both, To: discs}, targets.ErrNoReplacement},
		{targets.SetProfiles{Works: []works.WorkID{s.tree.ID}, Profile: discs}, targets.ErrNoProfile},
		{targets.SetWants{Work: works.WorkID{UUID: storage.NewUUID()}}, works.ErrNoWork},
	} {
		if _, err := s.svc.Change(t.Context(), admin, c.change, deleting); !errors.Is(err, c.want) {
			t.Errorf("%+v: err = %v, want %v", c.change, err, c.want)
		}
	}
}

func TestAnImportWhoseCellsWentIsRefused(t *testing.T) {
	l := open(t)
	empty := l.profile(t, "Empty")
	tree := l.work(t, "w1", true, &empty)
	svc := l.files(files.NoGrabs{})
	err := l.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
		_, err := l.land(ctx, tx, svc, tree.ID, holdingOf(tree, 0, files.HoldingOf(storage.NewUUID(), ".mkv"), 5, h264, release.WEBDL1080p))
		return err
	})
	if refused, ok := errors.AsType[*files.Refused](err); !ok || len(refused.Verdict.Meets) != 0 {
		t.Fatalf("an import into a Work wanting no Target = %v, want it refused for meeting no cell", err)
	}
	if n, moves := fileCount(t, l), l.queued(t); n != 0 || moves != 0 {
		t.Fatalf("the refused import left %d files and %d moves, want none", n, moves)
	}
}

var (
	h264 = media.Record{Video: media.Video{Width: 1920, Height: 1080, Codec: "h264"}}
	hevc = media.Record{Video: media.Video{Width: 1920, Height: 1080, Codec: "hevc"}}
)

// noX264 is Web refusing x264: WEB-DL 1080p of any video codec but x264.
func noX264(t *testing.T, id targets.TargetID) targets.UpdateTarget {
	t.Helper()
	var f targets.Filters
	if err := f.Set(targets.VideoCodec, targets.Not, []string{"x264"}); err != nil {
		t.Fatal(err)
	}
	return targets.UpdateTarget{ID: id, Spec: targets.Spec{Scores: targets.Scores{Increment: 1}, Name: "Web", Tiers: [][]release.Quality{{release.WEBDL1080p}}, Cutoff: release.WEBDL1080p, Filters: f}}
}

func TestATargetRefusingTheVideoCodecAFileWasProbedAtLetsGoOfIt(t *testing.T) {
	for _, c := range []struct {
		choice files.Unwanted
		impact string
		disk   map[string]string
	}{
		{
			files.Keep, "works=1 ownList=0 unwanted=1 bytes=4 renamed=1 newlyWanted=1 downloading=0\n" +
				"Shelf w1: Shelf w1/Shelf w1 - Scarf - Web.mkv -> Shelf w1/Shelf w1 - Scarf - Web (extra 1).mkv",
			map[string]string{"Shelf w1/Shelf w1 - Scarf - Web (extra 1).mkv": "h264", "Shelf w1/Shelf w1 - Mittens - Web.mkv": "hevc"},
		},
		{files.Delete, "works=1 ownList=0 unwanted=1 bytes=4 renamed=0 newlyWanted=1 downloading=0", map[string]string{"Shelf w1/Shelf w1 - Mittens - Web.mkv": "hevc"}},
	} {
		t.Run(string(c.choice), func(t *testing.T) {
			l := open(t)
			web := l.target(t, "Web", []release.Quality{release.WEBDL1080p})
			tree := l.work(t, "w1", true, new(l.profile(t, "Films", web)))
			svc := l.files(files.NoGrabs{})
			l.downloadProbed(t, svc, tree, 0, release.WEBDL1080p, "h264", h264)
			l.downloadProbed(t, svc, tree, 1, release.WEBDL1080p, "hevc", hevc)
			l.settle(t, svc)
			if got := shown(l.change(t, svc, noX264(t, web.ID), files.Mode{Unwanted: c.choice})); got != c.impact {
				t.Fatalf("refusing x264 under %s =\n%s\nwant the H.264 file unwanted and its cell wanted\n%s", c.choice, got, c.impact)
			}
			if disk := l.onDisk(t); !maps.Equal(disk, c.disk) {
				t.Fatalf("under %s the root holds %v, want %v", c.choice, disk, c.disk)
			}
			_, cells, _, err := svc.WorkCells(t.Context(), admin, tree.ID)
			if err != nil {
				t.Fatal(err)
			}
			want := "Scarf any Web missing wanted=true\n" +
				"Mittens any Web met wanted=false Shelf w1/Shelf w1 - Mittens - Web.mkv webdl-1080p 1920x1080\n"
			if lines(cells) != want {
				t.Fatalf("cells =\n%swant\n%s", lines(cells), want)
			}
		})
	}
}

func TestAnImportProbedAtAVideoCodecItsTargetRefusesFillsNothing(t *testing.T) {
	for _, c := range []struct {
		name  string
		probe media.Record
		disk  map[string]string
	}{
		{"hevc fills Web", hevc, map[string]string{"Shelf w1/Shelf w1 - Scarf - Web.mkv": "payload"}},
		{"h264 is refused", h264, nil},
	} {
		t.Run(c.name, func(t *testing.T) {
			l := open(t)
			web := must[targets.Target](t)(l.targets.CreateTarget(t.Context(), admin, noX264(t, targets.TargetID{}).Spec))
			tree := l.work(t, "w1", true, new(l.profile(t, "Films", web)))
			svc := l.files(files.NoGrabs{})
			holding := files.HoldingOf(storage.NewUUID(), ".mkv")
			l.put(t, holding, "payload")
			in := holdingOf(tree, 0, holding, 7, c.probe, release.WEBDL1080p)
			v := l.judge(t, svc, tree.ID, in)
			if fills := c.disk != nil; fills != slices.Equal(targetsOf(v.Fills), []targets.TargetID{web.ID}) || fills != v.Reasons[web.ID].Meets() {
				t.Fatalf("Judge = fills %v, Web's verdict %+v; want it to fill Web %t", v.Fills, v.Reasons[web.ID], fills)
			}
			err := l.lib.Write(t.Context(), func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
				_, err := l.land(ctx, tx, svc, tree.ID, in)
				return err
			})
			if _, refused := errors.AsType[*files.Refused](err); c.disk == nil != refused {
				t.Fatalf("Import = %v, want it refused %t", err, c.disk == nil)
			}
			if c.disk == nil {
				return
			}
			l.settle(t, svc)
			if disk := l.onDisk(t); !maps.Equal(disk, c.disk) {
				t.Fatalf("the root holds %v, want %v", disk, c.disk)
			}
		})
	}
}

// shown is i as its Admin reads it: its counts, then each rename it lists.
func shown(i files.Impact) string {
	out := []string{fmt.Sprintf("works=%d ownList=%d unwanted=%d bytes=%d renamed=%d newlyWanted=%d downloading=%d",
		i.Works, i.OwnList, i.Unwanted, i.Bytes, i.Renamed, i.NewlyWanted, i.Downloading)}
	for _, w := range i.Renames {
		for _, r := range w.Rows {
			out = append(out, w.Title+": "+r.From+" -> "+r.To)
		}
	}
	return strings.Join(out, "\n")
}
