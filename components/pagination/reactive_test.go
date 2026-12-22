package pagination

import (
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestReactiveTotalPagesAndSkinInPlace(t *testing.T) {
	page := ui.NewSignal(5)
	total := ui.NewSignal(8)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var bar Pagination
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Padding(12)).Children(func() {
			bar = New(page, total, Skin(skinSig))
		})
	}, 480, 100)
	defer tt.Close()

	tt.Frame()
	rootBefore := bar.Element
	if !tt.HasText("8") {
		t.Fatalf("expected initial total page 8")
	}

	// Shrink totalPages below current page: page should clamp in place without remount.
	total.Set(3)
	skinSig.Set(theme.SkinLiquid)
	tt.Frame()

	if bar.Element != rootBefore {
		t.Fatalf("pagination root element was rebuilt")
	}
	if page.Peek() != 3 {
		t.Fatalf("expected page clamped to 3, got %d", page.Peek())
	}
	if !tt.HasText("3") || tt.HasText("8") {
		t.Fatalf("expected page buttons updated in place for total=3")
	}
}
