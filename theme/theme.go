// Package theme holds goglass's design tokens: the colors, radii and blur
// distances of Solid Glass — the design system of
// https://deeplethe.github.io/solid-glass — written as mygo colors for native
// UI.
//
// Solid Glass stands between flat design and liquid glass. Every surface is a
// thick pane of smoky glass with very little see-through: from a distance it
// reads as solid, and only close up as glass. What makes it glass is at its
// edges — a line of light along the top, a hairline all round, a shadow
// gathered underneath. The face itself is neutral grey: it takes no color from
// what is behind it, bends nothing and does not flow.
//
// A Theme is resolved from the desktop's appearance, so the same view builds
// light or dark:
//
//	t := theme.Resolve(c)
//	ui.Column(c).Background(t.Background)
//
// Theme.UI turns the tokens into a *ui.Theme, so mygo's own widgets sit on the
// same material beside goglass's components.
package theme

import (
	"runtime"
	"sync"
	"weak"

	"github.com/egoist/mygo/ui"
)

// Theme is one appearance of Solid Glass: its panes, its finish and the
// distances its components are laid out by. Light and Dark return its two
// appearances; Resolve picks the one the desktop asks for.
//
// The names are shadcn/ui's, so a component written against shadcn's tokens
// reads the same here, as the original theme swaps one set of CSS variables
// for the other.
type Theme struct {
	// Dark reports the appearance, and selects it in Theme.UI.
	Dark bool

	// The page and what is written on it.
	Background ui.Color
	Foreground ui.Color

	// Thickness: panel < card < popover. Thicker is more opaque.
	Panel   ui.Color
	Card    ui.Color
	Popover ui.Color

	// Primary is the ink of the one solid pane, PrimaryText what is written
	// on it.
	Primary     ui.Color
	PrimaryText ui.Color

	Secondary     ui.Color
	SecondaryText ui.Color

	Muted     ui.Color
	MutedText ui.Color

	Accent     ui.Color
	AccentText ui.Color

	Destructive ui.Color
	Link        ui.Color
	// Progress is the fill of a progress bar: a bright azure, so that work
	// under way catches the eye on either appearance.
	Progress ui.Color

	// Border outlines controls, Input a field, Ring marks the focus.
	Border ui.Color
	Input  ui.Color
	Ring   ui.Color

	// The finish. Rim is the line of light along a pane's top edge, Inner a
	// faint second line inside it, Edge the hairline round the outside and
	// Shade the shadow underneath. Contact is the tight shadow of something
	// that rests on the page.
	Rim     ui.Color
	Inner   ui.Color
	Edge    ui.Color
	Shade   ui.Color
	Contact ui.Color
	Lift    ui.Color

	// WellShade is the shadow under the upper lip of a tray or a track, and
	// WellRim the light along its lower one: a groove the page recedes into,
	// where a pane stands on the page.
	WellShade ui.Color
	WellRim   ui.Color

	// Control is the fill of clear glass, ControlRim the light along its top
	// edge. Hover and HoverFaint tint what the pointer is over; State is the
	// one state of a chosen or expanded control, StateRim the light along its
	// top edge and StateEdge its hairline.
	Control    ui.Color
	ControlRim ui.Color
	Hover      ui.Color
	HoverFaint ui.Color
	State      ui.Color
	StateRim   ui.Color
	StateEdge  ui.Color

	// PopoverEdge is the hairline round a popover and PopoverUnder the shade
	// along its bottom edge: the thickest pane keeps a firmer hairline than a
	// card, since nearly white glass would lose its edge in the light.
	PopoverEdge  ui.Color
	PopoverUnder ui.Color

	// PrimarySolid is how much of Primary the solid pane keeps, from 0 to 1:
	// 88% in daylight, 86% in the dark, and 10 points less under the pointer.
	// PrimaryRim lights its top edge, PrimaryUnder shades its bottom one,
	// PrimaryInner is the faint line inside it and PrimaryEdge is mixed into
	// its hairline.
	PrimarySolid float32
	PrimaryRim   ui.Color
	PrimaryUnder ui.Color
	PrimaryInner ui.Color
	PrimaryEdge  ui.Color

	// Field is the fill of a field, FieldRim the light along its top edge and
	// FieldEdge its hairline. FocusLine draws the hairline of a field being
	// typed into, which is all the design system lights there.
	Field     ui.Color
	FieldRim  ui.Color
	FieldEdge ui.Color
	FocusLine ui.Color

	// Radius rounds a pane, ControlRadius a control on it (the two are the
	// CSS theme's --radius and --radius-control, in DIPs).
	Radius        float32
	ControlRadius float32

	// Hairline is the thickness of the lines that make a pane read: its
	// edge, the line of light along its top, the ring inside it and the mark
	// of a field. Half a DIP is one device pixel on a 2x display, and one
	// where a DIP is a pixel; mygo rounds a line to a whole device pixel and
	// never to nothing, so the hairline is a crisp pixel at either scale,
	// where a whole DIP is a band two pixels thick on a Retina display.
	Hairline float32

	// Blur is how much what is behind a pane blurs, in DIPs (a Gaussian's
	// standard deviation, as CSS's blur() takes it), ControlBlur the same for
	// a control. 0 draws no backdrop blur: a pane then shows only its fill.
	Blur        float32
	ControlBlur float32
}

