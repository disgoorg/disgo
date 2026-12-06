// Package libinfo holds the library name and version, so packages the root disgo package imports can use them too.
package libinfo

import (
	"runtime/debug"
)

const (
	// Name is the library name.
	Name = "disgo"
	// Module is the library module name.
	Module = "github.com/disgoorg/disgo"
	// GitHub is a link to the library's GitHub repository.
	GitHub = "https://github.com/disgoorg/disgo"
)

// Version is the currently used version of DisGo, read from the module build info ("unknown" if unavailable).
var Version = getVersion()

func getVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if ok {
		for _, dep := range bi.Deps {
			if dep.Path == Module {
				return dep.Version
			}
		}
	}
	return "unknown"
}
