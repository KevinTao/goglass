package button_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/theme"
)

func TestSurfaceScopedDefaultsAndFloatingBoundary(t *testing.T) {
	mode := ui.NewSignal(theme.SurfaceAuto)
	panel := ui.NewSignal(theme.SurfaceAuto)
	var nested, fixed, inDialog button.Button
	var builds int
	tt := ui.NewTester(func() {
		ui.Themed(theme.WithSurface(theme.Light().UI(), mode.Get)).Children(func() {
			card.New(card.Lens(true), card.Content(func() {
				nested = button.New("Nested", button.Lens(true))
				fixed = button.New("Fixed", button.Lens(true), button.Surface(theme.SurfaceGlass))
				dialog.New(ui.NewSignal(true), dialog.Lens(true), dialog.Surface(panel), dialog.Content(func() {
					builds++
					inDialog = button.New("Dialog action", button.Lens(true))
				}))
			}))
		})
	}, 480, 400)
	defer tt.Close()
	check := func(wantNested, wantDialog bool) {
		t.Helper()
		tt.Advance(300 * time.Millisecond)
		if builds != 1 || fixed.SurfaceRestoreForTest() == nil || (nested.SurfaceRestoreForTest() != nil) != wantNested || (inDialog.SurfaceRestoreForTest() != nil) != wantDialog {
			t.Fatalf("builds %d, fixed %T, nested %T, dialog %T", builds, fixed.SurfaceRestoreForTest(), nested.SurfaceRestoreForTest(), inDialog.SurfaceRestoreForTest())
		}
	}
	check(false, false)
	panel.Set(theme.SurfaceFlat)
	check(false, true) // The outer card does not cover the floating layer.
	mode.Set(theme.SurfaceFlat)
	check(false, false)
	mode.Set(theme.SurfaceGlass)
	check(true, true)
	mode.Set(theme.SurfaceAuto)
	panel.Set(theme.SurfaceAuto)
	check(false, false)
}
