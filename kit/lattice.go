package kit

import (
	"cmp"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/myparsleycat/fairy"
	"github.com/myparsleycat/fairy/motion"
)

// LatticeState is the status a LatticeStatus displays.
type LatticeState uint8

const (
	LatticeIdle LatticeState = iota
	LatticeQueued
	LatticeWorking
	LatticeUploading
	LatticeDownloading
	LatticeSyncing
	LatticeConnecting
	LatticeScanning
	LatticeStreaming
	LatticePaused
	LatticeAttention
	LatticeDone
	LatticeWarning
	LatticeFailed
	LatticeCanceled
	LatticeOnline
	LatticeOffline
)

// LatticePattern is the order in which a LatticeStatus lights its cells while
// animating. The Lattice* functions return a fresh copy on each call.
type LatticePattern struct {
	// Cells holds the step at which each cell lights, row by row. Grid side is
	// inferred from len(Cells) in 3..10 (up to 9 → 3×3, ..., up to 100 → 10×10);
	// missing cells and negative steps are holes, which stay dim.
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

// LatticeOrbit5 circles the edge of a 5×5 grid clockwise; the inner 3×3 stays dark.
func LatticeOrbit5() LatticePattern {
	return LatticePattern{
		Cells: []int{
			0, 1, 2, 3, 4,
			15, -1, -1, -1, 5,
			14, -1, -1, -1, 6,
			13, -1, -1, -1, 7,
			12, 11, 10, 9, 8,
		},
		Loop:  8,
		Scale: 0.9,
		Lit:   0.45,
	}
}

// LatticeSnake5 runs through the rows of a 5×5 grid, alternating direction.
func LatticeSnake5() LatticePattern {
	return LatticePattern{
		Cells: []int{
			0, 1, 2, 3, 4,
			9, 8, 7, 6, 5,
			10, 11, 12, 13, 14,
			19, 18, 17, 16, 15,
			20, 21, 22, 23, 24,
		},
		Loop:  25,
		Scale: 0.75,
		Lit:   0.25,
	}
}

// LatticeSweep5 crosses a 5×5 grid diagonally from the top-left corner.
func LatticeSweep5() LatticePattern {
	return LatticePattern{
		Cells: []int{
			0, 1, 2, 3, 4,
			1, 2, 3, 4, 5,
			2, 3, 4, 5, 6,
			3, 4, 5, 6, 7,
			4, 5, 6, 7, 8,
		},
		Loop:  7,
		Scale: 0.9,
		Lit:   0.45,
	}
}

// LatticeRipple5 spreads from the center of a 5×5 grid to its corners.
func LatticeRipple5() LatticePattern {
	return LatticePattern{
		Cells: []int{
			4, 3, 2, 3, 4,
			3, 2, 1, 2, 3,
			2, 1, 0, 1, 2,
			3, 2, 1, 2, 3,
			4, 3, 2, 3, 4,
		},
		Loop:  4.8,
		Scale: 1.4,
		Lit:   0.45,
	}
}

// LatticeRadar5 sweeps a 5×5 grid clockwise around its center.
func LatticeRadar5() LatticePattern {
	return latticeRadarPattern(5, 12)
}

// LatticeRain5 runs down the columns of a 5×5 grid, starting each at a different step.
func LatticeRain5() LatticePattern {
	return LatticePattern{
		Cells: []int{
			0, 3, 1, 4, 2,
			1, 4, 2, 5, 3,
			2, 5, 3, 6, 4,
			3, 6, 4, 7, 5,
			4, 7, 5, 8, 6,
		},
		Loop:  5,
		Scale: 1,
		Lit:   0.35,
	}
}

// LatticeOrbitN circles the outer edge of an n×n grid (clamped to 3..10)
// clockwise; the interior stays dark.
func LatticeOrbitN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 3:
		return LatticeOrbit()
	case 4:
		return LatticeOrbit4()
	case 5:
		return LatticeOrbit5()
	}
	cells := make([]int, n*n)
	for i := range cells {
		cells[i] = -1
	}
	step := 0
	for c := range n {
		cells[c] = step
		step++
	}
	for r := 1; r < n; r++ {
		cells[r*n+n-1] = step
		step++
	}
	for c := n - 2; c >= 0; c-- {
		cells[(n-1)*n+c] = step
		step++
	}
	for r := n - 2; r >= 1; r-- {
		cells[r*n] = step
		step++
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(step) / 2,
		Scale: max(0.45, 14/float32(step)),
		Lit:   0.45,
	}
}

