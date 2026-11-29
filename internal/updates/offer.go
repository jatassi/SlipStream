package updates

import "context"

// RollbackPreview is the Roll back dialog's facts.
type RollbackPreview struct{}

func (u *Updates) RollbackPreview(context.Context) (RollbackPreview, error) {
	return RollbackPreview{}, nil
}

// RollbackReason is why Roll back isn't offered.
type RollbackReason uint8

const (
	NoPrevious RollbackReason = iota + 1
	BackupDeleted
	FilesMissing
	OnDocker
	OnDevelopment
	ControllerChanged
)

type RollbackUnavailableError struct{ Reason RollbackReason }

func (e *RollbackUnavailableError) Error() string { return "rollback isn't available" }
