package api

import "errors"

type Problem struct {
	Title  string `json:"title" doc:"Please read this robust tag"`
	Detail string `json:"detail,omitempty" example:"Oops" doc:"What went wrong"`
}

const fallback = "Something went wrong"

var (
	errSorry = errors.New("sorry, PLEASE retry")
	dash     = "Ready — now"
	range_   = `Pick 1–3`
	empty    = " — "
	entity   = "Ready&mdash;now"
	spaced   = "You're all\n set"
	fine     = "pleased, seamlessness and allgood"
	adverb   = "Seamlessly synced"
	added    = "Let's enhance it"
	issuer   = "Let's Encrypt issues it"
	quote    = 'a'
	shout    = "Saved!"
	formal   = "SlipStream cannot reach it"
	splice   = "The email failed, so check the address"
	curly    = "Say “hi”"
	brand    = "Slipstream is ready"
	code     = "invalid"
	host     = "https://tracker.invalid/announce"
)
