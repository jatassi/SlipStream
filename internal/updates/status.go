package updates

// Status is the update for StatusReply.Update and the tray.
type Status struct{}

func (u *Updates) Status() Status { return Status{} }
