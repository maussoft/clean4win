// Package remove finds the apps that come with Windows and that a user can
// uninstall, and removes them: for every user of the computer, and for the
// users that are made later.
//
// Which apps those are is decided in two steps. Windows tells which app
// packages there are and which of them it lets go (not a framework, not a
// part of Windows itself, not marked as one that cannot be removed). Of
// those, the ones in Known are the apps that a new Windows brings along;
// they are selected. The rest are shown too, but not selected: an app of the
// maker of the computer, a driver's settings or something that came later.
// Keep lists the packages that are never offered, because something else
// needs them: the Store and winget, Windows Security, the codecs and the
// language packs.
package remove

import (
	"regexp"
	"sort"
	"strings"
)

// Package is an app package that Windows has, for at least one user. The
// fields are those of Get-AppxPackage.
type Package struct {
	Name          string `json:"Name"`
	FullName      string `json:"FullName"`
	NonRemovable  bool   `json:"NonRemovable"`
	IsFramework   bool   `json:"IsFramework"`
	IsResource    bool   `json:"IsResource"`
	SignatureKind string `json:"SignatureKind"`
}

// Provisioned is an app package that Windows installs for every new user.
// The fields are those of Get-AppxProvisionedPackage.
type Provisioned struct {
	Name        string `json:"Name"` // DisplayName, which is the name of the package
	PackageName string `json:"PackageName"`
}

// Item is one app in the list of apps to remove.
type Item struct {
	Name     string // the name of the package, or "OneDrive"
	Title    string // what Windows calls the app in its list of apps
	Note     string // why it is (not) selected, or what replaces it
	Selected bool   // selected from the start
	Win32    bool   // a program with an uninstaller, not an app package
}

// known is an app that a new Windows 11 has, and that its list of apps
// lets the user uninstall.
type known struct {
	title    string
	replaced string // the 4win app that does the same, if there is one
}