// Light returns Solid Glass in daylight: smoked white panes on a cool grey
// page.
func Light() Theme { return light }

var light = makeLight()

func makeLight() Theme {
	return Theme{
		Dark:       false,
		Background: ui.Oklch(0.925, 0.007, 265),
		Foreground: ui.Oklch(0.16, 0, 0),

		Panel:   ui.Oklch(0.975, 0.004, 265).Alpha(0.44),
		Card:    ui.Oklch(0.98, 0.004, 265).Alpha(0.60),
		Popover: ui.Oklch(0.985, 0.003, 265).Alpha(0.96),

		Primary:     ui.Oklch(0.2, 0, 0),
		PrimaryText: ui.Oklch(0.985, 0, 0),

		Secondary:     ui.Oklch(0.3, 0.02, 265).Alpha(0.09),
		SecondaryText: ui.Oklch(0.2, 0, 0),

		Muted:     ui.Oklch(0.3, 0.02, 265).Alpha(0.07),
		MutedText: ui.Oklch(0.47, 0, 0),

		Accent:     ui.Oklch(0.3, 0.02, 265).Alpha(0.09),
		AccentText: ui.Oklch(0.2, 0, 0),

		Destructive: ui.Oklch(0.577, 0.245, 27.325),
		Link:        ui.Oklch(0.5, 0.17, 255),
		Progress:    ui.Oklch(0.63, 0.16, 245),

		Border: ui.Oklch(0.3, 0.02, 265).Alpha(0.20),
		Input:  ui.Oklch(0.3, 0.02, 265).Alpha(0.15),
		Ring:   ui.Oklch(0.7, 0, 0),

		Rim:     ui.Oklch(1, 0, 0).Alpha(0.90),
		Inner:   ui.Oklch(1, 0, 0).Alpha(0.50),
		Edge:    ui.Oklch(0.38, 0.03, 265).Alpha(0.30),
		Shade:   ui.Oklch(0.3, 0.06, 265).Alpha(0.28),
		Contact: ui.Oklch(0.25, 0.03, 265).Alpha(0.06),
		Lift:    ui.Oklch(0.25, 0.03, 265).Alpha(0.14),

		WellShade: ui.Oklch(0.3, 0.06, 265).Alpha(0.14),
		WellRim:   ui.Oklch(1, 0, 0).Alpha(0.85),

		Control:    ui.Oklch(1, 0, 0).Alpha(0.55),
		ControlRim: ui.Oklch(1, 0, 0).Alpha(0.80),
		Hover:      ui.Oklch(0.3, 0.02, 265).Alpha(0.10),
		HoverFaint: ui.Oklch(0.3, 0.02, 265).Alpha(0.055),
		State:      ui.Oklch(0.3, 0.02, 265).Alpha(0.09),
		StateRim:   ui.Oklch(1, 0, 0).Alpha(0.85),
		StateEdge:  ui.Oklch(0.3, 0.02, 265).Alpha(0.13),

		PopoverEdge:  ui.Oklch(0.38, 0.03, 265).Alpha(0.22),
		PopoverUnder: ui.Oklch(0.38, 0.03, 265).Alpha(0.16),

		PrimarySolid: 0.88,
		PrimaryRim:   ui.Oklch(1, 0, 0).Alpha(0.30),
		PrimaryUnder: ui.Oklch(0, 0, 0).Alpha(0.45),
		PrimaryInner: ui.Oklch(1, 0, 0).Alpha(0.07),
		PrimaryEdge:  ui.Oklch(0.2, 0, 0).Alpha(0.30),

		Field:     ui.Oklch(1, 0, 0).Alpha(0.60),
		FieldRim:  ui.Oklch(1, 0, 0),
		FieldEdge: ui.Oklch(0.3, 0.02, 265).Alpha(0.20),
		FocusLine: ui.Oklch(0.2, 0, 0).Alpha(0.50),

		Radius:        14,
		ControlRadius: 11.2,
		Hairline:      0.5,

		Blur:        26,
		ControlBlur: 14,
	}
}

