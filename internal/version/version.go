// Package version exposes build metadata injected at link time via -ldflags.
package version

import "runtime"

// These are overridden at build time, e.g.
//
//	go build -ldflags "-X github.com/jpoplar3000/go-service/internal/version.Version=1.2.3"
var (
	Version = "dev"
	Commit  = "none"
	Date    = "unknown"
)

// Info is the build metadata returned by the /version endpoint.
type Info struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	Date      string `json:"date"`
	GoVersion string `json:"goVersion"`
}

// Get returns the current build metadata.
func Get() Info {
	return Info{Version: Version, Commit: Commit, Date: Date, GoVersion: runtime.Version()}
}
