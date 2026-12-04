//go:build ignore

// Command devicon writes the app icon of a build of the source: the icon of
// ClipDeck with its hues turned half a turn, so that the Finder, the Dock and
// the switcher tell the build being tried apart from the app the user
// installed. The shape and the shading are the icon's own; only the colours
// move, and white stays white.
//
//	go run scripts/devicon.go -in resources/icon.png -out build/devicon.iconset
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
)

// sizes maps the pixel size of each picture of an iconset to its name.
var sizes = []struct {
	px   int
	name string
}{
	{16, "icon_16x16.png"},
	{32, "icon_16x16@2x.png"},
	{32, "icon_32x32.png"},
	{64, "icon_32x32@2x.png"},
	{128, "icon_128x128.png"},
	{256, "icon_128x128@2x.png"},
	{256, "icon_256x256.png"},
	{512, "icon_256x256@2x.png"},
	{512, "icon_512x512.png"},
	{1024, "icon_512x512@2x.png"},
}

func main() {
	in := flag.String("in", "resources/icon.png", "the icon to turn")
	out := flag.String("out", "build/devicon.iconset", "the iconset to write")
	turnedPNG := flag.String("png", "", "the turned icon at full size, which the dev server of mygo takes as resources/icon-dev.png")
	flag.Parse()

	f, err := os.Open(*in)
	if err != nil {
		fail(err)
	}
	src, err := png.Decode(f)
	f.Close()
	if err != nil {
		fail(err)
	}
	// The hues are turned once, at full size, and the copies are made from
	// that: turning them again at each size would round the same colours
	// differently and the small ones would not match the large.
	turned := turn(src)
	if err := os.MkdirAll(*out, 0o755); err != nil {
		fail(err)
	}
	if *turnedPNG != "" {
		if err := writeCopy(*turnedPNG, turned, 1024); err != nil {
			fail(err)
		}
	}
	for _, s := range sizes {
		if err := writeCopy(filepath.Join(*out, s.name), turned, s.px); err != nil {
			fail(err)
		}
	}
	fmt.Printf("%s: 10 pictures, %dpx each side\n", *out, 1024)
}

func fail(err error) {
	fmt.Fprintln(os.Stderr, "devicon:", err)
	os.Exit(1)
}

// turn returns src with every colour's hue turned half a turn, and its
// saturation and lightness kept: a blue becomes an orange, and a white or a
// grey, which has no hue, is left alone.
func turn(src image.Image) image.Image {
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			c := color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)).(color.NRGBA)
			if c.A == 0 {
				continue
			}
			h, s, l := toHSL(c.R, c.G, c.B)
			if s > 0.04 {
				c.R, c.G, c.B = fromHSL(math.Mod(h+0.5, 1), s, l)
			}
			dst.SetNRGBA(x, y, c)
		}
	}
	return dst
}

// writeCopy writes src into path at size pixels each side, averaging the
// pixels it takes each one from: src is a power of two wider, as an icon of
// 1024 is for every size an iconset holds.
func writeCopy(path string, src image.Image, size int) error {
	b := src.Bounds()
	if b.Dx() < size || b.Dx()%size != 0 {
		return fmt.Errorf("%s: %dpx does not divide %dpx", path, size, b.Dx())
	}
	step := b.Dx() / size
	dst := image.NewNRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			var r, g, bl, a, n uint32
			for dy := 0; dy < step; dy++ {
				for dx := 0; dx < step; dx++ {
					c := color.NRGBAModel.Convert(src.At(b.Min.X+x*step+dx, b.Min.Y+y*step+dy)).(color.NRGBA)
					// Weighed by the coverage the pixel has, so that the edge
					// of the shape does not darken as it shrinks.
					r += uint32(c.R) * uint32(c.A)
					g += uint32(c.G) * uint32(c.A)
					bl += uint32(c.B) * uint32(c.A)
					a += uint32(c.A)
					n++
				}
			}
			var out color.NRGBA
			if a > 0 {
				out = color.NRGBA{
					R: uint8((r + a/2) / a),
					G: uint8((g + a/2) / a),
					B: uint8((bl + a/2) / a),
					A: uint8((a + n/2) / n),
				}
			}
			dst.SetNRGBA(x, y, out)
		}
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, dst); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// toHSL turns a colour given by its channels into its hue, in turns, its
// saturation and its lightness.
func toHSL(r, g, b uint8) (h, s, l float64) {
	rf, gf, bf := float64(r)/255, float64(g)/255, float64(b)/255
	max := math.Max(rf, math.Max(gf, bf))
	min := math.Min(rf, math.Min(gf, bf))
	l = (max + min) / 2
	if max == min {
		return 0, 0, l
	}
	d := max - min
	s = d / (1 - math.Abs(2*l-1))
	switch max {
	case rf:
		h = math.Mod((gf-bf)/d, 6) / 6
	case gf:
		h = ((bf-rf)/d + 2) / 6
	default:
		h = ((rf-gf)/d + 4) / 6
	}
	if h < 0 {
		h++
	}
	return h, s, l
}

// fromHSL turns a hue in turns, a saturation and a lightness back into the
// channels of a colour.
func fromHSL(h, s, l float64) (r, g, b uint8) {
	if s == 0 {
		v := channel(l)
		return v, v, v
	}
	q := l * (1 + s)
	if l >= 0.5 {
		q = l + s - l*s
	}
	p := 2*l - q
	return channel(hue(p, q, h+1.0/3)), channel(hue(p, q, h)), channel(hue(p, q, h-1.0/3))
}

func hue(p, q, t float64) float64 {
	if t < 0 {
		t++
	}
	if t > 1 {
		t--
	}
	switch {
	case t < 1.0/6:
		return p + (q-p)*6*t
	case t < 1.0/2:
		return q
	case t < 2.0/3:
		return p + (q-p)*(2.0/3-t)*6
	}
	return p
}

func channel(v float64) uint8 {
	return uint8(math.Round(math.Max(0, math.Min(1, v)) * 255))
}
