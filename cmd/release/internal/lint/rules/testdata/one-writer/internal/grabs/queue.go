package grabs

import "example.com/m/internal/grabs/internal/db"

func land(q *db.Queries) {
	q.PutDue()
	q.InsertDueItem()
	q.DeleteDueItems()
}
