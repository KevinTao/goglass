package bubble_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/bubble"
	"github.com/kevintao/goglass/components/button"
)

func TestBubbleAnchoredOpenAndCloseButton(t *testing.T) {
	open := ui.NewSignal(false)
	dismissed := 0

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(28, 36, 48)), sty.Padding(120)).Children(func() {
			btn := button.New("Ask assistant", button.Primary)
			btn.OnClick(func() {
				open.Set(!open.Peek())
			})
			bubble.New(btn.Element, open, func() {
				ui.Text("Hello! How can I help you today?")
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
	if !open.Peek() {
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
	if open.Peek() {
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
			open := ui.NewSignal(true)
			tt := ui.NewTester(func() {
				ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(24, 30, 42))).Children(func() {
					bubble.NewAt(open, 320, 240, func() {
						ui.Text("Pinned bubble message")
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
			if open.Peek() {
				t.Fatalf("side=%v: Escape did not close bubble", side)
			}
		}
	}
}
