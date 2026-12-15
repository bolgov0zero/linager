package main

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"

	"github.com/bolgov0zero/linager/app/internal/local"
	"github.com/bolgov0zero/linager/app/internal/tray"
)

//go:embed build/tray/tray-template.png
var trayTemplate []byte

//go:embed build/tray/tray-white.png
var trayWhite []byte

//go:embed build/tray/tray-black.png
var trayBlack []byte

//go:embed build/tray/item-terminal.png
var itemTerminal []byte

//go:embed build/tray/item16-terminal.png
var item16Terminal []byte

//go:embed build/tray/item16-rdp.png
var item16RDP []byte

//go:embed build/tray/item16-asst.png
var item16Asst []byte

//go:embed build/tray/item-rdp.png
var itemRDP []byte

//go:embed build/tray/item-asst.png
var itemAsst []byte

//go:embed build/tray/item-dot-warn.png
var itemDotWarn []byte

//go:embed build/tray/item16-dot-warn.png
var item16DotWarn []byte

//go:embed build/tray/item-dot-off.png
var itemDotOff []byte

//go:embed build/tray/item16-dot-off.png
var item16DotOff []byte

//go:embed build/tray/item-dot-new.png
var itemDotNew []byte

//go:embed build/tray/item16-dot-new.png
var item16DotNew []byte

// trayPoll is how often the state of the servers in the menu is read.
const trayPoll = 30 * time.Second

// trayCtl is the icon in the tray and its menu: "Open", the state of the servers, the connections chosen in the
// settings of the servers, "Quit". Closing the window of the application hides it here; only "Quit" (or Cmd+Q) ends the
// program.
type trayCtl struct {
	app   *application.App
	wins  *windows
	srv   *local.Server
	store *tray.Store
	lang  func() string // "ru" or "en"
	main  *application.WebviewWindow
	icon  *application.SystemTray

	quitting atomic.Bool
	kick     chan struct{}

	mu   sync.Mutex
	last string // the key of the menu now shown: it is rebuilt only when it changes
}

func newTrayCtl(store *tray.Store, lang func() string) *trayCtl {
	return &trayCtl{store: store, lang: lang, kick: make(chan struct{}, 1)}
}

// refresh asks for the menu to be read again soon (a connection, a server or the chosen entries changed).
func (c *trayCtl) refresh() {
	select {
	case c.kick <- struct{}{}:
	default:
	}
}

// quit ends the program (the window close hook lets the windows go from now on).
func (c *trayCtl) quit() {
	c.quitting.Store(true)
	c.app.Quit()
}

// showMain brings the main window back from the tray.
func (c *trayCtl) showMain() {
	if c.main == nil {
		return
	}
	c.main.Show()
	if c.main.IsMinimised() {
		c.main.UnMinimise()
	}
	c.main.Focus()
}

// hideOnClose makes the close button of the window hide it.
func (c *trayCtl) hideOnClose(win *application.WebviewWindow) {
	c.main = win
	// macOS: the window has left the full screen when the system says so (the style flag changes before the animation is over)
	exited := make(chan struct{}, 1)
	if runtime.GOOS == "darwin" {
		win.OnWindowEvent(events.Mac.WindowDidExitFullScreen, func(*application.WindowEvent) {
			select {
			case exited <- struct{}{}:
			default:
			}
		})
	}
	ops := windowOps{
		isFullscreen: win.IsFullscreen,
		leave:        func() { win.UnFullscreen() },
		hide:         func() { win.Hide() },
		show:         func() { win.Show() },
		visible:      win.IsVisible,
	}
	if runtime.GOOS == "darwin" {
		ops.exited = exited
	}
	win.RegisterHook(events.Common.WindowClosing, func(e *application.WindowEvent) {
		if c.quitting.Load() {
			return
		}
		e.Cancel()
		hideWindowed(ops, fullscreenPoll, fullscreenLimit, hideSettle)
	})
}

