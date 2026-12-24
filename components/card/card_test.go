package card_test

import (
	"bytes"
	"image"
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/theme"
)

func TestSections(t *testing.T) {
	clicked := 0
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"),
				card.Description("Ship the build to everyone."),
				card.Content(func() { ui.Text("Ready when you are.") }),
				card.Footer(func() {
					button.New("Ship it", button.Primary, button.MD, button.OnClick(func() { clicked++ }))
				}),
			)
		})
	}
	tt := ui.NewTester(view, 420, 300)
	for _, want := range []string{"Deploy", "Ship the build to everyone.", "Ready when you are."} {
		if !tt.HasText(want) {
			t.Errorf("no %q in the card: %v", want, tt.Texts())
		}
	}
	if err := tt.Click("Ship it"); err != nil {
		t.Fatal(err)
	}
	if clicked != 1 {
		t.Errorf("the footer's button ran %d times", clicked)
	}
}

// TestLiquid checks that a card on the glass plugin's pane draws and keeps its
// sections.
func TestLiquid(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Liquid"), card.Content(func() { ui.Text("Through the glass.") }), card.Liquid(true))
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Advance(200e6)
	if !tt.HasText("Liquid") || tt.Image() == nil {
		t.Error("the liquid card drew nothing")
	}
}

func TestFlatPaneReducesTransparency(t *testing.T) {
	tokens := theme.Light()
	tokens.Blur = 0
	themeUI := tokens.UI()
	backdrop := ui.NewSignal(sty.RGB(0, 0, 0))
	tt := ui.NewTester(func() {
		ui.Themed(themeUI).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(backdrop), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			card.New(card.Content(func() { ui.Box().Style(sty.Height(100)) })).Style(sty.Width(240))
		})
	}, 360, 240)
	tt.SetScale(1)
	translucent := tt.Image().RGBAAt(180, 120)
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true})
	onBlack := tt.Image().RGBAAt(180, 120)
	backdrop.Set(sty.RGB(255, 255, 255))
	tt.Frame()
	if onWhite := tt.Image().RGBAAt(180, 120); onBlack != onWhite || onBlack == translucent {
		t.Fatalf("flat card should become opaque, got normal %v, reduced on black %v and on white %v", translucent, onBlack, onWhite)
	}
}

// TestPane checks the card's face: the design system's card fill over the page,
// with its hairline outside the edge.
func TestPane(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			card.New(card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) }))
		})
	}
	tt := ui.NewTester(view, 320, 160)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)
	img := tt.Image()

	at := func(x, y int) (uint8, uint8, uint8) {
		i := img.PixOffset(x, y)
		return img.Pix[i], img.Pix[i+1], img.Pix[i+2]
	}
	// The content box, clear of text: the card fill over the page.
	token := theme.Light().Card
	a := float64(token.A) / 255
	r, g, b := at(160, 56) // the middle of the pane, clear of the corners
	for i, got := range []uint8{r, g, b} {
		want := a*float64([]uint8{token.R, token.G, token.B}[i]) + (1-a)*float64([]uint8{200, 210, 220}[i])
		if math.Abs(float64(got)-want) > 3 {
			t.Errorf("card face channel %d = %d; want %.0f", i, got, want)
		}
	}
	// The hairline stands just outside the card, over the page, and reads:
	// a pane on a busy page needs an edge, not a hint of one.
	if edge, _, _ := at(19, 56); edge > 180 {
		t.Errorf("the card's hairline reads %d over a page of 200; want at least 20 darker", edge)
	}
}

// TestHairlineIsOnePixel checks the finish is drawn in hairlines: the edge
// round a pane and the line of light along its top are one device pixel each at
// the window's scale. A whole DIP would be two device pixels on a Retina
// display, and a pane would read as a band rather than as an edge.
func TestHairlineIsOnePixel(t *testing.T) {
	page := sty.RGB(200, 210, 220)
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			card.New(card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) }))
		})
	}
	for _, scale := range []int{1, 2} {
		tt := ui.NewTester(view, 320, 160)
		tt.SetScale(float32(scale))
		tt.Advance(250 * time.Millisecond)
		img := tt.Image()
		x := 160 * scale
		edge, light := 0, 0
		for y := 18 * scale; y < 24*scale; y++ {
			switch r := int(img.RGBAAt(x, y).R); {
			case r < 180: // the hairline, darker than the page and its shadows
				edge++
			case r > 240: // the line of light, brighter than the fill
				light++
			}
		}
		if edge != 1 || light != 1 {
			t.Errorf("at scale %d the edge covers %d device pixels and the light %d; want one each",
				scale, edge, light)
		}
	}
}