// Dark returns Solid Glass as designed: smoked panes on an even, unlit page.
func Dark() Theme { return dark }

var dark = makeDark()

func makeDark() Theme {
	return Theme{
		Dark:       true,
		Background: ui.Oklch(0.16, 0, 0),
		Foreground: ui.Oklch(0.985, 0, 0),

		Panel:   ui.Oklch(1, 0, 0).Alpha(0.045),
		Card:    ui.Oklch(0.31, 0, 0).Alpha(0.46),
		Popover: ui.Oklch(0.22, 0, 0).Alpha(0.96),

		Primary:     ui.Oklch(0.94, 0, 0),
		PrimaryText: ui.Oklch(0.18, 0, 0),

		Secondary:     ui.Oklch(1, 0, 0).Alpha(0.10),
		SecondaryText: ui.Oklch(0.985, 0, 0),

		Muted:     ui.Oklch(1, 0, 0).Alpha(0.07),
		MutedText: ui.Oklch(0.72, 0, 0),

		Accent:     ui.Oklch(1, 0, 0).Alpha(0.08),
		AccentText: ui.Oklch(0.98, 0, 0),

		Destructive: ui.Oklch(0.704, 0.191, 22.216),
		Link:        ui.Oklch(0.76, 0.12, 250),
		Progress:    ui.Oklch(0.73, 0.15, 245),

		Border: ui.Oklch(1, 0, 0).Alpha(0.18),
		Input:  ui.Oklch(1, 0, 0).Alpha(0.13),
		Ring:   ui.Oklch(0.52, 0, 0),

		Rim:     ui.Oklch(1, 0, 0).Alpha(0.16),
		Inner:   ui.Oklch(1, 0, 0).Alpha(0.08),
		Edge:    ui.Oklch(1, 0, 0).Alpha(0.22),
		Shade:   ui.Oklch(0, 0, 0).Alpha(0.60),
		Contact: ui.Oklch(0, 0, 0).Alpha(0.10),
		Lift:    ui.Oklch(0, 0, 0).Alpha(0.22),

		WellShade: ui.Oklch(0, 0, 0).Alpha(0.38),
		WellRim:   ui.Oklch(1, 0, 0).Alpha(0.09),

		Control:    ui.Oklch(1, 0, 0).Alpha(0.07),
		ControlRim: ui.Oklch(1, 0, 0).Alpha(0.11),
		Hover:      ui.Oklch(1, 0, 0).Alpha(0.08),
		HoverFaint: ui.Oklch(1, 0, 0).Alpha(0.04),
		State:      ui.Oklch(1, 0, 0).Alpha(0.07),
		StateRim:   ui.Oklch(1, 0, 0).Alpha(0.11),
		StateEdge:  ui.Oklch(1, 0, 0).Alpha(0.06),

		PopoverEdge:  ui.Oklch(1, 0, 0).Alpha(0.06),
		PopoverUnder: ui.Oklch(0, 0, 0).Alpha(0),

		PrimarySolid: 0.86,
		PrimaryRim:   ui.Oklch(1, 0, 0),
		PrimaryUnder: ui.Oklch(0, 0, 0).Alpha(0.22),
		PrimaryInner: ui.Oklch(0, 0, 0).Alpha(0.07),
		PrimaryEdge:  ui.Oklch(1, 0, 0).Alpha(0.26),

		Field:     ui.Oklch(1, 0, 0).Alpha(0.06),
		FieldRim:  ui.Oklch(1, 0, 0).Alpha(0.15),
		FieldEdge: ui.Oklch(1, 0, 0).Alpha(0.14),
		FocusLine: ui.Oklch(1, 0, 0).Alpha(0.40),

		Radius:        14,
		ControlRadius: 11.2,
		Hairline:      0.5,

		Blur:        26,
		ControlBlur: 14,
	}
}

