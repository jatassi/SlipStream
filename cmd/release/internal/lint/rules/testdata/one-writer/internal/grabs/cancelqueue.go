package grabs

import "example.com/m/internal/grabs/internal/db"

func cancelQueued(q *db.Queries) {
	q.DeleteLaneItems()
	q.CancelLane()
}
