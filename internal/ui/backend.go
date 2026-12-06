//go:build windows

package ui

import (
	"context"
	"errors"
	"time"

	"github.com/maussoft/clean4win/internal/remove"
)

// backend is what the window does to Windows. The demo has one that only
// pretends.
type backend interface {
	List(ctx context.Context) ([]remove.Item, error)
	Remove(ctx context.Context, it remove.Item) error
}

// real changes Windows.
type real struct{}

func (real) List(ctx context.Context) ([]remove.Item, error) { return remove.List(ctx) }

func (real) Remove(ctx context.Context, it remove.Item) error { return remove.Remove(ctx, it) }

// demo shows what clean4win does on a new Windows, and touches nothing.
type demo struct{}

var demoInstalled = []string{
	"Clipchamp.Clipchamp", "Microsoft.BingNews", "Microsoft.BingSearch", "Microsoft.BingWeather",
	"Microsoft.Copilot", "Microsoft.GamingApp", "Microsoft.GetHelp", "Microsoft.Getstarted",
	"Microsoft.MicrosoftOfficeHub", "Microsoft.MicrosoftSolitaireCollection", "Microsoft.MicrosoftStickyNotes",
	"Microsoft.OutlookForWindows", "Microsoft.Paint", "Microsoft.PowerAutomateDesktop", "Microsoft.ScreenSketch",
	"Microsoft.Todos", "Microsoft.Windows.DevHome", "Microsoft.Windows.Photos", "Microsoft.WindowsAlarms",
	"Microsoft.WindowsCalculator", "Microsoft.WindowsCamera", "Microsoft.WindowsFeedbackHub",
	"Microsoft.WindowsNotepad", "Microsoft.WindowsSoundRecorder", "Microsoft.WindowsStore",
	"Microsoft.WindowsTerminal", "Microsoft.Xbox.TCUI", "Microsoft.XboxGamingOverlay",
	"Microsoft.XboxIdentityProvider", "Microsoft.XboxSpeechToTextOverlay", "Microsoft.YourPhone",
	"Microsoft.ZuneMusic", "MicrosoftCorporationII.MicrosoftFamily", "MicrosoftCorporationII.QuickAssist",
	"MicrosoftWindows.Client.WebExperience", "MSTeams", "Microsoft.HEIFImageExtension",
	"RealtekSemiconductorCorp.RealtekAudioControl",
}

func (demo) List(ctx context.Context) ([]remove.Item, error) {
	time.Sleep(time.Second)
	var pkgs []remove.Package
	for _, name := range demoInstalled {
		pkgs = append(pkgs, remove.Package{Name: name, SignatureKind: "Store"})
	}
	items := remove.Items(pkgs, nil)
	return append([]remove.Item{{Name: "OneDrive", Title: "Microsoft OneDrive", Selected: true, Win32: true,
		Note: "Also for users that are added later"}}, items...), nil
}

func (demo) Remove(ctx context.Context, it remove.Item) error {
	time.Sleep(150 * time.Millisecond)
	if it.Name == "Microsoft.XboxIdentityProvider" {
		return errors.New("Deployment failed with HRESULT: 0x80073CFA (demo)")
	}
	return nil
}
