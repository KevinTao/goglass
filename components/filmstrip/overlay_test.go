package filmstrip_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/filmstrip"
)

func TestVisibleOverlays(t *testing.T) {
	for _, curved := range []bool{false, true} {
		n, active, version := ui.NewSignal(2400), ui.NewSignal(0), ui.NewSignal(0)
		show := ui.NewSignal(true)
		drawn := map[int]ui.Rect{}
		chapters := map[int]bool{}
		id := func(i int) int { return (i + version.Peek()) % 2400 }
		tt := ui.NewTester(func() {
			ui.Themed(ui.DarkTheme()).Style(sty.Width(sty.Fill), sty.Padding(12)).Children(func() {
				ui.Show(show.Get, func() {
					filmstrip.New(active, n, func(i int) filmstrip.Item { return filmstrip.Item{Badge: "RAW"} },
						filmstrip.Curved(curved), filmstrip.AutoHide(true), filmstrip.ItemsVersion(version),
						filmstrip.ChapterStart(func(i int) bool {
							chapters[i] = id(i) < 3 || id(i) == 2399
							return chapters[i]
						}),
						filmstrip.ItemOverlay(func(p *ui.Painter, r ui.Rect, i int) {
							if i < 0 || i >= n.Peek() || r.Empty() || (!curved && (r.X+r.W <= 0 || r.X >= 540)) {
								t.Errorf("index %d outside viewport: %v", i, r)
							}
							drawn[i] = r
							p.Fill(r, sty.RGB(140, 20, 40).Alpha(.1), 0)
						})).Style(sty.Width(sty.Fill))
				})
			})
		}, 540, 240)
		tt.Advance(time.Second)
		if !chapters[0] || !chapters[1] || len(drawn) > 12 || len(chapters) != len(drawn) {
			t.Fatal(curved, drawn, chapters)
		}
		before := drawn[0]
		clear(drawn)
		clear(chapters)
		version.Set(3)
		tt.Frame()
		if drawn[0] != before || chapters[0] || active.Peek() != 0 {
			t.Fatal("reorder", before, drawn, chapters)
		}
		r := drawn[1]
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if active.Peek() != 1 {
			t.Fatal("overlay blocked pointer", curved, active.Peek(), r)
		}
		tt.Drag(ui.Point{X: 140, Y: 60}, ui.Point{X: 420, Y: 60})
		tt.Scroll(ui.Point{X: 230, Y: 60}, 0, 350)
		if err := tt.Focus("Filmstrip"); err != nil {
			t.Fatal(err)
		}
		tt.Key(0, ui.KeyEnd)
		tt.Advance(time.Second)
		clear(drawn)
		tt.Resize(300, 220)
		version.Set(0)
		tt.Advance(time.Second)
		if active.Peek() != 2399 || drawn[2399].Empty() || !chapters[2399] || len(drawn) > 7 {
			t.Fatal(curved, active.Peek(), drawn)
		}
		tt.Key(0, ui.KeyLeft)
		if active.Peek() != 2398 {
			t.Fatal(active.Peek())
		}
		clear(drawn)
		n.Set(0)
		tt.Frame()
		if len(drawn) > 0 || active.Peek() != 0 {
			t.Fatal(drawn, active.Peek())
		}
		show.Set(false)
		tt.Frame()
		n.Set(3)
		tt.Frame()
		if len(drawn) > 0 {
			t.Fatal(drawn)
		}
		show.Set(true)
		tt.Frame()
		if drawn[0].Empty() || len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
			t.Fatal(drawn, tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}
}
