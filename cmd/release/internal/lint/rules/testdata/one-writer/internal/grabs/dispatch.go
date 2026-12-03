package grabs

import "example.com/m/internal/grabs/internal/db"

func dispatch(q *db.Queries) {
	q.PaceDue()
	for _, f := range []func(){q.CancelLane} {
		f()
	}
}
