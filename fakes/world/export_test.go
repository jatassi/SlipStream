package world

import (
	"context"
	"net/http"
)

var LaunchWith = launch

var WriteAtomically = writeAtomically

var NetworkHome = networkHome

func ClusterMatches(ctx context.Context, m Manifest) CheckResult {
	d := &doctor{ctx: ctx, client: http.DefaultClient, m: m}
	var res CheckResult
	d.clusterMatches(&res)
	return res
}
