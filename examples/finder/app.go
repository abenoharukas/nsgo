//go:build darwin && !ios

package main

import (
	"os"

	"github.com/nsgo-dev/nsgo/core"
	"github.com/nsgo-dev/nsgo/desktop"
)

func App(cx *core.Scope) {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		home = "/"
	}
	startFinder(cx, home, openTerminal)
}

func startFinder(cx *core.Scope, initialPath string, terminalOpen func(string) error) *browser {
	desktop.SetShutdownMode(cx, desktop.ShutdownOnMainWindowClose)

	browser := newBrowser(cx, initialPath, terminalOpen)
	browser.navigate(initialPath)
	cx.SetMainView(func(*core.Scope) core.Node {
		return browser.view()
	})

	cx.Effect(func() {
		browser.revision.Get()
		desktop.SetApplicationMenu(cx, applicationMenu(browser))
	})
	return browser
}
