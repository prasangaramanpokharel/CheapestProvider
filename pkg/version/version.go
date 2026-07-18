// Package version exposes build metadata stamped in at link time via -ldflags.
package version

import "runtime/debug"

// These are set via -ldflags "-X github.com/prasanga/ai-gateway/pkg/version.Version=...".
var (
	Version = "dev"
	Commit  = ""
	Date    = ""
)

// Info is a snapshot of build metadata.
type Info struct {
	Version string `json:"version"`
	Commit  string `json:"commit,omitempty"`
	Date    string `json:"date,omitempty"`
}

// Get returns build metadata, falling back to VCS info embedded by the Go
// toolchain when ldflags were not supplied.
func Get() Info {
	i := Info{Version: Version, Commit: Commit, Date: Date}
	if i.Commit == "" {
		if bi, ok := debug.ReadBuildInfo(); ok {
			for _, s := range bi.Settings {
				switch s.Key {
				case "vcs.revision":
					i.Commit = s.Value
				case "vcs.time":
					if i.Date == "" {
						i.Date = s.Value
					}
				}
			}
		}
	}
	return i
}
