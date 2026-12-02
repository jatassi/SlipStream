//go:build !windows

package converting

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

func TestTheBinaryDigestStopsWhenItsContextEnds(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ffmpeg")
	if err := syscall.Mkfifo(path, 0o700); err != nil {
		t.Fatal(err)
	}
	d := newBinaryDigest()
	hashing, stopHashing := context.WithCancel(t.Context())
	hashed := make(chan error, 1)
	go func() {
		_, err := d.of(hashing, path)
		hashed <- err
	}()
	held := openForWrite(t, path)

	waiting, stopWaiting := context.WithCancel(t.Context())
	stopWaiting()
	if _, err := d.of(waiting, path); !errors.Is(err, context.Canceled) {
		t.Errorf("a caller waiting on the digest got %v, want context.Canceled", err)
	}

	stopHashing()
	if _, err := held.WriteString("ffmpeg "); err != nil {
		t.Fatal(err)
	}
	if err := <-hashed; !errors.Is(err, context.Canceled) {
		t.Errorf("a hash whose context ended got %v, want context.Canceled", err)
	}
	_ = held.Close()

	read := make(chan string, 1)
	go func() {
		sum, err := d.of(t.Context(), path)
		if err != nil {
			t.Error(err)
		}
		read <- sum
	}()
	whole := openForWrite(t, path)
	if _, err := whole.WriteString("ffmpeg 8.1.3-2"); err != nil {
		t.Fatal(err)
	}
	_ = whole.Close()
	want := sha256.Sum256([]byte("ffmpeg 8.1.3-2"))
	if got := <-read; got != hex.EncodeToString(want[:]) {
		t.Errorf("digest after a stopped hash is %q, want the whole file's %x", got, want)
	}
}

// openForWrite returns once a reader has opened the FIFO at path.
func openForWrite(t *testing.T, path string) *os.File {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}
	return f
}
