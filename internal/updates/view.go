package updates

import "context"

// View is GET /updates.
type View struct{}

func (u *Updates) View(context.Context) (View, error) { return View{}, nil }
