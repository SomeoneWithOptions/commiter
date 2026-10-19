package main

import (
	"encoding/json"
	"io"
	"runtime"
)

// result is the machine-readable outcome printed by --json.
type result struct {
	Mode          string   `json:"mode"` // suggest, dry-run, or commit
	Message       string   `json:"message"`
	Files         []string `json:"files"`
	Diff          string   `json:"diff,omitempty"` // dry-run only
	Model         string   `json:"model,omitempty"`
	DiffTruncated bool     `json:"diff_truncated"`
	Commit        string   `json:"commit,omitempty"`
	ShortCommit   string   `json:"short_commit,omitempty"`
	Branch        string   `json:"branch,omitempty"`
	Pushed        bool     `json:"pushed"`
}

type jsonError struct {
	Error    string `json:"error"`
	Code     string `json:"code"`
	ExitCode int    `json:"exit_code"`
}

type versionInfo struct {
	Version  string `json:"version"`
	Revision string `json:"revision"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
	Go       string `json:"go"`
}

func writeJSON(w io.Writer, v interface{}) error {
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	return encoder.Encode(v)
}

func writeJSONError(w io.Writer, err error) error {
	code := exitCodeFor(err)
	return writeJSON(w, jsonError{Error: err.Error(), Code: exitKind(code), ExitCode: code})
}

func currentVersionInfo() versionInfo {
	return versionInfo{Version: version, Revision: buildRevision(), OS: runtime.GOOS, Arch: runtime.GOARCH, Go: runtime.Version()}
}

// wantsJSON pre-scans args so main can format a failure as JSON even when
// flag parsing itself fails. Scanning stops at "--".
func wantsJSON(args []string) bool {
	for _, arg := range args {
		switch arg {
		case "--":
			return false
		case "--json", "-json", "--json=true", "-json=true":
			return true
		}
	}
	return false
}
