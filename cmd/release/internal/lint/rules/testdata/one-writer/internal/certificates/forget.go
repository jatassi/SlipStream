package certificates

type deleter interface{ DeleteState() }

func Forget(q deleter) { q.DeleteState() }
