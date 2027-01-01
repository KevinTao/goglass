package main

import (
	_ "embed"
	"image"
	"image/color"
	"math"
	"math/rand"
	"sync"
	"time"

	upstream "github.com/KevinTao/mygo-pulsoicon"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pulsoicon"
)

// Both landscapes store ink density in alpha. Filtering before packing
// keeps fine lines from sparkling as the light moves.
//
//go:embed assets/etching_mountains.png
var mountainInk []byte

//go:embed assets/etching_jianshan.png
var jianshanInk []byte

func landscapeMask(ink []byte) func() *ui.Bitmap {
	return sync.OnceValue(func() *ui.Bitmap {
		mask, err := ui.DecodeBitmap(ink)
		if err != nil {
			panic(err)
		}
		return mask
	})
}

// A stroke is a series of overlapping soft impressions. Use the maximum
// height so joins and crossings never form bright beads.
func dab(m *image.Alpha, x, y, radius, height float64) {
	r := radius + .6
	for j := max(0, int(y-r)); j <= min(m.Rect.Max.Y-1, int(y+r)); j++ {
		for i := max(0, int(x-r)); i <= min(m.Rect.Max.X-1, int(x+r)); i++ {
			dx, dy := float64(i)-x, float64(j)-y
			coverage := max(0, 1-(dx*dx+dy*dy)/(r*r))
			k := j*m.Stride + i
			m.Pix[k] = max(m.Pix[k], uint8(255*coverage*height))
		}
	}
}

// 圖卷 reads from right to left. Keep the cut paths separate from the grain so
// the characters are independent of the fonts installed on the host.
const sealPaths = `<svg xmlns="http://www.w3.org/2000/svg" width="100" height="100" viewBox="0 0 100 100">
<g fill="none" stroke="white" stroke-width="4" stroke-linejoin="round" stroke-linecap="round">
<path stroke-width="5.5" d="M9 6 Q47 4 89 6 Q95 6 95 13 L94 89 Q94 95 88 95 L11 94 Q5 94 5 87 L6 11 Q6 6 9 6Z"/>
<path d="M54 16 Q54 14 58 14 H83 Q86 14 86 18 V83 Q86 86 82 86 H56 Q54 86 54 82Z
M63 23 H77 V34 H63Z M70 34 V49 M61 42 H79 M62 76 V51 H78 V76Z M70 59 V68"/>
<path d="M14 15 Q14 25 22 26 M46 15 Q46 24 38 26 M30 13 V30 Q30 46 13 56
M14 33 H46 M13 43 H47 M34 43 Q38 51 47 56 M23 57 H38 Q41 57 41 60 V66 Q41 70 37 70 H29
M20 63 V79 Q20 86 27 86 H39 Q46 86 46 78"/>
</g></svg>`

func makeSealMask(w, h int) *ui.Bitmap {
	src := ui.MustParseSVG([]byte(sealPaths)).Image(w, h, color.White)
	m := image.NewAlpha(src.Bounds())
	rng := rand.New(rand.NewSource(1428))
	// A small off-axis impression, with chipped contours and dry spots.
	for y := range h {
		for x := range w {
			sx := float64(x) + .044*float64(y-h/2) + .8*math.Sin(float64(y)*.21) + rng.NormFloat64()*.32
			sy := float64(y) - .044*float64(x-w/2) + .9*math.Sin(float64(x)*.16) + rng.NormFloat64()*.32
			a := src.RGBAAt(int(math.Round(sx)), int(math.Round(sy))).A
			m.Pix[y*w+x] = uint8(float64(a) * (.90 + .10*rng.Float64()))
		}
	}
	for range w * h / 155 {
		x, y := rng.Intn(w), rng.Intn(h)
		r := 1 + rng.Intn(3)
		for j := max(0, y-r); j <= min(h-1, y+r); j++ {
			for i := max(0, x-r); i <= min(w-1, x+r); i++ {
				if (i-x)*(i-x)+(j-y)*(j-y) <= r*r {
					m.Pix[j*w+i] /= 3
				}
			}
		}
	}
	// Soften the cut shoulder by one texel before shading it.
	soft := image.NewAlpha(m.Rect)
	for y := 1; y < h-1; y++ {
		for x := 1; x < w-1; x++ {
			k := y*w + x
			soft.Pix[k] = uint8((4*int(m.Pix[k]) + int(m.Pix[k-1]) + int(m.Pix[k+1]) + int(m.Pix[k-w]) + int(m.Pix[k+w])) / 8)
		}
	}
	return ui.NewBitmap(soft)
}

