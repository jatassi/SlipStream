package proxy

import (
	"example.com/app/fakes/fake"
	"example.com/app/fakes/outside"
)

var Fake = fake.Spec{Name: string(outside.ProxyTarget)}
