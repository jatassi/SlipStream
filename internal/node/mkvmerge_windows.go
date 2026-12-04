package node

import (
	"os"
	"path/filepath"
)

func mkvmergeInstall() string {
	return filepath.Join(os.Getenv("ProgramFiles"), "MKVToolNix", "mkvmerge.exe")
}
