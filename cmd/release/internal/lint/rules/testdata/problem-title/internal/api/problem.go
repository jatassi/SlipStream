package api

type Code struct{ title string }

type Carrying[T any] struct{ *Code }

func NewCode(status int, name, title string) *Code { return &Code{title: title} }

func NewCarrying[T any](status int, name, title, member string) Carrying[T] {
	return Carrying[T]{NewCode(status, name, title)}
}

var (
	Invalid = NewCode(422, "invalid", "Some fields have values SlipStream can't accept.")
	Busy    = NewCarrying[int](409, "busy", "The Node is busy. Try again soon.", "until")
)
