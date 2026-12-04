package kit

import (
	"fmt"
	"image"
	"image/color"
	"testing"

	"github.com/myparsleycat/fairy"
	"github.com/myparsleycat/fairy/svg"
)

// The icon in a ProgressCircle stays on the ring's center at any position
// and scale, so a symmetric icon gives a mirror-symmetric drawing.
func TestProgressCircleIconCentered(t *testing.T) {
	square := svg.MustParse(`<svg viewBox="0 0 24 24"><rect x="4" y="4" width="16" height="16"/></svg>`)
	for _, scale := range []float32{1, 1.25, 1.5} {
		for _, size := range []float32{18, 24} {
			for _, offset := range []float32{0, 0.25, 0.5, 0.75} {
				el := fairy.Box(ProgressCircle(0, size, Icon(square))).PadEdges(offset, 0, 0, offset)
				img, err := fairy.RenderImage(el, 40, 40, scale)
				if err != nil {
					t.Fatal(err)
				}
				if err := mirrored(img); err != nil {
					t.Errorf("scale %v size %v offset %v: %v", scale, size, offset, err)
				}
			}
		}
	}
}

// mirrored reports where img is not symmetric left to right and top to bottom
// about the center of its opaque pixels' bounds.
func mirrored(img *image.NRGBA) error {
	at := func(x, y int) color.RGBA { return color.RGBAModel.Convert(img.NRGBAAt(x, y)).(color.RGBA) }
	b := img.Bounds()
	x0, y0, x1, y1 := b.Max.X, b.Max.Y, -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if at(x, y).A > 0 {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return fmt.Errorf("nothing drawn")
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			c := at(x, y)
			for _, m := range [][2]int{{x0 + x1 - x, y}, {x, y0 + y1 - y}} {
				o := at(m[0], m[1])
				for _, d := range []int{int(c.R) - int(o.R), int(c.G) - int(o.G), int(c.B) - int(o.B), int(c.A) - int(o.A)} {
					if d > 16 || -d > 16 {
						return fmt.Errorf("pixel (%d, %d) %v differs from its mirror (%d, %d) %v in bounds (%d, %d)-(%d, %d)",
							x, y, c, m[0], m[1], o, x0, y0, x1, y1)
					}
				}
			}
		}
	}
	return nil
}
