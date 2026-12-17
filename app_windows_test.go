package fairy

import (
	"errors"
	"fmt"
	"runtime"
	"syscall"
	"testing"
	"time"

	xwin "golang.org/x/sys/windows"

	"github.com/myparsleycat/fairy/internal/render"
	"github.com/myparsleycat/fairy/internal/win"
)

func TestDoReturnsWhenMainStartupFails(t *testing.T) {
	startErr := errors.New("startup failed")
	returned, ran := make(chan struct{}), make(chan struct{})
	err := Main(func() error {
		go func() {
			Do(func() { close(ran) })
			close(returned)
		}()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			app.mu.Lock()
			pending := len(app.calls) != 0
			app.mu.Unlock()
			if pending {
				return startErr
			}
			runtime.Gosched()
		}
		return errors.New("Do did not queue its callback")
	})
	if err != startErr {
		t.Fatal(err)
	}
	select {
	case <-returned:
	case <-time.After(time.Second):
		t.Error("Do did not return after Main failed")
		runAppCalls()
		return
	}
	select {
	case <-ran:
		t.Error("Do ran its callback after startup failed")
	default:
	}
}

func TestMainQuitDestroysOpenWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var hwnd win.HWND
	var closes, destroys int
	var replacement *Window
	var openErr error
	defer func() {
		if windows[hwnd] != nil {
			win.DestroyWindow(hwnd)
		}
		if replacement != nil && windows[replacement.hwnd] != nil {
			win.DestroyWindow(replacement.hwnd)
		}
		var msg win.MSG
		win.PeekMessage(&msg, 0, win.WM_QUIT, win.WM_QUIT, win.PM_REMOVE)
	}()

	err := Main(func() error {
		if err := registerClass(); err != nil {
			return err
		}
		var err error
		hwnd, err = win.CreateWindowEx(0, className, nil, 0, 0, 0, 0, 0, win.HWND(win.HWND_MESSAGE), 0, win.GetModuleHandle(), 0)
		if err != nil {
			return err
		}
		window := &Window{hwnd: hwnd, opts: Options{OnClose: func() bool { closes++; return true }}}
		window.SetOnDestroy(func() {
			destroys++
			replacement, openErr = NewWindow(Options{Headless: true, Width: 24, Height: 24, View: func(*Cx) *El {
				return Box()
			}})
		})
		windows[hwnd] = window
		Quit()
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if windows[hwnd] != nil {
		t.Fatal("Main returned without destroying the open window")
	}
	if closes != 0 || destroys != 1 {
		t.Fatalf("quit called OnClose %d times and OnDestroy %d times", closes, destroys)
	}
	if replacement != nil || !errors.Is(openErr, errUIUnavailable) {
		t.Fatalf("opening a window from OnDestroy during quit returned window=%t, error=%v", replacement != nil, openErr)
	}
	var msg win.MSG
	if win.PeekMessage(&msg, 0, win.WM_QUIT, win.WM_QUIT, win.PM_REMOVE) {
		t.Fatal("Main left a quit message on the UI thread")
	}
}

func TestDestroyCallbackRunsOnlyWhenCloseSucceeds(t *testing.T) {
	var closes, destroys int
	err := Main(func() error {
		if err := registerClass(); err != nil {
			return err
		}
		hwnd, err := win.CreateWindowEx(0, className, nil, 0, 0, 0, 0, 0, win.HWND(win.HWND_MESSAGE), 0, win.GetModuleHandle(), 0)
		if err != nil {
			return err
		}
		window := &Window{hwnd: hwnd, opts: Options{OnClose: func() bool {
			closes++
			return closes > 1
		}}}
		window.SetOnDestroy(func() {
			destroys++
			if !window.closed.Load() {
				t.Error("OnDestroy ran before the window was released")
			}
		})
		windows[hwnd] = window
		win.SendMessage(hwnd, win.WM_CLOSE, 0, 0)
		if destroys != 0 {
			t.Errorf("vetoed close ran OnDestroy %d times", destroys)
		}
		win.PostMessage(hwnd, win.WM_CLOSE, 0, 0)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if closes != 2 || destroys != 1 {
		t.Fatalf("close called OnClose %d times and OnDestroy %d times", closes, destroys)
	}
}

func TestAppWindowIsTopLevel(t *testing.T) {
	// Message-only windows cannot be enumerated and get no broadcasts, such
	// as TaskbarCreated.
	var hwnd win.HWND
	var listed bool
	enum := syscall.NewCallback(func(h win.HWND, _ uintptr) uintptr {
		listed = listed || h == hwnd
		return 1
	})
	err := Main(func() error {
		hwnd = app.hwnd
		xwin.EnumWindows(enum, nil)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if !listed {
		t.Error("the app window is not a top-level window")
	}
}

func TestOnSessionEndRunsOnlyWhenTheSessionEnds(t *testing.T) {
	calls := 0
	OnSessionEnd(func() { calls++ })
	defer OnSessionEnd(nil)
	err := Main(func() error {
		// wParam 0 reports that another application cancelled the shutdown.
		win.SendMessage(app.hwnd, win.WM_ENDSESSION, 0, 0)
		if calls != 0 {
			return fmt.Errorf("cancelled session end ran the hook %d times", calls)
		}
		win.SendMessage(app.hwnd, win.WM_ENDSESSION, 1, 0)
		if calls != 1 {
			return fmt.Errorf("session end ran the hook %d times", calls)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestAnimatingWindowsAllDraw(t *testing.T) {
	var counts [2]int
	err := Main(func() error {
		for i := range counts {
			_, err := NewWindow(Options{
				Title: fmt.Sprintf("animating %d", i), Width: 200, Height: 150,
				View: func(*Cx) *El {
					return Surface(func(SurfaceFrame) bool {
						counts[i]++
						return true
					}).WFull().HFull()
				},
			})
			if err != nil {
				return err
			}
		}
		time.AfterFunc(time.Second, Quit)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Windows hands out WM_PAINT to the same window first, which once kept
	// the other animating window from ever drawing again.
	if counts[0] < 10 || counts[1] < 10 {
		t.Fatalf("frames drawn in a second = %v, want both windows animating", counts)
	}
}

func TestPaintYieldsBetweenWindows(t *testing.T) {
	err := Main(func() error {
		var pair [2]*Window
		for i := range pair {
			w, err := NewWindow(Options{Width: 160, Height: 100, View: func(*Cx) *El {
				return Box()
			}})
			if err != nil {
				return err
			}
			pair[i] = w
			defer w.Close()
		}
		background, focused := pair[0], pair[1]
		background.osFocus, focused.osFocus = false, true
		background.invalidate()
		focused.invalidate()
		a, b := background.frame, focused.frame
		background.handle(win.WM_PAINT, 0, 0)
		if background.frame != a || focused.frame != b+1 {
			t.Errorf("first message drew %d background and %d focused frames", background.frame-a, focused.frame-b)
		}
		focused.invalidate()
		focused.handle(win.WM_ENTERSIZEMOVE, 0, 0)
		focused.handle(win.WM_PAINT, 0, 0)
		focused.handle(win.WM_EXITSIZEMOVE, 0, 0)
		if background.frame != a+1 || focused.frame != b+1 {
			t.Errorf("second message drew %d background and %d focused frames in total", background.frame-a, focused.frame-b)
		}
		// Live.Set invalidates the native region from any goroutine. Windows
		// can still keep delivering WM_PAINT to the focused window first.
		a = background.frame
		background.redrawAsync()
		for range 2 {
			focused.invalidate()
			focused.handle(win.WM_PAINT, 0, 0)
		}
		if background.frame == a {
			t.Error("a continuously animating window starved a Live update")
		}
		focused.handle(win.WM_PAINT, 0, 0)
		a = background.frame
		background.invalidate()
		for range 2 {
			focused.redrawAsync()
			focused.handle(win.WM_PAINT, 0, 0)
		}
		if background.frame == a {
			t.Error("continuous Live updates starved the other window")
		}
		focused.Minimize()
		a = background.frame
		background.invalidate()
		background.handle(win.WM_PAINT, 0, 0)
		if background.frame != a+1 {
			t.Error("a minimized window displaced the visible window's frame")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestDeferredPresentSurvivesWindowMove(t *testing.T) {
	err := Main(func() error {
		w, err := NewWindow(Options{Width: 160, Height: 100, View: func(*Cx) *El { return Box() }})
		if err != nil {
			return err
		}
		defer w.Close()
		w.handle(win.WM_PAINT, 0, 0)
		w.scheduleNextFrame(render.ErrPresentBusy)
		w.handle(win.WM_ENTERSIZEMOVE, 0, 0)
		w.handle(win.WM_EXITSIZEMOVE, 0, 0)
		if !w.needPaint {
			t.Error("ending a window move lost the deferred static frame")
		}
		w.handle(win.WM_PAINT, 0, 0)
		w.onTimer(timerAnim)
		if w.needPaint {
			t.Error("a stale retry requested another frame after a successful paint")
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestTimersFireWhileAnotherWindowAnimates(t *testing.T) {
	var spinner *Window
	err := Main(func() error {
		_, err := NewWindow(Options{
			Title: "animating", Width: 200, Height: 150,
			View: func(*Cx) *El {
				return Surface(func(SurfaceFrame) bool { return true }).WFull().HFull()
			},
		})
		if err != nil {
			return err
		}
		spinner, err = NewWindow(Options{
			Title: "spinner", Width: 200, Height: 150,
			View: func(*Cx) *El { return Spinner().Size(48, 48) },
		})
		if err != nil {
			return err
		}
		time.AfterFunc(time.Second, Quit)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// A spinner asks for its next frame with a timer. WM_TIMER comes only
	// when no WM_PAINT waits, which a window animating without pause always
	// leaves behind, so the spinner once stopped after its first frame.
	if spinner.frame < 10 {
		t.Fatalf("spinner frames drawn in a second = %d, want it animating", spinner.frame)
	}
}
