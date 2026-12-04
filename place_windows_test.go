package fairy

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/myparsleycat/fairy/internal/render"
	"github.com/myparsleycat/fairy/svg"
)

// A view that sizes one element by another's OnLayout report shows the
// measured size in the same frame, without waiting for an unrelated rebuild.
func TestOnLayoutChangeRebuildsInSameFrame(t *testing.T) {
	var measured float32
	var follower *El
	w := newListWindow(t, func() *El {
		follower = Box().W(10).H(measured)
		return Col(Box().Size(30, 24).OnLayout(func(_, h float32) bool { measured = h; return true }), follower)
	})
	frame := func() {
		for i := 0; i < 3; i++ {
			if w.dirty {
				w.build()
			}
			w.placeAll()
			if !w.dirty {
				break
			}
		}
	}

	frame()
	if follower.node.H != 24 {
		t.Fatalf("follower height after the first frame = %v, want the measured 24", follower.node.H)
	}
	frame()
	if w.dirty {
		t.Fatal("an unchanged OnLayout size asked for another build")
	}
}

// ScrollStep shows the next child below a covered bottom edge, and
// OnScrollEdges reports the edges when first placed and when they change. A
// pinned Absolute child stays where its insets put it and over the scrolled
// content for the pointer; an unpinned one scrolls.
func TestScrollStepAndPinToView(t *testing.T) {
	var edges [][2]bool
	w := newPointerWindow(t, func() *El {
		list := Col().Size(200, 100).ScrollY().ClipInset(0, 0, 20, 0).OnScrollEdges(func(top, bottom bool) {
			edges = append(edges, [2]bool{top, bottom})
		})
		for range 10 {
			list.Child(Box().Size(100, 28))
		}
		return list.Child(
			Box().Key("pinned").H(20).Left(0).Right(0).Bottom(0).Absolute().PinToView(),
			Box().Key("loose").H(20).Left(0).Right(0).Top(0).Absolute(),
		)
	})
	if w.ScrollStep("gone", false) {
		t.Fatal("ScrollStep reported an element with a key that is not in the view")
	}
	if !w.ScrollStep("pinned", false) {
		t.Fatal("ScrollStep reported no element with key \"pinned\"")
	}
	w.placeAll()
	if w.dirty {
		w.build()
	}
	w.placeAll()
	if y := w.root.state.ScrollY; y != 4 {
		t.Fatalf("scrollY = %v, want 4: the third row's bottom above the covered 20 pixels", y)
	}
	if want := [][2]bool{{true, false}, {false, false}}; len(edges) != 2 || edges[0] != want[0] || edges[1] != want[1] {
		t.Fatalf("OnScrollEdges got %v, want %v", edges, want)
	}
	pinned, loose := w.findKey("pinned"), w.findKey("loose")
	if pinned.absY != 80 {
		t.Fatalf("pinned child at y %v, want 80", pinned.absY)
	}
	if loose.absY != -4 {
		t.Fatalf("unpinned child at y %v, want -4", loose.absY)
	}
	if hit := w.hitTest(10, 90); hit != pinned {
		t.Fatalf("hit %v at the pinned child", hit)
	}
}

// ScrollStep passes over a separator, so a step does not stop on a line a
// pixel tall.
func TestScrollStepSkipsSeparator(t *testing.T) {
	w := newPointerWindow(t, func() *El {
		list := Col().Size(200, 100).ScrollY().ClipInset(0, 0, 20, 0)
		list.Child(Box().Size(100, 40), Box().Size(100, 41), Box().Size(100, 1).Role(RoleSeparator))
		for range 5 {
			list.Child(Box().Size(100, 28))
		}
		return list.Child(Box().Key("pinned").H(20).Left(0).Right(0).Bottom(0).Absolute().PinToView())
	})
	w.ScrollStep("pinned", false)
	w.placeAll()
	if y := w.root.state.ScrollY; y != 30 {
		t.Fatalf("scrollY = %v, want 30: the row after the separator above the covered 20 pixels", y)
	}
}

// ClipInset keeps scrolled children out of a strip along the edge, for
// painting, the pointer and scrolling into view, but not a PinToView child in
// it. A Hidden scroll bar is not placed, so it takes no presses.
func TestClipInsetAndHiddenScrollBar(t *testing.T) {
	w := newPointerWindow(t, func() *El {
		list := Col().Size(200, 100).ScrollY().ClipInset(0, 0, 20, 0).ScrollBarStyle(ScrollBarStyle{Hidden: true})
		for i := range 10 {
			list.Child(Box().Key("row"+strconv.Itoa(i)).Size(100, 28))
		}
		return list.Child(Box().Key("pinned").Size(20, 20).Right(0).Bottom(0).Absolute().PinToView())
	})
	row, pinned := w.findKey("row2"), w.findKey("pinned")
	if got := row.clipR.Y + row.clipR.H; got != 80 {
		t.Fatalf("row clip ends at y %v, want 80", got)
	}
	if got := pinned.clipR.Y + pinned.clipR.H; got != 100 {
		t.Fatalf("pinned clip ends at y %v, want 100", got)
	}
	if hit := w.hitTest(10, 82); hit != w.root {
		t.Fatalf("hit %v in the strip, want the list", hit)
	}
	if hit := w.hitTest(190, 90); hit != pinned {
		t.Fatalf("hit %v at the pinned child", hit)
	}
	if len(w.bars) != 0 {
		t.Fatalf("%d scroll bars placed, want none", len(w.bars))
	}
	w.scrollIntoView(w.findKey("row3"))
	if y := w.root.state.ScrollY; y != 32 {
		t.Fatalf("scrollY = %v after scrolling row 3 into view, want 32: its bottom above the strip", y)
	}
}

