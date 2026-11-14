//go:build windows

package interp

// off-screen windows need the X Composite extension, see `offscreen_linux.go`.
func (p *Interp) OffscreenSupported() bool {
	return false
}

// off-screen windows need the X Composite extension, see `offscreen_linux.go`.
func (p *Interp) OffscreenWindow(window_id uint64) bool {
	return false
}
