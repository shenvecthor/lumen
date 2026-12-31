//go:build windows

package main

// The libmpv engine inside Lumen's window. mpv draws into its own borderless
// window kept exactly behind Lumen's video area. Lumen's main window has no
// redirection surface (WS_EX_NOREDIRECTIONBITMAP) and the page turns its stage
// transparent, so the video shows through while every control, menu and panel
// stays exactly where it is. (A child window under WebView2 would be clipped
// away by the WebView2 window above it, transparent or not.)

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"time"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"github.com/jchv/go-webview2/pkg/edge"
	"golang.org/x/sys/windows"
)

var (
	pClientToScreen  = user32.NewProc("ClientToScreen")
	pIsIconicEng     = user32.NewProc("IsIconic")
	pIsWindowVisible = user32.NewProc("IsWindowVisible")
	pCreateWindowExW = user32.NewProc("CreateWindowExW")
	pSetWindowRgn    = user32.NewProc("SetWindowRgn")
	gdi32            = windows.NewLazySystemDLL("gdi32.dll")
	pCreateRoundRgn  = gdi32.NewProc("CreateRoundRectRgn")
	pCreateRectRgn   = gdi32.NewProc("CreateRectRgn")
	pCombineRgn      = gdi32.NewProc("CombineRgn")
	pDeleteObject    = gdi32.NewProc("DeleteObject")
	isWin11          = windows.RtlGetVersion().BuildNumber >= 22000
	kernel32         = windows.NewLazySystemDLL("kernel32.dll")
	pGetModuleHandle = kernel32.NewProc("GetModuleHandleW")
)

type engine struct {
	w      webview2.WebView
	parent uintptr
	scale  func() float64

	mu     sync.Mutex
	api    mpvAPI
	player *Player
	grab   *Grabber
	video  uintptr  // child window mpv draws into
	clear  bool     // WebView2 background made transparent
	want   [5]int32 // where the page wants the video, client px (applied once the window exists)
	client [2]int32 // Lumen's client size when want was set
	rgnKey [7]int32 // the video window's current corner shape
}

func (e *engine) clientSize() [2]int32 {
	var r rect
	pGetClientRect.Call(e.parent, uintptr(unsafe.Pointer(&r)))
	return [2]int32{r.R - r.L, r.B - r.T}
}

func (e *engine) emit(js string) {
	e.w.Dispatch(func() { e.w.Eval("window.__mpv&&window.__mpv(" + js + ")") })
}

// onUI runs f on the window's thread and waits for it.
func (e *engine) onUI(f func()) {
	done := make(chan struct{})
	e.w.Dispatch(func() { f(); close(done) })
	select {
	case <-done:
	case <-time.After(5 * time.Second):
	}
}

func (e *engine) start() (*Player, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.player != nil {
		return e.player, nil
	}
	api, err := loadMPV()
	if err != nil {
		return nil, err
	}
	e.api = api
	if e.video == 0 {
		e.onUI(func() {
			// unowned (an owned window would always sit above Lumen), no taskbar button, never activated
			const wsPopup, wsClipChildren, ssBlackRect = 0x80000000, 0x02000000, 0x4
			const wsExToolWindow, wsExNoActivate = 0x00000080, 0x08000000
			hinst, _, _ := pGetModuleHandle.Call(0)
			h, _, _ := pCreateWindowExW.Call(wsExToolWindow|wsExNoActivate, uintptr(unsafe.Pointer(u16("STATIC"))), uintptr(unsafe.Pointer(u16("Lumen video"))),
				wsPopup|wsClipChildren|ssBlackRect, 0, 0, 16, 16, 0, 0, hinst, 0)
			e.video = h
			off := int32(1) // DWMWA_TRANSITIONS_FORCEDISABLED: Lumen and its video window change size together
			pDwmSetWindowAttribute.Call(e.parent, 3, uintptr(unsafe.Pointer(&off)), 4)
			pDwmSetWindowAttribute.Call(h, 3, uintptr(unsafe.Pointer(&off)), 4)
		})
		go e.apply()
		if e.video == 0 {
			return nil, errors.New("couldn't create the video window")
		}
	}
	p, err := NewPlayer(api, append(playerOptions(strconv.FormatUint(uint64(e.video), 10)), ytdlOptions()...), e.emit)
	if err != nil {
		return nil, err
	}
	e.player = p
	return p, nil
}

