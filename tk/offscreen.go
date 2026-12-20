package tk

import (
	"fmt"
	"strconv"
)

// reports whether windows can be painted off screen and copied on screen in one go,
// see `interp.OffscreenWindow`.
// must be called on the Tk thread, after the main window exists.
func OffscreenSupported() bool {
	return mainInterp.OffscreenSupported()
}

// paints the Tk window at `path` off screen, copying the finished result on screen once
// per event loop pass, so a change painted in many steps appears in one.
// the window is created if it does not exist yet.
// returns false when the display cannot do it.
// must be called on the Tk thread.
func OffscreenWindowPath(path string) (bool, error) {
	out, err := evalAsString(fmt.Sprintf("winfo id %v", Quote(path)))
	if err != nil {
		return false, err
	}
	id, err := strconv.ParseUint(out, 0, 64)
	if err != nil {
		return false, fmt.Errorf("window id of %s: %w", path, err)
	}
	return mainInterp.OffscreenWindow(id), nil
}