// Known are the apps that come with Windows 11 (and the ones that came with
// Windows 10, or with some editions or countries), by package name.
var Known = map[string]known{
	"Microsoft.549981C3F5F10":                {title: "Cortana"},
	"Microsoft.BingFinance":                  {title: "Money"},
	"Microsoft.BingNews":                     {title: "News"},
	"Microsoft.BingSearch":                   {title: "Bing Search"},
	"Microsoft.BingSports":                   {title: "Sports"},
	"Microsoft.BingTranslator":               {title: "Translator"},
	"Microsoft.BingWeather":                  {title: "Weather"},
	"Microsoft.Copilot":                      {title: "Copilot"},
	"Microsoft.Edge.GameAssist":              {title: "Game Assist"},
	"Microsoft.GamingApp":                    {title: "Xbox"},
	"Microsoft.GetHelp":                      {title: "Get Help"},
	"Microsoft.Getstarted":                   {title: "Tips"},
	"Microsoft.Messaging":                    {title: "Messaging"},
	"Microsoft.Microsoft3DViewer":            {title: "3D Viewer"},
	"Microsoft.MicrosoftJournal":             {title: "Journal"},
	"Microsoft.MicrosoftOfficeHub":           {title: "Microsoft 365 Copilot"},
	"Microsoft.MicrosoftSolitaireCollection": {title: "Solitaire & Casual Games", replaced: "cards4win"},
	"Microsoft.MicrosoftStickyNotes":         {title: "Sticky Notes"},
	"Microsoft.MixedReality.Portal":          {title: "Mixed Reality Portal"},
	"Microsoft.MSPaint":                      {title: "Paint 3D", replaced: "paint4win"},
	"Microsoft.Office.OneNote":               {title: "OneNote for Windows 10"},
	"Microsoft.OneConnect":                   {title: "Mobile Plans"},
	"Microsoft.OutlookForWindows":            {title: "Outlook (new)"},
	"Microsoft.Paint":                        {title: "Paint", replaced: "paint4win"},
	"Microsoft.People":                       {title: "People"},
	"Microsoft.PowerAutomateDesktop":         {title: "Power Automate"},
	"Microsoft.Print3D":                      {title: "Print 3D"},
	"Microsoft.ScreenSketch":                 {title: "Snipping Tool", replaced: "snip4win"},
	"Microsoft.SkypeApp":                     {title: "Skype"},
	"Microsoft.Todos":                        {title: "Microsoft To Do"},
	"Microsoft.Wallet":                       {title: "Wallet"},
	"Microsoft.Whiteboard":                   {title: "Whiteboard"},
	"Microsoft.Windows.DevHome":              {title: "Dev Home"},
	"Microsoft.Windows.Photos":               {title: "Photos", replaced: "photo4win"},
	"Microsoft.WindowsAlarms":                {title: "Clock"},
	"Microsoft.WindowsCalculator":            {title: "Calculator", replaced: "calc4win"},
	"Microsoft.WindowsCamera":                {title: "Camera"},
	"microsoft.windowscommunicationsapps":    {title: "Mail and Calendar"},
	"Microsoft.WindowsFeedbackHub":           {title: "Feedback Hub"},
	"Microsoft.WindowsMaps":                  {title: "Maps"},
	"Microsoft.WindowsNotepad":               {title: "Notepad", replaced: "note4win"},
	"Microsoft.WindowsScan":                  {title: "Windows Scan", replaced: "scan4win"},
	"Microsoft.WindowsSoundRecorder":         {title: "Sound Recorder"},
	"Microsoft.Xbox.TCUI":                    {title: "Xbox Live in-game experience"},
	"Microsoft.XboxApp":                      {title: "Xbox Console Companion"},
	"Microsoft.XboxGameOverlay":              {title: "Xbox Game Overlay"},
	"Microsoft.XboxGamingOverlay":            {title: "Game Bar"},
	"Microsoft.XboxIdentityProvider":         {title: "Xbox Identity Provider"},
	"Microsoft.XboxSpeechToTextOverlay":      {title: "Xbox Speech to Text"},
	"Microsoft.YourPhone":                    {title: "Phone Link"},
	"Microsoft.ZuneMusic":                    {title: "Media Player"},
	"Microsoft.ZuneVideo":                    {title: "Films & TV"},
	"MicrosoftCorporationII.MicrosoftFamily": {title: "Microsoft Family Safety"},
	"MicrosoftCorporationII.QuickAssist":     {title: "Quick Assist"},
	"MicrosoftTeams":                         {title: "Microsoft Teams (personal)"},
	"MicrosoftWindows.Client.WebExperience":  {title: "Widgets"},
	"MSTeams":                                {title: "Microsoft Teams"},
	"Clipchamp.Clipchamp":                    {title: "Microsoft Clipchamp"},
	"7EE7776C.LinkedInforWindows":            {title: "LinkedIn"},
	// The apps of others that some editions put in the Start menu.
	"4DF9E0F8.Netflix":            {title: "Netflix"},
	"AmazonVideo.PrimeVideo":      {title: "Prime Video"},
	"BytedancePte.Ltd.TikTok":     {title: "TikTok"},
	"Disney.37853FC22B2CE":        {title: "Disney+"},
	"Facebook.Facebook":           {title: "Facebook"},
	"Facebook.InstagramBeta":      {title: "Instagram"},
	"king.com.CandyCrushSaga":     {title: "Candy Crush Saga"},
	"king.com.CandyCrushSodaSaga": {title: "Candy Crush Soda Saga"},
	"SpotifyAB.SpotifyMusic":      {title: "Spotify"},
}

