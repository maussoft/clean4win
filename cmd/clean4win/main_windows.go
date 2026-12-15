// Command clean4win cleans a new Windows 11: it removes the apps that came
// with Windows and that the user chooses.
//
// Its manifest asks for the rights of an administrator, so Windows asks
// for them when it starts. --demo shows what it does on a new Windows and
// touches nothing.
//
// It is built with -ldflags -H=windowsgui: a program with a window, which
// Windows gives no console.
package main

import (
	"fmt"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/maussoft/clean4win/internal/diag"
	"github.com/maussoft/clean4win/internal/trust"
	"github.com/maussoft/clean4win/internal/ui"
	"github.com/rodrigocfd/windigo/co"
	wui "github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
)

// version is set at build time by release.sh (-ldflags -X main.version=...).
var version = "dev"

func main() {
	demo := false
	for _, arg := range os.Args[1:] {
		switch strings.ToLower(arg) {
		case "--demo", "-demo", "/demo":
			demo = true
		default:
			wui.MsgError(nil, "clean4win", "Unknown option: "+arg, "The only option is --demo, which shows what clean4win does and changes nothing.")
			os.Exit(2)
		}
	}

	runtime.LockOSThread() // the Win32 GUI is single-threaded
	if !demo {
		diag.Start("clean4win", version, trust.Verify)
	}
	defer func() {
		if r := recover(); r != nil {
			diag.Crash(r, debug.Stack())
			wui.MsgError(nil, "clean4win", "clean4win crashed", fmt.Sprintf("%v\n\n%s", r, debug.Stack()))
			os.Exit(2)
		}
	}()
	win.CoInitializeEx(co.COINIT_APARTMENTTHREADED | co.COINIT_DISABLE_OLE1DDE)
	defer win.CoUninitialize()

	diag.Exit(ui.Run(version, demo))
}
