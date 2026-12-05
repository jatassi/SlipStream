package converting

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strconv"

	"github.com/jatassi/slipstream/internal/converting/pipeline"
	"github.com/jatassi/slipstream/internal/proctree"
)

// FFprobe is the Prober over the bundled ffprobe, run in Environ minus
// every SLIPSTREAM_ variable.
type FFprobe struct {
	Path    string
	Environ []string
}

func (f FFprobe) Probe(ctx context.Context, path string) (pipeline.Probe, error) {
	out, err := f.run(ctx, "-print_format", "json", "-show_format", "-show_streams", "-show_chapters", path)
	if err != nil {
		return pipeline.Probe{}, err
	}
	return pipeline.ParseProbe(out)
}

// Packets counts the first video stream's packets, reading the whole file.
func (f FFprobe) Packets(ctx context.Context, path string) (int64, error) {
	out, err := f.run(ctx, "-select_streams", "V:0", "-count_packets", "-show_entries", "stream=nb_read_packets", "-of", "default=nw=1:nk=1", path)
	if err != nil {
		return 0, err
	}
	n, err := strconv.ParseInt(string(bytes.TrimSpace(out)), 10, 64)
	if err != nil {
		return 0, fmt.Errorf("read ffprobe's packet count: %w", err)
	}
	return n, nil
}

func (f FFprobe) run(ctx context.Context, args ...string) ([]byte, error) {
	cmd := exec.CommandContext(ctx, f.Path, append([]string{"-v", "error", "-protocol_whitelist", "file,pipe"}, args...)...) //nolint:gosec // the bundled ffprobe on a media file
	cmd.Env = environ(f.Environ)
	out, err := proctree.Output(cmd)
	if err != nil {
		return nil, fmt.Errorf("run ffprobe: %w", err)
	}
	return out, nil
}
