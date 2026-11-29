package world

import "example.com/app/internal/install"

func place() { _ = install.Write("x", 0) }

func read() { _, _ = install.Read(install.Layout{}) }