// Grow glaze fractures in order. New cracks stop against older ones, making
// T-junctions, while later hairlines split the spaces between the main faults.
func makeIceCrackleMask(w, h int) *ui.Bitmap {
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewSource(20260405))
	type point struct{ x, y float64 }
	path := make([]point, 0, w+h)
	for i := range 90 {
		// Trace both halves before painting so the crack cannot hit itself.
		path = path[:0]
		x0, y0 := rng.Float64()*float64(w), rng.Float64()*float64(h)
		theta := rng.Float64() * math.Pi
		strength := .45 + .45*rng.Float64()
		width := .75
		if i > 24 {
			strength *= .48
			width = .45
		}
		for _, direction := range []float64{-1, 1} {
			x, y, angle := x0, y0, theta
			for step := 0; step < w+h; step++ {
				if x < 0 || y < 0 || x >= float64(w) || y >= float64(h) {
					break
				}
				if m.AlphaAt(int(x+.5), int(y+.5)).A > 12 {
					break
				}
				path = append(path, point{x, y})
				if step%8 == 0 {
					angle += .18*rng.NormFloat64() + .22*(theta-angle)
				}
				dy, dx := math.Sincos(angle + .09*rng.NormFloat64())
				x += direction * dx
				y += direction * dy
			}
		}
		for _, p := range path {
			dab(m, p.x, p.y, width, strength)
		}
	}
	return ui.NewBitmap(m)
}

// Ripples spread from a handful of raindrops on a foreshortened plane.
// Each wave train loses height outwards and is broken up by the surface drift.
func makeWaterRippleMask(w, h int) *ui.Bitmap {
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewSource(481))
	for _, drop := range []struct {
		x, y, radius float64
		rings        int
	}{
		{.64, .75, .44, 7}, {.1, .52, .27, 4}, {.88, .22, .32, 5},
		{.17, 1, .34, 6}, {1.05, .87, .18, 3}, {.45, .36, .1, 3},
		{.04, .18, .21, 3}, {.87, .47, .08, 2},
	} {
		cx, cy := drop.x*float64(w), drop.y*float64(h)
		aspect := .15 + .15*drop.y
		for ring := range drop.rings {
			t := (float64(ring) + .48 + .32*rng.Float64()) / float64(drop.rings)
			rad := drop.radius * float64(w) * t * (.6 + .55*t)
			amplitude := (1 - .82*t) * (.75 + .25*rng.Float64()) * min(1, .26+drop.y)
			phase := rng.Float64() * 2 * math.Pi
			for a := 0.; a < 2*math.Pi; a += .8 / rad {
				sn, cs := math.Sincos(a)
				x := cx + rad*cs
				y := cy + rad*sn*aspect + 1.5*math.Sin(.045*x+cy) + .7*math.Sin(.102*x+.03*rad)
				light := .45 + .30*math.Cos(3*a+phase) + .22*math.Sin(7*a+phase)
				dab(m, x, y, .9+(1.1+2*t)*math.Abs(sn), amplitude*max(0, light))
			}
		}
	}
	// Short, broken glints from the small waves between expanding rings.
	for range 145 {
		x, y := rng.Float64()*float64(w), rng.Float64()*float64(h)
		length := 10 + rng.Intn(76)
		slope := rng.NormFloat64() * .025
		ink := rng.Float64() * .16
		for j := range length {
			u := float64(j) / float64(length)
			dab(m, x+float64(j), y+float64(j)*slope+.8*math.Sin(6*u), .85, ink*4*u*(1-u))
		}
	}
	return ui.NewBitmap(m)
}

