package storing

import (
	"errors"
	"runtime"
	"slices"
	"testing"

	"github.com/jatassi/slipstream/internal/storage"
)

func TestLocateAnswersEachFolderAsTheDiskSpellsIt(t *testing.T) {
	for _, c := range []struct {
		name string
		fold bool
		rels []string
		want []string
	}{
		{"exact names", false,
			[]string{"Heat (1995)", "The Wire/Season 1", "Ronin (1998)", "Heat (1995)/Extras", "notes.txt"},
			[]string{"Heat (1995)", "The Wire/Season 1", "", "", ""}},
		{"a disk that folds case", true,
			[]string{"heat (1995)", "THE WIRE/season 1", "the wire", "ronin (1998)"},
			[]string{"Heat (1995)", "The Wire/Season 1", "The Wire", ""}},
	} {
		t.Run(c.name, func(t *testing.T) {
			w := newWalking(t, nil)
			w.disk.foldCase = c.fold
			w.file(t, "Heat (1995)/Heat.mkv", "film")
			w.file(t, "The Wire/Season 1/e1.mkv", "film")
			w.file(t, "notes.txt", "x")

			got, err := w.remote.Locate(t.Context(), w.at, c.rels)
			if err != nil {
				t.Fatal(err)
			}
			if spelled := relStrings(got); !slices.Equal(spelled, c.want) {
				t.Errorf("Locate(%q) = %q, want %q", c.rels, spelled, c.want)
			}
		})
	}
	if runtime.GOOS == "linux" {
		t.Run("a disk that keeps case", func(t *testing.T) {
			w := newWalking(t, nil)
			w.file(t, "Heat (1995)/Heat.mkv", "film")
			if got, err := w.remote.Locate(t.Context(), w.at, []string{"heat (1995)"}); err != nil || !slices.Equal(relStrings(got), []string{""}) {
				t.Errorf("Locate on a case-keeping disk = %q, %v; want it absent", relStrings(got), err)
			}
		})
	}
	t.Run("a root the Node doesn't hold", func(t *testing.T) {
		w := newWalking(t, nil)
		_, err := w.remote.Locate(t.Context(), At{Node: node, Root: storage.NewUUID()}, []string{"Heat (1995)"})
		if nr, ok := errors.AsType[*NotReady](err); !ok || !nr.Unknown {
			t.Errorf("Locate under an unknown root = %v, want NotReady unknown", err)
		}
	})
}

func relStrings(rels []Rel) []string {
	out := make([]string, len(rels))
	for i, r := range rels {
		out[i] = r.String()
	}
	return out
}