func TestGrowAppliesToCard(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		tt := ui.NewTester(func() {
			ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
				card.New(card.Title("Title"), card.Liquid(liquid)).Style(sty.Grow(1)).Role(ui.RoleGroup).Label("card")
			})
		}, 320, 100)
		a, ok := tt.AccessByRole(ui.RoleGroup, "card")
		if !ok || a.Bounds.W != 320 {
			t.Fatalf("liquid=%v: card bounds %v", liquid, a.Bounds)
		}
	}
}

func TestFooterDividerIsAboveFooter(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(10), sty.Background(sty.RGB(220, 220, 220))).Children(func() {
			card.New(card.Footer(func() { ui.Box().Style(sty.Width(4), sty.Height(10)) }))
		})
	}, 240, 100)
	tt.SetScale(1)
	img := tt.Image()
	// The footer starts after the card's 16-DIP top padding.
	top := img.RGBAAt(120, 26).R
	inside := img.RGBAAt(120, 27).R
	if int(inside)-int(top) < 10 {
		t.Fatalf("footer top %d, fill %d; expected a divider above the fill", top, inside)
	}
}

// TestFollowsThePointer checks that a card pressed on a part of its own and
// moved follows the pointer a little, then settles.
func TestFollowsThePointer(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"), card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) })).
				Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleGroup, "card")
	if !ok {
		t.Fatal("no card")
	}
	before := info.Bounds
	x, y := before.X+before.W/2, before.Y+before.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	beforeCenter := before.X + before.W/2
	if center := info.Bounds.X + info.Bounds.W/2; center <= beforeCenter+0.05 {
		t.Errorf("the card's middle is at %v after a 30 DIP drag from %v; want it to follow", center, beforeCenter)
	}
	if info.Bounds.W <= before.W+0.2 {
		t.Errorf("the card is %v wide after the drag; want it stretched from %v", info.Bounds.W, before.W)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
	tt.Advance(700 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	if math.Abs(float64(info.Bounds.X+info.Bounds.W/2-beforeCenter)) > 0.75 {
		t.Errorf("the card settled at %v; want its place %v", info.Bounds.X+info.Bounds.W/2, beforeCenter)
	}
}

// TestAChildKeepsThePress checks that a press on a control inside a card is the
// control's: the control follows, and the card stays where it is.
func TestAChildKeepsThePress(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"),
				card.Footer(func() {
					button.New("Ship it", button.Primary, button.MD)
				}),
			)
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	title, ok := tt.Find("Deploy")
	if !ok {
		t.Fatal("no title")
	}
	ship, ok := tt.Find("Ship it")
	if !ok {
		t.Fatal("no footer button")
	}
	x, y := ship.X+ship.W/2, ship.Y+ship.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	titleAfter, _ := tt.Find("Deploy")
	if math.Abs(float64(titleAfter.X-title.X)) > 0.5 {
		t.Errorf("the card moved to %v from %v for a press on its button", titleAfter.X, title.X)
	}
	shipAfter, _ := tt.Find("Ship it")
	if shipAfter.X+shipAfter.W/2 <= ship.X+ship.W/2+0.1 {
		t.Errorf("the footer button center is at %v after a drag from %v; want it to follow", shipAfter.X+shipAfter.W/2, ship.X+ship.W/2)
	}
}

// TestPressedCardLightsThePointer checks the highlight: it appears where the
// card is pressed and follows the pointer as it is dragged.
func TestPressedCardLightsThePointer(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New().Style(sty.Width(300), sty.Height(160)).Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 380, 240)
	tt.SetScale(1)
	tt.SetDark(true) // the highlight needs headroom to show
	tt.Advance(300 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleGroup, "card")
	if !ok {
		t.Fatal("no card")
	}
	a := info.Bounds
	bright := func(r ui.Rect, at float32) uint8 {
		img := tt.Image()
		i := img.PixOffset(int(r.X+at), int(r.Y+r.H/2))
		return img.Pix[i]
	}
	left, right := float32(40), a.W-40
	rest := bright(a, right)
	x, y := a.X+left, a.Y+a.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(200 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RoleGroup, "card")
	if lit := bright(pressed.Bounds, left); lit <= rest+3 {
		t.Errorf("the pressed card is %d at the pointer; want more than %d", lit, rest+3)
	}
	if far := bright(pressed.Bounds, right); far > rest+3 {
		t.Errorf("the card is %d away from the pointer; want the page's %d", far, rest)
	}

	// Drag the pointer across the card: the light goes with it.
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + (a.X+right-x)*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	moved, _ := tt.AccessByRole(ui.RoleGroup, "card")
	if lit := bright(moved.Bounds, right); lit <= rest+3 {
		t.Errorf("after the drag the card is %d at the pointer; want more than %d", lit, rest+3)
	}
	tt.Release(ui.Point{X: a.X + right, Y: y})
}

