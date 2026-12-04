package movesapi

import (
	problems "example.com/app/internal/api"
)

var (
	notFound = problems.NewCode(404, "not_found", "No torrent has that id")
	emptyAsk = problems.NewCode(422, "empty", "Pick a Work to move.")
	twoParts = problems.NewCarrying[string](409, "taken", "That name is taken. Pick another", "name")
	waiting  = problems.NewWaiting(503, "waiting", "SlipStream is starting. It's ready soon.")
	other    = fmtNewCode("No torrent has that id.")
)

func fmtNewCode(title string) string { return title }
