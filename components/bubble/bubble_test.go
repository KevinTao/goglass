package bubble_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
	"github.com/kevintao/goglass/components/button"
)

func TestBubbleAnchoredOpenAndCloseButton(t *testing.T) {
	open := false
	dismissed := 0

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Background(ui.RGB(28, 36, 48)).Padding(120).Children(func() {
			btn := button.New(c, "Ask assistant", button.Primary)
			if btn.Clicked() {
				open = !open
			}
			bubble.New(c, btn.Element, &open, func() {
				ui.Text(c, "Hello! How can I help you today?")
			},
				bubble.Title("Assistant"),
				bubble.Description("Ready to answer"),
				bubble.Top,
				bubble.Closable(true),
				bubble.OnDismiss(func() { dismissed++ }),
			)
		})
	}, 640, 480)

	if err := tt.Click("Ask assistant"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(600 * time.Millisecond)
	if !open {
		t.Fatal("clicking trigger should open bubble")
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Assistant"); !ok {
		t.Fatal("expected RoleDialog for bubble")
	}
	if !tt.HasText("Hello! How can I help you today?") {
		t.Fatal("expected bubble body text")
	}

	if err := tt.Click("Close"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if open {
		t.Fatal("clicking Close should dismiss bubble")
	}
	if dismissed != 1 {
		t.Fatalf("OnDismiss count = %d, want 1", dismissed)
	}
}

func TestBubbleAtCoordinateAndAllSkins(t *testing.T) {
	sides := []bubble.Side{bubble.Top, bubble.Bottom, bubble.Left, bubble.Right}
	skins := []bubble.Option{bubble.Solid(true), bubble.Liquid(true), bubble.Lens(true)}

	for _, side := range sides {
		for _, sk := range skins {
			open := true
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Box(c).Fill().Background(ui.RGB(24, 30, 42)).Children(func() {
					bubble.NewAt(c, &open, 320, 240, func() {
						ui.Text(c, "Pinned bubble message")
					},
						bubble.Title("Status"),
						side,
						sk,
						bubble.SoftwareLens(true),
					)
				})
			}, 640, 480)
			tt.Advance(600 * time.Millisecond)
			if img := tt.Image(); img == nil {
				t.Fatalf("side=%v: nil image", side)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(400 * time.Millisecond)
			if open {
				t.Fatalf("side=%v: Escape did not close bubble", side)
			}
		}
	}
}
