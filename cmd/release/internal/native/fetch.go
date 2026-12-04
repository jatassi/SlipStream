package native

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// Fetch makes the layer present in the cache and returns its directory. It
// downloads the asset beside the final directory, checks its SHA-256 against
// the lock, extracts it and renames it into place, so the cache never holds
// a layer that is partial or does not match the lock. A present layer costs
// no request.
func Fetch(ctx context.Context, cacheRoot string, l Layer) (string, error) {
	dir := LayerDir(cacheRoot, l)
	if _, err := os.Stat(dir); err == nil {
		return dir, nil
	} else if !errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("check the native cache: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return "", fmt.Errorf("create the native cache: %w", err)
	}
	tmp, err := os.MkdirTemp(filepath.Dir(dir), ".fetching-")
	if err != nil {
		return "", fmt.Errorf("create the native cache: %w", err)
	}
	defer func() { _ = os.RemoveAll(tmp) }()

	archive := filepath.Join(tmp, l.Asset)
	var sum string
	err = retry(ctx, func() error {
		f, err := os.Create(archive)
		if err != nil {
			return fmt.Errorf("create the layer archive: %w", err)
		}
		sum, err = download(ctx, l.URL, f)
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		return err
	})
	if err != nil {
		return "", err
	}
	if sum != l.SHA256 {
		return "", fmt.Errorf("%s has SHA-256 %s, %s pins %s", l.URL, sum, LockPath, l.SHA256)
	}
	extracted := filepath.Join(tmp, "layer")
	if err := extract(archive, extracted); err != nil {
		return "", err
	}
	if err := os.Rename(extracted, dir); err != nil {
		// A concurrent fetch of the same layer renamed its copy first.
		if _, statErr := os.Stat(dir); statErr == nil {
			return dir, nil
		}
		return "", fmt.Errorf("move the layer into the native cache: %w", err)
	}
	return dir, nil
}

// Pin hashes the published asset of each layer under base.
func Pin(ctx context.Context, base string, ids []LayerID) (Lock, error) {
	lock := Lock{Layers: []Layer{}}
	for _, id := range ids {
		url := id.URL(base)
		var sum string
		err := retry(ctx, func() (err error) {
			sum, err = download(ctx, url, io.Discard)
			return err
		})
		if err != nil {
			return Lock{}, err
		}
		lock.Layers = append(lock.Layers, Layer{id, id.AssetName(), url, sum})
	}
	return lock, nil
}

// noRedirects stops at GitHub's redirect for a release asset. The signed
// URL it redirects to accepts only GET.
var noRedirects = &http.Client{
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func Published(ctx context.Context, base string, id LayerID) (bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, id.URL(base), http.NoBody)
	if err != nil {
		return false, fmt.Errorf("HEAD %s: %w", id.URL(base), err)
	}
	resp, err := noRedirects.Do(req)
	if err != nil {
		return false, fmt.Errorf("HEAD %s: %w", req.URL, err)
	}
	_ = resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK, http.StatusFound:
		return true, nil
	case http.StatusNotFound:
		return false, nil
	}
	return false, fmt.Errorf("HEAD %s: %s", req.URL, resp.Status)
}

// retryWaits are the pauses between attempts at a GET that failed in
// transport or with a server error.
var retryWaits = []time.Duration{2 * time.Second, 4 * time.Second, 8 * time.Second}

// transientError is a failed GET that a later attempt may get through.
type transientError struct{ err error }

func (e transientError) Error() string { return e.err.Error() }
func (e transientError) Unwrap() error { return e.err }

// retry runs attempt until it returns no transientError, up to one more
// time than there are retryWaits, so attempt must start its output over.
func retry(ctx context.Context, attempt func() error) error {
	for _, wait := range retryWaits {
		err := attempt()
		if !errors.As(err, new(transientError)) || ctx.Err() != nil {
			return err
		}
		select {
		case <-ctx.Done():
			return err
		case <-time.After(wait):
		}
	}
	return attempt()
}

func download(ctx context.Context, url string, w io.Writer) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return "", fmt.Errorf("GET %s: %w", url, err)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return "", transientError{fmt.Errorf("GET %s: %w", url, err)}
	}
	defer func() { _ = resp.Body.Close() }()
	switch {
	case resp.StatusCode == http.StatusOK:
	case resp.StatusCode == http.StatusNotFound:
		return "", fmt.Errorf("%s is not published; %s", url, PublishHint)
	case resp.StatusCode >= 500:
		return "", transientError{fmt.Errorf("GET %s: %s", url, resp.Status)}
	default:
		return "", fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	h := sha256.New()
	if _, err := io.Copy(io.MultiWriter(w, h), resp.Body); err != nil {
		return "", transientError{fmt.Errorf("GET %s: %w", url, err)}
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// Bundle is a target's fetched layers and tools as the lock pins them for
// the current inputs and recipe: the libs layer, whose digest names the
// whole bundle, the path of every tool program, the path of every extra
// file by its slash path beside the programs, and the environment that
// builds against the libs with the target's toolchain and names the
// programs in ToolsEnv.
type Bundle struct {
	Libs  Layer
	Tools []string
	Extra map[string]string
	Env   []EnvVar
}

func FetchedBundle(root, cacheRoot string, in Inputs, t Target) (Bundle, error) {
	lock, err := LoadLock(filepath.Join(root, LockPath))
	if err != nil {
		return Bundle{}, err
	}
	ids, err := in.Layers(t, os.DirFS(filepath.Join(root, RecipeDir)))
	if err != nil {
		return Bundle{}, err
	}
	cc := xcodeCompilers
	var libs Layer
	var libsDir string
	for _, id := range ids {
		layer, err := lock.Pinned(id)
		if err != nil {
			return Bundle{}, err
		}
		dir := LayerDir(cacheRoot, layer)
		if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
			return Bundle{}, fmt.Errorf("the %s layer for %s is not fetched: run scripts/native-deps fetch -target %s", id.Kind, t.Name, t.Name)
		}
		switch id.Kind {
		case KindToolchain:
			if cc, err = ReadCompilers(dir); err != nil {
				return Bundle{}, err
			}
		case KindLibs:
			libs, libsDir = layer, dir
		}
	}
	md, err := ReadMetadata(libsDir)
	if err != nil {
		return Bundle{}, err
	}
	tools, extra, err := fetchedTools(lock, cacheRoot, in, t)
	if err != nil {
		return Bundle{}, err
	}
	env := append(CgoEnv(libsDir, md, cc, t), EnvVar{ToolsEnv, strings.Join(tools, string(os.PathListSeparator))})
	return Bundle{libs, tools, extra, env}, nil
}

func fetchedTools(lock Lock, cacheRoot string, in Inputs, t Target) (programs []string, extra map[string]string, err error) {
	extra = map[string]string{}
	for _, tool := range in.Tools {
		if !tool.Bundled(t.Name) {
			continue
		}
		p, err := lock.PinnedTool(ToolArchive{tool.Name, t.Name, tool.Archives[t.Name]})
		if err != nil {
			return nil, nil, err
		}
		dir := ToolDir(cacheRoot, p)
		if _, err := os.Stat(dir); errors.Is(err, fs.ErrNotExist) {
			return nil, nil, fmt.Errorf("the %s tool for %s is not fetched: run scripts/native-deps fetch -target %s", tool.Name, t.Name, t.Name)
		}
		for _, name := range tool.Programs {
			programs = append(programs, filepath.Join(dir, Program(t, name)))
		}
		for _, rel := range tool.Extra[t.Name] {
			extra[rel] = filepath.Join(dir, filepath.FromSlash(rel))
		}
	}
	return programs, extra, nil
}
