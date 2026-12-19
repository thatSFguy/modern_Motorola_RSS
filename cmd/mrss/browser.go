package main

import (
	"errors"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// openBrowser shows url in the default browser, without waiting for it.
func openBrowser(url string) error {
	var cmds [][]string
	switch runtime.GOOS {
	case "windows":
		cmds = [][]string{{"rundll32", "url.dll,FileProtocolHandler", url}}
	case "darwin":
		cmds = [][]string{{"open", url}}
	default:
		if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" && !wsl() {
			return errors.New("no display")
		}
		cmds = [][]string{{"xdg-open", url}, {"wslview", url}}
	}
	err := errors.New("no browser opener found")
	for _, c := range cmds {
		if _, e := exec.LookPath(c[0]); e != nil {
			continue
		}
		cmd := exec.Command(c[0], c[1:]...)
		if err = cmd.Start(); err == nil {
			go cmd.Wait() // reap it
			return nil
		}
	}
	return err
}

// wsl reports running under Windows Subsystem for Linux, where a Windows
// browser can be opened with no X display.
func wsl() bool {
	b, _ := os.ReadFile("/proc/version")
	return strings.Contains(strings.ToLower(string(b)), "microsoft")
}