// transparent lets the native video show through the page where the page is transparent.
func (e *engine) transparent() {
	if e.clear {
		return
	}
	e.clear = true
	e.onUI(func() {
		if c, ok := e.w.(interface{ Chromium() *edge.Chromium }); ok && c.Chromium() != nil {
			if ctl := c.Chromium().GetController(); ctl != nil {
				if c2 := ctl.GetICoreWebView2Controller2(); c2 != nil {
					c2.PutDefaultBackgroundColor(edge.COREWEBVIEW2_COLOR{A: 0, R: 0, G: 0, B: 0})
				}
			}
		}
	})
}

// place moves the video window to the stage (CSS pixels from the page).
func (e *engine) place(x, y, w, h float64, show bool) {
	s := e.scale()
	pos := [5]int32{int32(x*s + .5), int32(y*s + .5), int32(w*s + .5), int32(h*s + .5), 0}
	if show {
		pos[4] = 1
	}
	cs := e.clientSize()
	e.mu.Lock()
	same := pos == e.want
	e.want, e.client = pos, cs
	e.mu.Unlock()
	if !same {
		e.apply()
	}
}

// apply keeps the video window exactly behind the stage area of Lumen's window.
func (e *engine) apply() {
	e.mu.Lock()
	pos, video := e.want, e.video
	e.mu.Unlock()
	if video == 0 {
		return
	}
	iconic, _, _ := pIsIconicEng.Call(e.parent)
	visible, _, _ := pIsWindowVisible.Call(e.parent)
	if pos[4] == 0 || iconic != 0 || visible == 0 || pos[2] <= 0 || pos[3] <= 0 {
		pSetWindowPos.Call(video, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoZOrder|swpNoActivate|0x0080) // SWP_HIDEWINDOW
		return
	}
	pt := struct{ X, Y int32 }{pos[0], pos[1]}
	pClientToScreen.Call(e.parent, uintptr(unsafe.Pointer(&pt)))
	// match "always on top", then sit directly below Lumen in the Z order
	ex, _, _ := pGetWindowLongPtrW.Call(e.parent, ^uintptr(19)) // GWL_EXSTYLE (-20)
	band := uintptr(^uintptr(1))                                // HWND_NOTOPMOST (-2)
	if ex&0x8 != 0 {
		band = ^uintptr(0) // HWND_TOPMOST (-1)
	}
	pSetWindowPos.Call(video, band, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
	e.corners(video, pos)
	pSetWindowPos.Call(video, e.parent, uintptr(pt.X), uintptr(pt.Y), uintptr(pos[2]), uintptr(pos[3]), swpNoActivate|0x0040) // SWP_SHOWWINDOW
}

// corners rounds the video window's corners where it meets a rounded corner of
// Lumen's window (Windows 11, not maximized or fullscreen; all four in the mini
// player), so the picture never shows outside the frame.
func (e *engine) corners(video uintptr, pos [5]int32) {
	cs := e.clientSize()
	style, _, _ := pGetWindowLongPtrW.Call(e.parent, ^uintptr(15)) // GWL_STYLE
	zoomed, _, _ := pIsZoomed.Call(e.parent)
	rounded := isWin11 && zoomed == 0 && style&0x00040000 != 0 // WS_THICKFRAME: not fullscreen
	w, h := pos[2], pos[3]
	var tl, tr, bl, br int32
	if rounded {
		l, t, r, b := pos[0] <= 0, pos[1] <= 0, pos[0]+w >= cs[0], pos[1]+h >= cs[1]
		tl, tr, bl, br = b2i(t && l), b2i(t && r), b2i(b && l), b2i(b && r)
	}
	key := [7]int32{w, h, tl, tr, bl, br, int32(e.scale() * 100)}
	if key == e.rgnKey {
		return
	}
	e.rgnKey = key
	if tl+tr+bl+br == 0 {
		pSetWindowRgn.Call(video, 0, 1)
		return
	}
	d := int32(e.scale()*16 + 2.5) // Windows 11 rounds windows with an 8 px radius
	rgn, _, _ := pCreateRoundRgn.Call(0, 0, uintptr(w+1), uintptr(h+1), uintptr(d), uintptr(d))
	square := func(on int32, x0, y0, x1, y1 int32) { // keep a corner square
		if on == 0 {
			sq, _, _ := pCreateRectRgn.Call(uintptr(x0), uintptr(y0), uintptr(x1), uintptr(y1))
			pCombineRgn.Call(rgn, rgn, sq, 2) // RGN_OR
			pDeleteObject.Call(sq)
		}
	}
	square(tl, 0, 0, w/2+1, h/2+1)
	square(tr, w/2, 0, w, h/2+1)
	square(bl, 0, h/2, w/2+1, h)
	square(br, w/2, h/2, w, h)
	pSetWindowRgn.Call(video, rgn, 1) // the system owns the region from here
}

func b2i(b bool) int32 {
	if b {
		return 1
	}
	return 0
}

// follow re-applies the position when Lumen's window moves, resizes, activates or changes Z order.
func (e *engine) follow(msg uintptr) {
	switch msg {
	case 0x0003, 0x0005, 0x0006, 0x0018, 0x0047: // WM_MOVE, WM_SIZE, WM_ACTIVATE, WM_SHOWWINDOW, WM_WINDOWPOSCHANGED
		if e.video == 0 {
			return
		}
		// The page reports the new layout a few frames later; until then keep the
		// video's distance from each edge, so it doesn't sit at the old size.
		if cs := e.clientSize(); cs[0] > 0 && cs[1] > 0 {
			e.mu.Lock()
			if old, p := e.client, e.want; p[4] == 1 && old[0] > 0 && cs != old {
				r, b := old[0]-(p[0]+p[2]), old[1]-(p[1]+p[3])
				e.want = [5]int32{p[0], p[1], cs[0] - p[0] - r, cs[1] - p[1] - b, 1}
				e.client = cs
			}
			e.mu.Unlock()
		}
		e.apply()
	}
}

func (e *engine) grabber() (*Grabber, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.grab != nil {
		return e.grab, nil
	}
	api, err := loadMPV()
	if err != nil {
		return nil, err
	}
	g, err := NewGrabber(api)
	if err != nil {
		return nil, err
	}
	e.grab = g
	return g, nil
}

func (e *engine) bind(srv *Server) {
	w := e.w
	w.Bind("lumenEngine", func() map[string]any {
		_, err := loadMPV()
		out := map[string]any{"ok": err == nil}
		if err != nil {
			out["error"] = err.Error()
		}
		return out
	})
	w.Bind("lumenProbe", func(p string) Probe { return probeFile(p) })
	webview2.MessageHook = func(msg, wp, lp uintptr) { e.follow(msg) }
	w.Bind("lumenMpvOpen", func(path string, start float64, paused bool) error {
		p, err := e.start()
		if err != nil {
			return err
		}
		e.transparent()
		startOpt := "none"
		if start > 0 {
			startOpt = strconv.FormatFloat(start, 'f', 3, 64)
		}
		p.Set("start", startOpt)
		p.Set("pause", map[bool]string{true: "yes", false: "no"}[paused])
		return p.Command("loadfile", path, "replace")
	})
	w.Bind("lumenMpvCmd", func(args []string) error {
		if e.player == nil {
			return errors.New("engine not started")
		}
		return e.player.Command(args...)
	})
	w.Bind("lumenMpvSet", func(name, val string) error {
		if e.player == nil {
			return errors.New("engine not started")
		}
		return e.player.Set(name, val)
	})
	w.Bind("lumenMpvGet", func(name string) (string, error) {
		if e.player == nil {
			return "", errors.New("engine not started")
		}
		return e.player.Get(name)
	})
	w.Bind("lumenMpvStop", func() {
		if e.player != nil {
			e.player.Command("stop")
		}
		e.place(0, 0, 0, 0, false)
		if e.grab != nil {
			go e.grab.Forget()
		}
	})
	w.Bind("lumenMpvRect", func(x, y, wd, ht float64, show bool) { e.place(x, y, wd, ht, show) })
	w.Bind("lumenMpvFrame", func(path string, t float64, maxW int, exact bool) (string, error) {
		g, err := e.grabber()
		if err != nil {
			return "", err
		}
		return g.Frame(path, t, maxW, exact)
	})
	w.Bind("lumenMpvShot", func(name string) (string, error) {
		if e.player == nil {
			return "", errors.New("engine not started")
		}
		dir := snapshotDir()
		os.MkdirAll(dir, 0o755)
		p := filepath.Join(dir, safeName(name)+".png")
		for i := 2; fileExists(p); i++ {
			p = filepath.Join(dir, fmt.Sprintf("%s (%d).png", safeName(name), i))
		}
		if err := e.player.Command("screenshot-to-file", p, "video"); err != nil {
			return "", err
		}
		return p, nil
	})

	// Clip export (ffmpeg.exe from the engine folder), progress pushed to the page.
	w.Bind("lumenClipAvailable", func() bool { return clipAvailable() })
	w.Bind("lumenClipStart", func(j ClipJob) (string, error) {
		return clips.Start(j, func(p ClipProgress) {
			b, _ := json.Marshal(p)
			w.Dispatch(func() { w.Eval("window.__lumenClip&&window.__lumenClip(" + string(b) + ")") })
		})
	})
	w.Bind("lumenClipCancel", func(id string) { clips.Cancel(id) })
	w.Bind("lumenReveal", func(p string) {
		if fileExists(p) {
			revealFile(p)
		}
	})

	// yt-dlp helper for links to web pages.
	w.Bind("lumenYtdl", func() YtdlInfo { return ytdlInfo() })
	w.Bind("lumenYtdlGet", func() (YtdlInfo, error) {
		_, err := ytdlDownload(func(f float64) {
			w.Dispatch(func() { w.Eval(fmt.Sprintf("window.__lumenYtdl&&window.__lumenYtdl(%.3f)", f)) })
		})
		if err != nil {
			return YtdlInfo{}, err
		}
		e.restart()
		return ytdlInfo(), nil
	})
	w.Bind("lumenYtdlRemove", func() error { err := ytdlRemove(); e.restart(); return err })

	// Dropped files arrive with their real paths, so they can use the engine too.
	edge.FilesHook = func(tag string, paths []string) {
		var ok []string
		for _, p := range paths {
			if _, err := os.Stat(p); err == nil {
				ok = append(ok, p)
			}
		}
		go func() {
			b, _ := json.Marshal(srv.Expand(ok))
			t, _ := json.Marshal(tag)
			w.Dispatch(func() { w.Eval("window.__lumenDropped&&window.__lumenDropped(" + string(t) + "," + string(b) + ")") })
		}()
	}
}

// restart drops the player so the next file starts a fresh one with current options.
func (e *engine) restart() {
	e.mu.Lock()
	p := e.player
	e.player = nil
	e.mu.Unlock()
	if p != nil {
		p.Close()
	}
}

func (e *engine) close() {
	if e.player != nil {
		e.player.Close()
	}
}
