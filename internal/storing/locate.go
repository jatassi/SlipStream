package storing

import (
	"context"

	storagev1 "github.com/jatassi/slipstream/internal/pb/slipstream/storage/v1"
	"github.com/jatassi/slipstream/internal/rpc"
)

const locateBatch = 2000

func (s *Store) Locate(ctx context.Context, req *storagev1.LocateRequest) (*storagev1.LocateResponse, error) {
	if len(req.GetRels()) > locateBatch {
		return nil, rpc.Errorf(rpc.CodeInvalidArgument, "%d folders is more than one batch of %d", len(req.GetRels()), locateBatch)
	}
	rels := make([]Rel, len(req.GetRels()))
	for i, raw := range req.GetRels() {
		rel, err := s.host.Style.Rel(raw)
		if err != nil {
			return nil, rpc.Errorf(rpc.CodeInvalidArgument, "%v", err)
		}
		rels[i] = rel
	}
	root, err := rootID(req.GetRootId())
	if err != nil {
		return nil, err
	}
	dir, err := s.resolve(ctx, root, false)
	if err != nil {
		return nil, WireError(err)
	}
	fold, err := s.caseFold(ctx, dir)
	if err != nil {
		return nil, WireError(s.folderError(err))
	}
	spelled, err := s.locate(ctx, dir, rels, fold)
	if err != nil {
		return nil, WireError(err)
	}
	return &storagev1.LocateResponse{Spelled: spelled}, nil
}

// locate is each rel under the folder dir as the disk spells it, "" for
// one that isn't a folder there, listing each folder once. With fold, a
// name matches without case, as dir's disk finds it.
func (s *Store) locate(ctx context.Context, dir string, rels []Rel, fold bool) ([]string, error) {
	listed := map[Rel][]Entry{}
	spelled := make([]string, len(rels))
	for i, rel := range rels {
		var at Rel
		for _, name := range rel.segments() {
			es, ok := listed[at]
			if !ok {
				var err error
				if es, err = s.entries(ctx, s.host.Style.Under(dir, at)); err != nil {
					if k := folderErrorOf(err); k != FolderNotFound && k != FolderNotAFolder {
						return nil, s.folderError(err)
					}
				}
				listed[at] = es
			}
			found, ok := spelling(es, name, fold)
			if !ok {
				at = Rel{}
				break
			}
			at = at.join(found)
		}
		spelled[i] = at.s
	}
	return spelled, nil
}

// spelling is the folder among es named name, exactly or, with fold,
// without case.
func spelling(es []Entry, name string, fold bool) (string, bool) {
	var folded string
	for _, e := range es {
		switch {
		case !e.Dir:
		case e.Name == name:
			return e.Name, true
		case folded == "" && fold && Fold(e.Name) == Fold(name):
			folded = e.Name
		}
	}
	return folded, folded != ""
}

// Locate is each of rels under the root at as its disk spells it, the zero
// Rel for one that isn't a folder there. On a Windows Node a rel may use
// \. A name matches without case where the root's disk finds it so. A
// root not Ready now is *NotReady.
func (r Remote) Locate(ctx context.Context, at At, rels []string) ([]Rel, error) {
	out := make([]Rel, 0, len(rels))
	for from := 0; from < len(rels); from += locateBatch {
		batch := rels[from:min(from+locateBatch, len(rels))]
		res, err := r(at.Node).Locate(ctx, &storagev1.LocateRequest{RootId: at.Root.Bytes(), Rels: batch})
		if err != nil {
			return nil, answer(err)
		}
		for _, sp := range res.GetSpelled() {
			if sp == "" {
				out = append(out, Rel{})
				continue
			}
			rel, err := ParseRel(sp)
			if err != nil {
				return nil, err
			}
			out = append(out, rel)
		}
	}
	return out, nil
}
