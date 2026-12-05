package kit

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/myparsleycat/fairy"
	"github.com/myparsleycat/fairy/motion"
)

// LoaderStatus is what a LatticeLoader shows.
type LoaderStatus uint8

const (
	LoaderWorking LoaderStatus = iota
	LoaderDone
	LoaderFailed
)

// LatticePattern is the order in which a LatticeLoader lights its cells. The
// Lattice functions return a new one on each call, so changing it leaves the
// patterns of other loaders as they are.
type LatticePattern struct {
	// Cells holds the step at which each cell lights, row by row. Up to 9
	// cells make a 3×3 grid and up to 16 a 4×4 grid; missing cells and
	// negative steps are holes, which stay dim.
	Cells []int
	// Loop is the length of a cycle in steps; 0 means the last step plus 4.2.
	Loop float32
	// Scale multiplies the step duration; 0 means 1.
	Scale float32
	// Lit is the fraction of a cycle each cell stays lit, at most 1; 0 means
	// 0.62.
	Lit float32
}

// LatticeArrow sweeps a 3×3 grid from left to right in a chevron.
func LatticeArrow() LatticePattern {
	return LatticePattern{Cells: []int{1, 2, 3, 0, 1, 2, 1, 2, 3}, Loop: 7.2, Scale: 1}
}

// LatticeDots lights the columns of a 3×3 grid from left to right.
func LatticeDots() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 0, 1, 2, 0, 1, 2}, Loop: 3, Scale: 2.4}
}

// LatticeRipple spreads from the center of a 3×3 grid to its corners.
func LatticeRipple() LatticePattern {
	return LatticePattern{Cells: []int{2, 1, 2, 1, 0, 1, 2, 1, 2}, Loop: 4.8, Scale: 1.5}
}

// LatticeSpiral circles the edge of a 3×3 grid clockwise, then lights the center.
func LatticeSpiral() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 7, 8, 3, 6, 5, 4}, Loop: 9, Scale: 1.2, Lit: 0.35}
}

// LatticeOrbit circles the edge of a 3×3 grid clockwise; the center stays dark.
func LatticeOrbit() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 7, -1, 3, 6, 5, 4}, Loop: 8, Scale: 1.2}
}

// LatticeSnake runs through the rows of a 3×3 grid, alternating direction.
func LatticeSnake() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 5, 4, 3, 6, 7, 8}, Loop: 9, Scale: 1, Lit: 0.35}
}

// LatticeOrbit4 circles the edge of a 4×4 grid clockwise; the inner cells stay dark.
func LatticeOrbit4() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 3, 11, -1, -1, 4, 10, -1, -1, 5, 9, 8, 7, 6}, Loop: 6, Scale: 1.2, Lit: 0.45}
}

// LatticeSnake4 runs through the rows of a 4×4 grid, alternating direction.
func LatticeSnake4() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 3, 7, 6, 5, 4, 8, 9, 10, 11, 15, 14, 13, 12}, Loop: 16, Scale: 1, Lit: 0.25}
}

// LatticeSweep crosses a 4×4 grid diagonally from the top-left corner.
func LatticeSweep() LatticePattern {
	return LatticePattern{Cells: []int{0, 1, 2, 3, 1, 2, 3, 4, 2, 3, 4, 5, 3, 4, 5, 6}, Loop: 5, Scale: 1, Lit: 0.45}
}

// LatticeSpin lights the quarters of a 4×4 grid clockwise.
func LatticeSpin() LatticePattern {
	return LatticePattern{Cells: []int{0, 0, 1, 1, 0, 0, 1, 1, 3, 3, 2, 2, 3, 3, 2, 2}, Loop: 4, Scale: 1.6, Lit: 0.35}
}

// LatticeRain runs down the columns of a 4×4 grid, starting each at a different step.
func LatticeRain() LatticePattern {
	return LatticePattern{Cells: []int{0, 2, 1, 3, 1, 3, 2, 4, 2, 4, 3, 5, 3, 5, 4, 6}, Loop: 4, Scale: 1.2, Lit: 0.35}
}

