package fairy

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/myparsleycat/fairy/internal/embed"
	"github.com/myparsleycat/fairy/internal/win"
)

func TestSetBoundsPreservesSizeDuringDPIChange(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := registerClass(); err != nil {
		t.Fatal(err)
	}
	hwnd, err := win.CreateWindowEx(0, className, nil, win.WS_OVERLAPPEDWINDOW,
		64, 64, 320, 240, 0, 0, win.GetModuleHandle(), 0)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		delete(windows, hwnd)
		win.DestroyWindow(hwnd)
	}()
	w := &Window{hwnd: hwnd, opts: Options{Zoom: 1}}
	w.setDPI(96)
	windows[hwnd] = w

	bounds := w.Bounds()
	bounds.X += 32
	bounds.Y += 32
	bounds.W, bounds.H = 240, 160
	current := win.GetWindowRect(hwnd)
	want := win.RECT{Left: current.Left + 32, Top: current.Top + 32}
	want.Right = want.Left + int32(bounds.W)
	want.Bottom = want.Top + int32(bounds.H)
	suggested := want
	suggested.Right = suggested.Left + int32(bounds.W)*175/100
	suggested.Bottom = suggested.Top + int32(bounds.H)*175/100

	// Deliver a DPI change while SetWindowPlacement is moving the hidden window.
	var sent bool
	native := &moveObserver{moved: func() {
		clear(w.natives)
		_, sent = win.SendMessageTimeout(hwnd, win.WM_DPICHANGED, 168<<16|168, unsafe.Pointer(&suggested), 1000)
	}}
	w.natives = map[embed.Native]bool{native: true}
	w.SetBounds(bounds)
	if !sent {
		t.Fatal("SetBounds did not deliver the test DPI change")
	}
	if got := win.GetWindowRect(hwnd); got != want {
		t.Errorf("window rect after SetBounds = %+v, want %+v", got, want)
	}
	if got := w.Scale(); got != 1.75 {
		t.Errorf("scale after SetBounds = %v, want 1.75", got)
	}

	if _, ok := win.SendMessageTimeout(hwnd, win.WM_DPICHANGED, 96<<16|96, unsafe.Pointer(&suggested), 1000); !ok {
		t.Fatal("could not deliver the test DPI change outside SetBounds")
	}
	if got := win.GetWindowRect(hwnd); got != suggested {
		t.Errorf("window rect after standalone DPI change = %+v, want %+v", got, suggested)
	}
}

type moveObserver struct{ moved func() }

func (*moveObserver) Paint(*embed.Context) {}

func (*moveObserver) Unplaced(any) {}

func (o *moveObserver) Moved(any) { o.moved() }

func (*moveObserver) HostClosed(any) {}
