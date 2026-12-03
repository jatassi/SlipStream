package grabs

import "example.com/m/internal/grabs/internal/db"

func unqueue(q *db.Queries) {
	q.UnqueueDue()
	q.DeleteDueItems()
}