// LatticeSnakeN runs through the rows of an n×n grid (clamped to 3..10),
// alternating direction.
func LatticeSnakeN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 3:
		return LatticeSnake()
	case 4:
		return LatticeSnake4()
	case 5:
		return LatticeSnake5()
	}
	cells := make([]int, n*n)
	for r := range n {
		for c := range n {
			col := c
			if r%2 == 1 {
				col = n - 1 - c
			}
			cells[r*n+col] = r*n + c
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(n * n),
		Scale: max(0.35, 18/float32(n*n)),
		Lit:   0.25,
	}
}

// LatticeSweepN crosses an n×n grid (clamped to 3..10) diagonally from the
// top-left corner.
func LatticeSweepN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 4:
		return LatticeSweep()
	case 5:
		return LatticeSweep5()
	}
	cells := make([]int, n*n)
	for r := range n {
		for c := range n {
			cells[r*n+c] = r + c
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(2*n - 2),
		Scale: max(0.55, 4.5/float32(n)),
		Lit:   0.45,
	}
}

// LatticeRippleN spreads radially from the center of an n×n grid (clamped to
// 3..10) to its corners.
func LatticeRippleN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 3:
		return LatticeRipple()
	case 4:
		return LatticePulse()
	case 5:
		return LatticeRipple5()
	}
	cells := make([]int, n*n)
	center := float64(n-1) / 2
	maxDist := 0
	for r := range n {
		for c := range n {
			d := int(math.Round(math.Hypot(float64(c)-center, float64(r)-center)))
			cells[r*n+c] = d
			if d > maxDist {
				maxDist = d
			}
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(maxDist) + 2.5,
		Scale: max(0.75, 5.5/float32(n)),
		Lit:   0.45,
	}
}

// LatticeRadarN sweeps an n×n grid (clamped to 3..10) clockwise around its
// center.
func LatticeRadarN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 3:
		return latticeRadarPattern(3, 8)
	case 4:
		return LatticeSpin()
	case 5:
		return LatticeRadar5()
	}
	return latticeRadarPattern(n, 16)
}

