package mf

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
	"unsafe"

	"github.com/myparsleycat/fairy/internal/render"
)

// A clip played from a stream must leave its folder free to be renamed, and a
// second engine must load the same stream, as a restart after device loss does.
func TestSourceStreamLeavesFolderRenamable(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("testdata", "clip.mp4"))
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(t.TempDir(), "mod")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "preview.mp4")
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	stream, err := ReadStream(f, len(data))
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(stream.Release)

	dev, err := render.AcquireDevice()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(dev.Release)

	loadStream(t, dev.Dev.P, stream, path)
	if err := os.Rename(dir, dir+" renamed"); err != nil {
		t.Fatalf("rename while loaded: %v", err)
	}
	loadStream(t, dev.Dev.P, stream, path)

	if _, err := ReadStream(bytes.NewReader(data), len(data)-1); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("ReadStream past its limit: %v, want ErrTooLarge", err)
	}
}

// loadStream plays s on a new engine and waits for its metadata. The engine
// stays alive until the test ends.
func loadStream(t *testing.T, device unsafe.Pointer, s *Stream, url string) {
	t.Helper()
	events := make(chan uint32, 64)
	eng, err := NewEngine(device, func(event uint32, _ uintptr, _ uint32) {
		select {
		case events <- event:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(eng.Release)
	if err := eng.SetSourceStream(s, url); err != nil {
		t.Fatal(err)
	}
	timeout := time.After(10 * time.Second)
	for loaded := false; !loaded; {
		select {
		case event := <-events:
			switch event {
			case EventLoadedMetadata:
				loaded = true
			case EventError:
				code, hr := eng.Error()
				t.Fatalf("media engine error %d (%v)", code, hr)
			}
		case <-timeout:
			t.Fatal("metadata did not load")
		}
	}
	if w, h := eng.VideoSize(); w != 16 || h != 16 {
		t.Fatalf("video size %dx%d, want 16x16", w, h)
	}
}
