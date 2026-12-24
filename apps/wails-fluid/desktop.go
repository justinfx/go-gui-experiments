package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"sync/atomic"

	"gguix/core"
	"gguix/core/host"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/fluidui"
	"github.com/wailsapp/wails/v3/pkg/fluidui/skins"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// desktop is the platform of the real application: Wails' application APIs.
type desktop struct {
	wails    *application.App
	window   application.Window
	app      *App
	notifier *notifier

	menuWant                           atomic.Pointer[menuState]
	menuMu                             sync.Mutex
	export, revealExport               *application.MenuItem
	viewTable, viewCards               *application.MenuItem
	themeSystem, themeLight, themeDark *application.MenuItem
}

func themes() (light, dark fluidui.Theme) {
	family, _ := skins.Lookup(skins.Borealis)
	return family.Light, family.Dark
}

func (d *desktop) SaveFile(name string) (string, error) {
	return d.wails.Dialog.SaveFile().SetFilename(name).AddFilter("CSV files", "*.csv").
		CanCreateDirectories(true).AttachToWindow(d.window).PromptForSingleSelection()
}

func (d *desktop) OpenTextFile() (string, error) {
	return d.wails.Dialog.OpenFile().SetTitle("Import Notes").AddFilter("Text files", "*.txt").
		AttachToWindow(d.window).PromptForSingleSelection()
}

func (d *desktop) Confirm(message, accept, cancel string, done func(bool)) {
	q := d.wails.Dialog.Question().SetTitle(message).SetMessage("The changes to this item have not been saved.").AttachToWindow(d.window)
	yes := q.AddButton(accept).OnClick(func() { done(true) })
	no := q.AddButton(cancel).OnClick(func() { done(false) })
	q.SetDefaultButton(yes).SetCancelButton(no)
	go q.Show()
}

func (d *desktop) ShowError(message string) {
	d.wails.Dialog.Error().SetTitle("Error").SetMessage(message).AttachToWindow(d.window).Show()
}

func (d *desktop) ShowInfo(title, message string) {
	d.wails.Dialog.Info().SetTitle(title).SetMessage(message).AttachToWindow(d.window).Show()
}

func (d *desktop) SetClipboard(text string) bool { return d.wails.Clipboard.SetText(text) }

func (d *desktop) Notify(title, body string) error { return d.notifier.send(title, body) }

// Reveal uses Wails' own file manager call, and the core helper if that fails.
func (d *desktop) Reveal(path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
	}
	if err := d.wails.Env.OpenFileManager(path, true); err != nil {
		return host.RevealInFileManager(path)
	}
	return nil
}

func (d *desktop) Quit() { go d.wails.Quit() }

// saveSize records the size a new window needs to look like this one. On macOS that is
// the size of the content. Elsewhere it includes the menu bar, so the window is asked,
// off the UI thread because the call waits for the main thread.
func (d *desktop) saveSize(contentW, contentH int) {
	if runtime.GOOS == "darwin" {
		d.app.windowResized(contentW, contentH)
		return
	}
	go func() {
		if d.window != nil {
			d.app.windowResized(d.window.Size())
		}
	}()
}

func (d *desktop) about() {
	version := "unknown"
	if info, ok := debug.ReadBuildInfo(); ok {
		for _, m := range info.Deps {
			if m.Path == "github.com/wailsapp/wails/v3" {
				version = m.Version
			}
		}
	}
	d.ShowInfo("About GGUIX", strings.Join([]string{appTitle, "Wails " + version, runtime.Version(), "BuildMarker " + BuildMarker}, "\n"))
}

