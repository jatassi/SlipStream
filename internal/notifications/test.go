package notifications

import (
	"context"
	"time"

	"github.com/jatassi/slipstream/internal/notifications/internal/db"
	"github.com/jatassi/slipstream/internal/notifications/providers"
	"github.com/jatassi/slipstream/internal/storage"
)

// TestResult is how a Test went. A Test writes no delivery and no line.
type TestResult struct {
	Passed bool
	// Node is the Node that sent, or would have.
	Node string
	// Reason is why it failed, "" when it passed.
	Reason string
	// Field is the field the failure names, "" for none.
	Field string
}

// Test sends the Test message for d from the Node that would send it now.
func (s *Service) Test(ctx context.Context, d Draft) (TestResult, error) {
	c, secrets, err := s.draft(d, time.Now())
	if err != nil {
		return TestResult{}, err
	}
	return s.test(ctx, c, secrets)
}

// TestSaved lays e over saved connection id and sends the Test. A pass
// with no edits moves the revision, which unpauses it. With edits only the
// Save does.
func (s *Service) TestSaved(ctx context.Context, id ConnectionID, e Edit) (TestResult, error) {
	c, err := s.load(ctx, func(ctx context.Context, q *db.Queries) (Connection, error) { return adminConnection(ctx, q, id) })
	if err != nil {
		return TestResult{}, err
	}
	return s.retest(ctx, c, e)
}

// retest lays e over saved connection c and sends the Test, moving c's
// revision on a pass with no edits.
func (s *Service) retest(ctx context.Context, c Connection, e Edit) (TestResult, error) {
	secrets, err := s.open(c.ID, c.Sealed)
	if err != nil {
		return TestResult{}, err
	}
	if c, secrets, err = s.edited(c, secrets, e, time.Now()); err != nil {
		return TestResult{}, err
	}
	res, err := s.test(ctx, c, secrets)
	if err != nil || !res.Passed || !e.empty() {
		return res, err
	}
	err = s.cfg.Library.Write(ctx, func(ctx context.Context, tx *storage.Tx[file]) error {
		return db.New(tx).BumpRevision(ctx, c.ID)
	})
	if err != nil {
		return TestResult{}, err
	}
	if c.Owner == nil {
		s.changed(ctx)
	} else {
		s.mineChanged(ctx, *c.Owner)
	}
	return res, nil
}

// test sends c's Test message through the dial rule a send would take. A
// Member's result names no Node, since a Member doesn't know the Nodes.
func (s *Service) test(ctx context.Context, c Connection, secrets providers.Values) (TestResult, error) {
	local, err := s.memberLocal(ctx)
	if err != nil {
		return TestResult{}, err
	}
	now := time.Now()
	v, node := s.attempt(ctx, c, secrets, event{Kind: testRow.Kind, At: now, Subject: []byte("{}")}, nil, c.dial(world{memberLocal: local}))
	if node.IsZero() && c.script() {
		node = c.Node
	}
	res := TestResult{Passed: v.Outcome == providers.Sent}
	if !node.IsZero() && c.Owner == nil {
		res.Node = s.names(node)
	}
	if !res.Passed {
		res.Reason = s.wording(now, 0).of(c, s.provider(c.Provider), v.Reason)
		res.Field = v.Reason.Field
	}
	return res, nil
}
