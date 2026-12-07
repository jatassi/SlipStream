// Package noding is the Node half of an Intake: IntakeService, which
// finds a SlipStream v1 database on its Node, snapshots it into the Node's
// own taken folder, and serves the snapshot in chunks for the Controller
// to pull.
package noding

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/jatassi/slipstream/internal/install"
	intakev1 "github.com/jatassi/slipstream/internal/pb/slipstream/intake/v1"
	"github.com/jatassi/slipstream/internal/rpc"
	"github.com/jatassi/slipstream/internal/storage"
)

// Chunk is the most a Read answers, Handover's chunk.
const Chunk = 1 << 20

// Service is IntakeService on one Node.
type Service struct {
	dir     string
	layout  install.Layout
	account string
	timings storage.Timings
}

// New serves IntakeService over the folder dir, which it removes: a
// snapshot a Node took before it started again is stale. The first Take
// makes dir again. layout is the Node's process facts, account the
// account SlipStream runs as and t the Node's storage Timings.
func New(dir string, layout install.Layout, account string, t storage.Timings) (*Service, error) {
	if err := os.RemoveAll(dir); err != nil {
		return nil, fmt.Errorf("empty the taken folder: %w", err)
	}
	return &Service{dir: dir, layout: layout, account: account, timings: t}, nil
}

// V1Places is where SlipStream v1 keeps slipstream.db on l's OS by
// default, as v1 0.10.1's data dir rule reads l's environment.
func V1Places(l install.Layout) []string {
	var places []string
	add := func(p string, err error) {
		if err == nil {
			places = append(places, p)
		}
	}
	switch l.GOOS {
	case "windows":
		add(l.Under("LOCALAPPDATA", "SlipStream", "slipstream.db"))
	case "darwin":
		add(l.Under("HOME", "Library", "Application Support", "SlipStream", "slipstream.db"))
	case "linux":
		add(l.Under("HOME", ".local", "share", "slipstream", "slipstream.db"))
		config, err := l.Under("XDG_CONFIG_HOME", "slipstream", "slipstream.db")
		if err != nil {
			config, err = l.Under("HOME", ".config", "slipstream", "slipstream.db")
		}
		add(config, err)
	}
	return places
}

func (s *Service) Find(context.Context, *intakev1.FindRequest) (*intakev1.FindResponse, error) {
	res := &intakev1.FindResponse{Account: s.account}
	for _, p := range V1Places(s.layout) {
		if info, err := os.Stat(p); err == nil && info.Mode().IsRegular() {
			res.Paths = append(res.Paths, p)
		}
	}
	return res, nil
}

func (s *Service) Take(ctx context.Context, req *intakev1.TakeRequest) (*intakev1.TakeResponse, error) {
	dst, err := s.snapshot(req.GetRunId())
	if err != nil {
		return nil, err
	}
	if !filepath.IsAbs(req.GetPath()) {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "%q isn't an absolute path", req.GetPath())
	}
	if err := os.MkdirAll(s.dir, 0o700); err != nil {
		return nil, fmt.Errorf("make the taken folder: %w", err)
	}
	if err := storage.CopyForeign(ctx, req.GetPath(), dst, s.timings); err != nil {
		return nil, takeError(err)
	}
	info, err := os.Stat(dst)
	if err != nil {
		return nil, fmt.Errorf("read the snapshot's size: %w", err)
	}
	return &intakev1.TakeResponse{Size: info.Size()}, nil
}

func takeError(err error) error {
	switch {
	case errors.Is(err, storage.ErrNotADatabase):
		return rpc.ErrorWith(rpc.CodeFailedPrecondition, &intakev1.TakeRefused{Reason: intakev1.TakeRefusal_TAKE_REFUSAL_NOT_A_DATABASE}, err.Error())
	case errors.Is(err, storage.ErrWALWithoutSHM):
		return rpc.ErrorWith(rpc.CodeFailedPrecondition, &intakev1.TakeRefused{Reason: intakev1.TakeRefusal_TAKE_REFUSAL_WAL_WITHOUT_SHM}, err.Error())
	case errors.Is(err, fs.ErrNotExist):
		return rpc.Errorf(rpc.CodeNotFound, "%v", err)
	case errors.Is(err, fs.ErrPermission):
		return rpc.Errorf(rpc.CodePermissionDenied, "%v", err)
	}
	return err
}

func (s *Service) Read(_ context.Context, req *intakev1.ReadRequest) (_ *intakev1.ReadResponse, err error) {
	p, err := s.snapshot(req.GetRunId())
	if err != nil {
		return nil, err
	}
	f, err := os.Open(p) //nolint:gosec // G304: a run id parsed as a UUID names it in the taken folder
	if errors.Is(err, fs.ErrNotExist) {
		return nil, rpc.Errorf(rpc.CodeNotFound, "no snapshot of run %s", req.GetRunId())
	}
	if err != nil {
		return nil, fmt.Errorf("open the snapshot: %w", err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("read the snapshot's size: %w", err)
	}
	if req.GetOffset() < 0 || req.GetOffset() > info.Size() {
		return nil, rpc.Errorf(rpc.CodeOutOfRange, "offset %d is outside the %d byte snapshot", req.GetOffset(), info.Size())
	}
	data := make([]byte, min(Chunk, info.Size()-req.GetOffset()))
	if _, err := f.ReadAt(data, req.GetOffset()); err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("read the snapshot: %w", err)
	}
	return &intakev1.ReadResponse{Data: data, Size: info.Size()}, nil
}

func (s *Service) Drop(_ context.Context, req *intakev1.DropRequest) (*intakev1.DropResponse, error) {
	p, err := s.snapshot(req.GetRunId())
	if err != nil {
		return nil, err
	}
	if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, fmt.Errorf("drop the snapshot: %w", err)
	}
	return &intakev1.DropResponse{}, nil
}

// snapshot is where run's snapshot lies in the taken folder.
func (s *Service) snapshot(run string) (string, error) {
	id, err := storage.ParseUUID(run)
	if err != nil {
		return "", rpc.Errorf(rpc.CodeInvalidArgument, "run id: %v", err)
	}
	return filepath.Join(s.dir, id.String()+".db"), nil
}
