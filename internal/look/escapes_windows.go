package look

import "golang.org/x/sys/windows"

// enableEscapes makes a console act on escape codes, and reports whether it
// does. Consoles before Windows 10 can't, and would print them.
func enableEscapes(fd uintptr) bool {
	const want = windows.ENABLE_PROCESSED_OUTPUT | windows.ENABLE_VIRTUAL_TERMINAL_PROCESSING
	console := windows.Handle(fd)
	var mode uint32
	if err := windows.GetConsoleMode(console, &mode); err != nil {
		return false
	}
	return mode&want == want || windows.SetConsoleMode(console, mode|want) == nil
}
