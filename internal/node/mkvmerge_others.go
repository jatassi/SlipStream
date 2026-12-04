//go:build !windows && !darwin

package node

// mkvmergeInstall is empty: a Linux distro's mkvtoolnix puts mkvmerge on
// PATH.
func mkvmergeInstall() string { return "" }