// How long the window is given to leave the full screen (the animation of macOS) before it is hidden, how often that is looked at
// where there is no event for it, and how long to wait before looking whether the window has really gone.
const (
	fullscreenPoll  = 50 * time.Millisecond
	fullscreenLimit = 3 * time.Second
	hideSettle      = 300 * time.Millisecond
)

// windowOps is what hiding a window needs of it. exited, when set, says that the window left the full screen (macOS); without it
// the state of the window is looked at every so often.
type windowOps struct {
	isFullscreen func() bool
	leave        func()
	hide         func()
	show         func()
	visible      func() bool
	exited       <-chan struct{}
}

// hideWindowed hides a window, after it has left the full screen. On macOS a window that is hidden while it is on the full screen (or
// while it is still on its way out) leaves its Space empty and dark, or stays on the screen: the window is then marked as hidden, and
// its close button is ignored, so that nothing answers any more. So it comes back to a window first and is hidden once that is done
// (or when the time is up). Without the full screen it is hidden at once.
func hideWindowed(w windowOps, poll, limit, settle time.Duration) {
	if !w.isFullscreen() {
		w.hide()
		return
	}
	if w.exited != nil {
		select { // an old note of an exit is not the one that is awaited
		case <-w.exited:
		default:
		}
	}
	w.leave()
	go func() {
		if w.exited != nil {
			select {
			case <-w.exited:
				time.Sleep(settle) // the system finishes its animation
			case <-time.After(limit):
			}
		} else {
			for waited := time.Duration(0); w.isFullscreen() && waited < limit; waited += poll {
				time.Sleep(poll)
			}
		}
		w.hide()
		// A window that is still on the screen after that was marked as hidden without being so: the mark makes the close button
		// dead. It is shown again, so that it answers; the next click on the button hides it (it is not on the full screen now).
		time.Sleep(settle)
		if w.visible != nil && w.visible() {
			w.show()
		}
	}()
}

// start puts the icon in the tray and starts reading the state.
func (c *trayCtl) start() {
	c.icon = c.app.SystemTray.New()
	if runtime.GOOS == "darwin" {
		c.icon.SetTemplateIcon(trayTemplate)
	} else {
		c.icon.SetIcon(trayBlack)
		c.icon.SetDarkModeIcon(trayWhite)
	}
	c.icon.SetTooltip("Linager")
	// a click of either button opens the menu ("Open" in it brings the window back)
	c.icon.OnClick(c.icon.OpenMenu)
	c.icon.OnRightClick(c.icon.OpenMenu)
	c.render(nil, nil, nil)
	go c.loop()
}

func (c *trayCtl) loop() {
	tk := time.NewTicker(trayPoll)
	defer tk.Stop()
	c.update()
	for {
		select {
		case <-tk.C:
		case <-c.kick:
			time.Sleep(300 * time.Millisecond) // a burst of changes is one read
		}
		if c.quitting.Load() {
			return
		}
		c.update()
	}
}

type dashItem struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// read asks one Linager server (a profile) for what the menu shows of it: the state of its servers, what is chosen in the tray for it and
// the folders. ok is false when it does not answer.
func (c *trayCtl) read(ctx context.Context, profile string) (st tray.Status, entries []tray.Entry, folders map[string][]string, ok bool) {
	entries = c.store.List(profile)
	body, err := c.srv.GetFrom(ctx, profile, "api/dashboard")
	if err != nil {
		return st, entries, nil, false
	}
	st, err = tray.Summarize(body)
	if err != nil {
		return st, entries, nil, false
	}
	var d struct {
		Items []dashItem `json:"items"`
	}
	if json.Unmarshal(body, &d) == nil {
		for _, it := range d.Items {
			c.store.Rename(profile, it.ID, it.Name)
		}
	}
	// the full list, not the dashboard: a server may be taken off a dashboard and stay
	if raw, err := c.srv.GetFrom(ctx, profile, "api/servers"); err == nil {
		c.store.Prune(profile, raw)
		if groups, err := c.srv.GetFrom(ctx, profile, "api/groups"); err == nil {
			folders = tray.Folders(raw, groups)
		}
	}
	// only an administrator may read the list of the agents that wait; for others it is an error and zero
	if raw, err := c.srv.GetFrom(ctx, profile, "api/enrollments"); err == nil {
		var list []tray.Agent
		if json.Unmarshal(raw, &list) == nil {
			st.Waiting, st.Agents = len(list), list
		}
	}
	return st, c.store.List(profile), folders, true
}