// keep are the packages that are never offered for removal, as patterns
// of the name in which * stands for any text.
var keep = []string{
	"Microsoft.WindowsStore",        // the Store, which installs apps
	"Microsoft.StorePurchaseApp",    // and buys them
	"Microsoft.DesktopAppInstaller", // winget
	"Microsoft.Winget.*",            // its list of programs
	"Microsoft.SecHealthUI",         // Windows Security
	"Microsoft.WindowsTerminal",     // the terminal, which Windows opens consoles in
	"Microsoft.LanguageExperiencePack*",
	"Microsoft.*ImageExtension",  // codecs: HEIF, WebP, Raw
	"Microsoft.*VideoExtension*", // HEVC, VP9, AV1, MPEG-2
	"Microsoft.WebMediaExtensions",
	"Microsoft.DolbyAudioExtensions",
	"Microsoft.ApplicationCompatibilityEnhancements",
	"Microsoft.WidgetsPlatformRuntime",
	"Microsoft.WindowsAppRuntime*",
	"Microsoft.VCLibs*",
	"Microsoft.UI.Xaml*",
	"Microsoft.NET.*",
	"Microsoft.Services.Store.Engagement",
	"Microsoft.OneDriveSync",   // the part of OneDrive in Explorer, see OneDrive
	"Microsoft.MicrosoftEdge*", // Edge, which Windows does not let go
	"Microsoft.Edge",
	"MicrosoftWindows.CrossDevice",
}

// Kept reports whether a package is never offered for removal.
func Kept(name string) bool {
	for _, k := range keep {
		if match(k, name) {
			return true
		}
	}
	return false
}

// match compares a name with a pattern in which * stands for any text,
// without regard to capitals.
func match(pattern, name string) bool {
	pattern, name = strings.ToLower(pattern), strings.ToLower(name)
	parts := strings.Split(pattern, "*")
	if len(parts) == 1 {
		return pattern == name
	}
	if !strings.HasPrefix(name, parts[0]) {
		return false
	}
	name = name[len(parts[0]):]
	last := parts[len(parts)-1]
	for _, p := range parts[1 : len(parts)-1] {
		i := strings.Index(name, p)
		if i < 0 {
			return false
		}
		name = name[i+len(p):]
	}
	return strings.HasSuffix(name, last)
}

// validName is what a package name looks like. Names go into PowerShell, so
// nothing else is accepted.
var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9.\-]{0,127}$`)

// ValidName reports whether a package name is one that can be removed.
func ValidName(name string) bool { return validName.MatchString(name) }

// knownFor finds a name in Known, without regard to capitals.
func knownFor(name string) (known, bool) {
	if k, ok := Known[name]; ok {
		return k, true
	}
	for n, k := range Known {
		if strings.EqualFold(n, name) {
			return k, true
		}
	}
	return known{}, false
}

// Items makes the list of apps to remove from the packages that Windows
// has for its users and the ones it installs for new users. Each app is
// in it once, the known ones first.
func Items(installed []Package, provisioned []Provisioned) []Item {
	seen := map[string]bool{}
	var items []Item
	add := func(name string) {
		key := strings.ToLower(name)
		if seen[key] || !ValidName(name) || Kept(name) {
			return
		}
		seen[key] = true
		it := Item{Name: name, Title: name}
		if k, ok := knownFor(name); ok {
			it.Title = k.title
			it.Selected = true
			if k.replaced != "" {
				it.Note = "Replaced by " + k.replaced
			}
		} else {
			it.Note = "Not on the list of clean4win"
		}
		items = append(items, it)
	}
	// What the list of apps of Windows does not let go either, also when
	// it is among the packages for new users.
	blocked := map[string]bool{}
	for _, p := range installed {
		if p.IsFramework || p.IsResource || p.NonRemovable || strings.EqualFold(p.SignatureKind, "System") {
			blocked[strings.ToLower(p.Name)] = true
		}
	}
	for _, p := range installed {
		if !blocked[strings.ToLower(p.Name)] {
			add(p.Name)
		}
	}
	for _, p := range provisioned {
		if !blocked[strings.ToLower(p.Name)] {
			add(p.Name)
		}
	}
	Sort(items)
	return items
}

// Sort puts the selected apps first, then the others, each by title.
func Sort(items []Item) {
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Selected != items[j].Selected {
			return items[i].Selected
		}
		return strings.ToLower(items[i].Title) < strings.ToLower(items[j].Title)
	})
}
