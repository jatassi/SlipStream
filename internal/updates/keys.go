package updates

// releaseKeys are the minisign public keys of SlipStream's releases, one
// line each: the active key first, then the reserve. The list only grows,
// so every later version still verifies a release an older key signed.
var releaseKeys = []string{
	"RWQG1Sh1Wn0pGohxxeM7G7eSYXX5I0GVWp1hg938JMkuhL8V7pmYy2NU",
	"RWSaFCvc7VyJcdiaDr3n1ED+BlO/l4uVkhJN7QoDc1M6SQrEKElL1FOl",
}
