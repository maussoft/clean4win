//go:build windows

// Package ui is the window of clean4win: a wizard of three pages. The first
// says what is going to happen, the second lists the apps to remove and the
// third shows the work being done.
package ui

import (
	"context"
	"fmt"
	"log/slog"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/maussoft/clean4win/internal/remove"
	"github.com/rodrigocfd/windigo/co"
	"github.com/rodrigocfd/windigo/ui"
	"github.com/rodrigocfd/windigo/win"
	"golang.org/x/sys/windows"
)

const appName = "clean4win"

// repoURL is the page of clean4win on GitHub.
const repoURL = "https://github.com/maussoft/clean4win"

// The pages of the wizard.
const (
	pageWelcome = iota
	pageRemove
	pageWork
)

// App is the window and what it knows.
type App struct {
	version string
	demo    bool
	be      backend

	wnd       *ui.Main
	title     *ui.Static
	subtitle  *ui.Static
	welcome   *ui.Static
	link      *ui.Static
	removes   *ui.ListView
	all, none *ui.Button
	count     *ui.Static
	progress  *ui.ProgressBar
	log       *ui.Edit
	alpha     *ui.Static
	back      *ui.Button
	next      *ui.Button

	titleFont uintptr

	page    int
	listing bool // the apps are being looked for
	listed  bool
	items   []remove.Item // the rows of removes

	working   bool
	done      bool
	cancel    context.CancelFunc
	closeDone bool // close the window when the work stops
}

// Run shows the window until it is closed.
func Run(version string, demoMode bool) int {
	initTheme()
	a := &App{version: version, demo: demoMode}
	if demoMode {
		a.be = demo{}
	} else {
		a.be = real{}
	}
	title := appName + " " + version + " (alpha)"
	if demoMode {
		title += " - demo, nothing is changed"
	}
	o := ui.OptsMain().
		Title(title).
		ClassName(appName).
		Size(ui.Dpi(760, 560)).
		Style(co.WS_CAPTION | co.WS_SYSMENU | co.WS_CLIPCHILDREN | co.WS_BORDER |
			co.WS_MINIMIZEBOX | co.WS_MAXIMIZEBOX | co.WS_SIZEBOX).
		ClassBrush(win.HBRUSH(solidBrush(colors.dialog)))
	if hasIcon() {
		o.ClassIconId(1)
	}
	a.wnd = ui.NewMain(o)
	a.build()
	a.events()
	return a.wnd.RunAsMain()
}

// build makes the controls. They are all there from the start; a page
// shows some of them.
func (a *App) build() {
	w := a.wnd
	static := func(x, y, cx, cy int, lay ui.LAY, style co.SS) *ui.Static {
		return ui.NewStatic(w, ui.OptsStatic().Position(ui.Dpi(x, y)).Size(ui.Dpi(cx, cy)).
			Layout(lay).CtrlStyle(co.SS_LEFT|co.SS_NOPREFIX|style))
	}
	a.title = static(24, 16, 712, 36, ui.LAY_RESIZE_HOLD, 0)
	a.subtitle = static(24, 56, 712, 40, ui.LAY_RESIZE_HOLD, 0)

	a.welcome = static(24, 104, 712, 210, ui.LAY_RESIZE_HOLD, 0)
	a.link = ui.NewStatic(w, ui.OptsStatic().Text(strings.TrimPrefix(repoURL, "https://")).
		Position(ui.Dpi(24, 320)).Size(ui.Dpi(240, 20)).
		CtrlStyle(co.SS_LEFT|co.SS_NOPREFIX|co.SS_NOTIFY))

	a.removes = ui.NewListView(w, ui.OptsListView().Position(ui.Dpi(24, 104)).Size(ui.Dpi(712, 330)).
		Layout(ui.LAY_RESIZE_RESIZE).
		CtrlStyle(co.LVS_REPORT|co.LVS_NOSORTHEADER|co.LVS_SHOWSELALWAYS|co.LVS_SINGLESEL).
		CtrlExStyle(co.LVS_EX_CHECKBOXES|co.LVS_EX_FULLROWSELECT|co.LVS_EX_DOUBLEBUFFER|co.LVS_EX_LABELTIP).
		Column("App", ui.DpiX(220)).Column("Package", ui.DpiX(270)).Column("Note", ui.DpiX(200)))
	a.all = ui.NewButton(w, ui.OptsButton().Text("Select &all").Position(ui.Dpi(24, 442)).
		Width(ui.DpiX(100)).Layout(ui.LAY_HOLD_MOVE))
	a.none = ui.NewButton(w, ui.OptsButton().Text("Select &none").Position(ui.Dpi(132, 442)).
		Width(ui.DpiX(100)).Layout(ui.LAY_HOLD_MOVE))
	a.count = static(244, 447, 492, 20, ui.LAY_RESIZE_MOVE, 0)

	a.progress = ui.NewProgressBar(w, ui.OptsProgressBar().Position(ui.Dpi(24, 104)).Size(ui.Dpi(712, 20)).
		Layout(ui.LAY_RESIZE_HOLD))
	a.log = ui.NewEdit(w, ui.OptsEdit().Position(ui.Dpi(24, 136)).Width(ui.DpiX(712)).Height(ui.DpiY(360)).
		Layout(ui.LAY_RESIZE_RESIZE).
		CtrlStyle(co.ES_MULTILINE|co.ES_READONLY|co.ES_AUTOVSCROLL|co.ES_NOHIDESEL).
		WndStyle(co.WS_CHILD|co.WS_VISIBLE|co.WS_TABSTOP|co.WS_VSCROLL))

	a.alpha = static(24, 510, 480, 30, ui.LAY_RESIZE_MOVE, co.SS_CENTERIMAGE)
	a.back = ui.NewButton(w, ui.OptsButton().Text("< &Back").Position(ui.Dpi(528, 512)).
		Width(ui.DpiX(100)).Layout(ui.LAY_MOVE_MOVE))
	a.next = ui.NewButton(w, ui.OptsButton().Text("&Next >").Position(ui.Dpi(636, 512)).
		Width(ui.DpiX(100)).Layout(ui.LAY_MOVE_MOVE).CtrlStyle(co.BS_DEFPUSHBUTTON))
}

