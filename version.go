package main

import (
	"fmt"
	"io"
	"runtime"
	"runtime/debug"
)

// version is set at build time via -ldflags "-X main.version=v1.2.3".
// Source builds without ldflags report "dev" plus the VCS revision when known.
var version = "dev"

func printVersion(w io.Writer) error {
	_, err := fmt.Fprintf(w, "commiter %s (%s) %s/%s %s\n", version, buildRevision(), runtime.GOOS, runtime.GOARCH, runtime.Version())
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
