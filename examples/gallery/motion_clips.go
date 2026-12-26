package main

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/egoist/mygo/ui"
)

const (
	clipScale   = 1.5
	clipFrameMS = 33 // ~30 FPS
	// Advance adds one 16 ms frame; 17 ms + 16 ms = 33 ms per captured frame.
	clipAdvance = time.Duration(clipFrameMS)*time.Millisecond - testerRefresh
)

type motionClip struct {
	name string
	dark bool
	page int
	crop image.Rectangle // in DIPs
	run  func(*clipRecorder)
}

type clipRecorder struct {
	tt         *ui.Tester
	crop       image.Rectangle // in DIPs
	dir        string
	frames     []string
	err        error
	px, py     float32
	down       bool
	showCursor bool
}

func (r *clipRecorder) record() {
	if r.err == nil {
		r.err = r.capture()
	}
}

func (r *clipRecorder) capture() error {
	src := r.tt.Image()
	if src == nil {
		return fmt.Errorf("goglass: tester produced nil frame")
	}
	// Map DIP crop rectangle to physical pixels.
	b := src.Bounds()
	x0 := max(b.Min.X, int(math.Round(float64(r.crop.Min.X)*clipScale)))
	y0 := max(b.Min.Y, int(math.Round(float64(r.crop.Min.Y)*clipScale)))
	x1 := min(b.Max.X, int(math.Round(float64(r.crop.Max.X)*clipScale)))
	y1 := min(b.Max.Y, int(math.Round(float64(r.crop.Max.Y)*clipScale)))

	if x1 <= x0 || y1 <= y0 {
		return fmt.Errorf("goglass: empty frame for crop %v", r.crop)
	}
	dst := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1-y0))
	for y := y0; y < y1; y++ {
		for x := x0; x < x1; x++ {
			dst.Set(x-x0, y-y0, src.At(x, y))
		}
	}
	if r.showCursor {
		cx := (float64(r.px) - float64(r.crop.Min.X)) * clipScale
		cy := (float64(r.py) - float64(r.crop.Min.Y)) * clipScale
		drawPointerDisc(dst, cx, cy, r.down)
	}

	path := filepath.Join(r.dir, fmt.Sprintf("f%04d.png", len(r.frames)))
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(f, dst); err != nil {
		return errors.Join(err, f.Close())
	}
	if err := f.Close(); err != nil {
		return err
	}
	r.frames = append(r.frames, path)
	return nil
}

// drawPointerDisc paints a subtle iPadOS/visionOS-style translucent pointer disc
// so viewers can see hover trajectories, press compression, and drag motion.
func drawPointerDisc(img *image.NRGBA, cx, cy float64, pressed bool) {
	rad := 9.0 * clipScale
	if pressed {
		rad = 7.2 * clipScale
	}
	b := img.Bounds()
	x0 := max(b.Min.X, int(math.Floor(cx-rad-2)))
	x1 := min(b.Max.X-1, int(math.Ceil(cx+rad+2)))
	y0 := max(b.Min.Y, int(math.Floor(cy-rad-2)))
	y1 := min(b.Max.Y-1, int(math.Ceil(cy+rad+2)))

	fillA := 0.28
	rimA := 0.72
	if pressed {
		fillA = 0.42
		rimA = 0.88
	}
	for y := y0; y <= y1; y++ {
		dy := float64(y) + 0.5 - cy
		for x := x0; x <= x1; x++ {
			dx := float64(x) + 0.5 - cx
			d := math.Hypot(dx, dy)
			if d > rad+1.5 {
				continue
			}
			// Soft dark outer shadow halo for contrast on bright glass.
			if d > rad-0.5 {
				t := 1 - math.Abs(d-rad)/1.5
				if t > 0 {
					blendOver(img, x, y, color.NRGBA{0, 0, 0, uint8(t * 70)})
				}
			}
			// Translucent white disc + crisp rim.
			var a float64
			switch {
			case d <= rad-1.4:
				a = fillA
			case d <= rad:
				a = rimA
			case d < rad+1.0:
				a = rimA * (1 - (d - rad))
			}
			if a > 0 {
				blendOver(img, x, y, color.NRGBA{255, 255, 255, uint8(a * 255)})
			}
		}
	}
}

