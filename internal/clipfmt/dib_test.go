package clipfmt

import (
	"encoding/binary"
	"image"
	"image/color"
	"testing"
)

func dibHeader(w, h int32, bpp uint16, compression uint32) []byte {
	b := make([]byte, 40)
	le := binary.LittleEndian
	le.PutUint32(b[0:], 40)
	le.PutUint32(b[4:], uint32(w))
	le.PutUint32(b[8:], uint32(h))
	le.PutUint16(b[12:], 1)
	le.PutUint16(b[14:], bpp)
	le.PutUint32(b[16:], compression)
	return b
}

func TestDecodeDIB(t *testing.T) {
	red, blue := color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 255}

	// 2x2, 24 bpp, bottom-up: rows are padded to 4 bytes and stored last row first.
	bottomUp := dibHeader(2, 2, 24, 0)
	bottomUp = append(bottomUp, 255, 0, 0, 255, 0, 0, 0, 0) // bottom row: blue, blue
	bottomUp = append(bottomUp, 0, 0, 255, 0, 0, 255, 0, 0) // top row: red, red

	// 1x1, 32 bpp with every alpha byte zero, as many programs write it.
	zeroAlpha := append(dibHeader(1, 1, 32, 0), 0, 0, 255, 0)

	// 1x1, 32 bpp bit fields after a BITMAPINFOHEADER, without an alpha mask,
	// so the pixel's fourth byte is ignored.
	fields := append(dibHeader(1, -1, 32, 3), 0, 0, 0xff, 0, 0, 0xff, 0, 0, 0xff, 0, 0, 0)
	fields = append(fields, 0, 0, 255, 128)

	tests := []struct {
		name string
		data []byte
		want map[image.Point]color.NRGBA
	}{
		{"bottom-up 24 bpp", bottomUp, map[image.Point]color.NRGBA{{0, 0}: red, {1, 0}: red, {0, 1}: blue, {1, 1}: blue}},
		{"zero alpha is opaque", zeroAlpha, map[image.Point]color.NRGBA{{0, 0}: red}},
		{"bit fields", fields, map[image.Point]color.NRGBA{{0, 0}: {255, 0, 0, 255}}},
	}
	for _, tt := range tests {
		img, err := DecodeDIB(tt.data)
		if err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		for p, want := range tt.want {
			if got := img.NRGBAAt(p.X, p.Y); got != want {
				t.Errorf("%s: pixel %v = %v, want %v", tt.name, p, got, want)
			}
		}
	}

	if _, err := DecodeDIB(dibHeader(4, 4, 24, 0)); err == nil {
		t.Error("truncated pixels were accepted")
	}
}

func TestDecodeDIBV5PixelOffset(t *testing.T) {
	le := binary.LittleEndian
	header := append(dibHeader(3, 2, 32, 3), make([]byte, 84)...)
	le.PutUint32(header, uint32(len(header)))
	le.PutUint32(header[40:], 0xff0000)
	le.PutUint32(header[44:], 0x00ff00)
	le.PutUint32(header[48:], 0x0000ff)
	masks := header[40:52]

	// The bottom row is red, green, blue: its pixel bytes match the RGB masks.
	pixels := append([]byte(nil), masks...)
	pixels = append(pixels, 1, 1, 1, 0, 2, 2, 2, 0, 3, 3, 3, 0)
	want := []color.NRGBA{
		{1, 1, 1, 255}, {2, 2, 2, 255}, {3, 3, 3, 255},
		{255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255},
	}
	for _, tc := range []struct {
		name    string
		padding int
		profile bool
	}{
		{name: "standard"},
		{name: "standard with allocation slack", padding: 12},
		{name: "standard with trailing profile", profile: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dib := append([]byte(nil), header...)
			dib = append(dib, pixels...)
			if tc.profile {
				profile := []byte("example.icm\x00")
				le.PutUint32(dib[56:], 0x4c494e4b) // PROFILE_LINKED
				le.PutUint32(dib[112:], uint32(len(dib)))
				le.PutUint32(dib[116:], uint32(len(profile)))
				dib = append(dib, profile...)
			} else {
				le.PutUint32(dib[56:], 0x73524742) // LCS_sRGB
				le.PutUint32(dib[112:], uint32(len(dib)+12))
			}
			dib = append(dib, make([]byte, tc.padding)...)
			img, err := DecodeDIB(dib)
			if err != nil {
				t.Fatal(err)
			}
			for i, c := range want {
				x, y := i%3, i/3
				if got := img.NRGBAAt(x, y); got != c {
					t.Fatalf("pixel (%d, %d) = %v, want %v", x, y, got, c)
				}
			}
		})
	}
}

func TestDecodeDIBV5ProfileRange(t *testing.T) {
	le := binary.LittleEndian
	dib := append(dibHeader(1, 1, 32, 0), make([]byte, 84+4)...)
	le.PutUint32(dib, 124)
	le.PutUint32(dib[56:], 0x4d424544) // PROFILE_EMBEDDED
	le.PutUint32(dib[116:], 4)
	for _, offset := range []uint32{124, 128} {
		le.PutUint32(dib[112:], offset)
		if _, err := DecodeDIB(dib); err == nil {
			t.Errorf("accepted profile at %d overlapping pixels or outside the DIB", offset)
		}
	}
}

func TestEncodeDIBRoundTrip(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 3, 2))
	src.SetNRGBA(0, 0, color.NRGBA{10, 20, 30, 255})
	src.SetNRGBA(2, 1, color.NRGBA{200, 100, 50, 128})
	img, err := DecodeDIB(EncodeDIB(src))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []image.Point{{0, 0}, {2, 1}, {1, 1}} {
		if got, want := img.NRGBAAt(p.X, p.Y), src.NRGBAAt(p.X, p.Y); got != want {
			t.Errorf("pixel %v = %v, want %v", p, got, want)
		}
	}
}
