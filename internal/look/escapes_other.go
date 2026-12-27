//go:build !windows

package look

// enableEscapes reports whether a terminal acts on escape codes. Only Windows
// has to be asked.
func enableEscapes(uintptr) bool { return true }
