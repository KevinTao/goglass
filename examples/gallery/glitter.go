package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/draw"
	"image/jpeg"
	"math"
	"math/rand/v2"

	"github.com/egoist/mygo/ui"
)

// glitterJPEG is the Glitter backdrop's sheet, drawn by assets/glitter.py: a
// dust of flecks a pixel or three long, lit from the upper left at 45 degrees,
// so that it stays a texture when a pane blurs it and does not read as a field
// of stars. The sheet is composed again as its density moves, by glitterSheet.
//
//go:embed assets/glitter.jpg
var glitterJPEG []byte

// How far, in mask units, a clump of flecks fades out at the edge of the light:
// a patch either glitters or sinks into the ground, with a short seam between.
const glitterFade = 10

// The darkest and the brightest value of the sheet's mask: below the first a
// clump always glitters, above the last it never does.
const (
	glitterDim = 8
	glitterLit = 247
)

// groundBlock is the width and the height of the blocks the ground is read in:
// flecks are a pixel or three long, so the darkest pixel of a block of four by
// four is sure to be the black sheet under them.
const groundBlock = 4

// glitterSheet is the Glitter backdrop's sheet at a density of its flecks. The
// photograph is kept, and so is the ground under its flecks; moving the density
// composes the sheet again from the two, sinking whole clumps of flecks into
// the ground, so that the header's slider thins the dust as it is dragged.
type glitterSheet struct {
	// density is the share of the dust that still catches the light, in
	// percent: what the header's slider sets.
	density *ui.Signal[float64]

	src    *image.RGBA // the sheet as the photograph holds it
	ground *image.RGBA // the black sheet under the flecks
	sheet  *image.RGBA // the sheet as it is shown, at density
	mask   []uint8     // where the light still reaches, evenly across the sheet
	bmp    *ui.Bitmap  // sheet, as the painter shows it

	drawn  int  // the whole percent the sheet was drawn at; -1 before the first
	failed bool // the photograph did not decode
}

// newGlitterSheet returns the sheet at full density, drawn on first use.
func newGlitterSheet() *glitterSheet {
	return &glitterSheet{density: ui.NewSignal(100.0), drawn: -1}
}

// bitmap returns the sheet at its density, composing it again when the density
// has moved to another whole percent since the last frame. It returns nil when
// the photograph does not decode, which backdrop fills black.
func (g *glitterSheet) bitmap() *ui.Bitmap {
	if g.bmp == nil {
		if g.failed || !g.load() {
			return nil
		}
	}
	density := int(math.Round(min(max(g.density.Get(), 0), 100)))
	if density != g.drawn {
		g.draw(density)
		g.bmp.Update(g.sheet)
		g.drawn = density
	}
	return g.bmp
}

// load decodes the photograph and works out, once, the ground under its flecks
// and the clumps the slider lights.
func (g *glitterSheet) load() bool {
	img, err := jpeg.Decode(bytes.NewReader(glitterJPEG))
	if err != nil {
		g.failed = true
		return false
	}
	b := img.Bounds()
	g.src = image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(g.src, g.src.Bounds(), img, b.Min, draw.Src)
	g.ground = glitterGround(g.src)
	g.mask = glitterClumps(b.Dx(), b.Dy())
	g.sheet = image.NewRGBA(g.src.Bounds())
	g.bmp = ui.NewBitmap(g.sheet)
	return true
}

// draw composes the sheet at density: a pixel keeps its fleck where the clump it
// lies in is still lit, fading over the clump's edge, and falls back to the
// ground where it is not.
func (g *glitterSheet) draw(density int) {
	switch {
	case density >= 100:
		copy(g.sheet.Pix, g.src.Pix)
		return
	case density <= 0:
		copy(g.sheet.Pix, g.ground.Pix)
		return
	}
	lit := density * 255 / 100
	src, ground, out := g.src.Pix, g.ground.Pix, g.sheet.Pix
	for i, m := range g.mask {
		w := (lit-int(m))*255/glitterFade + 128
		j := i * 4
		switch {
		case w >= 255:
			out[j], out[j+1], out[j+2] = src[j], src[j+1], src[j+2]
		case w <= 0:
			out[j], out[j+1], out[j+2] = ground[j], ground[j+1], ground[j+2]
		default:
			for k := range 3 {
				s, gr := int(src[j+k]), int(ground[j+k])
				v := gr + ((s-gr)*w+127)/255
				out[j+k] = uint8(min(max(v, 0), 255))
			}
		}
		out[j+3] = 255
	}
}