// update reads every Linager server that is open and draws the menu: one server as it always was, several as a submenu each.
func (c *trayCtl) update() {
	open := c.srv.OpenProfiles()
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	switch len(open) {
	case 0:
		c.render(nil, nil, nil)
	case 1:
		st, entries, folders, ok := c.read(ctx, open[0])
		if !ok {
			c.render(nil, entries, nil)
			return
		}
		c.render(&st, entries, folders)
	default:
		var blocks []tray.Block
		attention := 0
		for _, profile := range open {
			st, entries, folders, ok := c.read(ctx, profile)
			b := tray.Block{Profile: profile, Title: c.srv.ProfileTitle(profile), Entries: entries, Folders: folders, Down: !ok}
			if ok {
				b.Status = &st
				attention += st.Attention + st.Waiting
			}
			blocks = append(blocks, b)
		}
		c.show(tray.MenuServers(c.lang(), blocks), attention)
	}
}

// modeIcon is the picture of a row of the menu (a connection or a dot of the details): on macOS 32 pixels at 144 dpi (16 points, sharp), elsewhere 16 pixels.
func modeIcon(mode string) []byte {
	big := runtime.GOOS == "darwin"
	pick := func(b, s []byte) []byte {
		if big {
			return b
		}
		return s
	}
	switch mode {
	case "terminal":
		return pick(itemTerminal, item16Terminal)
	case "rdp":
		return pick(itemRDP, item16RDP)
	case "asst":
		return pick(itemAsst, item16Asst)
	case "warn":
		return pick(itemDotWarn, item16DotWarn)
	case "off":
		return pick(itemDotOff, item16DotOff)
	case "new":
		return pick(itemDotNew, item16DotNew)
	}
	return nil
}

// render sets the menu and the mark on the icon. A menu is rebuilt only when what it shows changes, so that it does not
// flicker under the hand of the person.
func (c *trayCtl) render(st *tray.Status, entries []tray.Entry, folders map[string][]string) {
	attention := 0
	if st != nil {
		attention = st.Attention + st.Waiting
	}
	c.show(tray.Menu(c.lang(), st, entries, folders), attention)
}

// show draws a menu and the mark on the icon.
func (c *trayCtl) show(items []tray.Item, attention int) {
	var key strings.Builder
	key.WriteString(strconv.Itoa(attention))
	menuKey(&key, items)
	c.mu.Lock()
	if c.last == key.String() {
		c.mu.Unlock()
		return
	}
	c.last = key.String()
	c.mu.Unlock()

	menu := c.app.NewMenu()
	c.fill(menu, items)
	c.icon.SetMenu(menu)
	if runtime.GOOS == "darwin" {
		// a template image takes no colour: the number next to the icon tells that something needs a look
		if attention > 0 {
			c.icon.SetLabel(strconv.Itoa(attention))
		} else {
			c.icon.SetLabel("")
		}
		return
	}
	if attention > 0 {
		c.icon.SetIcon(withDot(trayBlack))
		c.icon.SetDarkModeIcon(withDot(trayWhite))
	} else {
		c.icon.SetIcon(trayBlack)
		c.icon.SetDarkModeIcon(trayWhite)
	}
}

