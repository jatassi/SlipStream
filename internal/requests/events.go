package requests

import "github.com/jatassi/slipstream/internal/live"

// Changed is for Admins: the queue, the counts and Home.
type Changed struct{}

// MyChanged is for the requester and each Watcher.
type MyChanged struct{}

// Listed is for everyone: the All list.
type Listed struct{}

var (
	ChangedEvent   = live.AdminEvent[Changed]("requests.changed")
	MyChangedEvent = live.AccountEvent[MyChanged]("requests.my-changed")
	ListedEvent    = live.EveryoneEvent[Listed]("requests.listed")
)
