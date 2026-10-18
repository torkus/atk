//go:build linux

package interp

// --- off-screen windows
//
// Tk paints straight into its X windows, a text widget line by line, so a large change
// such as expanding a tree row is visible while it is half painted. the X Composite
// extension can redirect a window to off-screen storage: Tk paints there, unseen, and
// once the event loop has nothing left to do the finished contents are copied, with a
// single request, into an overlay window of the same size placed over the original. the
// X Damage extension says when the storage has changed, so nothing is copied while
// nothing is painted.
//
// the overlay is a plain X window Tk knows nothing about, with an empty input shape so
// pointer events fall through to the redirected window below. copying into a window of
// our own, rather than onto the parent, keeps the parent's own repaints, such as the one
// after a menu unposts over it, from painting the parent's background over the copy.
//
// the copy happens in `main_loop`, which replaces `Tk_MainLoop` with the same loop plus
// a copy point: once every runnable event and idle callback has been serviced, and before
// the loop blocks for the next event. copies are spaced at least `OFFSCREEN_COPY_MS`
// apart, so a stream of repaints, such as a column being dragged, costs one copy per
// frame rather than one per event.
//
// `BW_OFFSCREEN_DEBUG` in the environment logs each window, damage report and copy to
// stderr.

/*
#cgo linux LDFLAGS: -lXcomposite -lXdamage -lXfixes -lX11

#include <tcl.h>
#include <tk.h>
#include <stdlib.h>
#include <stdio.h>
#include <time.h>
#include <X11/Xlib.h>
#include <X11/extensions/shape.h>
#include <X11/extensions/Xcomposite.h>
#include <X11/extensions/Xdamage.h>
#include <X11/extensions/Xfixes.h>

#define OFFSCREEN_MAX 16
#define OFFSCREEN_COPY_MS 16

typedef struct {
	Window win;     // the redirected window, painted off screen
	Window overlay; // our window over it, showing the last copy
	Damage damage;
	GC gc;
	int dirty;
} offscreen_t;

static Display *os_display;
static int os_damage_event_base = -1;
static int os_supported = -1;
static int os_debug = -1;
static offscreen_t os_windows[OFFSCREEN_MAX];
static int os_count;
static long os_last_copy_ms;
static int os_copy_timer_pending;
static int os_drag_motions; // pointer motions with a button held since the last copy

static long _c_offscreen_now_ms(void)
{
	struct timespec t;
	clock_gettime(CLOCK_MONOTONIC, &t);
	return t.tv_sec * 1000L + t.tv_nsec / 1000000L;
}

static int _c_offscreen_debug(void)
{
	if (os_debug < 0) {
		os_debug = getenv("BW_OFFSCREEN_DEBUG") != NULL;
	}
	return os_debug;
}

// a debug line prefixed with the time in milliseconds, so copies can be related to the
// damage that caused them
#define OFFSCREEN_LOG(...) do { \
	if (_c_offscreen_debug()) { \
		fprintf(stderr, "offscreen %ld: ", _c_offscreen_now_ms()); \
		fprintf(stderr, __VA_ARGS__); \
		fputc('\n', stderr); \
	} \
} while (0)

// 1 when the display has the Composite, Damage and XFixes extensions, 0 otherwise.
// the first call queries the server.
static int _c_offscreen_init(Tcl_Interp *interp)
{
	if (os_supported >= 0) {
		return os_supported;
	}
	Tk_Window main = Tk_MainWindow(interp);
	if (main == NULL) {
		return 0;
	}
	os_display = Tk_Display(main);
	int event_base, error_base, major = 0, minor = 4;
	os_supported = XCompositeQueryExtension(os_display, &event_base, &error_base)
		&& XCompositeQueryVersion(os_display, &major, &minor)
		&& (major > 0 || minor >= 2)
		&& XDamageQueryExtension(os_display, &os_damage_event_base, &error_base)
		&& XFixesQueryExtension(os_display, &event_base, &error_base);
	return os_supported;
}

static offscreen_t *_c_offscreen_find(Window win)
{
	for (int i = 0; i < os_count; i++) {
		if (os_windows[i].win == win) {
			return &os_windows[i];
		}
	}
	return NULL;
}

// moves and sizes the overlay of `os` to cover its window, border included.
static void _c_offscreen_place_overlay(offscreen_t *os, int x, int y, unsigned width, unsigned height, unsigned border)
{
	XMoveResizeWindow(os_display, os->overlay, x, y, width + 2 * border, height + 2 * border);
}

// copies the off-screen contents of `os` into its overlay.
// a window that is not viewable, such as one on a hidden tab, is left for the copy that
// follows its next painting.
static void _c_offscreen_copy(offscreen_t *os)
{
	XWindowAttributes attrs;
	if (!XGetWindowAttributes(os_display, os->win, &attrs) || attrs.map_state != IsViewable) {
		// nothing to copy until it is shown again, which marks it dirty, see `MapNotify`
		OFFSCREEN_LOG("%lx not viewable, map state %d", os->win, attrs.map_state);
		os->dirty = 0;
		return;
	}
	OFFSCREEN_LOG("copy %lx, %dx%d at %d,%d", os->win, attrs.width, attrs.height, attrs.x, attrs.y);
	Pixmap pixmap = XCompositeNameWindowPixmap(os_display, os->win);
	if (pixmap == None) {
		return;
	}
	unsigned border = attrs.border_width;
	XCopyArea(os_display, pixmap, os->overlay, os->gc, 0, 0,
		attrs.width + 2 * border, attrs.height + 2 * border, 0, 0);
	XFreePixmap(os_display, pixmap);
	os->dirty = 0;
}

static int _c_offscreen_any_dirty(void)
{
	for (int i = 0; i < os_count; i++) {
		if (os_windows[i].dirty) {
			return 1;
		}
	}
	return 0;
}

// wakes the event loop so the copy point runs again, see `_c_offscreen_copy_dirty`.
static void _c_offscreen_copy_timer(ClientData data)
{
	os_copy_timer_pending = 0;
}

// copies every off-screen window that changed since its last copy, unless a copy was
// made less than `OFFSCREEN_COPY_MS` ago, in which case a timer brings the loop back
// here once that has passed.
static void _c_offscreen_copy_dirty(void)
{
	if (!_c_offscreen_any_dirty()) {
		return;
	}
	long now = _c_offscreen_now_ms();
	long since = now - os_last_copy_ms;
	if (since < OFFSCREEN_COPY_MS) {
		if (!os_copy_timer_pending) {
			os_copy_timer_pending = 1;
			Tcl_CreateTimerHandler((int)(OFFSCREEN_COPY_MS - since), _c_offscreen_copy_timer, NULL);
		}
		return;
	}
	for (int i = 0; i < os_count; i++) {
		if (os_windows[i].dirty) {
			_c_offscreen_copy(&os_windows[i]);
		}
	}
	XFlush(os_display);
	os_last_copy_ms = now;
	os_drag_motions = 0;
}

// forgets `os`, freeing what it holds. the redirected window is gone or going.
static void _c_offscreen_remove(offscreen_t *os)
{
	XDestroyWindow(os_display, os->overlay);
	XFreeGC(os_display, os->gc);
	*os = os_windows[--os_count];
}

// sees every X event Tk receives. notes damage to an off-screen window and exposure of
// an overlay, and keeps each overlay placed over its window.
static int _c_offscreen_event(ClientData data, XEvent *event)
{
	if (os_damage_event_base >= 0 && event->type == os_damage_event_base + XDamageNotify) {
		XDamageNotifyEvent *dev = (XDamageNotifyEvent *)event;
		for (int i = 0; i < os_count; i++) {
			if (os_windows[i].damage == dev->damage) {
				OFFSCREEN_LOG("damage to %lx", os_windows[i].win);
				os_windows[i].dirty = 1;
				XDamageSubtract(os_display, dev->damage, None, None);
			}
		}
		return 1;
	}
	offscreen_t *os;
	switch (event->type) {
	case MotionNotify:
		if (event->xmotion.state & (Button1Mask | Button2Mask | Button3Mask)) {
			os_drag_motions++;
		}
		break;
	case Expose:
		for (int i = 0; i < os_count; i++) {
			if (os_windows[i].overlay == event->xexpose.window) {
				os_windows[i].dirty = 1;
				return 1;
			}
		}
		break;
	case ConfigureNotify:
		os = _c_offscreen_find(event->xconfigure.window);
		if (os != NULL) {
			_c_offscreen_place_overlay(os, event->xconfigure.x, event->xconfigure.y,
				event->xconfigure.width, event->xconfigure.height, event->xconfigure.border_width);
			os->dirty = 1;
		}
		break;
	case MapNotify:
		os = _c_offscreen_find(event->xmap.window);
		if (os != NULL) {
			XMapWindow(os_display, os->overlay);
			os->dirty = 1;
		}
		break;
	case UnmapNotify:
		os = _c_offscreen_find(event->xunmap.window);
		if (os != NULL) {
			XUnmapWindow(os_display, os->overlay);
		}
		break;
	case DestroyNotify:
		os = _c_offscreen_find(event->xdestroywindow.window);
		if (os != NULL) {
			_c_offscreen_remove(os);
		}
		break;
	}
	return 0;
}

// moves the X window `win` off screen, see the file comment. a window already off
// screen is left as it is.
// returns 0 when the display cannot do it or the table of windows is full.
static int _c_offscreen_add(Tcl_Interp *interp, Window win)
{
	if (_c_offscreen_find(win) != NULL) {
		return 1;
	}
	if (!_c_offscreen_init(interp) || os_count == OFFSCREEN_MAX) {
		return 0;
	}
	XWindowAttributes attrs;
	Window root, parent, *children = NULL;
	unsigned nchildren = 0;
	if (!XGetWindowAttributes(os_display, win, &attrs)
		|| !XQueryTree(os_display, win, &root, &parent, &children, &nchildren)) {
		return 0;
	}
	if (children != NULL) {
		XFree(children);
	}
	if (os_count == 0) {
		Tk_CreateGenericHandler(_c_offscreen_event, NULL);
	}
	OFFSCREEN_LOG("%lx moved off screen, parent %lx", win, parent);

	offscreen_t *os = &os_windows[os_count++];
	os->win = win;
	os->dirty = 1;

	// the overlay: no background of its own, so an exposure leaves it to the copy
	XSetWindowAttributes overlay_attrs;
	overlay_attrs.background_pixmap = None;
	overlay_attrs.event_mask = ExposureMask;
	unsigned border = attrs.border_width;
	os->overlay = XCreateWindow(os_display, parent, attrs.x, attrs.y,
		attrs.width + 2 * border, attrs.height + 2 * border, 0,
		CopyFromParent, InputOutput, CopyFromParent, CWBackPixmap | CWEventMask, &overlay_attrs);
	XserverRegion empty = XFixesCreateRegion(os_display, NULL, 0);
	XFixesSetWindowShapeRegion(os_display, os->overlay, ShapeInput, 0, 0, empty);
	XFixesDestroyRegion(os_display, empty);
	os->gc = XCreateGC(os_display, os->overlay, 0, NULL);

	XCompositeRedirectWindow(os_display, win, CompositeRedirectManual);
	os->damage = XDamageCreate(os_display, win, XDamageReportNonEmpty);
	if (attrs.map_state != IsUnmapped) {
		XMapWindow(os_display, os->overlay);
	}
	XFlush(os_display);
	return 1;
}

// services every runnable event and idle callback. when a copy is due, waits for the
// server to answer what was sent so far and services that too: Tk's own scrolling copies
// come back as expose events for the areas under child windows, and painting is not
// finished until they have been handled. the sync rounds are bounded, so a stream of
// events cannot keep the loop from its copy point for long.
//
// a change is drained in full before it is copied, however long it takes: a copy made
// part way through shows a half-painted table, which is what all this is for. the one
// exception is a drag: while a pointer button is held and motions keep coming, such as a
// scroll bar being dragged, the loop may never fall idle, and Tk paints only when it
// does. so once a frame has passed since the last copy, the drain runs the idle
// callbacks, which is where Tk paints, waits for the server to finish, and stops for a
// copy. the state painted is whole: every event handler has run to completion. nothing
// but a drag triggers this, so a click that expands a row is still copied once, whole.
static void _c_offscreen_drain(void)
{
	for (int round = 0; round < 3; round++) {
		while (Tcl_DoOneEvent(TCL_ALL_EVENTS | TCL_DONT_WAIT)) {
			if (os_drag_motions > 0 && _c_offscreen_now_ms() - os_last_copy_ms >= OFFSCREEN_COPY_MS) {
				while (Tcl_DoOneEvent(TCL_IDLE_EVENTS | TCL_DONT_WAIT)) {
				}
				XSync(os_display, False);
				for (int i = 0; i < os_count; i++) {
					os_windows[i].dirty = 1;
				}
				OFFSCREEN_LOG("drain stops for a copy after %d drag motions", os_drag_motions);
				return;
			}
		}
		if (os_count == 0 || Tk_GetNumMainWindows() == 0 || !_c_offscreen_any_dirty()) {
			return;
		}
		XSync(os_display, False);
		if (XEventsQueued(os_display, QueuedAlready) == 0) {
			return;
		}
	}
}

// `Tk_MainLoop` with a copy point: after everything runnable has run, before blocking.
static void _c_offscreen_mainloop(void)
{
	while (Tk_GetNumMainWindows() > 0) {
		_c_offscreen_drain();
		if (Tk_GetNumMainWindows() == 0) {
			break;
		}
		_c_offscreen_copy_dirty();
		Tcl_DoOneEvent(TCL_ALL_EVENTS);
	}
}
*/
import "C"

// runs Tk's event loop until the last main window is destroyed.
func main_loop() {
	C._c_offscreen_mainloop()
}

// reports whether windows can be moved off screen on this display.
// must be called on the Tk thread, after Tk has a main window.
func (p *Interp) OffscreenSupported() bool {
	return C._c_offscreen_init(p.interp) != 0
}

// moves the X window with id `window_id` off screen: Tk paints it unseen and the result
// is copied on screen once per event loop pass.
// returns false when the display does not support it. a window already off screen is
// left as it is, which is a success.
// must be called on the Tk thread, with the window already created.
func (p *Interp) OffscreenWindow(window_id uint64) bool {
	return C._c_offscreen_add(p.interp, C.Window(window_id)) != 0
}
