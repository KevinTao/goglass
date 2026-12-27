package lifted_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pagination"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/table"
	"github.com/kevintao/goglass/theme"
)

// Each control must repaint independently without rebuilding any items,
// disturbing the selection or restarting its animation.
func TestNavigationHighlight(t *testing.T) {
	for _, name := range []string{"sidebar", "pagination", "table"} {
		t.Run(name, func(t *testing.T) {
			skin := ui.NewSignal(theme.SkinLens)
			mode := ui.NewSignal(theme.HighlightDefault)
			index := ui.NewSignal(1)
			calls := 0
			change := func(int) { calls++ }
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Background(sty.RGB(145, 148, 152))).Children(func() {
					switch name {
					case "sidebar":
						sidebar.New(index, []sidebar.Item{{Label: "One"}, {Label: "Two"}},
							sidebar.Skin(skin), sidebar.Highlight(mode), sidebar.OnChange(change)).Style(sty.Width(200))
					case "pagination":
						pagination.New(index, 5, pagination.Highlight(mode.Get), pagination.Skin(skin), pagination.OnChange(change))
					case "table":
						table.New([]table.Column{{Title: "Item"}}, []table.Row{{Cells: []string{"One"}}, {Cells: []string{"Two"}, Tint: sty.RGB(0, 200, 30)}},
							table.Selected(index), table.Skin(skin), table.Highlight(mode), table.OnSelect(change), table.Striped(true))
					}
				})
			}, 350, 210)
			defer tt.Close()
			tt.SetScale(1)
			for _, dark := range []bool{false, true} {
				tt.SetDark(dark)
				for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLens, theme.SkinLiquid} {
					skin.Set(sk)
					mode.Set(theme.HighlightDefault)
					tt.Advance(time.Second)
					original := tt.Image()
					made := tt.Stats().Made
					mode.Set(sidebar.Flat)
					tt.Frame()
					flat := tt.Image()
					wantSameAsDefault := sk != theme.SkinSolid || name != "table"
					if wantSameAsDefault != bytes.Equal(original.Pix, flat.Pix) {
						t.Fatalf("unexpected default on %v, dark=%v", sk, dark)
					}
					mode.Set(pagination.Glass)
					tt.Frame()
					glass := tt.Image()
					mode.Set(table.Flat)
					tt.Frame()
					if bytes.Equal(flat.Pix, glass.Pix) || !bytes.Equal(flat.Pix, tt.Image().Pix) {
						t.Fatalf("failed round trip on %v, dark=%v", sk, dark)
					}
					if tt.Stats().Made != made || calls != 0 || index.Peek() != 1 {
						t.Fatal("highlight remounted items or changed selection")
					}
					if name == "table" {
						for _, it := range tt.AccessAll() {
							if it.Role == ui.RoleRow && it.Selected {
								x, y := int(it.Bounds.X+it.Bounds.W-30), int(it.Bounds.Y)
								c := flat.RGBAAt(x, y+12)
								if c.G <= c.R || c != flat.RGBAAt(x, y+1) {
									t.Fatalf("missing flat green row tint on %v: %v", sk, c)
								}
							}
						}
					}
				}
			}
			skin.Set(theme.SkinLens)
			for _, prefs := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
				tt.SetPreferences(prefs)
				mode.Set(theme.HighlightFlat)
				tt.Advance(time.Second)
				flat := tt.Image()
				mode.Set(theme.HighlightGlass)
				tt.Frame()
				if !bytes.Equal(flat.Pix, tt.Image().Pix) {
					t.Errorf("glass bypassed accessibility fallback: %+v", prefs)
				}
			}
			tt.Advance(time.Second)
			if tt.FrameRequested() || len(tt.Untracked())+len(tt.StaticEffects())+len(tt.OwnedWrites()) > 0 {
				t.Fatalf("pending frame %v, untracked %v, static %v, writes %v", tt.FrameRequested(), tt.Untracked(), tt.StaticEffects(), tt.OwnedWrites())
			}
		})
	}
}

