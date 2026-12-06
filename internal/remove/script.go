package remove

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf16"
)

// The app packages are listed and removed by the PowerShell of Windows
// (5.1), whose Appx module is what the list of apps in Settings uses as
// well. The scripts are passed with -EncodedCommand, so that nothing in
// them needs quotes for the command line.

// listScript lists the packages of all users and the packages for new
// users, as one JSON object.
const listScript = `$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$installed = @(Get-AppxPackage -AllUsers | ForEach-Object {
  [pscustomobject]@{
    Name = [string]$_.Name
    FullName = [string]$_.PackageFullName
    NonRemovable = [bool]$_.NonRemovable
    IsFramework = [bool]$_.IsFramework
    IsResource = [bool]$_.IsResourcePackage
    SignatureKind = [string]$_.SignatureKind
  }
})
$provisioned = @(Get-AppxProvisionedPackage -Online | ForEach-Object {
  [pscustomobject]@{ Name = [string]$_.DisplayName; PackageName = [string]$_.PackageName }
})
[pscustomobject]@{ Installed = $installed; Provisioned = $provisioned } | ConvertTo-Json -Depth 3 -Compress
`

// listResult is what listScript writes.
type listResult struct {
	Installed   []Package     `json:"Installed"`
	Provisioned []Provisioned `json:"Provisioned"`
}

// ParseList reads what listScript wrote.
func ParseList(out []byte) ([]Package, []Provisioned, error) {
	s := strings.TrimSpace(strings.TrimPrefix(string(out), "\uFEFF"))
	var r listResult
	if err := json.Unmarshal([]byte(s), &r); err != nil {
		return nil, nil, fmt.Errorf("cannot read the list of apps: %w", err)
	}
	return r.Installed, r.Provisioned, nil
}

// RemoveScript removes the packages with a name for all users, and from
// the packages that new users get. A bundle goes first: removing the main
// package of a bundle on its own fails. An error does not stop the rest;
// the errors are written at the end and make the script fail.
func RemoveScript(name string) (string, error) {
	if !ValidName(name) || Kept(name) {
		return "", fmt.Errorf("%q cannot be removed", name)
	}
	return fmt.Sprintf(`$ProgressPreference = 'SilentlyContinue'
[Console]::OutputEncoding = [Text.Encoding]::UTF8
$name = '%s'
$failed = @()
foreach ($type in 'Bundle', 'Main') {
  foreach ($p in @(Get-AppxPackage -AllUsers -Name $name -PackageTypeFilter $type)) {
    try { Remove-AppxPackage -Package $p.PackageFullName -AllUsers -ErrorAction Stop }
    catch { if (Get-AppxPackage -AllUsers -Name $name) { $failed += $_.Exception.Message } }
  }
}
foreach ($p in @(Get-AppxProvisionedPackage -Online | Where-Object { $_.DisplayName -eq $name })) {
  try { Remove-AppxProvisionedPackage -Online -AllUsers -PackageName $p.PackageName -ErrorAction Stop | Out-Null }
  catch { $failed += $_.Exception.Message }
}
if ($failed.Count -gt 0) { [Console]::Error.WriteLine(($failed | Select-Object -Unique) -join "`+"`n"+`"); exit 1 }
`, name), nil
}

// Encode makes the argument of -EncodedCommand: the script in UTF-16LE,
// in base64.
func Encode(script string) string {
	u := utf16.Encode([]rune(script))
	b := make([]byte, 2*len(u))
	for i, c := range u {
		b[2*i] = byte(c)
		b[2*i+1] = byte(c >> 8)
	}
	return base64.StdEncoding.EncodeToString(b)
}