// menuKey writes down everything the menu shows, submenus included.
func menuKey(key *strings.Builder, items []tray.Item) {
	for _, it := range items {
		key.WriteString("|" + it.Kind + ":" + it.Label + ":" + it.Mode + ":" + it.ServerID + ":" + it.Profile)
		if len(it.Children) > 0 {
			key.WriteString("[")
			menuKey(key, it.Children)
			key.WriteString("]")
		}
	}
}

// fill adds the rows to a menu or a submenu.
func (c *trayCtl) fill(menu *application.Menu, items []tray.Item) {
	add := func(label string, icon []byte, click func()) {
		mi := menu.Add(label)
		if icon != nil {
			mi.SetBitmap(icon)
		}
		mi.OnClick(func(*application.Context) { click() })
	}
	for _, it := range items {
		it := it
		switch it.Kind {
		case "sep":
			menu.AddSeparator()
		case "open":
			add(it.Label, nil, c.showMain)
		case "quit":
			add(it.Label, nil, c.quit)
		case "status":
			if len(it.Children) == 0 {
				menu.Add(it.Label).SetEnabled(false)
				continue
			}
			c.fill(menu.AddSubmenu(it.Label), it.Children)
		case "header":
			// only macOS has headings in menus; elsewhere it is a row that cannot be chosen
			if runtime.GOOS == "darwin" {
				menu.AddSectionHeader(it.Label)
			} else {
				menu.Add(it.Label).SetEnabled(false)
			}
		case "linager":
			// a Linager server when several are open: a submenu of its own
			if it.Disabled || len(it.Children) == 0 {
				menu.Add(it.Label).SetEnabled(false)
				continue
			}
			c.fill(menu.AddSubmenu(it.Label), it.Children)
		case "conn":
			add(it.Label, modeIcon(it.Mode), func() { _ = c.wins.show(it.Mode, c.profileOf(it), it.ServerID, it.Name, "") })
		case "server", "offline":
			icon := "warn"
			if it.Kind == "offline" {
				icon = "off"
			}
			// the id of a device in the lists of the page carries its Linager server: "<profile>~<id>"
			add(it.Label, modeIcon(icon), func() { c.openMain("#/s/" + url.PathEscape(c.profileOf(it)+"~"+it.ServerID) + "/overview") })
		case "agent":
			add(it.Label, modeIcon("new"), func() { c.openMain("#/tray/add?srv=" + url.QueryEscape(c.profileOf(it))) })
		case "health":
			add(it.Label, modeIcon("warn"), func() { c.openMain("#/tray/health?srv=" + url.QueryEscape(c.profileOf(it))) })
		case "more":
			add(it.Label, nil, func() { c.openMain("#/tray/dash") })
		}
	}
}

// profileOf is the Linager server of a row of the menu (the current one when the row does not say).
func (c *trayCtl) profileOf(it tray.Item) string {
	if it.Profile != "" {
		return it.Profile
	}
	return c.srv.Profile()
}

// openMain shows the main window at a page of the interface. Only the fragment of the address changes, so the page is not
// loaded again and what is open in it stays.
func (c *trayCtl) openMain(fragment string) {
	if c.main == nil || c.srv == nil {
		return
	}
	c.showMain()
	c.main.SetURL(c.srv.URL() + fragment)
}

// withDot draws a red dot in the lower right corner of a PNG.
func withDot(src []byte) []byte {
	img, err := png.Decode(bytes.NewReader(src))
	if err != nil {
		return src
	}
	b := img.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, img, b.Min, draw.Src)
	r := b.Dx() / 5
	cx, cy := b.Max.X-r-1, b.Max.Y-r-1
	red := color.RGBA{R: 0xef, G: 0x44, B: 0x44, A: 0xff}
	for y := cy - r; y <= cy+r; y++ {
		for x := cx - r; x <= cx+r; x++ {
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) <= r*r {
				dst.SetRGBA(x, y, red)
			}
		}
	}
	var out bytes.Buffer
	if err := png.Encode(&out, dst); err != nil {
		return src
	}
	return out.Bytes()
}
