//go:build !linux && !windows

package interp

/*
#cgo darwin pkg-config: tcl tk

#include <tk.h>
*/
import "C"

// runs Tk's event loop until the last main window is destroyed.
func main_loop() {
	C.Tk_MainLoop()
}

// off-screen windows need the X Composite extension, see `offscreen_linux.go`.
func (p *Interp) OffscreenSupported() bool {
	return false
}

// off-screen windows need the X Composite extension, see `offscreen_linux.go`.
func (p *Interp) OffscreenWindow(window_id uint64) bool {
	return false
}
