package node

import (
	"context"
	"errors"
	"path"
	"strings"

	"github.com/jatassi/slipstream/internal/bencode"
	"github.com/jatassi/slipstream/internal/conversions"
	"github.com/jatassi/slipstream/internal/downloadclients"
	"github.com/jatassi/slipstream/internal/files"
	"github.com/jatassi/slipstream/internal/grabs"
	"github.com/jatassi/slipstream/internal/imports"
	"github.com/jatassi/slipstream/internal/media"
	"github.com/jatassi/slipstream/internal/mediaservers"
	cv1 "github.com/jatassi/slipstream/internal/pb/slipstream/converting/v1"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/subtitles"
	"github.com/jatassi/slipstream/internal/torrent/engine"
	"github.com/jatassi/slipstream/internal/transfers"
	"github.com/jatassi/slipstream/internal/transfers/source"
)

// seeds is conversions.Seeds: the torrent file each library file was
// imported from, while its Grab's torrent is in SlipStream's engine or
// was in an external Download Client at its last poll.
type seeds struct{ files conversions.Files }

func (s seeds) Of(ctx context.Context, r storage.Reader[storage.Library], fs []files.ID) (map[files.ID]conversions.Seed, error) {
	videos, err := imports.Videos(ctx, r)
	if err != nil {
		return nil, err
	}
	out := map[files.ID]conversions.Seed{}
	for _, id := range fs {
		f, err := s.files.Located(ctx, r, id)
		if errors.Is(err, files.ErrNoFile) {
			continue
		}
		if err != nil {
			return nil, err
		}
		if f.Grab.IsZero() {
			continue
		}
		h, err := grabs.Handed(ctx, r, grabs.GrabID{UUID: f.Grab})
		if errors.Is(err, grabs.ErrNoGrab) {
			continue
		}
		if err != nil {
			return nil, err
		}
		live, err := downloadclients.Live(ctx, r, []downloadclients.ID{h.Torrent})
		if err != nil {
			return nil, err
		}
		tf, ok := importedFrom(h.Files, f.SourceName, videos)
		if !live[h.Torrent] || !ok {
			continue
		}
		out[id] = conversions.Seed{Ref: source.Torrent{Hash: h.InfoHash, File: tf.Index}, Node: h.Node, Size: tf.Size}
	}
	return out, nil
}

// importedFrom is the one video of the download whose name, less its
// extension, is the library file's source name's: an adjusted file's
// source name carries the container it was adjusted to.
func importedFrom(fs []engine.File, sourceName string, videos media.Videos) (engine.File, bool) {
	var found []engine.File
	for _, f := range fs {
		name := path.Base(strings.ReplaceAll(f.Path, `\`, "/"))
		if videos.Video(name) && stem(name) == stem(sourceName) {
			found = append(found, f)
		}
	}
	if len(found) != 1 {
		return engine.File{}, false
	}
	return found[0], true
}

func stem(name string) string { return strings.TrimSuffix(name, path.Ext(name)) }

// seedReader is converting.SeedReader: a Job's seed on this Node, through
// the opener transfers' sender reads torrents with. A seed this Node
// can't open now is one it holds none of.
type seedReader struct{ torrents transfers.Opener }

func (s seedReader) Path(_ context.Context, seed *cv1.Seed) (file string, held bool, err error) {
	t := seed.GetTorrent()
	file, err = s.torrents.Open(source.Torrent{Hash: bencode.InfoHash(t.GetInfoHash()), File: int(t.GetFile())})
	if absent := (*source.Absent)(nil); errors.As(err, &absent) {
		return "", false, nil
	}
	return file, err == nil, err
}

// busy is conversions.Config.Busy: the Media Servers playing a file, a
// Transfer sending it and a subtitle written beside it. Unlike writing, it
// leaves out the Conversions reading the file, the adjustment that asks
// among them.
func busy(shelf conversions.Files, servers *mediaservers.MediaServers) func(context.Context, storage.Reader[storage.Library], files.ID) (conversions.Busyness, error) {
	return func(ctx context.Context, r storage.Reader[storage.Library], id files.ID) (conversions.Busyness, error) {
		f, err := shelf.Located(ctx, r, id)
		if err != nil {
			return conversions.Busyness{}, err
		}
		playing, err := servers.Playing(ctx, r, []files.ID{id})
		if err != nil {
			return conversions.Busyness{}, err
		}
		ref := source.Library{Root: [16]byte(f.Root.Bytes()), Rel: f.Rel.String()}
		sending, err := transfers.Sending(ctx, r, []source.Library{ref})
		if err != nil {
			return conversions.Busyness{}, err
		}
		writing, err := subtitles.Writing(ctx, r, []files.ID{id})
		return conversions.Busyness{Plays: len(playing[id]), Sending: sending[ref], Writing: writing[id]}, err
	}
}
