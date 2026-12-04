package world

import (
	"example.com/app/fakes/dyn"
	"example.com/app/fakes/fake"
	"example.com/app/fakes/plex"
	"example.com/app/fakes/proxy"
	"example.com/app/fakes/tmdb"
)

var fakes = []fake.Spec{
	tmdb.Fake,
	plex.Fake,
	proxy.Fake,
	dyn.Fake,
}
