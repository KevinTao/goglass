package pulsoicon_test

import (
	"math"
	"testing"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/feedback"
)

func TestSizesAndPointSize(t *testing.T) {
	want := map[pulsoicon.Size]struct {
		name string
		dips float32
	}{
		pulsoicon.SM: {"sm", 16},
		pulsoicon.MD: {"md", 20},
		pulsoicon.LG: {"lg", 24},
		pulsoicon.XL: {"xl", 32},
	}
	if len(pulsoicon.Sizes) != len(want) {
		t.Fatalf("Sizes len = %d, want %d", len(pulsoicon.Sizes), len(want))
	}
	for _, sz := range pulsoicon.Sizes {
		if got := sz.String(); got != want[sz].name {
			t.Errorf("Size(%d).String() = %q, want %q", sz, got, want[sz].name)
		}
		var el pulsoicon.PulsoIcon
		tt := ui.NewTester(func() {
			el = pulsoicon.New(icons.Bell(), sz, nil)
		}, 120, 120)
		tt.Frame()
		b := el.Bounds()
		if b.W != want[sz].dips || b.H != want[sz].dips {
			t.Errorf("Size %s bounds = %vx%v, want %vx%v", sz, b.W, b.H, want[sz].dips, want[sz].dips)
		}
		if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 || len(tt.StaticEffects()) > 0 {
			t.Errorf("Size %s diagnostics: untracked=%v owned=%v static=%v", sz, tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}

	// Reactive PointSize updates bounds and falls back to preset on invalid values.
	sizeSig := ui.NewSignal(float32(28))
	var el pulsoicon.PulsoIcon
	tt := ui.NewTester(func() {
		el = pulsoicon.New(icons.Heart(), pulsoicon.LG, pulsoicon.PointSize(sizeSig))
	}, 160, 160)
	defer tt.Close()
	tt.Frame()
	if b := el.Bounds(); b.W != 28 || b.H != 28 {
		t.Fatalf("initial PointSize bounds = %vx%v, want 28x28", b.W, b.H)
	}
	sizeSig.Set(40)
	tt.Frame()
	if b := el.Bounds(); b.W != 40 || b.H != 40 {
		t.Fatalf("updated PointSize bounds = %vx%v, want 40x40", b.W, b.H)
	}
	sizeSig.Set(float32(math.NaN()))
	tt.Frame()
	if b := el.Bounds(); b.W != 24 || b.H != 24 {
		t.Fatalf("NaN PointSize fallback bounds = %vx%v, want 24x24", b.W, b.H)
	}
	if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 || len(tt.StaticEffects()) > 0 {
		t.Fatalf("diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestNilIconAndSVGHelper(t *testing.T) {
	if svg := pulsoicon.SVG(nil, pulsoicon.LG); svg != nil {
		t.Fatal("SVG(nil) should return nil")
	}
	if svg := pulsoicon.SVG(icons.Bell(), pulsoicon.LG, pulsoicon.Solid(true), pulsoicon.StrokeWidth(1.5), pulsoicon.AbsoluteStrokeWidth(true), pulsoicon.ClassName("custom")); svg == nil {
		t.Fatal("SVG(icons.Bell()) returned nil")
	}

	var el pulsoicon.PulsoIcon
	tt := ui.NewTester(func() {
		el = pulsoicon.New((*pulsoicon.Icon)(nil), pulsoicon.MD)
	}, 100, 100)
	defer tt.Close()
	tt.Frame()
	if b := el.Bounds(); b.W != 20 || b.H != 20 {
		t.Fatalf("nil icon box bounds = %vx%v, want 20x20", b.W, b.H)
	}
}

func TestAccessibility(t *testing.T) {
	label := ui.NewSignal("Notifications")
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Gap(8)).Children(func() {
			pulsoicon.New(icons.Bell(), pulsoicon.MD, pulsoicon.Label(label))
			pulsoicon.New(icons.Heart(), pulsoicon.MD)
			pulsoicon.New(icons.Star(), pulsoicon.MD, pulsoicon.Label("Ignored"), pulsoicon.Decorative(true))
		})
	}, 240, 80)
	defer tt.Close()
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleImage, "Notifications"); !ok {
		t.Fatal("expected accessible RoleImage for labeled PulsoIcon")
	}
	if _, ok := tt.AccessByRole(ui.RoleImage, "Ignored"); ok {
		t.Fatal("decorative PulsoIcon should be hidden from accessibility tree")
	}
	label.Set("Alerts")
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleImage, "Alerts"); !ok {
		t.Fatal("reactive Label update did not propagate to accessibility tree")
	}
}

