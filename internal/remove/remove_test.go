package remove

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestKept(t *testing.T) {
	for name, want := range map[string]bool{
		"Microsoft.WindowsStore":                 true,
		"microsoft.windowsstore":                 true,
		"Microsoft.HEIFImageExtension":           true,
		"Microsoft.HEVCVideoExtension":           true,
		"Microsoft.VP9VideoExtensions":           true,
		"Microsoft.LanguageExperiencePacknl-NL":  true,
		"Microsoft.Winget.Source":                true,
		"Microsoft.WindowsNotepad":               false,
		"Microsoft.BingNews":                     false,
		"Microsoft.WindowsStoreSomething":        false,
		"Microsoft.MicrosoftEdge.Stable":         true,
		"Microsoft.MicrosoftSolitaireCollection": false,
	} {
		if got := Kept(name); got != want {
			t.Errorf("Kept(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestValidName(t *testing.T) {
	for name, want := range map[string]bool{
		"Microsoft.BingNews":          true,
		"Disney.37853FC22B2CE":        true,
		"MSTeams":                     true,
		"":                            false,
		"a'b":                         false,
		"x; Remove-Item C:\\":         false,
		".hidden":                     false,
		strings.Repeat("a", 129):      false,
		"BytedancePte.Ltd.TikTok":     true,
		"7EE7776C.LinkedInforWindows": true,
	} {
		if got := ValidName(name); got != want {
			t.Errorf("ValidName(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestItems(t *testing.T) {
	installed := []Package{
		{Name: "Microsoft.WindowsNotepad", SignatureKind: "Store"},
		{Name: "Microsoft.WindowsNotepad", SignatureKind: "Store"}, // a second user
		{Name: "Microsoft.VCLibs.140.00", IsFramework: true, SignatureKind: "Store"},
		{Name: "Microsoft.Windows.ShellExperienceHost", SignatureKind: "System"},
		{Name: "Microsoft.Windows.ParentalControls", NonRemovable: true, SignatureKind: "Store"},
		{Name: "Microsoft.WindowsStore", SignatureKind: "Store"},
		{Name: "Microsoft.BingNews.resources", IsResource: true, SignatureKind: "Store"},
		{Name: "RealtekSemiconductorCorp.RealtekAudioControl", SignatureKind: "Store"},
		{Name: "Microsoft.BingWeather", SignatureKind: "Store"},
	}
	provisioned := []Provisioned{
		{Name: "Clipchamp.Clipchamp"},
		{Name: "microsoft.windowsnotepad"},           // the same app, other capitals
		{Name: "Microsoft.Windows.ParentalControls"}, // not removable, see above
	}
	items := Items(installed, provisioned)
	var got []string
	for _, it := range items {
		got = append(got, it.Title)
	}
	want := []string{"Microsoft Clipchamp", "Notepad", "Weather", "RealtekSemiconductorCorp.RealtekAudioControl"}
	if strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("items = %q, want %q", got, want)
	}
	if !items[1].Selected || items[1].Note != "Replaced by note4win" {
		t.Errorf("notepad = %+v", items[1])
	}
	if items[3].Selected {
		t.Errorf("an unknown app is selected: %+v", items[3])
	}
}

func TestParseList(t *testing.T) {
	out := "\uFEFF" + `{"Installed":[{"Name":"Microsoft.BingNews","FullName":"Microsoft.BingNews_1.0_x64__8wekyb3d8bbwe","NonRemovable":false,"IsFramework":false,"IsResource":false,"SignatureKind":"Store"}],"Provisioned":[{"Name":"Microsoft.BingNews","PackageName":"Microsoft.BingNews_1.0_neutral_~_8wekyb3d8bbwe"}]}` + "\r\n"
	inst, prov, err := ParseList([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if len(inst) != 1 || inst[0].SignatureKind != "Store" || len(prov) != 1 || prov[0].Name != "Microsoft.BingNews" {
		t.Errorf("got %+v %+v", inst, prov)
	}
	if _, _, err := ParseList([]byte("Get-AppxPackage : Access is denied")); err == nil {
		t.Error("no error for output that is no JSON")
	}
}

func TestRemoveScript(t *testing.T) {
	s, err := RemoveScript("Microsoft.BingNews")
	if err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{"$name = 'Microsoft.BingNews'", "Remove-AppxPackage", "Remove-AppxProvisionedPackage", "-join \"`n\""} {
		if !strings.Contains(s, part) {
			t.Errorf("script lacks %q:\n%s", part, s)
		}
	}
	for _, bad := range []string{"Microsoft.WindowsStore", "x'; Remove-Item C:\\ -Recurse; '"} {
		if _, err := RemoveScript(bad); err == nil {
			t.Errorf("RemoveScript(%q) gave no error", bad)
		}
	}
}

func TestEncode(t *testing.T) {
	b, err := base64.StdEncoding.DecodeString(Encode("Aé"))
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "A\x00\xe9\x00" {
		t.Errorf("got % x", b)
	}
}
