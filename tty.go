package main

import "os"

// isTerminal reports whether w is an *os.File attached to a character device
// such as a TTY. Pipes, files, and in-memory buffers return false.
func isTerminal(w interface{}) bool {
	file, ok := w.(*os.File)
	if !ok || file == nil {
		return false
	}
	info, err := file.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
