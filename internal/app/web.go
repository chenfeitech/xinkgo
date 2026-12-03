package app

import (
	"log/slog"
	"net/url"

	"github.com/egoist/mygo"
	"github.com/helightxu/xinkgo/internal/config"
	"github.com/helightxu/xinkgo/internal/locale"
)

// openWebURL opens a page in a window of this app's own, and not in the
// user's browser: what a link is asked to do when the settings say links
// are opened in the app.
//
// It needs the webview of the platform — WebView2 on Windows, which
// Windows 11 ships and Windows 10 installs as the WebView2 Runtime — and
// says so when there is none rather than leaving a click that does
// nothing.
func openWebURL(address string) error {
	win := mygo.NewWindow(mygo.WindowOptions{
		Title:  pageTitle(address),
		Width:  900,
		Height: 640,
	})
	return win.Page().LoadURL(address)
}

// pageTitle is what such a window is called: where the page is, and not
// the whole of its address, which is longer than a title can hold.
func pageTitle(address string) string {
	parsed, err := url.Parse(address)
	if err != nil || parsed.Host == "" {
		return Name + " · Web"
	}
	return parsed.Host
}

// openOutside is a link that is not a note of the vault: a page on the web
// goes where the user said links should go — their own browser, or a
// window of this app's — and a link that cannot be opened is said in the
// log, for there is nothing the user can do about it.
func (s *appState) openOutside(address string) {
	if s.config.Preview.LinkOpen == config.LinkInApp {
		// The Web viewer, when it is on and the machine has a webview,
		// takes external links into its own tab strip. When it is off or
		// refuses the address, the old bare-window path still stands
		// only when the viewer is off: a refused address must not be
		// loaded by a less-guarded window of this app.
		if s.coreEnabled("web-viewer") {
			if s.webOpenURL(address) {
				return
			}
			if err := mygo.Shell.OpenExternal(address); err != nil {
				slog.Warn("the link could not be opened",
					"url", address, "err", err)
			}
			return
		}
		if err := openWebURL(address); err != nil {
			slog.Warn("the page could not be opened here",
				"url", address, "err", err)
			// Out of the app rather than nowhere at all: a link
			// that does nothing is worse than one that opens
			// somewhere else.
			if err := mygo.Shell.OpenExternal(address); err != nil {
				slog.Warn("the link could not be opened",
					"url", address, "err", err)
			}
		}
		return
	}
	if err := mygo.Shell.OpenExternal(address); err != nil {
		slog.Warn("the link could not be opened", "url", address,
			"err", err)
	}
}

// openExternally is a file the app cannot edit opened by the program the
// machine has for it: a PDF is previewed so, and so is anything else the
// window can only say what it is.
func (s *appState) openExternally(path string) {
	if err := mygo.Shell.OpenPath(path); err != nil {
		slog.Warn("the file could not be opened", "path", path, "err", err)
		s.ws.Say(locale.SayFileNotOpened())
	}
}
