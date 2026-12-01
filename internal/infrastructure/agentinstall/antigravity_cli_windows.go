//go:build windows

package agentinstall

import (
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"

	catalog "omniproxy/internal/core/modelcatalog"
)

func AntigravityCLIPath() (string, error) {
	if path, err := exec.LookPath("agy.exe"); err == nil && filepath.IsAbs(path) {
		return path, nil
	}
	root := os.Getenv("LOCALAPPDATA")
	if filepath.IsAbs(root) {
		path := filepath.Join(root, "agy", "bin", "agy.exe")
		if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
			return path, nil
		}
	}
	return "", ErrAGYMissing
}

func LaunchAntigravityCLI(dir string, port int, key []byte, entries []catalog.Entry) error {
	if len(dir) > 4096 || !filepath.IsAbs(dir) || strings.HasPrefix(dir, `\\`) {
		return errAGYDirectory
	}
	if info, err := os.Stat(dir); err != nil || !info.IsDir() {
		return errAGYDirectory
	}
	path, err := AntigravityCLIPath()
	if err != nil {
		return err
	}
	env, model, err := antigravityCLIConfig(os.Environ(), port, key, entries)
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return ErrAGYLaunch
	}
	directory, err := windows.UTF16PtrFromString(dir)
	if err != nil {
		return errAGYDirectory
	}
	args := []string{windows.EscapeArg(path)}
	for _, arg := range antigravityCLIArgs(model) {
		args = append(args, windows.EscapeArg(arg))
	}
	command, err := windows.UTF16PtrFromString(strings.Join(args, " "))
	if err != nil {
		return ErrAGYLaunch
	}
	sort.Slice(env, func(i, j int) bool { return strings.ToUpper(env[i]) < strings.ToUpper(env[j]) })
	block := make([]uint16, 0, 4096)
	for _, item := range env {
		encoded, err := windows.UTF16FromString(item)
		if err != nil {
			clear(block)
			return ErrAGYLaunch
		}
		block = append(block, encoded...)
		clear(encoded)
	}
	block = append(block, 0)
	defer clear(block)
	// 不继承 GUI 的标准句柄，让 Windows 给新控制台建立交互输入和输出。
	startup := windows.StartupInfo{}
	startup.Cb = uint32(unsafe.Sizeof(startup))
	var process windows.ProcessInformation
	if err := windows.CreateProcess(file, command, nil, nil, false, windows.CREATE_NEW_CONSOLE|windows.CREATE_UNICODE_ENVIRONMENT, &block[0], directory, &startup, &process); err != nil {
		return ErrAGYLaunch
	}
	_ = windows.CloseHandle(process.Thread)
	_ = windows.CloseHandle(process.Process)
	return nil
}
