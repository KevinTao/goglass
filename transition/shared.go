package transition

import (
	"math"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Photo describes a center-cropped photo in local DIPs. ID must identify
// the same asset across thumbnail and full-resolution bitmaps. Set Offscreen
// for a scrolled-away source and Zoomed for a host-controlled crop.
type Photo struct {
	ID                string
	Image             *ui.Bitmap
	Rect              ui.Rect
	Radius            float32
	Offscreen, Zoomed bool
}

// SharedElement adds a decorative photo above both layers. Supply the stable
// asset ID and a reactive resolver for both endpoints, relative to the
// container's current bounds. Give the container a size. Nil disables it.
// Missing/mismatched identity, zoom or an invisible endpoint cross-fades
// in place. Missing images and empty rectangles draw nothing. The host owns
// the bitmaps, navigation and accessible content.
func SharedElement(id string, resolve func(bounds ui.Rect) (from, to Photo)) Option {
	return optionFunc(func(c *config) { c.shared = resolve; c.sharedID = id })
}

func (p Photo) visible(bounds ui.Rect) bool {
	r := p.Rect
	sum := float64(r.X + r.Y + r.W + r.H)
	return !p.Offscreen && p.Image != nil && !math.IsNaN(sum) && !math.IsInf(sum, 0) && !r.Intersect(bounds).Empty()
}

func interpolate(a, b Photo, v float32) (ui.Rect, float32) {
	mix := func(x, y float32) float32 { return x + (y-x)*v }
	return ui.Rect{X: mix(a.Rect.X, b.Rect.X), Y: mix(a.Rect.Y, b.Rect.Y), W: mix(a.Rect.W, b.Rect.W), H: mix(a.Rect.H, b.Rect.H)}, mix(a.Radius, b.Radius)
}

type pair struct {
	from, to Photo
	move     bool
}

func resolvePair(id string, bounds ui.Rect, a, b Photo) pair {
	if !a.visible(bounds) {
		a = Photo{}
	}
	if !b.visible(bounds) {
		b = Photo{}
	}
	move := id != "" && id == a.ID && id == b.ID && !a.Zoomed && !b.Zoomed
	return pair{a, b, move}
}

func (t Transition) shared(id string, resolve func(ui.Rect) (Photo, Photo)) {
	size := t.Size()
	photos := ui.NewMemo(func() pair {
		s := size.Get()
		r := ui.Rect{W: s.Width, H: s.Height}
		if r.Empty() {
			return pair{}
		}
		a, b := resolve(r)
		// Keep only the current image in the memo between transitions.
		if t.Settled() {
			if t.Open() {
				a = Photo{}
			} else {
				b = Photo{}
			}
		}
		return resolvePair(id, r, a, b)
	})
	for _, dest := range []bool{false, true} {
		ui.Show(func() bool { return t.Open() == dest || !t.Settled() }, func() {
			layer := ui.Box().IgnoreInput(true).AccessHidden(true).Style(sty.Position(sty.Absolute), sty.Insets(0), sty.Overflow(sty.Clip),
				sty.Opacity(func() float32 {
					if dest {
						// One opaque layer is enough for a shared bitmap.
						if pair := photos.Get(); pair.move && pair.from.Image == pair.to.Image {
							return 0
						}
						return t.Progress()
					}
					if photos.Get().move {
						return 1
					}
					return 1 - t.Progress()
				}))
			ui.Effect(func() { photos.Get(); t.phase.Get(); layer.Repaint() })
			layer.Draw(func(p *ui.Painter, box ui.Rect) {
				set := photos.Peek()
				photo := set.from
				if dest {
					photo = set.to
				}
				if photo.Image == nil {
					return
				}
				r, rad := photo.Rect, photo.Radius
				if set.move {
					r, rad = interpolate(set.from, set.to, ui.Untrack(t.Progress))
				}
				if !(rad > 0) {
					rad = 0
				}
				r.X += box.X
				r.Y += box.Y
				p.Clip(r, min(rad, r.W/2, r.H/2), func() { p.Image(photo.Image, r, ui.Cover) })
			})
		})
	}
}
