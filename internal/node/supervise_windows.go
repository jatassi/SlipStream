package node

import "errors"

// execInPlace is the deb and rpm launcher's exec, which launch refuses to
// reach on Windows.
func execInPlace(string, []string, []string) error {
	return errors.New("windows has no exec in place")
}
