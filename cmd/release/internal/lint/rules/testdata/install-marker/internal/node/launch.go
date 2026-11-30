package node

import "example.com/app/internal/install"

func launch() {
	_, _ = install.Read(install.Layout{})
	_ = install.Write("x", 0)
}
