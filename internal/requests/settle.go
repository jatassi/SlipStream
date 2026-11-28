package requests

import (
	"context"
	"errors"
)

// ErrStopped is a command's wait on the loop after Run returned.
var ErrStopped = errors.New("the Requests loop has stopped")

// Run is the settle loop. The start pass's error fails the Node.
func (s *Requests) Run(context.Context) error { return errNotBuilt }
