package button

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	lens "github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func TestLensPressPreservedOnThemeChange(t *testing.T) {
	var b Button
	var w float32
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(12)).Children(func() {
			b = New("Go", Primary, Lens(true))
			b.Style(sty.Width(120))
			b.DrawOver(func(p *ui.Painter, r ui.Rect) {
				m := b.surface.restore.(lens.Material)
				box, _ := m.GlowBox(p, r, 11)
				w = box.W
			})
		})
	}, 220, 120)
	defer tt.Close()
	tt.Frame()
	tt.Image()
	rest := w
	r := b.Bounds()
	tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
	tt.Advance(1 * time.Second)
	tt.Image()
	before := w
	if before <= rest+1 {
		t.Fatalf("expected lens press animation to grow width: rest=%v before=%v", rest, before)
	}
	tt.SetDark(true)
	tt.Image()
	after := w
	if before != after {
		t.Fatalf("pressed lens width jumped on theme change: before=%v after=%v", before, after)
	}
	if got := b.SurfaceTint(); got != theme.Dark().Primary {
		t.Fatalf("lens SurfaceTint() = %v, want %v", got, theme.Dark().Primary)
	}
}

func TestLensFirstFrameTintOnScopedSwitch(t *testing.T) {
	local := ui.NewSignal(theme.Light().UI())
	var b Button
	var dark, observed bool
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			b = New("Go", Primary, Lens(true))
			b.DrawOver(func(p *ui.Painter, _ ui.Rect) {
				dark = p.Theme().Dark
				observed = b.SurfaceTint() == theme.Dark().Primary
			})
		})
	}, 200, 100)
	defer tt.Close()
	tt.Frame()
	local.Set(theme.Dark().UI())
	tt.Frame()
	if !dark || !observed {
		t.Fatalf("first frame after scoped theme switch used stale lens tint: dark=%v observed=%v tint=%v", dark, observed, b.SurfaceTint())
	}
}

func TestCornerRadiusFollowsTheme(t *testing.T) {
	var ctx *ui.Context
	var b Button
	tt := ui.NewTester(func() {
		ctx = ui.Current()
		b = New("Go", Primary)
	}, 200, 100)
	defer tt.Close()
	tt.Frame()
	custom := theme.Light()
	custom.ControlRadius = 3
	ctx.SetTheme(custom.UI())
	tt.Frame()
	if got := b.CornerRadius(); got != custom.ControlRadius {
		t.Fatalf("CornerRadius() = %v, want %v", got, custom.ControlRadius)
	}
}

func TestDisabledControlBlurThemeSwitch(t *testing.T) {
	t.Run("default", func(t *testing.T) { checkDisabledControlBlur(t, Disabled(true)) })
	t.Run("dynamic", func(t *testing.T) { checkDisabledControlBlur(t, Disabled(true), Skin(ui.NewSignal(theme.SkinSolid))) })
}

func checkDisabledControlBlur(t *testing.T, opts ...Option) {
	a, b := theme.Dark(), theme.Dark()
	b.Primary = sty.RGB(200, 0, 255)
	b.ControlBlur = 0
	local := ui.NewSignal(a.UI())
	tt := ui.NewTesterWith(func() {
		ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			btn := New("A", append([]Option{Primary}, opts...)...)
			btn.Style(sty.Width(140))
		})
	}, 200, 80, ui.TesterOptions{ReduceMotion: true})
	defer tt.Close()
	tt.SetScale(1)
	tt.Advance(time.Second)
	local.Set(b.UI())
	tt.Frame()
	tt.Advance(time.Second)
	got := tt.Image().RGBAAt(30, 28)
	tt.SetScale(1)
	tt.Frame()
	want := tt.Image().RGBAAt(30, 28)
	if got != want {
		t.Fatalf("disabled button ControlBlur 14->0 left stale pixels: got=%v want=%v", got, want)
	}
}

func TestCallerDrawPreservedOnThemeChange(t *testing.T) {
	calls := 0
	var btn Button
	local := ui.NewSignal(theme.Light().UI())
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			btn = New("Demo", Primary)
			btn.Draw(func(_ *ui.Painter, _ ui.Rect) {
				calls++
			})
		})
	}, 200, 80)
	defer tt.Close()
	tt.Frame()
	if calls == 0 {
		t.Fatal("caller Draw callback never ran")
	}
	local.Set(theme.Dark().UI())
	tt.Advance(300 * time.Millisecond)
	calls = 0
	btn.Repaint()
	tt.Frame()
	tt.Image()
	if calls == 0 {
		t.Fatal("caller Draw callback was overwritten after theme switch")
	}
}

type spyCallerMaterial int

func (s *spyCallerMaterial) PaintMaterial(_ *ui.Painter, _ ui.Rect, _ [4]float32) { *s++ }

func TestCallerMaterialPreservedWhenBlurUnchanged(t *testing.T) {
	a, b := theme.Light(), theme.Dark()
	a.ControlBlur = 0
	b.ControlBlur = 0
	local := ui.NewSignal(a.UI())
	var mat spyCallerMaterial
	var btn Button
	tt := ui.NewTester(func() {
		ui.Themed(local).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			btn = New("Primary", Primary)
			btn.Material(&mat)
		})
	}, 200, 80)
	defer tt.Close()
	tt.Frame()
	if mat == 0 {
		t.Fatal("caller Material never painted initially")
	}
	local.Set(b.UI())
	tt.Advance(300 * time.Millisecond)
	mat = 0
	btn.Repaint()
	tt.Frame()
	tt.Image()
	if mat == 0 {
		t.Fatal("caller Material was overwritten on theme switch when ControlBlur remained 0")
	}
}

type countingMaterial int

func (n *countingMaterial) PaintMaterial(*ui.Painter, ui.Rect, [4]float32) { *n++ }

func TestPressKeepsCallerMaterial(t *testing.T) {
	for _, variant := range []Variant{Ghost, Link, Destructive, Primary} {
		t.Run(variant.String(), func(t *testing.T) {
			tokens := theme.Light()
			tokens.ControlBlur = 0
			var paints countingMaterial
			var el ui.Element
			tt := ui.NewTester(func() {
				ui.Themed(tokens.UI()).Children(func() { el = New("Test", variant).Material(&paints) })
			}, 180, 90)
			defer tt.Close()
			tt.Advance(time.Second)
			if paints == 0 {
				t.Fatal("caller material was not mounted")
			}
			r := el.Bounds()
			tt.Press(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2}, 0)
			tt.Advance(400 * time.Millisecond)
			paints = 0
			tt.SetScale(1)
			if paints == 0 {
				t.Fatal("press removed the caller's material")
			}
		})
	}
}
