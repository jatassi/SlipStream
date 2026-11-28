package requests

import "time"

// TooOftenError is a Member call over the searches a minute allows. Wait
// is until the oldest call in the window leaves it.
type TooOftenError struct{ Wait time.Duration }

func (e *TooOftenError) Error() string { return "more Member searches than a minute allows" }
