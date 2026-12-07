// Package nodeenv builds the explicit environment a Fake world Node runs
// with, so a stray variable in the caller's shell never reaches it.
package nodeenv

import (
	"os"
	"path/filepath"
)

// inherited are the variables a process needs to run on each OS. Windows
// needs SystemRoot to initialize sockets.
var inherited = []string{"PATH", "HOME", "USERPROFILE", "SystemRoot", "TMPDIR", "TEMP", "TMP", "LOCALAPPDATA", "APPDATA"}

// Environ is the inherited variables the caller has set, then the world's
// own.
func Environ(caFile, home string) []string {
	var env []string
	for _, name := range inherited {
		if v, ok := os.LookupEnv(name); ok {
			env = append(env, name+"="+v)
		}
	}
	return append(env, World(caFile, home)...)
}

// World is what the world adds to a Node's environment: every variable a
// production Node lacks or has elsewhere, each one a divergence. A
// non-empty home is a folder inside the world that the base variables of
// every OS's per-user data folder rule point into, so a Node looks for a
// SlipStream v1 install there and never in the host's own.
func World(caFile, home string) []string {
	env := []string{"SSL_CERT_FILE=" + caFile}
	if home != "" {
		env = append(env,
			"HOME="+home,
			"XDG_CONFIG_HOME="+filepath.Join(home, ".config"),
			"LOCALAPPDATA="+filepath.Join(home, "AppData", "Local"),
		)
	}
	return env
}
