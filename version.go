package main

import (
	"fmt"
	"io"
	"runtime/debug"
)

// version is set at build time via -ldflags "-X main.version=v1.2.3".
// Source builds without ldflags report "dev" plus the VCS revision when known.
var version = "dev"

func printVersion(w io.Writer, asJSON bool) error {
	info := currentVersionInfo()
	if asJSON {
		return writeJSON(w, info)
	}
	_, err := fmt.Fprintf(w, "commiter %s (%s) %s/%s %s\n", info.Version, info.Revision, info.OS, info.Arch, info.Go)
	return err
}

func buildRevision() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "unknown"
	}
	revision, modified := "unknown", false
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
			if len(revision) > 12 {
				revision = revision[:12]
			}
		case "vcs.modified":
			modified = setting.Value == "true"
		}
	}
	if modified {
		revision += "-dirty"
	}
	return revision
}