// TestPressGrowthCarriesTheTitle checks that a pressed card grows its title
// with it.
func TestPressGrowthCarriesTheTitle(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"), card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) })).
				Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(300 * time.Millisecond)
	info, _ := tt.AccessByRole(ui.RoleGroup, "card")
	b := info.Bounds
	glyphs := func(r ui.Rect) int {
		img := tt.Image()
		x0, x1 := 10000, -1
		for y := int(r.Y); y < int(r.Y+r.H); y++ {
			for x := int(r.X); x < int(r.X+r.W); x++ {
				if img.RGBAAt(x, y).R < 80 {
					x0, x1 = min(x0, x), max(x1, x)
				}
			}
		}
		return x1 - x0 + 1
	}
	title, ok := tt.Find("Deploy")
	if !ok {
		t.Fatal("no title")
	}
	w0 := glyphs(title)
	tt.Press(ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}, 0)
	tt.Advance(300 * time.Millisecond)
	title, _ = tt.Find("Deploy")
	if w1 := glyphs(title); w1 <= w0 {
		t.Errorf("the title is %d wide pressed, was %d; want it to grow with the card", w1, w0)
	}
}

// TestDragFollowDisabled checks that DragFollow(false) stops the card from
// moving with a drag while preserving PressGrow.
func TestDragFollowDisabled(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"),
				card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) }),
				card.DragFollow(false),
			).Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleGroup, "card")
	if !ok {
		t.Fatal("no card")
	}
	before := info.Bounds
	beforeCenter := before.X + before.W/2
	x, y := beforeCenter, before.Y+before.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Advance(150 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	afterCenter := info.Bounds.X + info.Bounds.W/2
	if math.Abs(float64(afterCenter-beforeCenter)) > 0.25 {
		t.Errorf("card center moved to %v from %v with DragFollow(false)", afterCenter, beforeCenter)
	}
	if info.Bounds.W <= before.W+0.5 {
		t.Errorf("card width is %v pressed (was %v); want PressGrow to remain active", info.Bounds.W, before.W)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
}

// TestPressGrowDisabled checks that PressGrow(false) stops the card from
// scaling up on press while preserving DragFollow.
func TestPressGrowDisabled(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"),
				card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) }),
				card.PressGrow(false),
			).Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleGroup, "card")
	if !ok {
		t.Fatal("no card")
	}
	before := info.Bounds
	beforeCenter := before.X + before.W/2
	x, y := beforeCenter, before.Y+before.H/2

	// Press without moving: card must not grow.
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Advance(250 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	if math.Abs(float64(info.Bounds.W-before.W)) > 0.25 || math.Abs(float64(info.Bounds.H-before.H)) > 0.25 {
		t.Errorf("card size changed to %vx%v from %vx%v on press with PressGrow(false)",
			info.Bounds.W, info.Bounds.H, before.W, before.H)
	}

	// Dragging still follows the pointer.
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	if center := info.Bounds.X + info.Bounds.W/2; center <= beforeCenter+0.05 {
		t.Errorf("card center is %v after drag from %v; want DragFollow to remain active", center, beforeCenter)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
}

// TestDragFollowAndPressGrowBothDisabled checks that disabling both options
// keeps the card completely still on press and drag.
func TestDragFollowAndPressGrowBothDisabled(t *testing.T) {
	view := func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Deploy"),
				card.Content(func() { ui.Box().Style(sty.Height(40), sty.Width(sty.Fill)) }),
				card.DragFollow(false),
				card.PressGrow(false),
			).Role(ui.RoleGroup).Label("card")
		})
	}
	tt := ui.NewTester(view, 420, 260)
	tt.SetScale(1)
	tt.Advance(200 * time.Millisecond)
	info, ok := tt.AccessByRole(ui.RoleGroup, "card")
	if !ok {
		t.Fatal("no card")
	}
	before := info.Bounds
	x, y := before.X+before.W/2, before.Y+before.H/2
	tt.Press(ui.Point{X: x, Y: y}, 0)
	tt.Frame()
	for i := 1; i <= 6; i++ {
		tt.MoveTo(ui.Point{X: x + 30*float32(i)/6, Y: y})
		tt.Advance(16 * time.Millisecond)
	}
	tt.Advance(150 * time.Millisecond)
	info, _ = tt.AccessByRole(ui.RoleGroup, "card")
	if info.Bounds != before {
		t.Errorf("card bounds changed to %v from %v with DragFollow(false) and PressGrow(false)", info.Bounds, before)
	}
	tt.Release(ui.Point{X: x + 30, Y: y})
}