func TestSidebarHighlightCustomPane(t *testing.T) {
	mode := ui.NewSignal("flat")
	var pane highlightPane
	builds := 0
	selected := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		sidebar.New(selected, []sidebar.Item{{Label: "One"}, {Label: "Two"}}, sidebar.Highlight(mode), sidebar.LiquidWith(func(theme.Theme) (ui.Material, ui.Material) {
			builds++
			return nil, &pane
		})).Style(sty.Width(160))
	}, 240, 140)
	defer tt.Close()
	tt.Advance(time.Second)
	if pane.paints != 0 {
		t.Fatal("flat drew custom pane")
	}
	initial := builds
	for _, v := range []string{"glass", "flat", ""} {
		pane.paints = 0
		mode.Set(v)
		tt.Frame()
		if (pane.paints > 0) != (v != "flat") || initial != builds {
			t.Fatalf("mode %q: %d pane paints, %d new material builds", v, pane.paints, builds-initial)
		}
	}
}

// A live appearance change must not release pointer capture, even when
// the selected page change subsequently rebuilds the ellipsis buttons.
func TestNavigationHighlightDuringDrag(t *testing.T) {
	for _, name := range []string{"sidebar", "pagination", "table"} {
		t.Run(name, func(t *testing.T) {
			mode := ui.NewSignal(sidebar.Flat)
			index := ui.NewSignal(0)
			total := ui.NewSignal(16)
			calls, result := 0, -1
			change := func(i int) { calls++; result = i }
			role, start, end, want := ui.RoleTreeItem, "One", "Three", 2
			switch name {
			case "pagination":
				index.Set(1)
				role, start, end, want = ui.RoleButton, "Page 1", "Page 16", 16
			case "table":
				role, start, end = ui.RoleButton, "Reorder One", "Reorder Three"
			}
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
					switch name {
					case "sidebar":
						sidebar.New(index, []sidebar.Item{{Label: "One"}, {Label: "Two", Disabled: true}, {Label: "Three"}}, sidebar.Lens(true), sidebar.Highlight(mode), sidebar.OnChange(change)).Style(sty.Width(220))
					case "pagination":
						pagination.New(index, total, pagination.Lens(true), pagination.Highlight(mode), pagination.OnChange(change))
					case "table":
						table.New([]table.Column{{Title: "Item"}}, []table.Row{{Cells: []string{"One"}}, {Cells: []string{"Two"}}, {Cells: []string{"Three"}}},
							table.Lens(true), table.Highlight(mode), table.Selected(index), table.Reorderable(true), table.OnReorder(func(from, to int) {
								if from != 0 {
									t.Errorf("drag started at %d", from)
								}
								change(to)
							}))
					}
				})
			}, 440, 260)
			defer tt.Close()
			tt.Advance(time.Second)
			point := func(label string) ui.Point {
				a, ok := tt.AccessByRole(role, label)
				if !ok {
					t.Fatal("missing", label)
				}
				return a.Bounds.Center()
			}
			a, b := point(start), point(end)
			tt.Press(a, 0)
			tt.Advance(250 * time.Millisecond)
			tt.MoveTo(b)
			tt.Advance(200 * time.Millisecond)
			mode.Set(pagination.Glass)
			tt.Frame()
			if calls != 0 {
				t.Fatal("premature commit")
			}
			tt.Release(b)
			tt.MoveTo(ui.Point{})
			tt.Advance(2 * time.Second)
			if calls != 1 || result != want || tt.FrameRequested() {
				t.Fatalf("calls %d, result %d, want %d, pending frame %v", calls, result, want, tt.FrameRequested())
			}
			if name == "pagination" {
				if !tt.HasText("…") || index.Peek() != 16 {
					t.Fatal("last page not selected")
				}
				total.Set(4)
				mode.Set(table.Flat)
				tt.Advance(time.Second)
				if tt.HasText("…") || index.Peek() != 4 {
					t.Fatal("page count was not clamped")
				}
				if err := tt.Click("Page 1"); err != nil || index.Peek() != 1 {
					t.Fatal("cannot return to first page", err)
				}
			}
		})
	}
}