// glitterGround finds the black sheet under the photograph's flecks: the
// darkest pixel of each block of four by four, which no fleck can be, smoothed
// between the blocks. The sheen and the mottling, tens of pixels across, stay;
// the flecks, a pixel or three long, are gone.
func glitterGround(src *image.RGBA) *image.RGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	bw, bh := (w+groundBlock-1)/groundBlock, (h+groundBlock-1)/groundBlock

	grid := make([]uint8, bw*bh*3)
	for by := range bh {
		y0, y1 := by*groundBlock, min((by+1)*groundBlock, h)
		for bx := range bw {
			x0, x1 := bx*groundBlock, min((bx+1)*groundBlock, w)
			r, g, bl := uint8(255), uint8(255), uint8(255)
			for y := y0; y < y1; y++ {
				row := src.Pix[y*src.Stride:]
				for x := x0; x < x1; x++ {
					i := x * 4
					r, g, bl = min(r, row[i]), min(g, row[i+1]), min(bl, row[i+2])
				}
			}
			j := (by*bw + bx) * 3
			grid[j], grid[j+1], grid[j+2] = r, g, bl
		}
	}

	// The block centres stay apart one block: the ground glides between them.
	xs, x1s, xts := make([]int, w), make([]int, w), make([]float32, w)
	for x := range w {
		f := (float32(x)+0.5)/groundBlock - 0.5
		n := int(math.Floor(float64(f)))
		xs[x], x1s[x] = clampIndex(n, bw), clampIndex(n+1, bw)
		xts[x] = smoothstep(f - float32(n))
	}

	out := image.NewRGBA(b)
	for y := range h {
		f := (float32(y)+0.5)/groundBlock - 0.5
		n := int(math.Floor(float64(f)))
		y0, y1 := clampIndex(n, bh), clampIndex(n+1, bh)
		ty := smoothstep(f - float32(n))
		r0, r1 := grid[y0*bw*3:], grid[y1*bw*3:]
		row := out.Pix[y*out.Stride:]
		for x := range w {
			tx := xts[x]
			i0, i1 := xs[x]*3, x1s[x]*3
			for k := range 3 {
				top := float32(r0[i0+k]) + (float32(r0[i1+k])-float32(r0[i0+k]))*tx
				bottom := float32(r1[i0+k]) + (float32(r1[i1+k])-float32(r1[i0+k]))*tx
				row[x*4+k] = uint8(top + (bottom-top)*ty + 0.5)
			}
			row[x*4+3] = 255
		}
	}
	return out
}

// glitterClumps is the sheet's unevenness: a smooth field across it, lit in
// clumps as a real sheet is. Each value is then replaced by its share of the
// sheet, so that the density is the very share of the sheet that glitters.
func glitterClumps(w, h int) []uint8 {
	const cell = 24
	gw, gh := w/cell+2, h/cell+2

	rng := rand.New(rand.NewPCG(23, 7))
	grid := make([]float32, gw*gh)
	for i := range grid {
		grid[i] = float32(rng.Float64())
	}

	field := make([]uint8, w*h)
	for y := range h {
		fy := float32(y) / cell
		y0 := int(fy)
		ty := smoothstep(fy - float32(y0))
		r0, r1 := grid[y0*gw:], grid[(y0+1)*gw:]
		row := field[y*w:]
		for x := range w {
			fx := float32(x) / cell
			x0 := int(fx)
			tx := smoothstep(fx - float32(x0))
			top := r0[x0] + (r0[x0+1]-r0[x0])*tx
			bottom := r1[x0] + (r1[x0+1]-r1[x0])*tx
			row[x] = uint8((top + (bottom-top)*ty) * 255)
		}
	}

	var hist [256]int
	for _, v := range field {
		hist[v]++
	}
	var cum int
	share := [256]uint8{}
	for v := range share {
		cum += hist[v]
		share[v] = uint8(glitterDim + cum*(glitterLit-glitterDim)/len(field))
	}
	for i, v := range field {
		field[i] = share[v]
	}
	return field
}

// smoothstep eases t toward its ends, so that the field and the ground curve
// rather than fold at the edge of a cell.
func smoothstep(t float32) float32 { return t * t * (3 - 2*t) }

// clampIndex keeps an index inside n cells.
func clampIndex(i, n int) int { return min(max(i, 0), n-1) }
