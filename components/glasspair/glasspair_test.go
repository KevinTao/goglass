package glasspair_test

import (
	"math"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/glasspair"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

var (
	iconShare = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="18" cy="5" r="3"/><circle cx="6" cy="12" r="3"/><circle cx="18" cy="19" r="3"/><path d="M8.59 13.51 15.42 17.49"/><path d="M15.41 6.51 8.59 10.49"/></svg>`))
	iconTrash = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M3 6h18"/><path d="M19 6v14H5V6"/></svg>`))
)

var pageBG = sty.RGB(205, 214, 224)

func assertCleanDiagnostics(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if reads := tt.Untracked(); len(reads) > 0 {
		t.Errorf("untracked signal reads: %v", reads)
	}
	if writes := tt.OwnedWrites(); len(writes) > 0 {
		t.Errorf("writes in read-only scopes: %v", writes)
	}
	if effects := tt.StaticEffects(); len(effects) > 0 {
		t.Errorf("effects without dependencies: %v", effects)
	}
}

func TestClickAndDisabled(t *testing.T) {
	firstClicks, secondClicks := 0, 0
	disabledSecond := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageBG), sty.Padding(16)).Children(func() {
			glasspair.New(
				glasspair.Item{
					Label:   "Share",
					Icon:    iconShare,
					OnClick: func() { firstClicks++ },
				},
				glasspair.Item{
					Label:        "Delete",
					Icon:         iconTrash,
					Variant:      glasspair.Destructive,
					DisabledFunc: disabledSecond.Get,
					OnClick:      func() { secondClicks++ },
				},
				glasspair.Name("File actions"),
			)
		})
	}, 360, 140)

	if tt.Image() == nil {
		t.Fatal("expected non-nil rendered image")
	}
	if !tt.HasText("Share") || !tt.HasText("Delete") {
		t.Fatalf("expected both button labels to render")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "File actions"); !ok {
		t.Errorf("expected group role named 'File actions'")
	}

	if err := tt.Click("Share"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if firstClicks != 1 || secondClicks != 1 {
		t.Fatalf("clicks = (%d, %d), want (1, 1)", firstClicks, secondClicks)
	}

	// Disable the second button reactively and confirm clicks are ignored.
	disabledSecond.Set(true)
	tt.Frame()
	if err := tt.Click("Delete"); err != nil {
		t.Fatal(err)
	}
	if secondClicks != 1 {
		t.Fatalf("disabled button ran callback: got %d, want 1", secondClicks)
	}
	info, ok := tt.AccessByRole(ui.RoleButton, "Delete")
	if !ok || !info.Disabled {
		t.Errorf("expected disabled Delete button in accessibility tree, got %+v (ok=%v)", info, ok)
	}

	assertCleanDiagnostics(t, tt)
}

func TestSkinsSizesAndOrientations(t *testing.T) {
	for _, dark := range []bool{false, true} {
		for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
			tt := ui.NewTester(func() {
				th := theme.Light().UI()
				if dark {
					th = theme.Dark().UI()
				}
				ui.Themed(th).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageBG), sty.Padding(12), sty.Gap(10)).Children(func() {
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						for _, sz := range glasspair.Sizes {
							glasspair.New(
								glasspair.Item{Label: "Prev", Variant: glasspair.Default},
								glasspair.Item{Label: "Next", Variant: glasspair.Primary},
								sz,
								glasspair.Skin(sk),
							)
						}
					})
					ui.Row().Style(sty.Gap(10), sty.Align(sty.Center)).Children(func() {
						glasspair.New(
							glasspair.Item{Name: "Share", Icon: iconShare},
							glasspair.Item{Name: "Delete", Icon: iconTrash, Variant: glasspair.Destructive},
							glasspair.MD,
							glasspair.Skin(sk),
							glasspair.Pill(false),
							glasspair.Direction(glasspair.Vertical),
						)
						glasspair.New(
							glasspair.Item{Label: "Custom A", Tint: sty.RGB(80, 140, 240)},
							glasspair.Item{Label: "Custom B"},
							glasspair.LiquidWith(liquid.Material{Style: liquid.Clear, Refraction: 22, Bezel: 14, Specular: true}),
							glasspair.GroupBlend(false),
							glasspair.Equal(true),
						)
					})
				})
			}, 640, 260)

			if tt.Image() == nil {
				t.Fatalf("dark=%v skin=%v: nil image", dark, sk)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Share"); !ok {
				t.Errorf("dark=%v skin=%v: icon-only button 'Share' missing", dark, sk)
			}
			assertCleanDiagnostics(t, tt)
		}
	}
}

func TestSizesHeights(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(10), sty.Gap(8)).Children(func() {
			glasspair.New(glasspair.Item{Label: "SM-A"}, glasspair.Item{Label: "SM-B"}, glasspair.SM)
			glasspair.New(glasspair.Item{Label: "MD-A"}, glasspair.Item{Label: "MD-B"}, glasspair.MD)
			glasspair.New(glasspair.Item{Label: "LG-A"}, glasspair.Item{Label: "LG-B"}, glasspair.LG)
		})
	}, 360, 200)

	want := map[string]float32{"SM-A": 28, "MD-A": 34, "LG-A": 40}
	for name, h := range want {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Fatalf("button %q not found", name)
		}
		if math.Abs(float64(info.Bounds.H-h)) > 0.5 {
			t.Errorf("button %q height = %v, want %v", name, info.Bounds.H, h)
		}
	}
	assertCleanDiagnostics(t, tt)
}

