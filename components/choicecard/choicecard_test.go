package choicecard_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/choicecard"
	"github.com/kevintao/goglass/theme"
)

func sampleItems() []choicecard.Item {
	return []choicecard.Item{
		{
			ID:          "ref",
			Label:       "仅添加引用",
			Description: "原片留在原位，仅建立索引和预览。",
		},
		{
			ID:          "copy-keep",
			Label:       "复制入库并保留原文件",
			Description: "复制并校验原片，保留来源文件。",
		},
		{
			ID:          "copy-del",
			Label:       "复制入库并删除原文件",
			Description: "校验通过后，将来源原片移入回收站。",
		},
	}
}

func TestClickKeyboardAndDisabled(t *testing.T) {
	sel := ui.NewSignal(0)
	changes := 0
	last := -1
	reported := false

	items := sampleItems()
	items[2].Disabled = true

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			cc := choicecard.New(sel, items,
				choicecard.Title("本次导入方式"),
				choicecard.Status("在线 · 可申请来源回收"),
				choicecard.OnChange(func(i int) {
					changes++
					last = i
				}),
			)
			cc.Style(sty.Width(420))
			cc.OnChange(func() { reported = true })
		})
	}, 480, 360)

	tt.Advance(50 * time.Millisecond)

	// Click second option.
	if err := tt.Click("复制入库并保留原文件"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(300 * time.Millisecond)
	if sel.Peek() != 1 || last != 1 || changes != 1 || !reported {
		t.Fatalf("after click: sel=%d last=%d changes=%d reported=%v; want 1, 1, 1, true",
			sel.Peek(), last, changes, reported)
	}

	// Clicking disabled third option does not change selection.
	if info, ok := tt.AccessByRole(ui.RoleRadio, "复制入库并删除原文件"); !ok || !info.Disabled {
		t.Fatalf("expected disabled radio option, got ok=%v info=%+v", ok, info)
	} else {
		tt.ClickAt(ui.Point{X: info.Bounds.X + 20, Y: info.Bounds.Y + 20})
	}
	tt.Advance(100 * time.Millisecond)
	if sel.Peek() != 1 {
		t.Fatalf("clicking disabled option changed sel to %d; want 1", sel.Peek())
	}

	// Keyboard Up wraps/moves back to option 0.
	if info, ok := tt.AccessByRole(ui.RoleRadio, "复制入库并保留原文件"); ok {
		tt.ClickAt(ui.Point{X: info.Bounds.X + 20, Y: info.Bounds.Y + 20})
	}
	tt.Key(0, ui.KeyUp)
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 0 {
		t.Fatalf("after KeyUp: sel=%d; want 0", sel.Peek())
	}

	// Keyboard End skips disabled last item and lands on index 1.
	tt.Key(0, ui.KeyEnd)
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 1 {
		t.Fatalf("after KeyEnd: sel=%d; want 1", sel.Peek())
	}

	// Keyboard Home lands on index 0.
	tt.Key(0, ui.KeyHome)
	tt.Advance(200 * time.Millisecond)
	if sel.Peek() != 0 {
		t.Fatalf("after KeyHome: sel=%d; want 0", sel.Peek())
	}
}

func TestSkinsSizesAndHighlights(t *testing.T) {
	cases := []struct {
		name string
		opts []choicecard.Option
	}{
		{"solid-md-glass", []choicecard.Option{choicecard.Solid(true), choicecard.MD}},
		{"liquid-sm-flat", []choicecard.Option{choicecard.Liquid(true), choicecard.SM, choicecard.Highlight(choicecard.Flat)}},
		{"lens-lg-pill-false", []choicecard.Option{choicecard.Lens(true), choicecard.LG, choicecard.Pill(false)}},
		{"custom-face", []choicecard.Option{
			choicecard.LiquidWith(func(t theme.Theme) (ui.Material, ui.Material) { return nil, nil }),
			choicecard.Tint(sty.RGB(99, 102, 241)),
			choicecard.StatusColor(sty.RGB(52, 211, 153)),
		}},
		{"no-header", nil},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			sel := ui.NewSignal(0)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
					opts := append([]choicecard.Option{}, tc.opts...)
					if tc.name != "no-header" {
						opts = append(opts, choicecard.Title("Import"), choicecard.Status("Ready"))
					}
					choicecard.New(sel, sampleItems(), opts...).Style(sty.Width(420))
				})
			}, 480, 360)

			tt.Advance(100 * time.Millisecond)
			sel.Set(2)
			tt.Advance(450 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s drew nothing", tc.name)
			}
		})
	}
}