// TestFaces checks Solid, Liquid and Lens skins on a card.
func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []card.Option
	}{
		{"solid", []card.Option{card.Lens(true), card.Solid(true)}},
		{"liquid", []card.Option{card.Liquid(true)}},
		{"lens", []card.Option{card.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]card.Option{
						card.Title("Deploy"),
						card.Content(func() { ui.Text("Ready.") }),
					}, tc.opts...)
					card.New(opts...)
				})
			}, 360, 180)
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("Deploy") || tt.Image() == nil {
				t.Fatalf("%s card drew nothing", tc.name)
			}
		})
	}
}

// TestInteractiveCard checks that an interactive card fires OnClick and Clicked.
func TestInteractiveCard(t *testing.T) {
	clicks := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			card.New(card.Title("Open project"), card.OnClick(func() { clicks++ }))
		})
	}, 320, 140)
	if err := tt.Click("Open project"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Errorf("interactive card OnClick ran %d times; want 1", clicks)
	}
}

func TestSolidReflection(t *testing.T) {
	render := func(scale int, tokens theme.Theme, prefs ui.Preferences, opts ...card.Option) *image.RGBA {
		tt := ui.NewTester(func() {
			ui.Themed(tokens.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(tokens.Background), sty.Padding(12)).Children(func() {
				card.New(opts...).Style(sty.Width(160), sty.Height(80))
			})
		}, 184, 104)
		defer tt.Close()
		tt.SetScale(float32(scale))
		tt.SetPreferences(prefs)
		tt.Frame()
		return tt.Image()
	}

	dark := theme.Dark()
	for _, scale := range []int{1, 2} {
		lit := render(scale, dark, ui.Preferences{})
		flat := render(scale, dark, ui.Preferences{}, card.LightNone)
		gain := func(x int) int {
			return int(lit.RGBAAt(x, 52*scale).R) - int(flat.RGBAAt(x, 52*scale).R)
		}
		// Both vertical walls lose the flat white outline. The top and
		// bottom catch light without adding a halo outside the seam.
		left, right := 12*scale, 172*scale-1
		if gain(left) != gain(right) || gain(left) >= 0 || gain(left-1) >= 0 {
			t.Errorf("%dx reflection gain left=%d right=%d seam=%d", scale, gain(left), gain(right), gain(left-1))
		}
		center := func(y int) int { return int(lit.RGBAAt(92*scale, y).R) }
		top, bottom := 12*scale, 92*scale-1
		if a, b := center(top), center(bottom); a < b-3 || b < a-3 || a <= center(top+1) || b <= center(bottom-1) || center(top+1) <= center(top+4*scale) {
			t.Errorf("%dx vertical profile %d %d ... %d %d", scale, a, center(top+1), center(bottom-1), b)
		}
		for x := range lit.Bounds().Dx() {
			if (x < left-1 || x > right+1 || (x > left && x < right)) && gain(x) != 0 {
				t.Fatalf("%dx reflection spread to pixel %d with gain %d", scale, x, gain(x))
			}
		}
	}
	flatTheme := dark
	flatTheme.Blur = 0
	for _, tc := range []struct {
		name   string
		tokens theme.Theme
		prefs  ui.Preferences
	}{
		{"high contrast", dark, ui.Preferences{HighContrast: true}},
		{"reduced transparency", dark, ui.Preferences{ReduceTransparency: true}},
		{"zero blur", flatTheme, ui.Preferences{}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := render(1, tc.tokens, tc.prefs)
			want := render(1, tc.tokens, tc.prefs, card.Light(card.LightNone))
			if !bytes.Equal(got.Pix, want.Pix) {
				t.Error("expected just the Solid hairlines")
			}
		})
	}
}