func blendOver(img *image.NRGBA, x, y int, src color.NRGBA) {
	if src.A == 0 {
		return
	}
	dst := img.NRGBAAt(x, y)
	sa := float64(src.A) / 255.0
	da := 1 - sa
	img.SetNRGBA(x, y, color.NRGBA{
		R: uint8(math.Round(float64(src.R)*sa + float64(dst.R)*da)),
		G: uint8(math.Round(float64(src.G)*sa + float64(dst.G)*da)),
		B: uint8(math.Round(float64(src.B)*sa + float64(dst.B)*da)),
		A: 255,
	})
}

func (r *clipRecorder) step(n int) {
	for range n {
		r.tt.Advance(clipAdvance)
		r.record()
	}
}

func (r *clipRecorder) moveInstant(x, y float32) {
	r.px, r.py = x, y
	r.tt.MoveTo(ui.Point{X: x, Y: y})
}

func (r *clipRecorder) glide(tx, ty float32, frames int) {
	sx, sy := r.px, r.py
	for i := 1; i <= frames; i++ {
		t := float32(i) / float32(frames)
		// Smoothstep cubic ease-in-out.
		e := t * t * (3 - 2*t)
		r.px = sx + (tx-sx)*e
		r.py = sy + (ty-sy)*e
		r.tt.MoveTo(ui.Point{X: r.px, Y: r.py})
		r.tt.Advance(clipAdvance)
		r.record()
	}
}

func (r *clipRecorder) press() {
	r.down = true
	r.tt.Press(ui.Point{X: r.px, Y: r.py}, 0)
	r.tt.Advance(clipAdvance)
	r.record()
}

func (r *clipRecorder) release() {
	r.down = false
	r.tt.Release(ui.Point{X: r.px, Y: r.py})
	r.tt.Advance(clipAdvance)
	r.record()
}

// Labels such as Overview also occur in the sidebar and window toolbar.
// Only point at controls that are visible in the recorded part of the page.
func (r *clipRecorder) target(text string) (float32, float32, bool) {
	if r.err != nil {
		return 0, 0, false
	}
	for _, node := range r.tt.AccessAll() {
		if node.Name != text || (node.Role != ui.RoleButton && node.Role != ui.RoleTab) ||
			node.Disabled || node.Bounds.W <= 0 || node.Bounds.H <= 0 {
			continue
		}
		p := node.Bounds.Center()
		if image.Pt(int(p.X), int(p.Y)).In(r.crop) {
			return p.X, p.Y, true
		}
	}
	r.err = fmt.Errorf("goglass: missing clip target %q in %v", text, r.crop)
	return 0, 0, false
}

func (r *clipRecorder) clickText(text string, moveFrames, holdFrames, settleFrames int) {
	x, y, ok := r.target(text)
	if !ok {
		return
	}
	r.glide(x, y, moveFrames)
	r.press()
	r.step(holdFrames)
	r.release()
	r.step(settleFrames)
}