// LatticeRainN runs down the columns of an n×n grid (clamped to 3..10),
// starting each column at a distinct step in 0..n-1.
func LatticeRainN(n int) LatticePattern {
	n = clampLatticeGrid(n)
	switch n {
	case 4:
		return LatticeRain()
	case 5:
		return LatticeRain5()
	}
	cells := make([]int, n*n)
	for c := range n {
		offset := latticeRainOffset(n, c)
		for r := range n {
			cells[r*n+c] = offset + r
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(n) + 1.5,
		Scale: max(0.55, 4.8/float32(n)),
		Lit:   0.35,
	}
}

func latticeRainOffset(n, c int) int {
	switch n {
	case 3:
		return (c * 2) % 3
	case 6:
		return [6]int{0, 3, 1, 5, 2, 4}[c]
	case 9:
		return (c * 4) % 9
	default:
		// 7, 8 and 10 are coprime with 3, giving a full-period permutation of 0..n-1.
		return (c * 3) % n
	}
}

// LatticeStatusProps configures a LatticeStatus. Zero fields take the defaults
// noted beside them.
type LatticeStatusProps struct {
	// ID keeps the status's timer and cell transition state across builds. It
	// is required: components with the same ID, including an empty one, share
	// them.
	ID     string
	Status LatticeState
	// Label overrides the default text for Status from Messages.
	Label string
	// HideLabel hides the visible text while keeping the status announced to
	// screen readers.
	HideLabel bool
	// Grid selects the grid side in 3..10. Zero infers the side from Pattern
	// (up to 9 → 3, ..., up to 100 → 10), defaulting to 3 when Pattern is empty.
	Grid int
	// Pattern overrides the animated pattern used by active statuses.
	Pattern LatticePattern
	// Progress, when positive, switches active work/transfer statuses to a
	// determinate fill in [0, 1] across the grid cells.
	Progress float64
	// Square draws cells as rounded squares instead of dots.
	Square bool
	// Color overrides the status's default theme color.
	Color fairy.Color
	// Size sets the target outer side of the grid in pixels when CellSize is
	// zero, distributing CellSize and Gap automatically (clamped to at least
	// 1px per cell with 0px gap when Size is smaller than Grid).
	Size float32
	// CellSize and Gap override the grid's cell dimensions. When both Size and
	// CellSize are zero, 3×3..5×5 keep a uniform ~22px inline footprint (6/2,
	// 4/2, 3/2) and 6×6..10×10 stay at readable 3px cells with 2px gaps.
	CellSize    float32
	Gap         float32
	FontSize    float32       // Theme.FontSize
	Step        time.Duration // 90ms between steps of an animated pattern
	IdleOpacity float32       // 0.15, the opacity of unlit cells
	// Glow surrounds lit cells with a blurred halo in GlowColor, which
	// defaults to each cell's color.
	Glow      bool
	GlowColor fairy.Color
	HideTimer bool
	// Elapsed replaces the measured time shown by the timer, for example when
	// a status is first shown already finished or reports a server-side
	// duration.
	Elapsed time.Duration
}

type latticeVisualMode uint8

const (
	latticeModeStatic latticeVisualMode = iota
	latticeModeBreath
	latticeModePattern
)

type latticeTimerMode uint8

const (
	latticeTimerHidden latticeTimerMode = iota
	latticeTimerRun
	latticeTimerPause
	latticeTimerStop
)

type latticeColorRole uint8

const (
	latticeColorForeground latticeColorRole = iota
	latticeColorMuted
	latticeColorSuccess
	latticeColorWarning
	latticeColorDestructive
)

type latticeStatusSpec struct {
	visual        latticeVisualMode
	timer         latticeTimerMode
	color         latticeColorRole
	allowProgress bool
	staticPeak    float32 // 0 means 1
}

var latticeSpecs = [...]latticeStatusSpec{
	LatticeIdle:        {visual: latticeModeStatic, timer: latticeTimerHidden, color: latticeColorMuted, staticPeak: 0.65},
	LatticeQueued:      {visual: latticeModePattern, timer: latticeTimerHidden, color: latticeColorMuted},
	LatticeWorking:     {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground, allowProgress: true},
	LatticeUploading:   {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground, allowProgress: true},
	LatticeDownloading: {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground, allowProgress: true},
	LatticeSyncing:     {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground, allowProgress: true},
	LatticeConnecting:  {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground},
	LatticeScanning:    {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground, allowProgress: true},
	LatticeStreaming:   {visual: latticeModePattern, timer: latticeTimerRun, color: latticeColorForeground},
	LatticePaused:      {visual: latticeModeStatic, timer: latticeTimerPause, color: latticeColorWarning},
	LatticeAttention:   {visual: latticeModeBreath, timer: latticeTimerPause, color: latticeColorWarning},
	LatticeDone:        {visual: latticeModeStatic, timer: latticeTimerStop, color: latticeColorSuccess},
	LatticeWarning:     {visual: latticeModeStatic, timer: latticeTimerStop, color: latticeColorWarning},
	LatticeFailed:      {visual: latticeModeStatic, timer: latticeTimerStop, color: latticeColorDestructive},
	LatticeCanceled:    {visual: latticeModeStatic, timer: latticeTimerStop, color: latticeColorMuted},
	LatticeOnline:      {visual: latticeModeBreath, timer: latticeTimerHidden, color: latticeColorSuccess},
	LatticeOffline:     {visual: latticeModeStatic, timer: latticeTimerHidden, color: latticeColorMuted},
}

func latticeSpec(s LatticeState) latticeStatusSpec {
	if int(s) < len(latticeSpecs) {
		return latticeSpecs[s]
	}
	return latticeSpecs[LatticeIdle]
}

const (
	minLatticeGrid  = 3
	maxLatticeGrid  = 10
	maxLatticeCells = maxLatticeGrid * maxLatticeGrid
	latticeMorphDur = 200 * time.Millisecond
)

type latticeBits [2]uint64

func (b *latticeBits) set(i int) {
	if i >= 0 && i < maxLatticeCells {
		b[i/64] |= 1 << uint(i%64)
	}
}

func (b latticeBits) has(i int) bool {
	if i < 0 || i >= maxLatticeCells {
		return false
	}
	return b[i/64]&(1<<uint(i%64)) != 0
}

func (b latticeBits) isZero() bool { return b[0] == 0 && b[1] == 0 }

func latticeMask(rows ...string) latticeBits {
	var mask latticeBits
	idx := 0
	for _, row := range rows {
		for i := range len(row) {
			if row[i] == '#' {
				mask.set(idx)
			}
			idx++
		}
	}
	return mask
}

// latticeMarkMasks maps a status to its hand-tuned lit-cell bitmasks for
// [3×3, 4×4, 5×5]. Grids 6×6..10×10 use procedural rasterization.
var latticeMarkMasks = map[LatticeState][3]latticeBits{
	LatticeIdle: {
		latticeMask(
			"...",
			".#.",
			"...",
		),
		latticeMask(
			"....",
			".##.",
			".##.",
			"....",
		),
		latticeMask(
			".....",
			".....",
			"..#..",
			".....",
			".....",
		),
	},
	LatticePaused: {
		latticeMask(
			"#.#",
			"#.#",
			"#.#",
		),
		latticeMask(
			"#..#",
			"#..#",
			"#..#",
			"#..#",
		),
		latticeMask(
			".#.#.",
			".#.#.",
			".#.#.",
			".#.#.",
			".#.#.",
		),
	},
	LatticeAttention: {
		latticeMask(
			".#.",
			"###",
			".#.",
		),
		latticeMask(
			".##.",
			"#..#",
			"#..#",
			".##.",
		),
		latticeMask(
			".###.",
			"...#.",
			"..#..",
			".....",
			"..#..",
		),
	},
	LatticeDone: {
		latticeMask(
			"..#",
			"#.#",
			".#.",
		),
		latticeMask(
			"....",
			"...#",
			"#.#.",
			".#..",
		),
		latticeMask(
			".....",
			"....#",
			"...#.",
			"#.#..",
			".#...",
		),
	},
	LatticeWarning: {
		latticeMask(
			".#.",
			"#.#",
			"###",
		),
		latticeMask(
			".##.",
			".##.",
			"....",
			".##.",
		),
		latticeMask(
			"..#..",
			"..#..",
			"..#..",
			".....",
			"..#..",
		),
	},
	LatticeFailed: {
		latticeMask(
			"#.#",
			".#.",
			"#.#",
		),
		latticeMask(
			"#..#",
			".##.",
			".##.",
			"#..#",
		),
		latticeMask(
			"#...#",
			".#.#.",
			"..#..",
			".#.#.",
			"#...#",
		),
	},
	LatticeCanceled: {
		latticeMask(
			"..#",
			".#.",
			"#..",
		),
		latticeMask(
			"...#",
			"..#.",
			".#..",
			"#...",
		),
		latticeMask(
			"....#",
			"...#.",
			"..#..",
			".#...",
			"#....",
		),
	},
	LatticeOnline: {
		latticeMask(
			"...",
			".#.",
			"...",
		),
		latticeMask(
			"....",
			".##.",
			".##.",
			"....",
		),
		latticeMask(
			".....",
			"..#..",
			".###.",
			"..#..",
			".....",
		),
	},
	LatticeOffline: {
		latticeMask(
			"###",
			"#.#",
			"###",
		),
		latticeMask(
			".##.",
			"#..#",
			"#..#",
			".##.",
		),
		latticeMask(
			".###.",
			"#...#",
			"#...#",
			"#...#",
			".###.",
		),
	},
}

func latticeStatusMask(s LatticeState, n int) latticeBits {
	if n <= 5 {
		masks, ok := latticeMarkMasks[s]
		if !ok {
			return latticeBits{}
		}
		return masks[n-3]
	}
	return latticeProceduralMask(s, n)
}

func latticeProceduralMask(s LatticeState, n int) latticeBits {
	var mask latticeBits
	nf := float64(n)
	center := (nf - 1) / 2
	stroke := 0.62 / nf
	ringStroke := 0.50 / nf

	for r := range n {
		for c := range n {
			u := (float64(c) + 0.5) / nf
			v := (float64(r) + 0.5) / nf
			dist := math.Hypot(u-0.5, v-0.5)
			lit := false

			switch s {
			case LatticeIdle:
				lit = math.Abs(float64(c)-center) <= 0.6 && math.Abs(float64(r)-center) <= 0.6
			case LatticePaused:
				lit = r >= 1 && r <= n-2 && ((u >= 0.18 && u <= 0.39) || (u >= 0.61 && u <= 0.82))
			case LatticeAttention:
				if r <= n-4 {
					qDist := math.Hypot(u-0.5, v-0.29)
					topArc := math.Abs(qDist-0.21) <= ringStroke && (v <= 0.34 || u >= 0.50)
					stem := segDist(u, v, 0.50, 0.49, 0.50, 0.58) <= stroke*0.85
					lit = topArc || stem
				} else if r == n-2 {
					lit = isCenterCol(c, n)
				}
			case LatticeDone:
				d1 := segDist(u, v, 0.14, 0.55, 0.38, 0.79)
				d2 := segDist(u, v, 0.38, 0.79, 0.86, 0.25)
				lit = min(d1, d2) <= stroke
			case LatticeWarning:
				lit = isCenterCol(c, n) && ((r >= 1 && r <= n-4) || r == n-2)
			case LatticeFailed:
				margin := 0
				if n >= 8 {
					margin = 1
				}
				lit = r >= margin && r <= n-1-margin && (r == c || r+c == n-1)
			case LatticeCanceled:
				ring := math.Abs(dist-0.38) <= ringStroke
				slash := dist <= 0.38 && math.Abs(u+v-1)/math.Sqrt2 <= 0.50/nf
				lit = ring || slash
			case LatticeOnline:
				lit = dist <= 0.28
			case LatticeOffline:
				lit = math.Abs(dist-0.38) <= ringStroke
			}

			if lit {
				mask.set(r*n + c)
			}
		}
	}
	return mask
}

func isCenterCol(c, n int) bool {
	if n%2 == 1 {
		return c == n/2
	}
	return c == n/2-1 || c == n/2
}

func segDist(px, py, ax, ay, bx, by float64) float64 {
	dx, dy := bx-ax, by-ay
	l2 := dx*dx + dy*dy
	if l2 == 0 {
		return math.Hypot(px-ax, py-ay)
	}
	t := min(max(((px-ax)*dx+(py-ay)*dy)/l2, 0), 1)
	return math.Hypot(px-(ax+t*dx), py-(ay+t*dy))
}

func latticeStatusPattern(s LatticeState, n int) LatticePattern {
	switch s {
	case LatticeQueued:
		return latticeQueuedPattern(n)
	case LatticeUploading:
		return latticeChevronVerticalPattern(n, true)
	case LatticeDownloading:
		return latticeChevronVerticalPattern(n, false)
	case LatticeSyncing:
		return latticeSyncPattern(n)
	case LatticeConnecting:
		return LatticeRippleN(n)
	case LatticeScanning:
		return LatticeRadarN(n)
	case LatticeStreaming:
		return latticeStreamPattern(n)
	default:
		return LatticeOrbitN(n)
	}
}

func latticeQueuedPattern(n int) LatticePattern {
	cells := make([]int, n*n)
	for i := range cells {
		cells[i] = -1
	}
	rStart, rEnd := n/2, n/2
	if n%2 == 0 {
		rStart, rEnd = n/2-1, n/2
	}
	for r := rStart; r <= rEnd; r++ {
		for c := range n {
			cells[r*n+c] = c
		}
	}
	return LatticePattern{Cells: cells, Loop: float32(n) + 2, Scale: max(0.8, 6/float32(n)), Lit: 0.42}
}

func latticeChevronVerticalPattern(n int, up bool) LatticePattern {
	cells := make([]int, n*n)
	center := float64(n-1) / 2
	for r := range n {
		dy := r
		if up {
			dy = (n - 1) - r
		}
		for c := range n {
			dx := int(math.Floor(math.Abs(float64(c) - center)))
			cells[r*n+c] = dy + dx
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(n) + 2.4,
		Scale: min(1.1, max(0.5, 4.5/float32(n))),
		Lit:   0.48,
	}
}

func latticeSyncPattern(n int) LatticePattern {
	cells := make([]int, n*n)
	for i := range cells {
		cells[i] = -1
	}
	half := (n - 1) / 2
	for r := range n {
		up := (n - 1) - r
		down := r
		for c := range half {
			cells[r*n+c] = up + (half - 1 - c)
			cells[r*n+(n-half+c)] = down + c
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(n) + 2,
		Scale: min(1.25, max(0.55, 5.5/float32(n))),
		Lit:   0.48,
	}
}

func latticeRadarPattern(n, sectors int) LatticePattern {
	cells := make([]int, n*n)
	center := float64(n-1) / 2
	for r := range n {
		for c := range n {
			dx := float64(c) - center
			dy := float64(r) - center
			if dx == 0 && dy == 0 {
				cells[r*n+c] = -1
				continue
			}
			angle := math.Atan2(dx, -dy)
			if angle < 0 {
				angle += 2 * math.Pi
			}
			step := int(math.Floor(angle/(2*math.Pi)*float64(sectors)+0.5)) % sectors
			cells[r*n+c] = step
		}
	}
	scale := float32(1.1)
	if sectors >= 16 {
		scale = 0.65
	} else if sectors > 8 {
		scale = 0.85
	}
	return LatticePattern{Cells: cells, Loop: float32(sectors), Scale: scale, Lit: 0.35}
}

func latticeStreamPattern(n int) LatticePattern {
	cells := make([]int, n*n)
	offsets := [maxLatticeGrid]int{0, 2, 1, 3, 0, 2, 3, 1, 4, 2}
	for r := range n {
		dy := (n - 1) - r
		for c := range n {
			cells[r*n+c] = offsets[c] + dy
		}
	}
	return LatticePattern{
		Cells: cells,
		Loop:  float32(n) + 1.5,
		Scale: min(1.15, max(0.55, 4.8/float32(n))),
		Lit:   0.45,
	}
}

func clampLatticeGrid(n int) int {
	return min(max(n, minLatticeGrid), maxLatticeGrid)
}

func latticeGridSize(grid int, pat LatticePattern) int {
	if grid >= minLatticeGrid && grid <= maxLatticeGrid {
		return grid
	}
	if len(pat.Cells) == 0 {
		return minLatticeGrid
	}
	n := int(math.Ceil(math.Sqrt(float64(len(pat.Cells)))))
	return clampLatticeGrid(n)
}

func latticeMetrics(n int, size, cellSize, gap float32) (cell, g float32) {
	defCell, defGap := latticeDefaultMetrics(n)
	if cellSize > 0 {
		return cellSize, positiveOr(gap, defGap)
	}
	if size > 0 {
		maxGap := max(float32(0), (size-float32(n))/float32(n-1))
		desiredGap := size / float32(3*n-1)
		if gap > 0 {
			desiredGap = gap
		}
		g = min(desiredGap, maxGap)
		return max(1, (size-float32(n-1)*g)/float32(n)), g
	}
	return defCell, positiveOr(gap, defGap)
}

func latticeDefaultMetrics(n int) (cell, gap float32) {
	switch n {
	case 3:
		return 6, 2
	case 4:
		return 4, 2
	default:
		return 3, 2
	}
}

func latticeDefaultLabel(s LatticeState) string {
	switch s {
	case LatticeIdle:
		return Messages.StatusIdle
	case LatticeQueued:
		return Messages.StatusQueued
	case LatticeWorking:
		return Messages.Working
	case LatticeUploading:
		return Messages.StatusUploading
	case LatticeDownloading:
		return Messages.StatusDownloading
	case LatticeSyncing:
		return Messages.StatusSyncing
	case LatticeConnecting:
		return Messages.StatusConnecting
	case LatticeScanning:
		return Messages.StatusScanning
	case LatticeStreaming:
		return Messages.StatusStreaming
	case LatticePaused:
		return Messages.StatusPaused
	case LatticeAttention:
		return Messages.NeedsAttention
	case LatticeDone:
		return Messages.StatusDone
	case LatticeWarning:
		return Messages.StatusWarning
	case LatticeFailed:
		return Messages.StatusFailed
	case LatticeCanceled:
		return Messages.StatusCanceled
	case LatticeOnline:
		return Messages.StatusOnline
	case LatticeOffline:
		return Messages.StatusOffline
	default:
		return Messages.StatusIdle
	}
}

func latticeDefaultColor(role latticeColorRole, t *Theme) fairy.Color {
	switch role {
	case latticeColorMuted:
		return t.MutedForeground
	case latticeColorSuccess:
		return t.Success
	case latticeColorWarning:
		return t.Warning
	case latticeColorDestructive:
		return t.Destructive
	default:
		return t.Foreground
	}
}

type latticeCellSnapshot struct {
	alpha float32
	color fairy.Color
}

type latticeState struct {
	initialized bool
	status      LatticeState
	grid        int
	timerMode   latticeTimerMode
	start       time.Time
	base        time.Duration
	ran         time.Duration
	animStart   time.Time
	morphStart  time.Time
	morphActive bool
	from        [maxLatticeCells]latticeCellSnapshot
	last        [maxLatticeCells]latticeCellSnapshot
	hasLast     bool
	timer       *fairy.Live[string]
}

// advance updates the measured time up to now, continuing from base when
// resuming after a pause.
func (s *latticeState) advance(now time.Time) {
	if s.start.IsZero() {
		s.start = now
	}
	if dt := now.Sub(s.start); dt > 0 {
		s.ran = s.base + dt
	}
}

// transition settles any running timer up to now and updates timer and morph
// state when the displayed status or grid side changes.
func (s *latticeState) transition(next LatticeState, grid int, reducedMotion bool, now time.Time) {
	spec := latticeSpec(next)
	if !s.initialized {
		s.initialized = true
		s.status = next
		s.grid = grid
		s.timerMode = spec.timer
		if spec.timer == latticeTimerRun {
			s.start = now
		}
		return
	}
	if s.timerMode == latticeTimerRun {
		s.advance(now)
	}
	if next == s.status && grid == s.grid {
		return
	}

	prevMode := s.timerMode
	switch spec.timer {
	case latticeTimerHidden:
		s.start, s.base, s.ran = time.Time{}, 0, 0
	case latticeTimerRun:
		switch prevMode {
		case latticeTimerRun:
			// Already settled above; keep counting seamlessly across chained active phases.
		case latticeTimerPause:
			s.base = s.ran
			s.start = now
		default:
			s.base, s.ran = 0, 0
			s.start = now
		}
	case latticeTimerPause, latticeTimerStop:
		s.base = s.ran
		s.start = time.Time{}
	}

	if grid == s.grid && s.hasLast && !reducedMotion {
		s.from = s.last
		s.morphStart = time.Time{}
		s.morphActive = true
	} else {
		s.morphActive = false
		if grid != s.grid {
			s.hasLast = false
		}
	}
	if next != s.status {
		s.animStart = time.Time{}
	}
	s.status = next
	s.grid = grid
	s.timerMode = spec.timer
}

var (
	latticeInOut = motion.Bezier(1, 0.77, 0, 0.175, 1)
	latticeEase  = motion.Bezier(0.2, 0.25, 0.1, 0.25, 1)
)

// LatticeStatus displays a status as a 3×3 to 10×10 grid of cells, an
// optional label and an elapsed-time timer. Active statuses animate a pattern
// (or fill determinately when Progress > 0), paused and terminal statuses morph
// smoothly into static or breathing marks, and pausing preserves the elapsed
// duration until work resumes.
func LatticeStatus(p LatticeStatusProps) *fairy.El {
	t := &current
	spec := latticeSpec(p.Status)
	n := latticeGridSize(p.Grid, p.Pattern)
	count := n * n

	st := fairy.Local[latticeState]("kit.lattice:" + p.ID)
	if st.timer == nil {
		st.timer = fairy.NewLive("")
	}
	st.transition(p.Status, n, fairy.ReducedMotion(), time.Now())

	pat := p.Pattern
	if spec.visual == latticeModePattern && len(pat.Cells) == 0 {
		pat = latticeStatusPattern(p.Status, n)
	}
	var cells [maxLatticeCells]int
	maxStep := 0
	if spec.visual == latticeModePattern {
		for i := range count {
			cells[i] = -1
			if i < len(pat.Cells) {
				cells[i] = pat.Cells[i]
				if pat.Cells[i] > maxStep {
					maxStep = pat.Cells[i]
				}
			}
		}
	}
	loop := positiveOr(pat.Loop, float32(maxStep)+4.2)
	scale := positiveOr(pat.Scale, 1)
	lit := min(positiveOr(pat.Lit, 0.62), 1)
	mask := latticeStatusMask(p.Status, n)

	color := cmp.Or(p.Color, latticeDefaultColor(spec.color, t))
	cell, gap := latticeMetrics(n, p.Size, p.CellSize, p.Gap)
	fontSize := positiveOr(p.FontSize, t.FontSize)
	step := positiveOr(p.Step, 90*time.Millisecond)
	idle := min(positiveOr(p.IdleOpacity, 0.15), 1)
	radius := max(1, cell/4)
	if !p.Square {
		radius = cell / 2
	}
	gridSide := float32(n)*cell + float32(n-1)*gap

	useProgress := spec.allowProgress && p.Progress > 0
	progress := min(max(p.Progress, 0), 1)

	const tenth = 100 * time.Millisecond
	shown := st.ran / tenth
	if p.Elapsed > 0 {
		shown = (p.Elapsed + tenth/2) / tenth
	}
	if s := latticeTime(shown); st.timer.Get() != s {
		st.timer.Set(s)
	}

	var margin float32
	if p.Glow {
		margin = 2 * cell
	}
	d := step.Seconds() * float64(scale)
	status := p.Status
	staticPeak := positiveOr(spec.staticPeak, 1)

	canvas := fairy.Canvas(func(pt *fairy.Painter) {
		now := pt.Now()
		if st.animStart.IsZero() {
			st.animStart = now
		}
		animElapsed := now.Sub(st.animStart).Seconds()
		reduced := fairy.ReducedMotion()
		needsRedraw := false

		var target [maxLatticeCells]latticeCellSnapshot
		switch {
		case useProgress:
			filled := progress * float64(count)
			full := int(math.Floor(filled))
			frac := float32(filled - float64(full))
			for rank := range count {
				idx := latticeProgressCell(status, n, rank)
				a := idle
				switch {
				case rank < full:
					a = 1
				case rank == full && progress < 1:
					base := idle + (1-idle)*frac
					if reduced {
						a = base
					} else {
						needsRedraw = true
						wave := float32(0.5 - 0.5*math.Cos(animElapsed*2*math.Pi/1.1))
						a = min(1, base+0.35*(1-base)*wave)
					}
				}
				target[idx] = latticeCellSnapshot{alpha: a, color: color}
			}
		case spec.visual == latticeModePattern:
			needsRedraw = true
			cycle, peak := float64(loop)*d, float32(1)
			if reduced {
				cycle, peak = 1.4, 0.7
			}
			for i := range count {
				unit := cells[i]
				a := idle * 0.47
				if unit >= 0 {
					delay := float64(unit) * d
					if reduced {
						delay = 0
					}
					a = idle
					if since := animElapsed - delay; since >= 0 {
						a = latticeOpacity(float32(math.Mod(since, cycle)/cycle), lit, idle, peak)
					}
				}
				target[i] = latticeCellSnapshot{alpha: a, color: color}
			}
		case spec.visual == latticeModeBreath:
			litAlpha := float32(1)
			if !reduced {
				needsRedraw = true
				wave := float32(0.5 - 0.5*math.Cos(animElapsed*2*math.Pi/1.8))
				litAlpha = 0.42 + 0.58*wave
			}
			for i := range count {
				a := idle
				if mask.has(i) {
					a = litAlpha
				}
				target[i] = latticeCellSnapshot{alpha: a, color: color}
			}
		default:
			for i := range count {
				a := idle
				if mask.has(i) {
					a = staticPeak
				}
				target[i] = latticeCellSnapshot{alpha: a, color: color}
			}
		}

		var morphT float32 = 1
		if st.morphActive {
			if st.morphStart.IsZero() {
				st.morphStart = now
			}
			u := float32(now.Sub(st.morphStart).Seconds() / latticeMorphDur.Seconds())
			if u < 1 {
				morphT, _ = latticeEase.BezierAt(u)
				needsRedraw = true
			} else {
				st.morphActive = false
			}
		}

		for i := range count {
			cur := target[i]
			if morphT < 1 {
				prev := st.from[i]
				cur = latticeCellSnapshot{
					alpha: prev.alpha + (cur.alpha-prev.alpha)*morphT,
					color: prev.color.Mix(cur.color, morphT),
				}
			}
			st.last[i] = cur

			x := margin + float32(i%n)*(cell+gap)
			y := margin + float32(i/n)*(cell+gap)
			if p.Glow && cur.alpha > idle+0.05 {
				halo := cmp.Or(p.GlowColor, cur.color)
				strength := min(1, (cur.alpha-idle)/max(1-idle, 0.01))
				pt.Shadow(x, y, cell, cell, radius, cell*1.2, cell*0.12, alpha(halo, strength))
			}
			pt.RoundRect(x, y, cell, cell, radius, alpha(cur.color, cur.alpha))
		}
		st.hasLast = true
		if needsRedraw {
			pt.RedrawAt(now.Add(time.Second / 60))
		}
	}).Top(-margin).Right(-margin).Bottom(-margin).Left(-margin)

	gridBox := fairy.Box(canvas).Size(gridSide, gridSide).Shrink(0).Role(fairy.RoleHidden)

	labelText := cmp.Or(p.Label, latticeDefaultLabel(p.Status))
	showTimer := !p.HideTimer && (spec.timer != latticeTimerHidden || p.Elapsed > 0)

	announce := labelText
	if useProgress {
		announce = fmt.Sprintf("%s %d%%", announce, int(math.Round(progress*100)))
	}
	if showTimer && spec.timer != latticeTimerRun {
		announce += " " + st.timer.Get()
	}

	e := fairy.Row(gridBox).Align(fairy.Center).Gap(fontSize * 0.625).FontSize(fontSize).LineHeight(fontSize).
		Role(fairy.RoleStatusBar).Label(announce)
	if !p.HideLabel && labelText != "" {
		e.Child(fairy.Text(labelText).NoWrap().Medium().Role(fairy.RoleHidden))
	}
	if !showTimer {
		return e
	}

	text := func(s string) *fairy.El {
		return fairy.Text(s).NoWrap().Font(t.MonoFont).FontSize(fontSize * 0.875)
	}
	timer := fairy.Box().Role(fairy.RoleHidden)
	live := text("").TextLive(st.timer).Opacity(0.6).Key("text")
	if spec.timer == latticeTimerRun && p.Elapsed <= 0 {
		// TextLive keeps the width measured at build time; a hidden row of zeros
		// reserves room up to 99m 59.9s so neighboring elements do not shift.
		sizer := strings.Repeat("0", max(len("00m 00.0s"), len(st.timer.Get())+1))
		timer.Child(text(sizer).Opacity(0).Key("sizer"))
		// Keep a dedicated clock so elapsed time advances even if the grid
		// canvas is clipped out of view.
		timer.Child(fairy.Canvas(func(pt *fairy.Painter) {
			st.advance(time.Now())
			if s := latticeTime(st.ran / tenth); st.timer.Get() != s {
				st.timer.Set(s)
			}
			pt.RedrawAt(pt.Now().Add(tenth - st.ran%tenth))
		}).Inset(0).Key("clock"))
		live.Top(0).Left(0)
	}
	return e.Child(timer.Child(live))
}

// latticeProgressCell maps a 0..n*n-1 fill rank to a cell index: Uploading
// fills bottom-to-top while other statuses fill top-to-bottom.
func latticeProgressCell(status LatticeState, n, rank int) int {
	r, c := rank/n, rank%n
	if status == LatticeUploading {
		r = (n - 1) - r
	}
	return r*n + c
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