// LatticePulse spreads from the center of a 4×4 grid to its corners.
func LatticePulse() LatticePattern {
	return LatticePattern{Cells: []int{2, 1, 1, 2, 1, 0, 0, 1, 1, 0, 0, 1, 2, 1, 1, 2}, Loop: 2.4, Scale: 2.5, Lit: 0.45}
}

// The cells lit by the check and the cross shown when work ends, per grid side.
var latticeMarks = map[int][2][]int{
	3: {{2, 3, 5, 7}, {0, 2, 4, 6, 8}},
	4: {{7, 8, 10, 13}, {0, 3, 5, 6, 9, 10, 12, 15}},
}

// LatticeLoaderProps configures a LatticeLoader. Zero fields take the
// defaults noted beside them.
type LatticeLoaderProps struct {
	// ID keeps the loader's timer and last mark across builds. It is
	// required: loaders with the same ID, including an empty one, share them.
	ID     string
	Status LoaderStatus
	// Label is shown while working, DoneLabel when done and FailedLabel when
	// failed. DoneLabel and FailedLabel default to Messages.LoaderDone and
	// Messages.LoaderFailed.
	Label       string
	DoneLabel   string
	FailedLabel string
	Pattern     LatticePattern // LatticeOrbit()
	// Square draws cells as rounded squares instead of dots.
	Square      bool
	Color       fairy.Color   // Foreground
	DoneColor   fairy.Color   // Success
	FailedColor fairy.Color   // Destructive
	CellSize    float32       // 6
	Gap         float32       // 2
	FontSize    float32       // Theme.FontSize
	Step        time.Duration // 90ms between steps of the pattern
	IdleOpacity float32       // 0.15, the opacity of unlit cells
	// Glow surrounds lit cells with a blurred halo in GlowColor, which
	// defaults to the cell's color.
	Glow      bool
	GlowColor fairy.Color
	HideTimer bool
	// Elapsed replaces the measured time shown by the timer. The loader
	// measures up to the last frame it drew while working, so pass the time
	// the work took when the loader was off screen or the window minimized as
	// the work ended, or when the loader is first shown already done.
	Elapsed time.Duration
}

type latticeState struct {
	status LoaderStatus
	failed bool      // whether the mark is the cross rather than the check
	start  time.Time // when the cells started, on the paint clock; zero until painted
	ran    time.Duration
	timer  *fairy.Live[string]
}

// advance sets the measured time to now on the paint clock, starting the
// clock at the first call after work began.
func (s *latticeState) advance(now time.Time) {
	if s.start.IsZero() {
		s.start = now
	}
	s.ran = now.Sub(s.start)
}

var (
	latticeInOut = motion.Bezier(1, 0.77, 0, 0.175, 1)
	latticeEase  = motion.Bezier(0.2, 0.25, 0.1, 0.25, 1)
	latticeOut   = motion.Bezier(0.2, 0.23, 1, 0.32, 1)
	latticeLeave = motion.Bezier(0.16, 0.23, 1, 0.32, 1)
)

