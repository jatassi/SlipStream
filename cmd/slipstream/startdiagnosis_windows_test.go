package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// startDiagnosis is what a desktop start that wrote no readiness record
// left, for the failure message: the trampoline's exit and output, every
// file in the install folder with the tail of each log, every process still
// running from the folder with the text of its windows, where an Alert's
// message shows, and what node prints when run directly on the data dir.
func startDiagnosis(installDir, node string, trampoline *exec.Cmd, output []byte) string {
	var b strings.Builder
	fmt.Fprintf(&b, "trampoline %s: %s, output %q\n", trampoline.Path, trampoline.ProcessState, output)
	installFiles(&b, installDir)
	installProcesses(&b, installDir)
	directRun(&b, node, filepath.Join(installDir, "data"))
	return b.String()
}

func installFiles(b *strings.Builder, dir string) {
	fmt.Fprintf(b, "files in %s:\n", dir)
	logs := filepath.Join(dir, "data", "logs")
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(b, "  %s: %v\n", path, err)
			return nil
		}
		if d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(dir, path)
		info, err := d.Info()
		if err != nil {
			fmt.Fprintf(b, "  %s: %v\n", rel, err)
			return nil
		}
		fmt.Fprintf(b, "  %s, %d bytes\n", rel, info.Size())
		if strings.HasPrefix(path, logs+string(filepath.Separator)) && filepath.Ext(path) != ".gz" || d.Name() == "node.pid" {
			tail(b, path)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(b, "  walk: %v\n", err)
	}
}

func tail(b *strings.Builder, path string) {
	body, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(b, "    read: %v\n", err)
		return
	}
	lines := strings.Split(strings.TrimRight(string(body), "\n"), "\n")
	for _, line := range lines[max(0, len(lines)-40):] {
		fmt.Fprintf(b, "    | %s\n", line)
	}
}

// installProcesses lists each process whose program is inside dir, and the
// windows they own.
func installProcesses(b *strings.Builder, dir string) {
	fmt.Fprintf(b, "processes running from %s:\n", dir)
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		fmt.Fprintf(b, "  snapshot: %v\n", err)
		return
	}
	defer func() { _ = windows.CloseHandle(snap) }()
	pids := map[uint32]bool{}
	entry := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &entry); err == nil; err = windows.Process32Next(snap, &entry) {
		path, err := imagePath(entry.ProcessID)
		if err != nil || len(path) <= len(dir) || !strings.EqualFold(path[:len(dir)+1], dir+`\`) {
			continue
		}
		pids[entry.ProcessID] = true
		fmt.Fprintf(b, "  PID %d, parent %d: %s\n", entry.ProcessID, entry.ParentProcessID, path)
	}
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		fmt.Fprintf(b, "  enumerate processes: %v\n", err)
	}
	if len(pids) > 0 {
		windowsOf(b, pids)
	}
}

func imagePath(pid uint32) (string, error) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return "", fmt.Errorf("open PID %d: %w", pid, err)
	}
	defer func() { _ = windows.CloseHandle(h) }()
	var buf [windows.MAX_LONG_PATH]uint16
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return "", fmt.Errorf("program of PID %d: %w", pid, err)
	}
	return windows.UTF16ToString(buf[:size]), nil
}

var sendMessageTimeout = windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW")

// windowText asks h for its text, which also reads a control in another
// process, as GetWindowText doesn't.
func windowText(h windows.HWND) string {
	const wmGetText, abortIfHung = 0x000D, 0x0002
	var buf [2048]uint16
	var n uintptr
	ok, _, _ := sendMessageTimeout.Call(uintptr(h), wmGetText, uintptr(len(buf)), uintptr(unsafe.Pointer(&buf[0])), abortIfHung, 1000, uintptr(unsafe.Pointer(&n))) //nolint:gosec // G103: buffers for a Win32 call
	if ok == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:min(int(n), len(buf))])
}

func windowClass(h windows.HWND) string {
	var buf [256]uint16
	n, _ := windows.GetClassName(h, &buf[0], int32(len(buf)))
	return windows.UTF16ToString(buf[:n])
}

// windowsOf lists each top-level window a process in pids owns, with the
// text of its children: a message box's text is a child's.
func windowsOf(b *strings.Builder, pids map[uint32]bool) {
	var texts []string
	child := windows.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		if s := windowText(h); s != "" {
			texts = append(texts, s)
		}
		return 1
	})
	top := windows.NewCallback(func(h windows.HWND, _ uintptr) uintptr {
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(h, &pid); err != nil || !pids[pid] {
			return 1
		}
		texts = nil
		windows.EnumChildWindows(h, child, nil)
		fmt.Fprintf(b, "  window of PID %d, class %s, visible %t, title %q, text %q\n", pid, windowClass(h), windows.IsWindowVisible(h), windowText(h), texts)
		return 1
	})
	if err := windows.EnumWindows(top, nil); err != nil {
		fmt.Fprintf(b, "  enumerate windows: %v\n", err)
	}
}

// directRun runs node on dataDir with its stderr captured, which the
// trampoline's start discards, for up to 30 seconds.
func directRun(b *strings.Builder, node, dataDir string) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, node, "run", "--data-dir", dataDir)
	cmd.Env = childEnv(localListeners...)
	cmd.WaitDelay = 5 * time.Second
	start := time.Now()
	out, err := cmd.CombinedOutput()
	fmt.Fprintf(b, "%s run --data-dir %s: %v, after %s\n", node, dataDir, err, time.Since(start).Round(time.Second))
	lines := strings.Split(strings.TrimRight(string(out), "\n"), "\n")
	for _, line := range lines[max(0, len(lines)-40):] {
		fmt.Fprintf(b, "    | %s\n", line)
	}
}
