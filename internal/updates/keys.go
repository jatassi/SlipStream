package updates

// releaseKeys are the minisign public keys of SlipStream's releases, one
// line each. The list only grows, so every later version still verifies
// a release an older key signed.
var releaseKeys = []string{} //nolint:unused // NewTrust reads it once the trust rule is built