// Paper pulp gathers in soft patches. Layer short, faint strands under a
// smaller number of long, tapered bast fibres.
func makeXuanFiberMask(w, h int) *ui.Bitmap {
	m := image.NewAlpha(image.Rect(0, 0, w, h))
	rng := rand.New(rand.NewSource(90210))
	for i := range m.Pix {
		m.Pix[i] = uint8(14 + rng.Intn(26))
	}
	for _, size := range []int{42, 12, 4} {
		cols := w/size + 2
		field := make([]float64, cols*(h/size+2))
		for i := range field {
			field[i] = rng.Float64() * 28
		}
		for y := range h {
			v := float64(y%size) / float64(size)
			for x := range w {
				u := float64(x%size) / float64(size)
				k := y/size*cols + x/size
				a := field[k]*(1-u) + field[k+1]*u
				b := field[k+cols]*(1-u) + field[k+cols+1]*u
				m.Pix[y*w+x] += uint8(a*(1-v) + b*v)
			}
		}
	}
	for i := range w * h / 55 {
		x, y := rng.Float64()*float64(w), rng.Float64()*float64(h)
		angle := rng.Float64() * math.Pi * 2
		length := 6 + rng.Intn(26)
		ink := .38 + .26*rng.Float64()
		if i%15 == 0 {
			length += 24 + rng.Intn(60)
			ink += .28
		}
		for k := range length {
			t := float64(k) / float64(length)
			dab(m, x, y, .68, ink*(.35+2.6*t*(1-t)))
			angle += .085 * rng.NormFloat64()
			dy, dx := math.Sincos(angle)
			x += dx
			y += dy * .74
		}
	}
	return ui.NewBitmap(m)
}

const pulsoEtchSteps = 24

type pulsoEtchKey struct {
	key   string
	solid bool
	step  int
}

var (
	pulsoEtchMu    sync.Mutex
	pulsoEtchStore = make(map[pulsoEtchKey]*ui.Bitmap)
)

// pulsoEtchFrame lazily rasterizes and caches one softened alpha mask frame of
// a PulsoIcon animation. step == 0 returns the rest pose; step in 1..pulsoEtchSteps
// samples the icon's native timeline via icon.At.
func pulsoEtchFrame(ic *pulsoicon.Icon, solid bool, step int) *ui.Bitmap {
	if ic == nil {
		return nil
	}
	if step < 0 || step > pulsoEtchSteps {
		step = 0
	}
	k := pulsoEtchKey{key: ic.Key(), solid: solid, step: step}
	pulsoEtchMu.Lock()
	if bmp, ok := pulsoEtchStore[k]; ok {
		pulsoEtchMu.Unlock()
		return bmp
	}
	pulsoEtchMu.Unlock()

	opts := upstream.Options{Size: 24, Solid: solid, StrokeWidth: 2.2}
	var svg *ui.SVG
	if step == 0 {
		svg = ic.SVG(opts)
	} else {
		d := ic.Duration(opts)
		if d <= 0 {
			svg = ic.SVG(opts)
		} else {
			elapsed := time.Duration(float64(d) * float64(step) / float64(pulsoEtchSteps))
			svg = ic.At(elapsed, opts)
		}
	}
	if svg == nil {
		return nil
	}

	// PulsoIcon SVGs include a 24-unit animation pad around the 24-unit glyph
	// (72x72 total). Rasterize at 360x360 and keep a fixed 200x200 center crop
	// so the motif fills the glass slot while leaving generous motion headroom.
	const fullSize = 360
	const cropSize = 200
	const offset = (fullSize - cropSize) / 2
	src := svg.Image(fullSize, fullSize, color.White)
	raw := image.NewAlpha(image.Rect(0, 0, cropSize, cropSize))
	for y := range cropSize {
		for x := range cropSize {
			raw.Pix[y*cropSize+x] = src.RGBAAt(x+offset, y+offset).A
		}
	}
	// Soften the cut shoulder by 1 texel for smooth glass relief normals.
	soft := image.NewAlpha(raw.Rect)
	for y := 1; y < cropSize-1; y++ {
		for x := 1; x < cropSize-1; x++ {
			i := y*cropSize + x
			soft.Pix[i] = uint8((4*int(raw.Pix[i]) + int(raw.Pix[i-1]) + int(raw.Pix[i+1]) + int(raw.Pix[i-cropSize]) + int(raw.Pix[i+cropSize])) / 8)
		}
	}
	bmp := ui.NewBitmap(soft)

	pulsoEtchMu.Lock()
	pulsoEtchStore[k] = bmp
	pulsoEtchMu.Unlock()
	return bmp
}
