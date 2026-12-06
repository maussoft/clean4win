//go:build windows

package remove

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// OneDrive is no app package but a program, which Windows installs for
// each user when the user signs in for the first time: the setup is in the
// Run key of the default user, from which the profile of a new user is
// made. Removing it means its uninstaller for the users that have it, and
// that entry for the users that come.

const (
	uninstallKey = `Software\Microsoft\Windows\CurrentVersion\Uninstall\OneDriveSetup.exe`
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	runValue     = "OneDriveSetup"
	defaultHive  = `clean4win-default`
)

// oneDriveItem is OneDrive in the list.
var oneDriveItem = Item{Name: "OneDrive", Title: "Microsoft OneDrive", Selected: true, Win32: true,
	Note: "Also for users that are added later"}

// uninstallers are the commands that uninstall OneDrive, for this user and
// for the computer.
func uninstallers() [][]string {
	var cmds [][]string
	for _, root := range []registry.Key{registry.CURRENT_USER, registry.LOCAL_MACHINE} {
		k, err := registry.OpenKey(root, uninstallKey, registry.QUERY_VALUE|registry.WOW64_64KEY)
		if err != nil {
			continue
		}
		s, _, err := k.GetStringValue("UninstallString")
		k.Close()
		if err != nil || strings.TrimSpace(s) == "" {
			continue
		}
		if args, err := windows.DecomposeCommandLine(s); err == nil && len(args) > 0 && filepath.IsAbs(args[0]) {
			cmds = append(cmds, args)
		}
	}
	return cmds
}

// defaultUserHive is the registry of the default user.
func defaultUserHive() string {
	return filepath.Join(os.Getenv("SystemDrive")+`\`, "Users", "Default", "NTUSER.DAT")
}

// inDefaultUser reports whether new users get OneDrive.
func inDefaultUser(ctx context.Context) bool {
	found := false
	_ = withDefaultUser(ctx, func(key string) error {
		found = run(ctx, []string{regExe(), "query", key + `\` + runKey, "/v", runValue}) == nil
		return nil
	})
	return found
}

func findOneDrive() (Item, bool) {
	if len(uninstallers()) > 0 || inDefaultUser(context.Background()) {
		return oneDriveItem, true
	}
	return Item{}, false
}

func removeOneDrive(ctx context.Context, _ Item) error {
	var errs []error
	system, _ := windows.GetSystemDirectory()
	// A running OneDrive keeps its files.
	_ = run(ctx, []string{filepath.Join(system, "taskkill.exe"), "/f", "/im", "OneDrive.exe"})
	for _, cmd := range uninstallers() {
		if err := run(ctx, cmd); err != nil {
			errs = append(errs, err)
		}
	}
	err := withDefaultUser(ctx, func(key string) error {
		k := key + `\` + runKey
		if run(ctx, []string{regExe(), "query", k, "/v", runValue}) != nil {
			return nil // not there
		}
		return run(ctx, []string{regExe(), "delete", k, "/v", runValue, "/f"})
	})
	if err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

func regExe() string {
	system, _ := windows.GetSystemDirectory()
	return filepath.Join(system, "reg.exe")
}

// withDefaultUser loads the registry of the default user for a moment.
func withDefaultUser(ctx context.Context, fn func(key string) error) error {
	hive := defaultUserHive()
	if _, err := os.Stat(hive); err != nil {
		return err
	}
	key := `HKU\` + defaultHive
	if err := run(ctx, []string{regExe(), "load", key, hive}); err != nil {
		return err
	}
	defer run(context.Background(), []string{regExe(), "unload", key})
	return fn(key)
}
