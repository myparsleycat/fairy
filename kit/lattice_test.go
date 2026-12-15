package kit

import (
	"testing"
	"time"

	"github.com/myparsleycat/fairy"
)

func allLatticeStates() []LatticeState {
	return []LatticeState{
		LatticeIdle,
		LatticeQueued,
		LatticeWorking,
		LatticeUploading,
		LatticeDownloading,
		LatticeSyncing,
		LatticeConnecting,
		LatticeScanning,
		LatticeStreaming,
		LatticePaused,
		LatticeAttention,
		LatticeDone,
		LatticeWarning,
		LatticeFailed,
		LatticeCanceled,
		LatticeOnline,
		LatticeOffline,
	}
}

func TestLatticeGridSize(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		grid int
		pat  LatticePattern
		want int
	}{
		{name: "empty defaults to 3", want: 3},
		{name: "infer 3 from 9 cells", pat: LatticeOrbit(), want: 3},
		{name: "infer 4 from 16 cells", pat: LatticeOrbit4(), want: 4},
		{name: "infer 5 from 25 cells", pat: LatticeOrbit5(), want: 5},
		{name: "infer 7 from 49 cells", pat: LatticeOrbitN(7), want: 7},
		{name: "infer 10 from 100 cells", pat: LatticeOrbitN(10), want: 10},
		{name: "explicit grid overrides pattern", grid: 10, pat: LatticeOrbit(), want: 10},
		{name: "out of range grid falls back to inference", grid: 12, pat: LatticeSweepN(8), want: 8},
		{name: "oversized pattern clamps to 10", pat: LatticePattern{Cells: make([]int, 144)}, want: 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := latticeGridSize(tt.grid, tt.pat); got != tt.want {
				t.Errorf("latticeGridSize(%d, len=%d) = %d, want %d", tt.grid, len(tt.pat.Cells), got, tt.want)
			}
		})
	}
}

func TestLatticeMetricsSize(t *testing.T) {
	t.Parallel()

	for n := minLatticeGrid; n <= maxLatticeGrid; n++ {
		for _, size := range []float32{float32(n), 16, 22, 48} {
			if size < float32(n) {
				continue
			}
			for _, reqGap := range []float32{0, 2} {
				cell, gap := latticeMetrics(n, size, 0, reqGap)
				if cell < 1 || gap < 0 {
					t.Errorf("grid %d size %v reqGap %v: invalid metrics cell=%v gap=%v", n, size, reqGap, cell, gap)
				}
				got := float32(n)*cell + float32(n-1)*gap
				if diff := got - size; diff < -0.01 || diff > 0.01 {
					t.Errorf("grid %d size %v reqGap %v: outer=%v (cell=%v gap=%v), want %v", n, size, reqGap, got, cell, gap, size)
				}
			}
		}
	}

	// Below the 1px-per-cell minimum (size < n), metrics clamp to cell=1, gap=0
	// even when an explicit Gap is provided.
	for _, reqGap := range []float32{0, 2} {
		if cell, gap := latticeMetrics(10, 6, 0, reqGap); cell != 1 || gap != 0 {
			t.Errorf("grid 10 size 6 reqGap %v: got cell=%v gap=%v, want 1, 0", reqGap, cell, gap)
		}
	}

	// Explicit CellSize takes precedence over Size.
	cell, gap := latticeMetrics(10, 48, 5, 0)
	if cell != 5 || gap != 2 {
		t.Errorf("explicit CellSize=5: got cell=%v gap=%v, want 5, 2", cell, gap)
	}
}

func TestLatticeRainNUniqueColumnStarts(t *testing.T) {
	t.Parallel()

	for n := minLatticeGrid; n <= maxLatticeGrid; n++ {
		pat := LatticeRainN(n)
		seen := make(map[int]bool, n)
		for c := range n {
			start := pat.Cells[c]
			if start < 0 || start >= n {
				t.Errorf("LatticeRainN(%d) col %d start = %d, want in [0, %d)", n, c, start, n)
			}
			if seen[start] {
				t.Errorf("LatticeRainN(%d) col %d duplicates start step %d (row0=%v)", n, c, start, pat.Cells[:n])
			}
			seen[start] = true
		}
		if pat.Loop < float32(n) {
			t.Errorf("LatticeRainN(%d) Loop = %v, want >= %d so columns do not alias", n, pat.Loop, n)
		}
	}
}