// OnScroll hears of each change of the offset once, whether it came from an
// event or from a glide placed several times a frame, and the view is built
// again only when the handler asks for it.
func TestOnScrollReportsOncePerChange(t *testing.T) {
	for _, rebuild := range []bool{false, true} {
		var got []float32
		w := newListWindow(t, func() *El {
			return Col(Box().Size(100, 400)).Size(200, 100).ScrollY().OnScroll(func(_, y float32) bool {
				got = append(got, y)
				return rebuild
			})
		})
		w.build()
		w.placeAll()

		w.wheelScroll(w.root, 0, 40)
		w.dt = 1.0 / 60
		w.placeAll()
		w.dt = 0
		w.placeAll()
		w.placeAll()
		if len(got) != 1 || got[0] != w.root.state.ScrollY || got[0] == 0 {
			t.Fatalf("glide frame reported %v, want the one offset %v", got, w.root.state.ScrollY)
		}
		if w.dirty != rebuild {
			t.Fatalf("handler returning %v left dirty = %v", rebuild, w.dirty)
		}

		w.dirty = false
		got = got[:0]
		base := w.root.state.ScrollY
		w.scrollNow(w.root, 0, 10)
		if len(got) != 1 || got[0] == base || w.dirty != rebuild {
			t.Fatalf("scrollNow reported %v (from %v) with dirty = %v", got, base, w.dirty)
		}
	}
}

// ScrollOffset finds the containers of the build before while View runs,
// with their offset as it is now, until a build leaves them out.
func TestScrollOffsetDuringView(t *testing.T) {
	show := true
	var y float32
	var ok bool
	w := newListWindow(t, func() *El {
		_, y, ok = CurrentWindow().ScrollOffset("list")
		if !show {
			return Box()
		}
		return Col(Box().Size(100, 400)).Key("list").Size(200, 100).ScrollY()
	})
	w.build()
	if ok {
		t.Fatal("first build found a container")
	}
	w.placeAll()
	w.scrollNow(w.root, 0, 30)
	w.build()
	if !ok || y != 30 {
		t.Fatalf("second build read (%v, %v), want (30, true)", y, ok)
	}
	show = false
	w.build()
	w.build()
	if ok {
		t.Fatal("container left out of the last build is still found")
	}
}

// Icons, arcs and spinners snap to the pixel grid as the rects around them
// do, at any position and scale. An icon padded into an arc's box, with a
// spinner whose larger box float error puts a hair off center, as kit's
// ProgressCircle and IconSpinner lay them out, shares the rings' center; an
// icon centered in a filled button shares the fill's.
func TestIconSnapsWithItsSurroundings(t *testing.T) {
	r := offscreenRenderer(t)
	icon := svg.MustParse(`<svg viewBox="0 0 24 24"><rect width="24" height="24"/></svg>`)
	cases := []struct {
		name  string
		view  func() *El
		prims int
	}{
		{"ring", func() *El {
			size := float32(18)
			spinner := size * 24 / 20
			return Box(
				Arc(0, 2*math.Pi).Inset(0),
				Spinner().Inset((size-spinner)/2),
				Icon(icon).Inset(0).Pad(4.5),
			).Size(size, size)
		}, 3},
		{"button", func() *El {
			return Box(Icon(icon).Size(14, 14)).Size(26, 26).Fill(Hex(0xeeeeee)).Radius(6).Center()
		}, 2},
	}
	for _, c := range cases {
		for _, scale := range []float32{1, 1.25, 1.5, 2} {
			for i := range 32 {
				off := float32(i) / 8
				w := newListWindow(t, func() *El { return Box(c.view()).PadEdges(off, 0, 0, off*1.37) })
				w.r, w.iconTiles, w.scale = r, map[iconKey]render.Tile{}, scale
				w.build()
				w.placeAll()
				w.paint(w.root, 1, w.opts.TextColor)
				var centers [][2]float32
				for _, p := range w.scene.Prims {
					if p.Kind == render.KindArc || p.Kind == render.KindGlyph || p.Kind == render.KindRect {
						centers = append(centers, [2]float32{p.Bounds[0] + p.Bounds[2]/2, p.Bounds[1] + p.Bounds[3]/2})
					}
				}
				if len(centers) != c.prims || slices.ContainsFunc(centers, func(p [2]float32) bool { return p != centers[0] }) {
					t.Fatalf("%s at scale %v offset %v: centers %v, want %d equal", c.name, scale, off, centers, c.prims)
				}
			}
		}
	}
}
