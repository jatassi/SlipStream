package grabs

import "example.com/m/internal/grabs/internal/db"

func backlog(q *db.Queries) {
	q.DeleteIdleDue()
	q.InsertBacklogDue()
	q.RefreshDueOrder()
	q.QueueBacklogDue()
}
