package grabs

import "example.com/m/internal/grabs/internal/db"

func seed(q *db.Queries) { q.PutDue(); _ = afterFailure }
