package updates

import "example.com/app/internal/install"

func CopySeed() { _ = install.Write("x", 0) }

func Adopt() { _ = install.Write("x", 0) }