// Resolve returns the theme for the appearance c is drawn in, so a view
// follows the desktop, and a ui.Themed subtree of its own.
func Resolve(c *ui.Context) Theme {
	u := c.Theme()
	if tokens, ok := customThemes.Load(weak.Make(u)); ok {
		return tokens.(Theme)
	}
	if u.Dark {
		return Dark()
	}
	return Light()
}

// mygo scopes themes by pointer. Keep the extra glass tokens for the lifetime
// of a customized UI theme, including when multiple windows use different ones.
var customThemes sync.Map // weak.Pointer[ui.Theme] -> Theme

// UI returns the tokens as a *ui.Theme, for ui.Themed and for mygo's own
// widgets: the page's colors, the accent the ink's, and a 2 DIP focus ring
// with a 1 DIP offset, as Solid Glass draws it.
func (t Theme) UI() *ui.Theme {
	var u *ui.Theme
	if t.Dark {
		u = ui.DarkTheme()
	} else {
		u = ui.LightTheme()
	}
	u.Background = t.Background
	u.Surface = t.Card
	u.SurfaceHover = t.Muted
	u.SurfacePressed = t.Secondary
	u.Border = t.Border
	u.Text = t.Foreground
	u.TextMuted = t.MutedText
	u.Accent = t.Primary
	u.AccentHover = t.Primary.MixOklab(t.Foreground, 0.12)
	u.AccentPressed = t.Primary.MixOklab(t.Foreground, 0.20)
	u.AccentText = t.PrimaryText
	u.Danger = t.Destructive
	u.Selection = t.Ring.Alpha(0.35)
	u.Focus = t.FocusLine
	u.FocusRingWidth = 2
	u.FocusRingOffset = 1
	u.Scrollbar = t.Foreground.Alpha(0.28)
	u.Radius = 8
	if t != light && t != dark {
		key := weak.Make(u)
		customThemes.Store(key, t)
		runtime.AddCleanup(u, func(k weak.Pointer[ui.Theme]) { customThemes.Delete(k) }, key)
	}
	return u
}

// Solid returns c at pct of full alpha, as CSS's
// color-mix(in oklch, c pct%, transparent): a pane of clear glass is a
// translucent fill, not a lighter color.
func Solid(c ui.Color, pct float32) ui.Color {
	return c.Alpha(pct / 100)
}

// Mix returns a and b mixed in the Oklab space, pctA of the way from b to a,
// as CSS's color-mix(in oklab, a pctA%, b) does, alpha included.
func Mix(a, b ui.Color, pctA float32) ui.Color {
	return a.MixOklab(b, 1-pctA/100)
}

// PrimaryFill is the solid pane of a primary button, thinned by 10 points
// under the pointer, as CSS thins it: it does not change color.
func (t Theme) PrimaryFill(hovered bool) ui.Color {
	solid := t.PrimarySolid
	if hovered {
		solid -= 0.10
	}
	return t.Primary.Alpha(solid)
}

// PrimaryHairline is the hairline round a primary button: the ink toned
// toward the edge's own color, as CSS mixes them in oklab. A grey one round
// ink of a color would read as an outline drawn round it.
func (t Theme) PrimaryHairline() ui.Color {
	return Mix(t.Primary, t.PrimaryEdge, 55)
}