func (a *App) events() {
	on := a.wnd.On()
	on.WmCreate(func(_ ui.WmCreate) int {
		lf := messageFont()
		lf.Height = lf.Height * 7 / 4
		lf.Weight = 600
		a.titleFont = createFont(&lf)
		a.title.Hwnd().SendMessage(co.WM_SETFONT, win.WPARAM(a.titleFont), 1)
		a.alpha.Hwnd().SetWindowText("   Alpha: clean4win is new. Check the list before you start.")
		a.welcome.Hwnd().SetWindowText(welcomeText)
		themeWindow(a.wnd.Hwnd())
		a.show(pageWelcome)
		return 0
	})
	on.WmDestroy(func() { deleteObject(a.titleFont) })
	on.WmCtlColorStatic(func(p ui.WmCtlColor) win.HBRUSH {
		back, text := colors.dialog, colors.text
		switch p.HwndControl() {
		case a.alpha.Hwnd():
			back, text = colors.warnBack, colors.warnText
		case a.log.Hwnd():
			back = colors.field
		case a.subtitle.Hwnd(), a.count.Hwnd():
			text = colors.dim
		case a.link.Hwnd():
			text = colors.accent
		}
		procSetTextColor.Call(uintptr(p.Hdc()), uintptr(text))
		procSetBkColor.Call(uintptr(p.Hdc()), uintptr(back))
		return win.HBRUSH(solidBrush(back))
	})
	on.Wm(co.WM(wmSettingChange), func(p ui.Wm) uintptr {
		if p.LParam != 0 && windows.UTF16PtrToString(*(**uint16)(unsafe.Pointer(&p.LParam))) == "ImmersiveColorSet" && loadTheme() {
			procSetClassLongPtrW.Call(uintptr(a.wnd.Hwnd()), ^uintptr(9), solidBrush(colors.dialog)) // GCLP_HBRBACKGROUND (-10)
			themeWindow(a.wnd.Hwnd())
		}
		return 0
	})
	on.WmClose(func() {
		if a.working {
			if !ui.MsgOkCancel(a.wnd, appName, "Stop?",
				"clean4win stops after the app it is removing now. What is removed stays removed.", "Stop") {
				return
			}
			a.closeDone = true
			a.cancel()
			a.next.Hwnd().EnableWindow(false)
			a.logLine("Stopping after this app...")
			return
		}
		a.wnd.Hwnd().DestroyWindow()
	})
	a.link.On().StnClicked(func() { openURL(a.wnd.Hwnd(), repoURL) })
	on.WmSetCursor(func(p ui.WmSetCursor) bool {
		if p.Hwnd() == a.link.Hwnd() {
			procSetCursor.Call(loadCursor(idcHand))
			return true
		}
		return a.wnd.Hwnd().DefWindowProc(co.WM_SETCURSOR, p.Raw.WParam, p.Raw.LParam) != 0
	})
	a.back.On().BnClicked(func() {
		if a.page == pageRemove {
			a.show(pageWelcome)
		}
	})
	a.next.On().BnClicked(a.onNext)
	a.all.On().BnClicked(func() { a.checkAll(true) })
	a.none.On().BnClicked(func() { a.checkAll(false) })
	a.removes.On().LvnItemChanged(func(_ *win.NMLISTVIEW) { a.updateCount() })
}

