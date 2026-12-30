package page

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestZoomRouteSourceDetailAndEscape(t *testing.T) {
	selected := ui.NewSignal("")
	detailLive := 0

	tt := ui.NewTester(func() {
		ZoomRoute(selected, "",
			func(ns *ZoomNamespace) {
				ui.ButtonBase().Label("CardA").Style(sty.Width(100), sty.Height(80), ns.Source("A"))
			},
			func(id string, ns *ZoomNamespace) {
				detailLive++
				ui.OnCleanup(func() { detailLive-- })
				ui.ButtonBase().Label("Detail"+id).Style(sty.Width(280), sty.Height(200), ns.Destination(id))
			},
		)
	}, 360, 260)
	defer tt.Close()

	if detailLive != 0 {
		t.Fatalf("expected detailLive=0 initially, got %d", detailLive)
	}
	if _, ok := tt.AccessNamed("CardA"); !ok {
		t.Fatalf("source card missing from accessibility")
	}

	// Open hero detail.
	selected.Set("A")
	tt.Advance(200 * time.Millisecond)
	if detailLive != 1 {
		t.Fatalf("expected detailLive=1 after selecting A, got %d", detailLive)
	}
	if _, ok := tt.AccessNamed("DetailA"); !ok {
		t.Fatalf("detail hero missing from accessibility")
	}

	// Escape key returns to source view.
	tt.Focus("DetailA")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	if selected.Peek() != "" || detailLive != 0 {
		t.Fatalf("after Escape: selected=%q detailLive=%d", selected.Peek(), detailLive)
	}
	if _, ok := tt.AccessNamed("CardA"); !ok {
		t.Fatalf("source card accessibility not restored")
	}

	assertClean(t, tt)
}

func TestZoomDragUsesPointerDistance(t *testing.T) {
	selected := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ZoomRoute(selected, 0, nil, func(int, *ZoomNamespace) { ui.Box().Style(sty.Width(50), sty.Height(50)) }, ZoomDragThreshold(90))
	}, 360, 480)
	defer tt.Close()
	start, end := ui.Point{X: 160, Y: 20}, ui.Point{X: 160, Y: 120}
	tt.Press(start, 0)
	tt.MoveTo(ui.Point{X: 160, Y: 450})
	tt.CancelPress()
	tt.Advance(time.Second)
	if selected.Peek() != 1 {
		t.Fatal("canceled gesture dismissed detail")
	}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Advance(200 * time.Millisecond)
	tt.Release(end)
	if selected.Peek() != 0 {
		t.Fatal("100 DIP drag did not cross 90 DIP dismissal threshold")
	}
	assertClean(t, tt)
}
