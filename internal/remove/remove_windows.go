//go:build windows

package remove

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"

	"golang.org/x/sys/windows"
)

// List finds the apps that can be removed: the app packages, and OneDrive.
func List(ctx context.Context) ([]Item, error) {
	out, err := powershell(ctx, listScript)
	if err != nil {
		return nil, err
	}
	installed, provisioned, err := ParseList(out)
	if err != nil {
		return nil, err
	}
	items := Items(installed, provisioned)
	if od, ok := findOneDrive(); ok {
		items = append([]Item{od}, items...)
	}
	return items, nil
}

// Remove removes one app, for every user.
func Remove(ctx context.Context, it Item) error {
	if it.Win32 {
		return removeOneDrive(ctx, it)
	}
	script, err := RemoveScript(it.Name)
	if err != nil {
		return err
	}
	_, err = powershell(ctx, script)
	return err
}

// powershell runs a script in the PowerShell of Windows, without a window,
// and returns what it wrote.
func powershell(ctx context.Context, script string) ([]byte, error) {
	system, err := windows.GetSystemDirectory()
	if err != nil {
		return nil, err
	}
	exe := filepath.Join(system, `WindowsPowerShell\v1.0\powershell.exe`)
	cmd := exec.CommandContext(ctx, exe, "-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass",
		"-EncodedCommand", Encode(script))
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	cmd.SysProcAttr = hidden()
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return nil, err
		}
		return nil, errors.New(firstLines(msg, 4))
	}
	return stdout.Bytes(), nil
}

// hidden starts a console program without a console window.
func hidden() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}

// firstLines keeps the start of an error: PowerShell adds where in the
// script it happened, which tells the user nothing.
func firstLines(s string, n int) string {
	var keep []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r", ""), "\n") {
		if l = strings.TrimSpace(l); l != "" {
			keep = append(keep, l)
		}
		if len(keep) == n {
			break
		}
	}
	return strings.Join(keep, " ")
}

// run starts a program and waits for it, without a window.
func run(ctx context.Context, args []string) error {
	if len(args) == 0 {
		return errors.New("no command")
	}
	cmd := exec.CommandContext(ctx, args[0], args[1:]...)
	cmd.SysProcAttr = hidden()
	out, err := cmd.CombinedOutput()
	if err != nil && len(bytes.TrimSpace(out)) > 0 {
		return fmt.Errorf("%w: %s", err, firstLines(string(out), 2))
	}
	return err
}