// buildMenu makes the native menu. Items run on goroutines of their own, so each
// one posts to the UI thread.
func (d *desktop) buildMenu() {
	a := d.app
	on := func(f func()) func(*application.Context) { return func(*application.Context) { a.post(f) } }
	mac := runtime.GOOS == "darwin"
	menu := d.wails.Menu.New()
	if mac {
		app := menu.AddSubmenu("GGUIX")
		app.Add("About GGUIX").OnClick(func(*application.Context) { d.about() })
		app.AddSeparator()
		app.AddRole(application.Hide)
		app.AddRole(application.HideOthers)
		app.AddRole(application.UnHide)
		app.AddSeparator()
		app.Add("Quit GGUIX").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) { d.wails.Quit() })
	}

	file := menu.AddSubmenu("File")
	d.export = file.Add("Export CSV…").SetAccelerator("CmdOrCtrl+E").OnClick(on(a.exportCSV))
	file.Add("Import Notes…").SetAccelerator("CmdOrCtrl+O").OnClick(on(a.importNotes))
	d.revealExport = file.Add("Reveal Last Export").SetEnabled(false).OnClick(on(func() { a.reveal(a.lastExport) }))

	edit := menu.AddSubmenu("Edit")
	for _, role := range []application.Role{application.Undo, application.Redo, application.NoRole,
		application.Cut, application.Copy, application.Paste, application.SelectAll, application.NoRole} {
		if role == application.NoRole {
			edit.AddSeparator()
			continue
		}
		edit.AddRole(role)
	}
	edit.Add("Copy Row").SetAccelerator("CmdOrCtrl+Shift+C").OnClick(on(a.copyRow))

	view := menu.AddSubmenu("View")
	d.viewTable = view.AddRadio("Table", !a.cardsView).SetAccelerator("CmdOrCtrl+1").OnClick(on(func() { a.setView(false) }))
	d.viewCards = view.AddRadio("Cards", a.cardsView).SetAccelerator("CmdOrCtrl+2").OnClick(on(func() { a.setView(true) }))
	view.AddSeparator()
	theme := view.AddSubmenu("Theme")
	pick := func(t string) func(*application.Context) { return on(func() { a.setTheme(t) }) }
	d.themeSystem = theme.AddRadio("System", a.theme == core.ThemeSystem).OnClick(pick(core.ThemeSystem))
	d.themeLight = theme.AddRadio("Light", a.theme == core.ThemeLight).OnClick(pick(core.ThemeLight))
	d.themeDark = theme.AddRadio("Dark", a.theme == core.ThemeDark).OnClick(pick(core.ThemeDark))
	view.AddSeparator()
	view.Add("Reload").SetAccelerator("CmdOrCtrl+R").OnClick(on(a.reload))
	view.Add("Focus Search").SetAccelerator("CmdOrCtrl+F").OnClick(on(func() { _ = a.ui.Focus(searchID) }))

	help := menu.AddSubmenu("Help")
	help.Add("Host Info…").SetAccelerator("CmdOrCtrl+I").OnClick(on(a.showHost))
	if !mac {
		help.Add("About GGUIX").OnClick(func(*application.Context) { d.about() })
		file.AddSeparator()
		file.Add("Quit").SetAccelerator("CmdOrCtrl+Q").OnClick(func(*application.Context) { d.wails.Quit() })
	}
	d.wails.Menu.Set(menu)
}

// keyBindings covers Linux, where Wails 3.2.0 drops the accelerator of a radio item:
// menuRadioItemNewWithGroup never records the action name the accelerator is set on.
func (d *desktop) keyBindings() map[string]func(application.Window) {
	if runtime.GOOS != "linux" {
		return nil
	}
	view := func(cards bool) func(application.Window) {
		return func(application.Window) { d.app.post(func() { d.app.setView(cards) }) }
	}
	return map[string]func(application.Window){"CmdOrCtrl+1": view(false), "CmdOrCtrl+2": view(true)}
}

// SyncMenu is called on the UI thread, which on macOS is not the main thread. Changing
// a menu item waits for the main thread, so it is done elsewhere, one state at a time.
func (d *desktop) SyncMenu(s menuState) {
	d.menuWant.Store(&s)
	go func() {
		d.menuMu.Lock()
		defer d.menuMu.Unlock()
		if d.export == nil {
			return
		}
		s := *d.menuWant.Load() // the latest, whichever goroutine gets here last
		d.export.SetEnabled(!s.exporting)
		d.revealExport.SetEnabled(s.hasExport)
		d.viewTable.SetChecked(!s.cards)
		d.viewCards.SetChecked(s.cards)
		d.themeSystem.SetChecked(s.theme == core.ThemeSystem)
		d.themeLight.SetChecked(s.theme == core.ThemeLight)
		d.themeDark.SetChecked(s.theme == core.ThemeDark)
	}()
}

// notifier wraps Wails' notifications service. On macOS that service refuses to start
// outside a bundle and would stop the application, so it is only added inside one.
type notifier struct {
	service *notifications.NotificationService
}

func newNotifier() *notifier {
	if runtime.GOOS == "darwin" {
		exe, err := os.Executable()
		if err != nil || !strings.HasSuffix(filepath.Dir(exe), ".app/Contents/MacOS") {
			return &notifier{}
		}
	}
	return &notifier{service: notifications.New()}
}

func (n *notifier) services() []application.Service {
	if n.service == nil {
		return nil
	}
	return []application.Service{application.NewService(n.service)}
}

var errNoNotifications = errors.New("notifications need the packaged application")

func (n *notifier) send(title, body string) error {
	if n.service == nil {
		return errNoNotifications
	}
	ok, err := n.service.CheckNotificationAuthorization()
	if err == nil && !ok {
		ok, err = n.service.RequestNotificationAuthorization()
	}
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("notifications are not allowed")
	}
	return n.service.SendNotification(notifications.NotificationOptions{ID: "gguix-export", Title: title, Body: body})
}