func TestLatticeStatusVisualContracts(t *testing.T) {
	t.Parallel()

	for _, status := range allLatticeStates() {
		spec := latticeSpec(status)
		for n := minLatticeGrid; n <= maxLatticeGrid; n++ {
			count := n * n
			if spec.visual == latticeModePattern {
				pat := latticeStatusPattern(status, n)
				if len(pat.Cells) != count {
					t.Errorf("status %d grid %d: pattern len = %d, want %d", status, n, len(pat.Cells), count)
				}
				active := 0
				for _, step := range pat.Cells {
					if step >= 0 {
						active++
					}
				}
				if active == 0 {
					t.Errorf("status %d grid %d: pattern has no lit cells", status, n)
				}
				continue
			}

			mask := latticeStatusMask(status, n)
			if mask.isZero() {
				t.Errorf("status %d grid %d: empty mark mask", status, n)
			}
			for i := count; i < maxLatticeCells; i++ {
				if mask.has(i) {
					t.Errorf("status %d grid %d: mark mask has bit %d outside %d cells", status, n, i, count)
					break
				}
			}
		}
	}

	for n := minLatticeGrid; n <= maxLatticeGrid; n++ {
		count := n * n
		for name, pat := range map[string]LatticePattern{
			"orbit":  LatticeOrbitN(n),
			"snake":  LatticeSnakeN(n),
			"sweep":  LatticeSweepN(n),
			"ripple": LatticeRippleN(n),
			"radar":  LatticeRadarN(n),
			"rain":   LatticeRainN(n),
		} {
			if len(pat.Cells) != count {
				t.Errorf("%s(%d): len=%d, want %d", name, n, len(pat.Cells), count)
			}
		}
	}
}

func TestLatticeLocalizedLabels(t *testing.T) {
	locales := []struct {
		name string
		s    Strings
	}{
		{"en", EnglishStrings},
		{"ko", KoreanStrings},
		{"ja", JapaneseStrings},
		{"zh", ChineseStrings},
	}
	prev := Messages
	t.Cleanup(func() { Messages = prev })

	for _, loc := range locales {
		Messages = loc.s
		for _, status := range allLatticeStates() {
			if got := latticeDefaultLabel(status); got == "" {
				t.Errorf("locale %s status %d: empty default label", loc.name, status)
			}
		}
	}
}

func TestLatticeStateTimerAndMorph(t *testing.T) {
	t.Parallel()

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	var st latticeState

	// Start working and accumulate 2s.
	st.transition(LatticeWorking, 5, false, t0)
	st.advance(t0.Add(2 * time.Second))
	st.hasLast = true
	if st.ran != 2*time.Second {
		t.Fatalf("after 2s working: ran = %v, want 2s", st.ran)
	}

	// Chaining active phases keeps accumulating without reset.
	st.transition(LatticeUploading, 5, false, t0.Add(3*time.Second))
	if !st.morphActive {
		t.Errorf("expected morphActive on same-grid status change")
	}
	if st.ran != 3*time.Second {
		t.Fatalf("after chained upload: ran = %v, want 3s", st.ran)
	}

	// Pausing preserves accumulated duration and excludes paused wall time on resume.
	st.transition(LatticePaused, 5, false, t0.Add(3*time.Second))
	if st.ran != 3*time.Second {
		t.Fatalf("while paused: ran = %v, want 3s", st.ran)
	}
	st.transition(LatticeUploading, 5, false, t0.Add(10*time.Second))
	st.advance(t0.Add(11500 * time.Millisecond))
	if st.ran != 4500*time.Millisecond {
		t.Fatalf("after pause/resume: ran = %v, want 4.5s", st.ran)
	}

	// Terminal status freezes ran; starting new work afterward resets to 0.
	st.transition(LatticeDone, 5, false, t0.Add(11500*time.Millisecond))
	if st.ran != 4500*time.Millisecond {
		t.Fatalf("when done: ran = %v, want 4.5s", st.ran)
	}
	st.transition(LatticeDownloading, 5, false, t0.Add(15*time.Second))
	if st.ran != 0 || st.base != 0 {
		t.Fatalf("new work after Done: ran=%v base=%v, want 0", st.ran, st.base)
	}

	// Changing grid size or enabling reduced motion disables cell morphing.
	st.transition(LatticePaused, 3, false, t0.Add(16*time.Second))
	if st.morphActive {
		t.Errorf("expected morphActive=false when grid size changes")
	}
	st.hasLast = true
	st.transition(LatticeDone, 3, true, t0.Add(17*time.Second))
	if st.morphActive {
		t.Errorf("expected morphActive=false with reduced motion")
	}
}

