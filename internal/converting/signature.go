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
	"path/filepath"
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
	program := filepath.Base(name)
	path, err := exec.LookPath(name)
	if err != nil {
		return "", fmt.Errorf("find %s: %w", program, err)
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("read %s: %w", program, err)
	}
	select {
	case d.lock <- struct{}{}:
	case <-ctx.Done():
		return "", fmt.Errorf("read %s: %w", program, ctx.Err())
	}
	defer func() { <-d.lock }()
	if d.sum != "" && d.path == path && d.size == info.Size() && d.mod.Equal(info.ModTime()) {
		return d.sum, nil
	}
	f, err := os.Open(path) //nolint:gosec // G304: a tool the Node runs
	if err != nil {
		return "", fmt.Errorf("read %s: %w", program, err)
	}
	defer func() { _ = f.Close() }()
	h := sha256.New()
	buf := make([]byte, 1<<20)
	for {
		if err := ctx.Err(); err != nil {
			return "", fmt.Errorf("read %s: %w", program, err)
		}
		n, err := f.Read(buf)
		h.Write(buf[:n])
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", fmt.Errorf("read %s: %w", program, err)
		}
	}
	d.path, d.size, d.mod, d.sum = path, info.Size(), info.ModTime(), hex.EncodeToString(h.Sum(nil))
	return d.sum, nil
}

// AdjustSignature signs the Node's signature with dovi_tool's digest and
// mkvmerge's, or none on a Node without it, so a replaced tool proves the
// step keys again (ADR 0007).
func (p *realProofs) AdjustSignature(ctx context.Context) (Signature, error) {
	p.mu.Lock()
	sig := p.last
	p.mu.Unlock()
	if sig == "" {
		var err error
		if sig, _, err = p.Signature(ctx); err != nil {
			return "", err
		}
	}
	dovi, err := p.conv.dovi.of(ctx, p.cfg.Tools.DoviTool)
	if err != nil {
		return "", err
	}
	mkvmerge := "none"
	if path := p.conv.installed.get(); path != "" {
		if mkvmerge, err = p.conv.mkvmerge.of(ctx, path); err != nil {
			return "", err
		}
	}
	h := sha256.New()
	_, _ = fmt.Fprintf(h, "%q", []string{string(sig), dovi, mkvmerge})
	return Signature(hex.EncodeToString(h.Sum(nil))), nil
}
