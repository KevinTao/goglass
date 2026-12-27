package glasspair_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/glasspair"
)

func TestLifecycleMountUnmount(t *testing.T) {
	visible := ui.NewSignal(true)
	clicks := 0

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			ui.Show(visible, func() {
				glasspair.New(
					glasspair.Item{Label: "Alpha", OnClick: func() { clicks++ }},
					glasspair.Item{Label: "Beta", Variant: glasspair.Primary},
					glasspair.Lens(true),
				)
			})
		})
	}, 320, 120)

	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if clicks != 1 {
		t.Fatalf("clicks = %d, want 1", clicks)
	}

	// Unmount mid-animation and remount cleanly.
	info, ok := tt.AccessByRole(ui.RoleButton, "Alpha")
	if !ok {
		t.Fatal("Alpha missing")
	}
	tt.Press(ui.Point{X: info.Bounds.X + info.Bounds.W/2, Y: info.Bounds.Y + info.Bounds.H/2}, 0)
	tt.Advance(30 * time.Millisecond)

	visible.Set(false)
	tt.Frame()
	if tt.HasText("Alpha") {
		t.Fatal("Alpha should be unmounted")
	}

	visible.Set(true)
	tt.Frame()
	if !tt.HasText("Alpha") || !tt.HasText("Beta") {
		t.Fatal("GlassPair should remount cleanly")
	}

	if err := tt.Click("Alpha"); err != nil {
		t.Fatal(err)
	}
	if clicks != 2 {
		t.Fatalf("clicks after remount = %d, want 2", clicks)
	}

	assertCleanDiagnostics(t, tt)
}