func TestPlaybackTriggersAndWithin(t *testing.T) {
	hovered := ui.NewSignal(false)
	trigger := ui.NewSignal(0)
	handle := pulsoicon.NewHandle()
	var btn ui.Element

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Gap(16), sty.Padding(16)).Children(func() {
			pulsoicon.New(icons.Bell(), pulsoicon.LG, pulsoicon.Hovered(hovered))
			pulsoicon.New(icons.Heart(), pulsoicon.LG, pulsoicon.Trigger(trigger), pulsoicon.Still(true))
			pulsoicon.New(icons.Sparkles(), pulsoicon.LG, pulsoicon.WithHandle(handle), pulsoicon.Still(true))
			btn = ui.Button("").Label("Save").Style(sty.Padding(6, 12)).Children(func() {
				pulsoicon.New(icons.Save(), pulsoicon.MD, pulsoicon.Within(btn))
				ui.Text("Save")
			})
		})
	}, 400, 120)
	defer tt.Close()
	tt.Frame()

	// Drive Hovered signal through play and release.
	hovered.Set(true)
	tt.Advance(150 * time.Millisecond)
	hovered.Set(false)
	tt.Advance(350 * time.Millisecond)

	// Drive Trigger signal.
	trigger.Set(1)
	tt.Advance(200 * time.Millisecond)

	// Drive Handle imperatively.
	handle.StartAnimation()
	tt.Advance(120 * time.Millisecond)
	handle.StopAnimation()
	tt.Advance(350 * time.Millisecond)

	// Hover ancestor Within button.
	tt.MoveTo(btn.Bounds().Center())
	tt.Advance(150 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(350 * time.Millisecond)

	if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 || len(tt.StaticEffects()) > 0 {
		t.Fatalf("diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestReactiveOptionsFeedbackAndLifecycle(t *testing.T) {
	show := ui.NewSignal(true)
	iconSig := ui.NewSignal(icons.Bell())
	solidSig := ui.NewSignal(false)
	strokeSig := ui.NewSignal(float32(2))
	colorSig := ui.NewSignal(sty.Hex("#2563EB"))
	animSig := ui.NewSignal(true)
	policy := ui.NewSignal(feedback.Full)

	tt := ui.NewTester(func() {
		ui.Show(show, func() {
			pulsoicon.New(iconSig,
				pulsoicon.LG,
				pulsoicon.Solid(solidSig),
				pulsoicon.StrokeWidth(strokeSig),
				pulsoicon.Color(colorSig),
				pulsoicon.Animated(animSig),
				pulsoicon.Feedback(policy.Get),
				pulsoicon.Label("Dynamic"),
			)
		})
	}, 160, 160)
	defer tt.Close()
	tt.Frame()

	// Exercise reactive updates across icon, solid, stroke, color, animated, feedback, and ReduceMotion.
	iconSig.Set(icons.Heart())
	solidSig.Set(true)
	strokeSig.Set(1.5)
	colorSig.Set(sty.Hex("#E11D48"))
	tt.Frame()

	policy.Set(feedback.Off)
	tt.Frame()
	policy.Set(feedback.Full)
	animSig.Set(false)
	tt.Frame()
	animSig.Set(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()

	// Unmount and remount cleanly.
	show.Set(false)
	tt.Frame()
	show.Set(true)
	tt.Frame()

	if len(tt.Untracked()) > 0 || len(tt.OwnedWrites()) > 0 || len(tt.StaticEffects()) > 0 {
		t.Fatalf("diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