func TestPressDragAndSettle(t *testing.T) {
	clicked := 0
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageBG), sty.Padding(20)).Children(func() {
			glasspair.New(
				glasspair.Item{Label: "Play", OnClick: func() { clicked++ }},
				glasspair.Item{Label: "Save", Variant: glasspair.Primary},
				glasspair.MD,
				glasspair.Lens(true),
				glasspair.Gap(5),
				glasspair.Merge(16),
			)
		})
	}, 360, 140)

	info, ok := tt.AccessByRole(ui.RoleButton, "Play")
	if !ok {
		t.Fatal("Play button not found")
	}
	cx := info.Bounds.X + info.Bounds.W/2
	cy := info.Bounds.Y + info.Bounds.H/2

	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(ui.Point{X: cx + 18, Y: cy + 4})
	tt.Advance(80 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image during drag")
	}
	tt.Release(ui.Point{X: cx + 18, Y: cy + 4})
	tt.Advance(500 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image after release")
	}

	assertCleanDiagnostics(t, tt)
}

func TestReactivePropsAndSurfaceInheritance(t *testing.T) {
	label := ui.NewSignal("Draft")
	sk := ui.NewSignal(theme.SkinLens)
	surf := ui.NewSignal(theme.SurfaceAuto)
	gap := ui.NewSignal[float32](5)
	merge := ui.NewSignal[float32](14)
	pairDisabled := ui.NewSignal(false)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageBG), sty.Padding(16)).Children(func() {
			card.New(card.Lens(true), card.Content(func() {
				glasspair.New(
					glasspair.Item{LabelFunc: label.Get},
					glasspair.Item{Label: "Publish", Variant: glasspair.Primary},
					glasspair.Skin(sk),
					glasspair.Surface(surf),
					glasspair.Gap(gap),
					glasspair.Merge(merge),
					glasspair.Disabled(pairDisabled),
				)
			}))
		})
	}, 420, 200)

	if !tt.HasText("Draft") {
		t.Fatal("expected initial label 'Draft'")
	}

	// Mutate reactive props in place.
	label.Set("Saved")
	sk.Set(theme.SkinSolid)
	surf.Set(theme.SurfaceGlass)
	gap.Set(8)
	merge.Set(20)
	pairDisabled.Set(true)
	tt.Frame()

	if !tt.HasText("Saved") {
		t.Fatal("expected updated label 'Saved'")
	}
	if info, ok := tt.AccessByRole(ui.RoleButton, "Publish"); !ok || !info.Disabled {
		t.Errorf("expected pair-level Disabled to disable Publish button, got %+v", info)
	}

	// Switch to Flat and accessibility preferences.
	pairDisabled.Set(false)
	surf.Set(theme.SurfaceFlat)
	tt.Frame()

	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	tt.SetPreferences(ui.Preferences{HighContrast: true})
	tt.Frame()

	assertCleanDiagnostics(t, tt)
}

func TestBridgeDisconnectAndReconnectTransition(t *testing.T) {
	var pair glasspair.GlassPair
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(pageBG), sty.Padding(20)).Children(func() {
			pair = glasspair.New(
				glasspair.Item{Label: "Filter"},
				glasspair.Item{Label: "Sort", Variant: glasspair.Primary},
				glasspair.MD,
				glasspair.Lens(true),
				glasspair.Gap(4),
				glasspair.Merge(14),
			)
		})
	}, 360, 140)

	// Engage external surface replacement (simulating DropMorph opening) and
	// sample mid-disconnect and settled frames.
	pair.ReplaceFirstSurface(func(p *ui.Painter, box ui.Rect) {})
	pair.FirstContentOpacity(0.2)
	tt.Advance(80 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image during bridge disconnect")
	}
	tt.Advance(220 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image after bridge disconnect")
	}

	// Release external surface replacement (simulating DropMorph closing) and
	// sample mid-reconnect and settled frames.
	pair.ReplaceFirstSurface(nil)
	pair.FirstContentOpacity(1)
	tt.Advance(100 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image during bridge reconnect")
	}
	tt.Advance(400 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("nil image after bridge reconnect")
	}

	assertCleanDiagnostics(t, tt)
}

func TestOutwardDragSeparatesAndRejoins(t *testing.T) {
	for _, dir := range []glasspair.Orientation{glasspair.Horizontal, glasspair.Vertical} {
		t.Run(dir.String(), func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Padding(160), sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					glasspair.New(glasspair.Item{Label: "One"}, glasspair.Item{Label: "Two"}, dir)
				})
			}, 500, 500)
			defer tt.Close()
			rect := func(label string) ui.Rect {
				info, ok := tt.AccessByRole(ui.RoleButton, label)
				if !ok {
					t.Fatalf("missing button %s", label)
				}
				return info.Bounds
			}
			gap := func() float32 {
				a, b := rect("One"), rect("Two")
				if dir == glasspair.Vertical {
					return b.Y - a.Y - a.H
				}
				return b.X - a.X - a.W
			}
			a := rect("One")
			rest := gap()
			p := ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}
			tt.Press(p, 0)
			if dir == glasspair.Vertical {
				p.Y -= 145
			} else {
				p.X -= 145
			}
			tt.MoveTo(p)
			tt.Advance(450 * time.Millisecond)
			if g := gap(); g < 8 {
				t.Fatalf("default pull cannot pass pinch-off: gap %g", g)
			}
			tt.Release(p)
			tt.Advance(2 * time.Second)
			if g := gap(); math.Abs(float64(g-rest)) > .01 {
				t.Fatalf("rest gap %g, settled at %g", rest, g)
			}
			assertCleanDiagnostics(t, tt)
		})
	}
}
