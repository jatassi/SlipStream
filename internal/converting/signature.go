package converting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"slices"
	"time"

	"github.com/jatassi/slipstream/internal/converting/internal/drivers"
)

// readSignature reads the SHA-256 of the ffmpeg binary and the Node's
// adapters, and signs the two, so an ffmpeg an update replaced proves
// again even when it reports the same version (ADR 0007).
func readSignature(ctx context.Context, ffmpeg *binaryDigest, path string, read drivers.Reader) (Signature, []Device, error) {
	digest, err := ffmpeg.of(ctx, path)
	if err != nil {
		return "", nil, err
	}
	adapters, err := read(ctx)
	if err != nil {
		return "", nil, err
	}
	devices := make([]Device, len(adapters))
	for i, a := range adapters {
		devices[i] = Device(a)
	}
	return sign(digest, devices), devices, nil
}

// sign hashes ffmpeg's digest and the devices' driver versions in sorted
// order, so the order the OS lists adapters in doesn't change it.
func sign(ffmpeg string, devices []Device) Signature {
	versions := make([]string, len(devices))
	for i, d := range devices {
		versions[i] = d.Driver
	}
	slices.Sort(versions)
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%q", append([]string{ffmpeg}, versions...))
	return Signature(hex.EncodeToString(h.Sum(nil)))
}

// binaryDigest is a binary's SHA-256, read again only once its path, size
// or modification time changes. lock lets one caller read it at a time,
// and lets a waiting caller leave when its context ends.
type binaryDigest struct {
	lock chan struct{}
	path string
	size int64
	mod  time.Time
	sum  string
}

func newBinaryDigest() *binaryDigest {
	return &binaryDigest{lock: make(chan struct{}, 1)}
}

func (d *binaryDigest) of(ctx context.Context, name string) (string, error) {
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("find ffmpeg: %w", err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read ffmpeg: %w", err)
	}
	select {
	case d.lock <- struct{}{}:
	case <-ctx.Done():
		return "", fmt.Errorf("read ffmpeg: %w", ctx.Err())
	}
	defer func() { <-d.lock }()
	if d.sum != "" && d.path == path && d.size == info.Size() && d.mod.Equal(info.ModTime()) {
		return d.sum, nil
	}
	f, err := os.Open(path) //nolint:gosec // G304: the ffmpeg the Node runs
	if err != nil {
		return "", fmt.Errorf("read ffmpeg: %w", err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("read ffmpeg: %w", err)
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read ffmpeg: %w", err)
		}
	}
	d.path, d.size, d.mod, d.sum = path, info.Size(), info.ModTime(), hex.EncodeToString(h.Sum(nil))
	return d.sum, nil
}

func (p *realProofs) AdjustSignature(context.Context) (Signature, error) { panic("not built: WK") }
