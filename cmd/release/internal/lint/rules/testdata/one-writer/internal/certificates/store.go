package certificates

type queries interface{ PutState() }

func put(q queries) { q.PutState() }