const welcomeText = `clean4win removes the apps that came with Windows and that you could uninstall yourself, one by one: Clipchamp, News, Xbox, Solitaire, Copilot, OneDrive and the like.

You see the list first, and choose. The apps are removed for every user of this computer, and users that are added later do not get them.

The Store, winget, Windows Security, Edge, the Terminal, the codecs and the language packs are never removed. An app that was removed can be installed again from the Store.

Run it right after the first start of Windows. Afterwards, install4win installs the apps of the 4win series that take the place of Notepad, Paint, Photos, the Snipping Tool and more.`

// show goes to a page.
func (a *App) show(page int) {
	a.page = page
	vis := func(on bool, ctrls ...interface{ Hwnd() win.HWND }) {
		for _, c := range ctrls {
			if on {
				c.Hwnd().ShowWindow(co.SW_SHOW)
			} else {
				c.Hwnd().ShowWindow(co.SW_HIDE)
			}
		}
	}
	vis(page == pageWelcome, a.welcome, a.link)
	vis(page == pageRemove, a.removes, a.all, a.none, a.count)
	vis(page == pageWork, a.progress, a.log)
	a.back.Hwnd().EnableWindow(page == pageRemove)
	a.next.Hwnd().EnableWindow(true)
	a.next.SetText("&Next >")

	switch page {
	case pageWelcome:
		a.setTitle("Clean a new Windows", "Remove the apps that came with Windows and that you do not need.")
	case pageRemove:
		a.setTitle("Remove apps", "The selected apps are removed for every user of this computer, and new users will not get them. The ones that are not selected stay.")
		a.next.SetText("&Start")
		if !a.listed {
			a.listApps()
		} else if len(a.items) == 0 {
			a.next.Hwnd().EnableWindow(false)
		}
	case pageWork:
		a.setTitle("Removing", "This takes a few minutes. Windows may be slow in the meantime.")
		a.back.Hwnd().EnableWindow(false)
		a.next.Hwnd().EnableWindow(false)
	}
	a.updateCount()
}

func (a *App) setTitle(title, sub string) {
	a.title.Hwnd().SetWindowText(title)
	a.subtitle.Hwnd().SetWindowText(sub)
}

func (a *App) onNext() {
	switch a.page {
	case pageWelcome:
		a.show(pageRemove)
	case pageRemove:
		a.start()
	case pageWork:
		if a.done {
			a.wnd.Hwnd().DestroyWindow()
		}
	}
}

// listApps looks for the apps to remove, which takes a few seconds.
func (a *App) listApps() {
	if a.listing {
		return
	}
	a.listing = true
	a.next.Hwnd().EnableWindow(false)
	a.count.Hwnd().SetWindowText("Looking for the apps that came with Windows...")
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		defer cancel()
		items, err := a.be.List(ctx)
		a.wnd.UiThread(func() {
			a.listing = false
			if err != nil {
				a.count.Hwnd().SetWindowText("")
				slog.Error("Cannot list the apps of Windows", "text", err.Error())
				ui.MsgError(a.wnd, appName, "Cannot list the apps of Windows", err.Error())
			} else {
				a.listed = true
				a.fillRemoves(items)
			}
			if a.page == pageRemove {
				a.next.Hwnd().EnableWindow(len(a.items) > 0)
			}
			a.updateCount()
		})
	}()
}

func (a *App) fillRemoves(items []remove.Item) {
	a.items = items
	a.removes.SetRedraw(false)
	a.removes.DeleteAllItems()
	for i, it := range items {
		pkg := it.Name
		if it.Win32 {
			pkg = "(a program, not an app package)"
		}
		a.removes.AddItem(it.Title, pkg, it.Note)
		setChecked(a.removes, i, it.Selected)
	}
	a.removes.SetRedraw(true)
}

func (a *App) checkAll(on bool) {
	for i := range a.removes.ItemCount() {
		setChecked(a.removes, i, on)
	}
}

func (a *App) updateCount() {
	if a.page != pageRemove || a.listing {
		return
	}
	l := a.removes
	text := fmt.Sprintf("%d of %d selected", len(checkedRows(l)), l.ItemCount())
	if a.listed && l.ItemCount() == 0 {
		text = "Nothing to remove: the apps that came with Windows are gone already."
	}
	a.count.Hwnd().SetWindowText(text)
}

