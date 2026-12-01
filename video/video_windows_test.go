package video

import (
	"bytes"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"testing/synctest"
	"time"

	"github.com/myparsleycat/fairy"
)

// A file too large for memory must play from one temporary copy shared by its
// Videos, which leaves its folder free to be renamed and is removed
// copyLinger after the last release.
func TestCopySourceSharesLargeFileCopy(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMP", temp)
	synctest.Test(t, func(t *testing.T) {
		dir := filepath.Join(t.TempDir(), "mod")
		if err := os.Mkdir(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, "preview.mp4")
		f, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = f.Truncate(memoryLimit + 1)
		if cerr := f.Close(); err == nil {
			err = cerr
		}
		if err != nil {
			t.Fatal(err)
		}

		var acquired, released int
		acquire := func(_ context.Context, paths ...string) (func(), error) {
			acquired++
			if len(paths) != 2 || paths[0] != path || filepath.Dir(paths[1]) != filepath.Clean(os.TempDir()) {
				t.Fatalf("disk copy paths = %q", paths)
			}
			return func() { released++ }, nil
		}
		first, err := copySource(context.Background(), path, acquire)
		if err != nil {
			t.Fatal(err)
		}
		if first.mem != nil || first.tmp == nil {
			t.Fatalf("copySource = %+v, want a temporary copy", first)
		}
		if filepath.Ext(first.tmp.path) != ".mp4" {
			t.Fatalf("copy %s does not keep the extension", first.tmp.path)
		}
		second, err := copySource(context.Background(), path, acquire)
		if err != nil {
			t.Fatal(err)
		}
		if second.tmp != first.tmp {
			t.Fatalf("second copy %+v, want the shared %s", second.tmp, first.tmp.path)
		}
		if err := os.Rename(dir, dir+" renamed"); err != nil {
			t.Fatalf("rename after copy: %v", err)
		}

		first.release()
		second.release()
		synctest.Sleep(copyLinger - time.Second)
		if _, err := os.Stat(first.tmp.path); err != nil {
			t.Fatalf("copy before copyLinger ends: %v", err)
		}
		synctest.Sleep(time.Second)
		if _, err := os.Stat(first.tmp.path); !errors.Is(err, fs.ErrNotExist) {
			t.Fatalf("copy after copyLinger: %v", err)
		}
		if acquired != 1 || released != 1 {
			t.Fatalf("I/O slots acquired = %d, released = %d", acquired, released)
		}
	})
}

func TestCopySourceWaitsWithoutOpeningOriginal(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "mod")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "preview.mp4")
	if err := os.WriteFile(path, []byte("preview"), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	called := false
	acquire := func(ctx context.Context, paths ...string) (func(), error) {
		called = true
		if !slices.Equal(paths, []string{path}) {
			t.Fatalf("memory copy paths = %q", paths)
		}
		if err := os.Rename(dir, dir+" renamed"); err != nil {
			t.Fatalf("rename while waiting for I/O: %v", err)
		}
		cancel()
		return nil, ctx.Err()
	}
	_, err := copySource(ctx, path, acquire)
	if !called || !errors.Is(err, context.Canceled) {
		t.Fatalf("copy while waiting = %v, callback invoked = %v", err, called)
	}
}

func TestCopySourceAcceptsNilRelease(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.mp4")
	if err := os.WriteFile(path, []byte("preview"), 0o600); err != nil {
		t.Fatal(err)
	}
	called := false
	copied, err := copySource(t.Context(), path, func(context.Context, ...string) (func(), error) {
		called = true
		return nil, nil
	})
	defer copied.release()
	if err != nil {
		t.Fatal(err)
	}
	if !called || copied.mem == nil {
		t.Fatalf("I/O callback invoked = %v, memory copy present = %v", called, copied.mem != nil)
	}
}

func TestCopySourceReleasesMemoryGateBeforeDiskFallback(t *testing.T) {
	path := filepath.Join(t.TempDir(), "preview.mp4")
	if err := os.WriteFile(path, []byte("preview"), 0o600); err != nil {
		t.Fatal(err)
	}
	var acquired, released int
	diskUnavailable := errors.New("injected disk acquisition failure")
	acquire := func(_ context.Context, paths ...string) (func(), error) {
		if acquired != released {
			t.Fatal("previous I/O slot was not released")
		}
		acquired++
		switch acquired {
		case 1:
			if !slices.Equal(paths, []string{path}) {
				t.Fatalf("memory copy paths = %q", paths)
			}
			if err := os.Truncate(path, memoryLimit+1); err != nil {
				t.Fatal(err)
			}
		case 2:
			if len(paths) != 2 || paths[0] != path || filepath.Dir(paths[1]) != filepath.Clean(os.TempDir()) {
				t.Fatalf("disk copy paths = %q", paths)
			}
			return nil, diskUnavailable
		default:
			t.Fatalf("unexpected acquisition %d", acquired)
		}
		return func() { released++ }, nil
	}
	_, err := copySource(t.Context(), path, acquire)
	if !errors.Is(err, diskUnavailable) || acquired != 2 || released != 1 {
		t.Fatalf("I/O slots acquired = %d, released = %d, copy error = %v", acquired, released, err)
	}
}

func TestCopyToTempRemovesPartialCopyWhenCanceled(t *testing.T) {
	temp := t.TempDir()
	t.Setenv("TMP", temp)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := copyToTemp(ctx, bytes.NewReader(make([]byte, 1<<20)), ".mp4"); !errors.Is(err, context.Canceled) {
		t.Fatalf("copyToTemp = %v, want context.Canceled", err)
	}
	if names, _ := filepath.Glob(filepath.Join(temp, tempPattern)); len(names) != 0 {
		t.Fatalf("partial copies left: %v", names)
	}
}

// A slow video must sleep until shortly before its next frame, ignore a
// dropped frame and a loop, and poll every refresh once a frame is late.
func TestVideoPacerWakesBeforeNextFrame(t *testing.T) {
	const step = 41_708_333 * time.Nanosecond // 23.976 fps
	var p videoPacer
	now := time.Unix(0, 0)
	pts := func(d time.Duration) int64 { return int64(d / 100) }
	for i := range 3 {
		p.frame(pts(time.Duration(i) * step))
	}
	if p.interval != step/100*100 {
		t.Fatalf("interval %v, want %v", p.interval, step)
	}
	p.frame(pts(4 * step)) // frame 3 was dropped
	p.frame(pts(0))        // the video looped
	if p.interval != step/100*100 {
		t.Fatalf("interval after a drop and a loop %v, want %v", p.interval, step)
	}

	at, ok := p.wake(now, true, 10*time.Millisecond)
	if want := now.Add(p.interval - 10*time.Millisecond - videoWakeEarly); !ok || !at.Equal(want) {
		t.Fatalf("wake after a new frame = %v, %v; want %v", at, ok, want)
	}
	if again, ok := p.wake(now.Add(5*time.Millisecond), false, 0); !ok || !again.Equal(at) {
		t.Fatalf("an unrelated paint moved the wake-up to %v, %v", again, ok)
	}
	if _, ok := p.wake(at, false, 0); ok {
		t.Fatal("a wake-up without its frame did not poll")
	}

	var fast videoPacer
	for i := range 4 {
		fast.frame(pts(time.Duration(i) * time.Second / 60))
	}
	if _, ok := fast.wake(now, true, 0); ok {
		t.Fatal("60 fps video was not polled every refresh")
	}
}

func TestViewOfNilDrawsNothing(t *testing.T) {
	if _, err := fairy.RenderImage(View(nil).W(8).H(8), 8, 8, 1); err != nil {
		t.Fatal(err)
	}
}
