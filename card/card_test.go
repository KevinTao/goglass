package card_test

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/button"
	"github.com/kevintao/goglass/card"
	"github.com/kevintao/goglass/theme"
)

func TestSections(t *testing.T) {
	clicked := 0
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			card.New(c,
				card.Title("Deploy"),
				card.Description("Ship the build to everyone."),
				card.Content(func() { ui.Text(c, "Ready when you are.") }),
				card.Footer(func() {
					button.New(c, "Ship it", button.Primary, button.MD, button.OnClick(func() { clicked++ }))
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
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			card.New(c, card.Title("Liquid"), card.Content(func() { ui.Text(c, "Through the glass.") }), card.Liquid(true))
		})
	}
	tt := ui.NewTester(view, 420, 240)
	tt.Advance(200e6)
	if !tt.HasText("Liquid") || tt.Image() == nil {
		t.Error("the liquid card drew nothing")
	}
}

// TestPane checks the card's face: the design system's card fill over the page,
// with its hairline outside the edge.
func TestPane(t *testing.T) {
	page := ui.RGB(200, 210, 220)
	view := func(c *ui.Context) {
		ui.Column(c).Fill().Background(page).Padding(20).Children(func() {
			card.New(c, card.Content(func() { ui.Box(c).Height(40).FillWidth() }))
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
	// The hairline stands just outside the card, over the page.
	if _, _, edge := at(19, 56); edge > 200 {
		t.Errorf("no hairline at the card's edge: %d", edge)
	}
}

func TestGrowAppliesToCard(t *testing.T) {
	for _, liquid := range []bool{false, true} {
		tt := ui.NewTester(func(c *ui.Context) {
			ui.Row(c).Fill().Children(func() {
				card.New(c, card.Title("Title"), card.Liquid(liquid)).Grow(1).Role(ui.RoleGroup).Label("card")
			})
		}, 320, 100)
		a, ok := tt.AccessByRole(ui.RoleGroup, "card")
		if !ok || a.Bounds.W != 320 {
			t.Fatalf("liquid=%v: card bounds %v", liquid, a.Bounds)
		}
	}
}

func TestFooterDividerIsAboveFooter(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(10).Background(ui.RGB(220, 220, 220)).Children(func() {
			card.New(c, card.Footer(func() { ui.Box(c).Size(4, 10) }))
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