// checked reports whether the box of a row is checked.
func checked(l *ui.ListView, i int) bool {
	r, _ := l.Hwnd().SendMessage(co.LVM_GETITEMSTATE, win.WPARAM(i), win.LPARAM(co.LVIS_STATEIMAGEMASK))
	return (r>>12)&0xf == 2
}

// setChecked checks or unchecks the box of a row.
func setChecked(l *ui.ListView, i int, on bool) {
	state := co.LVIS(1 << 12)
	if on {
		state = co.LVIS(2 << 12)
	}
	lvi := win.LVITEM{State: state, StateMask: co.LVIS_STATEIMAGEMASK}
	l.Hwnd().SendMessage(co.LVM_SETITEMSTATE, win.WPARAM(i), win.LPARAM(unsafe.Pointer(&lvi)))
}

func checkedRows(l *ui.ListView) []int {
	var rows []int
	for i := range l.ItemCount() {
		if checked(l, i) {
			rows = append(rows, i)
		}
	}
	return rows
}

// start asks once more, and does the work.
func (a *App) start() {
	var rm []remove.Item
	for _, i := range checkedRows(a.removes) {
		if i < len(a.items) {
			rm = append(rm, a.items[i])
		}
	}
	if len(rm) == 0 {
		ui.MsgOk(a.wnd, appName, "Nothing selected", "Select an app to remove, or close clean4win.")
		return
	}
	body := fmt.Sprintf("%s removed for all users.\n\nA removed app can be installed again from the Store, but clean4win cannot undo this.",
		plural(len(rm), "app is", "apps are"))
	if !ui.MsgOkCancel(a.wnd, appName, "Remove?", body, "Remove") {
		return
	}
	a.show(pageWork)
	ctx, cancel := context.WithCancel(context.Background())
	a.cancel = cancel
	a.working = true
	a.progress.SetRange(0, len(rm))
	a.progress.SetPos(0)
	go a.work(ctx, rm)
}

func plural(n int, one, more string) string {
	if n == 1 {
		return "1 " + one
	}
	return fmt.Sprintf("%d %s", n, more)
}

// work removes the apps, on its own goroutine. It reaches the window
// through ui.
func (a *App) work(ctx context.Context, rm []remove.Item) {
	ui := func(fn func()) { a.wnd.UiThread(fn) }
	log := func(s string) { ui(func() { a.logLine(s) }) }

	failed, removed := 0, 0
	log(fmt.Sprintf("Removing %s:", plural(len(rm), "app", "apps")))
	for i, it := range rm {
		if ctx.Err() != nil {
			break
		}
		// Not stopped halfway: an app that Windows is removing gets
		// removed.
		if err := a.be.Remove(context.Background(), it); err != nil {
			failed++
			log(fmt.Sprintf("  %s: not removed. %v", it.Title, err))
		} else {
			removed++
			log(fmt.Sprintf("  %s: removed", it.Title))
		}
		ui(func() { a.progress.SetPos(i + 1) })
	}

	ui(func() {
		a.working, a.done = false, true
		if a.closeDone {
			a.wnd.Hwnd().DestroyWindow()
			return
		}
		a.logLine("")
		summary := fmt.Sprintf("Removed %d of %d.", removed, len(rm))
		if ctx.Err() != nil {
			summary = "Stopped. " + summary
		}
		a.logLine(summary)
		if failed > 0 {
			a.setTitle("Done, with problems", summary+" See the list for what went wrong; running clean4win again tries those once more.")
			a.progress.SetState(co.PBST_ERROR)
		} else {
			a.setTitle("Done", summary+" Next, install4win installs the 4win apps that take their place.")
		}
		a.next.SetText("&Close")
		a.next.Hwnd().EnableWindow(true)
	})
}

// logLine adds a line at the end of the log.
func (a *App) logLine(s string) {
	h := a.log.Hwnd()
	n, _ := h.SendMessage(co.WM_GETTEXTLENGTH, 0, 0)
	h.SendMessage(co.EM_SETSEL, win.WPARAM(n), win.LPARAM(n))
	if n > 0 {
		s = "\r\n" + s
	}
	u, _ := syscall.UTF16FromString(s)
	h.SendMessage(co.EM_REPLACESEL, 0, win.LPARAM(unsafe.Pointer(&u[0])))
}

// openURL opens a web page in the browser of the user. clean4win runs as
// administrator and the browser should not: Explorer, which does not,
// opens it.
func openURL(owner win.HWND, url string) {
	if !onWine {
		if root, err := windows.GetSystemWindowsDirectory(); err == nil {
			if exec.Command(filepath.Join(root, "explorer.exe"), url).Start() == nil {
				return
			}
		}
	}
	shellOpen(owner, url)
}