func TestDragAcrossOptions(t *testing.T) {
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			choicecard.New(sel, sampleItems(), choicecard.Lens(true)).Style(sty.Width(420))
		})
	}, 480, 360)

	tt.Advance(60 * time.Millisecond)

	first, ok1 := tt.AccessByRole(ui.RoleRadio, "仅添加引用")
	third, ok3 := tt.AccessByRole(ui.RoleRadio, "复制入库并删除原文件")
	if !ok1 || !ok3 {
		t.Fatalf("could not find radio options: ok1=%v ok3=%v", ok1, ok3)
	}

	start := ui.Point{X: first.Bounds.X + first.Bounds.W/2, Y: first.Bounds.Y + first.Bounds.H/2}
	end := ui.Point{X: third.Bounds.X + third.Bounds.W/2, Y: third.Bounds.Y + third.Bounds.H/2}

	tt.Press(start, 0)
	tt.Advance(80 * time.Millisecond)
	tt.MoveTo(ui.Point{X: start.X, Y: (start.Y + end.Y) / 2})
	tt.Advance(50 * time.Millisecond)
	tt.MoveTo(end)
	tt.Advance(50 * time.Millisecond)
	tt.Release(end)
	tt.Advance(450 * time.Millisecond)

	if sel.Peek() != 2 {
		t.Fatalf("after drag to third option: sel=%d; want 2", sel.Peek())
	}
}

func TestTextStaysStationaryDuringSelectionChange(t *testing.T) {
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			choicecard.New(sel, sampleItems(), choicecard.Lens(true)).Style(sty.Width(420))
		})
	}, 480, 360)

	tt.Advance(60 * time.Millisecond)
	before0, ok0 := tt.AccessByRole(ui.RoleRadio, "仅添加引用")
	before1, ok1 := tt.AccessByRole(ui.RoleRadio, "复制入库并保留原文件")
	if !ok0 || !ok1 {
		t.Fatalf("missing radio rows")
	}

	sel.Set(1)
	tt.Advance(100 * time.Millisecond) // mid-slide
	mid0, _ := tt.AccessByRole(ui.RoleRadio, "仅添加引用")
	mid1, _ := tt.AccessByRole(ui.RoleRadio, "复制入库并保留原文件")

	tt.Advance(400 * time.Millisecond) // settled
	after0, _ := tt.AccessByRole(ui.RoleRadio, "仅添加引用")
	after1, _ := tt.AccessByRole(ui.RoleRadio, "复制入库并保留原文件")

	if before0.Bounds != mid0.Bounds || before0.Bounds != after0.Bounds {
		t.Fatalf("row 0 bounds moved during transition: before=%+v mid=%+v after=%+v",
			before0.Bounds, mid0.Bounds, after0.Bounds)
	}
	if before1.Bounds != mid1.Bounds || before1.Bounds != after1.Bounds {
		t.Fatalf("row 1 bounds moved during transition: before=%+v mid=%+v after=%+v",
			before1.Bounds, mid1.Bounds, after1.Bounds)
	}
}

func TestCustomSelectedAndUnselectedIcons(t *testing.T) {
	starFilled := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor"><polygon points="12 2 15 9 22 9 16 14 18 21 12 17 6 21 8 14 2 9 9 9"/></svg>`))
	starOutline := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`))

	t.Run("card-and-item-svg-icons", func(t *testing.T) {
		sel := ui.NewSignal(0)
		items := sampleItems()
		items[1].SelectedIcon = starFilled
		items[1].UnselectedIcon = starOutline

		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				choicecard.New(sel, items,
					choicecard.SelectedIcon(starFilled),
					choicecard.UnselectedIcon(starOutline),
					choicecard.Lens(true),
				).Style(sty.Width(420))
			})
		}, 480, 360)

		tt.Advance(60 * time.Millisecond)
		if err := tt.Click("复制入库并保留原文件"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(300 * time.Millisecond)
		if sel.Peek() != 1 || tt.Image() == nil {
			t.Fatalf("sel=%d image=%v; want 1 and non-nil image", sel.Peek(), tt.Image() != nil)
		}
	})

	t.Run("custom-indicator-builder", func(t *testing.T) {
		sel := ui.NewSignal(0)
		calls := 0
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				choicecard.New(sel, sampleItems(),
					choicecard.Indicator(func(selected func() bool) {
						calls++
						ui.Text(func() string {
							if selected() {
								return "ON"
							}
							return "OFF"
						})
					}),
				).Style(sty.Width(420))
			})
		}, 480, 360)

		tt.Advance(60 * time.Millisecond)
		if calls != 3 {
			t.Fatalf("indicator builder called %d times; want 3", calls)
		}
		if err := tt.Click("复制入库并删除原文件"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(200 * time.Millisecond)
		if sel.Peek() != 2 {
			t.Fatalf("sel=%d; want 2", sel.Peek())
		}
	})
}

func TestNilSelectedAndEmptyItemsSafe(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			cc := choicecard.New(nil, nil)
			if cc.Selected() != -1 {
				t.Errorf("nil selected returned %d; want -1", cc.Selected())
			}
			sel := ui.NewSignal(0)
			choicecard.New(sel, nil, choicecard.Title("Empty"))
		})
	}, 320, 200)
	tt.Advance(50 * time.Millisecond)
}