func writeClips(dir string, base *demo) error {
	if _, err := exec.LookPath("img2webp"); err != nil {
		return fmt.Errorf("goglass: img2webp not found in PATH: %w", err)
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	contentCrop := image.Rect(240, 128, 932, 568) // 692x440 DIPs -> 1038x660 px at 1.5x

	clips := []motionClip{
		{
			name: "motion-slider",
			page: pageSlider,
			crop: image.Rect(244, 134, 924, 514),
			run: func(r *clipRecorder) {
				info, ok := r.tt.AccessByRole(ui.RoleSlider, "Brightness slider")
				if !ok {
					r.err = fmt.Errorf("goglass: missing brightness slider")
					return
				}
				b := info.Bounds
				midX := b.X + b.W*0.50
				midY := b.Y + b.H*0.50
				r.showCursor = true
				r.moveInstant(b.X+b.W*0.18, midY+52)
				r.step(6)
				// Glide onto knob: hover swell.
				r.glide(midX, midY, 12)
				r.step(6)
				// Press knob: optical lens droplet blooms + tooltip appears.
				r.press()
				r.step(8)
				// Smooth drag right to ~86%, then left to ~20%, then back to 50%.
				r.glide(b.X+b.W*0.86, midY, 18)
				r.step(5)
				r.glide(b.X+b.W*0.20, midY, 24)
				r.step(5)
				r.glide(midX, midY, 16)
				r.step(4)
				// Release: spring rebound back to resting knob.
				r.release()
				r.step(10)
				r.glide(b.X+b.W*0.18, midY+52, 10)
				r.step(6)
			},
		},
		{
			name: "motion-tabs",
			page: pageTabBars,
			crop: contentCrop,
			run: func(r *clipRecorder) {
				r.showCursor = true
				ox, oy, ok := r.target("Overview")
				if !ok {
					return
				}
				r.moveInstant(ox-40, oy+60)
				r.step(6)
				// Click through Analytics -> Settings -> Overview so both Row and Stacked bars glide in lockstep.
				r.clickText("Analytics", 12, 4, 14)
				r.clickText("Settings", 14, 4, 14)
				r.clickText("Overview", 14, 4, 14)
				// Click through equal-width badge tabs: Review -> Archive -> Inbox.
				r.clickText("Review", 12, 4, 12)
				r.clickText("Archive", 12, 4, 12)
				r.clickText("Inbox", 12, 4, 14)
				r.glide(ox-40, oy+60, 10)
				r.step(6)
			},
		},
		{
			name: "motion-buttons",
			page: pageButtons,
			crop: image.Rect(244, 134, 924, 590),
			run: func(r *clipRecorder) {
				r.showCursor = true
				px, py, ok := r.target("Primary")
				if !ok {
					return
				}
				r.moveInstant(px-30, py+48)
				r.step(5)
				// Glide across buttons to showcase immediate dual-axis hover swell & pointer light.
				for _, label := range []string{"Primary", "Outline", "Secondary", "Destructive", "Glass"} {
					x, y, found := r.target(label)
					if !found {
						return
					}
					r.glide(x, y, 10)
					r.step(5)
				}
				// Press & bounce Glass button.
				r.press()
				r.step(8)
				r.release()
				r.step(10)
				// Glide to Pill destructive and press & bounce.
				r.clickText("Pill destructive", 14, 8, 12)
				// Glide to New file and press & bounce.
				r.clickText("New file", 14, 7, 12)
				r.glide(px-30, py+48, 10)
				r.step(6)
			},
		},
		{
			name: "motion-capsule",
			dark: true,
			page: pageCapsule,
			crop: image.Rect(244, 134, 924, 534),
			run: func(r *clipRecorder) {
				r.showCursor = true
				mx, my, ok := r.target("-15%")
				if !ok {
					return
				}
				r.moveInstant(mx+180, my+36)
				r.step(6)
				// Drop liquid level twice so waves slosh and meniscus shifts.
				r.clickText("-15%", 10, 4, 12)
				r.press()
				r.step(4)
				r.release()
				r.step(14)
				// Raise level once, then Reset back to starting heights.
				r.clickText("+15%", 10, 4, 14)
				r.clickText("Reset", 10, 4, 18)
				r.glide(mx+180, my+36, 10)
				r.step(8)
			},
		},
	}

	for _, c := range clips {
		if err := writeClip(dir, base, c); err != nil {
			return fmt.Errorf("%s: %w", c.name, err)
		}
	}
	return nil
}

func writeClip(dir string, base *demo, c motionClip) (err error) {
	tmpDir, err := os.MkdirTemp("", "goglass-clip-"+c.name+"-*")
	if err != nil {
		return err
	}

	defer func() { err = errors.Join(err, os.RemoveAll(tmpDir)) }()

	app := newDemo()
	app.photo, app.photoDark = base.photo, base.photoDark
	app.appearance.Set(appearanceLight)
	if c.dark {
		app.appearance.Set(appearanceDark)
	}
	app.skin.Set(skinLens)
	app.backdrop.Set(backdropMesh)
	app.softwareLens = true
	app.page.Set(c.page)

	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{Now: shotEpoch})
	tt.SetScale(clipScale)
	tt.Advance(250*time.Millisecond - testerRefresh)

	rec := &clipRecorder{
		tt:   tt,
		crop: c.crop,
		dir:  tmpDir,
	}
	c.run(rec)
	tt.Close()
	if rec.err != nil {
		return rec.err
	}
	if len(rec.frames) == 0 {
		return fmt.Errorf("goglass: no frames captured")
	}

	outPath := filepath.Join(dir, c.name+".webp")
	args := []string{"-loop", "0", "-lossy", "-q", "80", "-m", "4", "-d", fmt.Sprintf("%d", clipFrameMS)}
	args = append(args, rec.frames...)
	args = append(args, "-o", outPath)
	cmd := exec.Command("img2webp", args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("goglass: img2webp %s: %w\n%s", outPath, err, string(out))
	}
	fi, err := os.Stat(outPath)
	if err != nil {
		return err
	}
	if fi.Size() == 0 {
		return fmt.Errorf("goglass: empty output %s", outPath)
	}
	fmt.Printf("%s (%d frames, %.1f KB)\n", outPath, len(rec.frames), float64(fi.Size())/1024)
	return nil
}