func TestInteractiveReflectionFollowsPointer(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12), sty.Background(theme.Dark().Background)).Children(func() {
			card.New(card.Interactive(true)).Style(sty.Width(200), sty.Height(80))
		})
	}, 224, 104)
	defer tt.Close()
	tt.SetScale(1)
	hover := func(x float32) *image.RGBA {
		tt.MoveTo(ui.Point{X: x, Y: 15})
		tt.Advance(250 * time.Millisecond)
		return tt.Image()
	}
	left, right := hover(50), hover(174)
	if left.RGBAAt(50, 12).R <= right.RGBAAt(50, 12).R || right.RGBAAt(174, 12).R <= left.RGBAAt(174, 12).R {
		t.Error("the reflection did not follow the pointer along the top edge")
	}
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	if !bytes.Equal(hover(50).Pix, hover(174).Pix) {
		t.Error("the reflection should stay still with reduced motion")
	}
}

func TestCardLightEffects(t *testing.T) {
	effects := []card.LightEffect{
		card.LightNone,
		card.LightGlow,
		card.LightSweep,
		card.LightPointer,
		card.LightIridescent,
		card.LightSpecular,
	}
	for _, eff := range effects {
		t.Run(eff.String(), func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
					card.New(card.Title("Lit Card"),
						card.Content(func() { ui.Text(eff.String()) }),
						card.Light(eff),
						card.LightColor(sty.Oklch(0.70, 0.17, 240)),
						card.LightIntensity(1.1),
						card.Animated(true),
					)
				})
			}, 340, 180)
			if eff == card.LightPointer {
				tt.MoveTo(ui.Point{X: 60, Y: 28})
			}
			tt.Advance(200 * time.Millisecond)
			if !tt.HasText("Lit Card") || tt.Image() == nil {
				t.Fatalf("card with light %s drew nothing", eff)
			}
			tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
			tt.Frame()
			if tt.Image() == nil {
				t.Fatalf("card with light %s failed under reduced preferences", eff)
			}
		})
	}
}

func TestDescriptionFollowsSignalWithoutRemount(t *testing.T) {
	message := ui.NewSignal("")
	builds := 0
	tt := ui.NewTester(func() {
		card.New(card.Title("Activity"), card.Description(message), card.Content(func() { builds++; ui.Text("Content") }))
	}, 320, 220)
	for _, s := range []string{"First", "Second", ""} {
		message.Set(s)
		tt.Frame()
		if tt.HasText("First") != (s == "First") || tt.HasText("Second") != (s == "Second") || builds != 1 || !tt.HasText("Content") {
			t.Fatalf("description %q, got %v, content built %d times", s, tt.Texts(), builds)
		}
	}
}

func TestThemeUpdatesInPlace(t *testing.T) {
	builds := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(128, 128, 128)), sty.Padding(20)).Children(func() {
			card.New(
				card.Title("Theme"),
				card.Description("Follows window theme without remount."),
				card.Content(func() {
					builds++
					ui.Box().Style(sty.Height(40), sty.Width(sty.Fill))
				}),
				card.Footer(func() { ui.Text("Footer") }),
			)
		})
	}, 320, 220)
	tt.SetScale(1)
	tt.Frame()
	lightPx := tt.Image().RGBAAt(160, 100)

	tt.SetDark(true)
	tt.Frame()
	darkPx := tt.Image().RGBAAt(160, 100)

	if builds != 1 {
		t.Fatalf("card rebuilt on theme switch: builds = %d, want 1", builds)
	}
	if lightPx.R <= 160 || darkPx.R >= 100 {
		t.Fatalf("card surface did not follow theme in place: light=%v dark=%v", lightPx, darkPx)
	}
}

func TestCustomCardPreservedOnInactiveWindow(t *testing.T) {
	custom := theme.Light()
	custom.Blur = 0
	custom.Card = sty.RGB(250, 20, 30)
	custom.Radius = 2
	u := custom.UI()
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(u)
		card.New(card.Content(func() {
			ui.Box().Style(sty.Width(120), sty.Height(60))
		})).Style(sty.Width(160), sty.Height(90))
	}, 200, 120)
	defer tt.Close()
	tt.SetScale(1)
	tt.Frame()
	activePx := tt.Image().RGBAAt(80, 45)

	tt.SetWindowActive(false)
	tt.Frame()
	inactivePx := tt.Image().RGBAAt(80, 45)

	if activePx.R < 240 || activePx.G > 30 || inactivePx != activePx {
		t.Fatalf("custom card paint lost on inactive window: active=%v inactive=%v", activePx, inactivePx)
	}
}