// LatticeLoader shows work in progress as a grid of cells lit in a pattern,
// a label and the time since it started. When Status leaves LoaderWorking the
// cells turn into a check (LoaderDone) or a cross (LoaderFailed) in
// DoneColor or FailedColor, the label changes and the timer stops. With
// ReducedMotion every cell pulses together. Screen readers announce the label
// and, when the work ends, the time it took unless HideTimer is set.
func LatticeLoader(p LatticeLoaderProps) *fairy.El {
	t := &current
	st := fairy.Local[latticeState]("kit.lattice:" + p.ID)
	if st.timer == nil {
		st.timer = fairy.NewLive("")
	}
	if p.Status != st.status {
		if p.Status == LoaderWorking {
			st.start, st.ran = time.Time{}, 0
		} else {
			st.failed = p.Status == LoaderFailed
		}
		st.status = p.Status
	}

	pat := p.Pattern
	if len(pat.Cells) == 0 {
		pat = LatticeOrbit()
	}
	n := 3
	if len(pat.Cells) > 9 {
		n = 4
	}
	cells := make([]int, n*n)
	for i := range cells {
		cells[i] = -1
		if i < len(pat.Cells) {
			cells[i] = pat.Cells[i]
		}
	}
	loop := positiveOr(pat.Loop, float32(max(0, slices.Max(cells)))+4.2)
	scale := positiveOr(pat.Scale, 1)
	lit := min(positiveOr(pat.Lit, 0.62), 1)

	color := cmp.Or(p.Color, t.Foreground)
	markColor := cmp.Or(p.DoneColor, t.Success)
	if st.failed {
		markColor = cmp.Or(p.FailedColor, t.Destructive)
	}
	glow, markGlow := cmp.Or(p.GlowColor, color), cmp.Or(p.GlowColor, markColor)
	cell := positiveOr(p.CellSize, 6)
	gap := positiveOr(p.Gap, 2)
	fontSize := positiveOr(p.FontSize, t.FontSize)
	step := positiveOr(p.Step, 90*time.Millisecond)
	idle := min(positiveOr(p.IdleOpacity, 0.15), 1)
	radius := max(1, cell/4)
	if !p.Square {
		radius = cell / 2
	}
	working, failed := p.Status == LoaderWorking, p.Status == LoaderFailed

	const tenth = 100 * time.Millisecond
	shown := st.ran / tenth
	if p.Elapsed > 0 {
		shown = (p.Elapsed + tenth/2) / tenth
	}
	if s := latticeTime(shown); st.timer.Get() != s {
		st.timer.Set(s)
	}

	// The halo spreads about two cells past the grid; the canvas reaches over
	// it so its clip does not cut the halo.
	var margin float32
	if p.Glow {
		margin = 2 * cell
	}
	d := step.Seconds() * float64(scale)
	run := fairy.Canvas(func(pt *fairy.Painter) {
		if working {
			now := pt.Now()
			st.advance(now)
			pt.RedrawAt(now.Add(time.Second / 60))
		}
		elapsed, cycle, peak := st.ran.Seconds(), float64(loop)*d, float32(1)
		reduced := fairy.ReducedMotion()
		if reduced {
			cycle, peak = 1.4, 0.7
		}
		for i, unit := range cells {
			x := margin + float32(i%n)*(cell+gap)
			y := margin + float32(i/n)*(cell+gap)
			a := idle * 0.47
			if unit >= 0 {
				delay := float64(unit) * d
				if reduced {
					delay = 0
				}
				a = idle
				if since := elapsed - delay; since >= 0 {
					a = latticeOpacity(float32(math.Mod(since, cycle)/cycle), lit, idle, peak)
				}
				if p.Glow {
					pt.Shadow(x, y, cell, cell, radius, cell*1.2, cell*0.12, alpha(glow, a))
				}
			}
			pt.RoundRect(x, y, cell, cell, radius, alpha(color, a))
		}
	}).Top(-margin).Right(-margin).Bottom(-margin).Left(-margin).Opacity(0).Animate(latticeEase)
	if working {
		run.Opacity(1)
	}

	on := latticeMarks[n][0]
	if st.failed {
		on = latticeMarks[n][1]
	}
	mark := fairy.Col().Gap(gap)
	for r := range n {
		row := fairy.Row().Gap(gap)
		for c := range n {
			fill, a, halo := color, idle, markGlow.Alpha(0)
			if slices.Contains(on, r*n+c) {
				fill, a, halo = markColor, 1, markGlow
			}
			e := fairy.Box().Size(cell, cell).Radius(radius).Fill(fill).Opacity(a).Animate(latticeEase)
			if p.Glow {
				e.Shadow(0, 0, cell*1.2, cell*0.12, halo)
			}
			row.Child(e)
		}
		mark.Child(row)
	}
	if working {
		mark.Opacity(0).Scale(0.9).Animate(latticeLeave).ScaleMotion(latticeLeave)
	} else {
		mark.Opacity(1).Scale(1).Animate(latticeEase).ScaleMotion(latticeOut)
	}

	doneLabel := cmp.Or(p.DoneLabel, Messages.LoaderDone)
	failedLabel := cmp.Or(p.FailedLabel, Messages.LoaderFailed)
	// The new label fades in and the old one goes at once, so that the old
	// one does not cover the timer, which moves as soon as the width changes.
	label := func(s string, active bool) *fairy.El {
		e := fairy.Text(s).NoWrap()
		if active {
			return e.Animate(latticeEase)
		}
		return e.Opacity(0).Animate(motion.Instant).Top(0).Left(0)
	}
	announce := cmp.Or(p.Label, Messages.Working)
	if !working {
		announce = doneLabel
		if failed {
			announce = failedLabel
		}
		if !p.HideTimer {
			announce += " " + st.timer.Get()
		}
	}

	e := fairy.Row(
		fairy.Box(run, mark).Shrink(0).Role(fairy.RoleHidden),
		fairy.Box(
			label(p.Label, working),
			label(doneLabel, !working && !failed),
			label(failedLabel, failed),
		).Medium().Role(fairy.RoleHidden),
	).Align(fairy.Center).Gap(fontSize * 0.625).FontSize(fontSize).LineHeight(fontSize).
		Role(fairy.RoleStatusBar).Label(announce)
	if p.HideTimer {
		return e
	}
	text := func(s string) *fairy.El {
		return fairy.Text(s).NoWrap().Font(t.MonoFont).FontSize(fontSize * 0.875)
	}
	timer := fairy.Box().Role(fairy.RoleHidden)
	live := text("").TextLive(st.timer).Opacity(0.6).Key("text")
	if working && p.Elapsed <= 0 {
		// TextLive keeps the width the text had at this build, and the view
		// may not be built again while the time grows, as inside a Memo, so a
		// hidden row of zeros gives the box the width of the longest time up
		// to 99m 59.9s. The monospaced font draws every character as wide as a
		// zero.
		sizer := strings.Repeat("0", max(len("00m 00.0s"), len(st.timer.Get())+1))
		timer.Child(text(sizer).Opacity(0).Key("sizer"))
		// The timer keeps its own clock, so it runs while the grid is out of
		// view. The clock comes before the text so that it updates the text
		// before the text is drawn.
		timer.Child(fairy.Canvas(func(pt *fairy.Painter) {
			now := pt.Now()
			st.advance(now)
			if s := latticeTime(st.ran / tenth); st.timer.Get() != s {
				st.timer.Set(s)
			}
			pt.RedrawAt(now.Add(tenth - st.ran%tenth))
		}).Inset(0).Key("clock"))
		live.Top(0).Left(0)
	}
	return e.Child(timer.Child(live))
}

// latticeOpacity returns a cell's opacity at phase (0 to 1) of its cycle: it
// rises from idle to peak, holds, and falls back by lit, then rests.
func latticeOpacity(phase, lit, idle, peak float32) float32 {
	rise, hold := lit*18/62, lit*42/62
	switch {
	case phase < rise:
		y, _ := latticeInOut.BezierAt(phase / rise)
		return idle + (peak-idle)*y
	case phase < hold:
		return peak
	case phase < lit:
		y, _ := latticeInOut.BezierAt((phase - hold) / (lit - hold))
		return peak - (peak-idle)*y
	}
	return idle
}

func positiveOr[T float32 | time.Duration](v, def T) T {
	if v > 0 {
		return v
	}
	return def
}

// latticeTime formats tenths of a second as 4.2s or 1m 3.0s.
func latticeTime(tenths time.Duration) string {
	if tenths < 600 {
		return fmt.Sprintf("%d.%ds", tenths/10, tenths%10)
	}
	return fmt.Sprintf("%dm %d.%ds", tenths/600, tenths%600/10, tenths%10)
}
