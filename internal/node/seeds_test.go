package node

import (
	"testing"

	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/torrent/engine"
)

func TestASeedIsTheOneVideoOfItsDownloadNamedAsTheFile(t *testing.T) {
	pack := []engine.File{
		{Index: 0, Path: `Lantern.S01\Lantern.S01E01.mkv`},
		{Index: 1, Path: "Lantern.S01/Lantern.S01E02.mkv"},
		{Index: 2, Path: "Lantern.S01/Lantern.S01E02.nfo"},
		{Index: 3, Path: "Lantern.S01/Sample/Lantern.S01E03.mkv"},
		{Index: 4, Path: "Lantern.S01/Lantern.S01E03.mkv"},
	}
	videos := media.NewVideos("mkv", "mp4")
	for _, c := range []struct {
		name, source string
		index        int
		ok           bool
	}{
		{"a Windows path", "Lantern.S01E01.mkv", 0, true},
		{"beside a file of its name that isn't a video", "Lantern.S01E02.mkv", 1, true},
		{"an adjusted file in another container", "Lantern.S01E02.mp4", 1, true},
		{"two videos of its name", "Lantern.S01E03.mkv", 0, false},
		{"no video of its name", "Lantern.S01E04.mkv", 0, false},
	} {
		f, ok := importedFrom(pack, c.source, videos)
		if ok != c.ok || ok && f.Index != c.index {
			t.Errorf("%s: file %d %t, want %d %t", c.name, f.Index, ok, c.index, c.ok)
		}
	}
}