func TestLatticeProgressCellOrder(t *testing.T) {
	t.Parallel()

	// Uploading fills from the bottom row upward; Downloading fills top-down.
	if got := latticeProgressCell(LatticeUploading, 5, 0); got != 20 {
		t.Errorf("uploading rank 0 on 5x5 = %d, want 20 (bottom-left)", got)
	}
	if got := latticeProgressCell(LatticeUploading, 5, 24); got != 4 {
		t.Errorf("uploading rank 24 on 5x5 = %d, want 4 (top-right)", got)
	}
	if got := latticeProgressCell(LatticeUploading, 10, 0); got != 90 {
		t.Errorf("uploading rank 0 on 10x10 = %d, want 90 (bottom-left)", got)
	}
	if got := latticeProgressCell(LatticeUploading, 10, 99); got != 9 {
		t.Errorf("uploading rank 99 on 10x10 = %d, want 9 (top-right)", got)
	}
	if got := latticeProgressCell(LatticeDownloading, 5, 0); got != 0 {
		t.Errorf("downloading rank 0 on 5x5 = %d, want 0 (top-left)", got)
	}
	if got := latticeProgressCell(LatticeDownloading, 10, 99); got != 99 {
		t.Errorf("downloading rank 99 on 10x10 = %d, want 99 (bottom-right)", got)
	}
}

func TestLatticeStatusTimerSettlesWithoutRedraw(t *testing.T) {
	t.Parallel()

	t0 := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	// Start uploading at t0 without any intermediate advance() calls (as when
	// HideTimer=true with Progress=1 or ReducedMotion stops redraws), then
	// complete 5s later.
	var st latticeState
	st.transition(LatticeUploading, 5, false, t0)
	st.transition(LatticeDone, 5, false, t0.Add(5*time.Second))
	if st.ran != 5*time.Second {
		t.Fatalf("after 5s without redraw: ran = %v, want 5s", st.ran)
	}

	// Same-status rebuild (e.g. unhiding the timer mid-work) settles ran up to now,
	// and pause/resume without intermediate paints counts only active time.
	var st2 latticeState
	st2.transition(LatticeDownloading, 5, true, t0)
	st2.transition(LatticeDownloading, 5, true, t0.Add(2*time.Second))
	if st2.ran != 2*time.Second {
		t.Fatalf("same-status rebuild after 2s: ran = %v, want 2s", st2.ran)
	}
	st2.transition(LatticePaused, 5, true, t0.Add(3*time.Second))
	if st2.ran != 3*time.Second {
		t.Fatalf("paused after 3s: ran = %v, want 3s", st2.ran)
	}
	st2.transition(LatticeDownloading, 5, true, t0.Add(10*time.Second))
	st2.transition(LatticeDone, 5, true, t0.Add(11500*time.Millisecond))
	if st2.ran != 4500*time.Millisecond {
		t.Fatalf("after pause/resume without redraw: ran = %v, want 4.5s", st2.ran)
	}
}

func TestLatticeStatusRender(t *testing.T) {
	cases := []LatticeStatusProps{
		{ID: "render-3-work", Status: LatticeWorking, Grid: 3},
		{ID: "render-4-pause", Status: LatticePaused, Grid: 4, Square: true, Glow: true},
		{ID: "render-5-upload", Status: LatticeUploading, Grid: 5, Progress: 0.6},
		{ID: "render-5-warn", Status: LatticeWarning, Grid: 5, HideLabel: true, HideTimer: true},
		{ID: "render-5-radar", Status: LatticeScanning, Pattern: LatticeRadar5(), Elapsed: 1200 * time.Millisecond},
		{ID: "render-8-attention", Status: LatticeAttention, Grid: 8, Size: 38, Glow: true},
		{ID: "render-10-upload", Status: LatticeUploading, Grid: 10, Progress: 0.73, Glow: true},
		{ID: "render-10-done", Status: LatticeDone, Grid: 10, Size: 48, HideLabel: true, HideTimer: true},
	}
	for _, p := range cases {
		t.Run(p.ID, func(t *testing.T) {
			img, err := fairy.RenderImage(LatticeStatus(p), 260, 72, 1)
			if err != nil {
				t.Fatal(err)
			}
			drawn := false
			b := img.Bounds()
			for y := b.Min.Y; y < b.Max.Y && !drawn; y++ {
				for x := b.Min.X; x < b.Max.X; x++ {
					if img.NRGBAAt(x, y).A > 0 {
						drawn = true
						break
					}
				}
			}
			if !drawn {
				t.Fatalf("LatticeStatus(%+v) drew no opaque pixels", p)
			}
		})
	}
}
