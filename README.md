# clean4win

**Alpha.** clean4win has not been run on many computers yet. Check the list
before you start.

Cleans a new Windows 11: it removes the apps that came with Windows and that
you could uninstall yourself, one by one: Clipchamp, News, Xbox, Solitaire,
Copilot, OneDrive and the like. You see the list first, and choose. Written
in Go with [Windigo](https://github.com/rodrigocfd/windigo).

Run it right after the first start of Windows, before you install anything
else. Afterwards,
[install4win](https://github.com/maussoft/install4win) installs the apps of
the 4win series that take the place of Notepad, Paint, Photos, the Snipping
Tool and more.

## Using it

Download `clean4win-<version>-amd64.exe` from the
[releases](https://github.com/maussoft/clean4win/releases) and run it. It
needs the rights of an administrator, so Windows asks for them. It is not
installed itself: delete it when you are done.

The window is a wizard of three pages:

1. What is going to happen.
2. The apps to remove. The apps that a new Windows brings along are
   selected. An app that clean4win does not know, such as one of the maker
   of the computer, is in the list too, at the bottom and not selected.
3. The work, with what was removed and what went wrong. Running clean4win
   again tries again what went wrong.

The selected apps are removed for every user of the computer, and users
that are added later do not get them.

## What it removes, and what not

The list of apps comes from Windows itself (`Get-AppxPackage -AllUsers` and
`Get-AppxProvisionedPackage -Online`). clean4win only offers an app that
Windows lets go: not a framework, not a part of Windows itself and not
marked as one that cannot be removed. Of those, the ones it knows are in
`internal/remove/catalog.go`, in `Known`.

These are never offered, because something else needs them: the Store and
winget, Windows Security, the Terminal, the codecs (HEIF, WebP, HEVC, VP9,
AV1), the language packs, the runtimes that apps are built on, and Edge,
which Windows does not let go. The list is `keep` in the same file.

OneDrive is no app but a program, and is handled on its own: its
uninstaller runs for the current user and for the computer, and the entry
that installs it for every new user is taken out of the default profile.

An app that was removed can be installed again from the Store.

Not done yet:

- The optional features of Windows (WordPad, Steps Recorder, Windows Media
  Player Legacy, Math Recognizer) are left alone.
- The suggestions and pinned apps in the Start menu stay.
- OneDrive is only removed for the user that runs clean4win and for new
  users, not for other users that exist already.

## Security

- The apps are removed by the PowerShell of Windows. Only package names
  that look like package names are passed to it, and never one of the
  packages that are kept.
- clean4win uses no network.

## Install

Download `clean4win-<version>-amd64.exe` from the
[releases](https://github.com/maussoft/clean4win/releases), or
`clean4win-<version>-arm64.exe` for Windows on ARM.

Each release has a `SHA256SUMS` file. To check a download, compare its hash
with the one listed there, for example in PowerShell:

    Get-FileHash clean4win-<version>-amd64.exe

The exes are signed with a Certum code signing certificate issued to
Maussoft B.V. To check, right-click the file in Explorer, choose Properties
and open the "Digital Signatures" tab. SmartScreen may warn about a new
release until enough people have downloaded it ("More info", "Run anyway").

## Data

clean4win keeps no log. When you record a problem in bugs4win, clean4win sends to
it what you do and what it does, with pictures of its windows, until you stop the
recording. What you type in password boxes is left out.

## Build (on Linux)

Install the tools once:

    sudo apt install jq wine
    go install github.com/tc-hib/go-winres@latest

    go test ./...
    ./run.sh --demo

`run.sh` builds `clean4win.exe` and runs it with Wine. Wine has no app
packages of Windows, so `--demo` shows a list of the apps of a new Windows
and pretends to remove them: nothing is changed.
`CLEAN4WIN_THEME=dark ./run.sh --demo` shows the dark colours.

`go test ./...` tests the list of apps and the PowerShell scripts.

The icon is `winres/icon.svg`. After changing it, run `go run ./tools/genicon`
(needs Inkscape) to render the PNG files next to it.

## Release

    ./release.sh          # 0.1.0 -> 0.1.1 (build, the default)
    ./release.sh minor    # 0.1.1 -> 0.2.0
    ./release.sh major    # 0.2.0 -> 1.0.0
    ./release.sh exe      # only build the exes of the current version

`release.sh` needs a clean working tree. It raises the version in
`winres/winres.json`, runs the tests, builds and signs the portable exes for
amd64 and arm64 and `dist/SHA256SUMS`, commits and pushes the version bump
and creates the GitHub release with those three files. It needs `gh` and
[ssctl](https://github.com/mevdschee/simplysign-go), see the top of the
script.

## Layout

- `internal/remove`: the apps of Windows. `catalog.go` is which apps
  clean4win knows and which it never touches, `script.go` the PowerShell
  scripts that list and remove them, `remove_windows.go` runs them and
  `onedrive_windows.go` removes OneDrive.
- `internal/ui`: the window. `app.go` is the wizard, `backend.go` what it
  does to Windows (and the demo that only pretends), `theme.go` light and
  dark.
- `cmd/clean4win`: the program.
- `tools/genicon`: renders the icon.
