package library

import (
	"context"
	"errors"

	"github.com/jatassi/slipstream/internal/identity"
	"github.com/jatassi/slipstream/internal/roots"
	"github.com/jatassi/slipstream/internal/searches"
	"github.com/jatassi/slipstream/internal/storage"
	"github.com/jatassi/slipstream/internal/targets"
	"github.com/jatassi/slipstream/internal/works"
)

// Adding is an add's choices. A nil choice takes its Content Type's
// default.
type Adding struct {
	// Type and Key name the Work Add prepares.
	Type    works.TypeID
	Key     works.Key
	Profile *targets.ProfileID
	Root    *roots.ID
	// Preset is the monitoring preset the new Work's Items follow.
	Preset *works.Preset
	// IncludeAsides adds the Items of aside levels to what Preset monitors.
	IncludeAsides *bool
	LevelFolders  *bool
	// Search is what a new Work searches once its preset applies; nil
	// searches nothing.
	Search *works.SearchScope
	By     works.AddedBy
	// AddedAt is when the Work was added, now when zero.
	AddedAt storage.Time
	// Attach runs in the add's Write once the Work has its Profile and
	// root and before its preset applies, so a preset that reads files
	// (missing, existing) counts the files it attaches.
	Attach func(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary) error
	// Remember makes each given choice the type's default, and Announce
	// records Works added; only Add reads them. Only the add flow
	// announces, so Pending imports' Add and a Library scan's adopt record
	// nothing.
	Remember bool
	Announce bool
}

// Added is the Work an add made or found. Created is false when it was
// already in the library.
type Added struct {
	Tree    works.Tree
	Created bool
}

// remembered is the defaults an add moved.
type remembered struct {
	profile bool
	roots   []roots.ID
	add     bool
}

// Add puts the Work a names in the library, wanting from its Profile,
// homed in its root and monitored as its preset says, or answers the Work
// already there: Prepare, one Write with AddIn, then the publishes. Only
// an add that creates the Work remembers, so finding one moves no
// default.
func (l *Library) Add(ctx context.Context, by identity.Admin, a Adding) (Added, error) {
	var p works.Prepared
	var s works.Summary
	var created bool
	var moved remembered
	var err error
	for range 2 {
		if p, err = l.cfg.Works.Prepare(ctx, a.Type, a.Key, works.ForAdd); err != nil {
			return Added{}, err
		}
		err = l.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[storage.Library]) error {
			s, created, moved, err = l.addIn(ctx, tx, by, p, a)
			return err
		})
		if !errors.Is(err, works.ErrNotPrepared) {
			break
		}
	}
	if err != nil {
		return Added{}, err
	}
	if created {
		l.cfg.Works.Added(ctx, p, s)
	}
	if moved.profile {
		l.cfg.Targets.Publish(ctx, nil)
	}
	l.cfg.Roots.Publish(ctx, moved.roots)
	if moved.add {
		l.cfg.Works.PublishContentTypesChanged(ctx, a.Type)
	}
	tree, err := l.cfg.Works.Get(ctx, by, s.ID)
	return Added{Tree: tree, Created: created}, err
}

// addIn is AddIn, then, for a Work it created, a's announcement and
// remembered choices.
func (l *Library) addIn(ctx context.Context, tx *storage.Tx[storage.Library], by identity.Admin, p works.Prepared, a Adding) (works.Summary, bool, remembered, error) {
	s, created, err := l.AddIn(ctx, tx, p, a)
	if err != nil || !created {
		return s, created, remembered{}, err
	}
	if a.Announce {
		if err := l.announceAdded(ctx, tx, actorOf(by), s.ID); err != nil {
			return works.Summary{}, false, remembered{}, err
		}
	}
	if !a.Remember {
		return s, true, remembered{}, nil
	}
	moved, err := remember(ctx, tx, a)
	return s, true, moved, err
}

// AddIn adds p's Work in tx, or answers the one already there with
// created false: a new Work takes a's Profile, root and files, then a's
// preset, and queues what a searches. It publishes nothing; a caller adding
// a batch publishes with works.AddedMany once the Write commits.
func (l *Library) AddIn(ctx context.Context, tx *storage.Tx[storage.Library], p works.Prepared, a Adding) (s works.Summary, created bool, err error) {
	defaults, err := works.AddDefaultsIn(ctx, tx, p.Type())
	if err != nil {
		return works.Summary{}, false, err
	}
	choice, folders := defaults.Monitor, defaults.LevelFolders
	if a.Preset != nil {
		choice.Preset = *a.Preset
	}
	if a.IncludeAsides != nil {
		choice.Asides = a.IncludeAsides
	}
	if a.LevelFolders != nil {
		folders = *a.LevelFolders
	}
	return l.cfg.Works.AddIn(ctx, tx, p, works.Adding{
		LevelFolders: folders,
		By:           a.By,
		AddedAt:      a.AddedAt,
		Also: func(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary) error {
			return l.settleIn(ctx, tx, w, a, choice)
		},
	})
}

// settleIn gives new Work w a's Profile, root and files, applies choice
// and queues what a searches, in the add's Write.
func (l *Library) settleIn(ctx context.Context, tx *storage.Tx[storage.Library], w works.Summary, a Adding, choice works.Choice) error {
	if err := targets.Assign(ctx, tx, w, a.Profile); err != nil {
		return err
	}
	if err := roots.Assign(ctx, tx, w, a.Root); err != nil {
		return err
	}
	if a.Attach != nil {
		if err := a.Attach(ctx, tx, w); err != nil {
			return err
		}
	}
	if _, err := l.applyIn(ctx, tx, works.Only([]works.WorkID{w.ID}), choice); err != nil {
		return err
	}
	if a.Search == nil || *a.Search == works.SearchNone {
		return nil
	}
	return l.queueAdd(ctx, tx, w.ID, *a.Search)
}

// queueAdd queues the Items of Work id that s searches, in the add's
// Write. A scope that picks nothing queues nothing.
func (l *Library) queueAdd(ctx context.Context, tx *storage.Tx[storage.Library], id works.WorkID, s works.SearchScope) error {
	among := works.Only([]works.WorkID{id})
	trees, err := works.OutlinesIn(ctx, tx, among)
	if err != nil {
		return err
	}
	var facts map[works.WorkID]works.Facts
	if s.NeedsFacts() {
		if facts, err = l.cfg.Files.ItemFacts(ctx, tx, among); err != nil {
			return err
		}
	}
	items := s.ItemsOf(trees[0], facts[id])
	if len(items) == 0 {
		return nil
	}
	return l.cfg.Queue.Queue(ctx, tx, searches.Add, searches.Ask{Work: id, Items: items})
}

// remember makes each choice a gives its type's default in tx, through
// the paths Make default takes.
func remember(ctx context.Context, tx *storage.Tx[storage.Library], a Adding) (remembered, error) {
	var moved remembered
	var err error
	if a.Profile != nil {
		if moved.profile, err = targets.MakeDefaultIn(ctx, tx, *a.Profile); err != nil {
			return remembered{}, err
		}
	}
	if a.Root != nil {
		if moved.roots, err = roots.MakeDefaultIn(ctx, tx, *a.Root); err != nil {
			return remembered{}, err
		}
	}
	moved.add, err = works.RememberIn(ctx, tx, a.Type, works.Remembering{Preset: a.Preset, Asides: a.IncludeAsides, LevelFolders: a.LevelFolders, Search: a.Search})
	return moved, err
}
