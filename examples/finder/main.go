//go:build darwin && !ios

package main

import (
	"github.com/nsgo-dev/nsgo"
	"github.com/nsgo-dev/nsgo/core"
)

func main() {
	nsgo.Run(App,
		nsgo.WindowSize(1100, 720),
		nsgo.WindowMaterial(core.WindowMaterialSidebar),
	)
}
