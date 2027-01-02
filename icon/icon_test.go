package icon_test

import (
	"testing"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/sfsymbol"
	"github.com/kevintao/goglass/icon"
)

func TestSpecKindsAndMount(t *testing.T) {
	if (icon.Spec{}).IsSet() {
		t.Fatal("zero Spec should not be set")
	}
	if icon.SVG(nil).IsSet() || icon.SF("").IsSet() || icon.Pulso(nil).IsSet() {
		t.Fatal("empty constructors should return unset Spec")
	}

	hovered := ui.NewSignal(false)
	trigger := ui.NewSignal(0)
	tint := ui.NewSignal(sty.Hex("#2563EB"))

	var sfEl, pulsoEl ui.Element
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Gap(12), sty.Padding(12)).Children(func() {
			sfEl = icon.SF("bell.fill", sfsymbol.Animate(sfsymbol.EffectWiggle)).Mount(icon.MountOptions{
				Size:    20,
				Color:   tint.Get,
				Trigger: trigger.Get,
			})
			_ = icon.SFOnHover("sparkles", sfsymbol.EffectBreathe).Mount(icon.MountOptions{
				Size:    18,
				Color:   tint.Get,
				Hovered: hovered.Get,
			})
			pulsoEl = icon.Pulso(icons.Heart(), pulsoicon.Solid(true)).Mount(icon.MountOptions{
				Size:    22,
				Color:   tint.Get,
				Hovered: hovered.Get,
			})
		})
	}, 200, 80)
	defer tt.Close()
	tt.Frame()

	if b := sfEl.Bounds(); b.W != 20 || b.H != 20 {
		t.Fatalf("sfEl bounds = %vx%v, want 20x20", b.W, b.H)
	}
	if b := pulsoEl.Bounds(); b.W != 22 || b.H != 22 {
		t.Fatalf("pulsoEl bounds = %vx%v, want 22x22", b.W, b.H)
	}

	// Trigger SF Symbol animation and PulsoIcon hover animation.
	trigger.Set(1)
	hovered.Set(true)
	tt.Advance(150 * time.Millisecond)
	hovered.Set(false)
	tt.Advance(300 * time.Millisecond)

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestUnifiedComponentAndControllerAcrossAllThreeSources(t *testing.T) {
	svg := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`))
	ctrl := icon.NewController()
	animOn := ui.NewSignal(true)

	var svgIcon, sfIcon, pulsoIconEl icon.Icon
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Gap(16), sty.Padding(16)).Children(func() {
			svgIcon = icon.New(icon.SVG(svg), icon.LG, icon.Animate(icon.EffectRotate), icon.WithController(ctrl), icon.Animated(animOn), icon.Label("Sync SVG"))
			sfIcon = icon.New(icon.SF("bell.fill"), icon.LG, icon.Animate(icon.EffectWiggle), icon.WithController(ctrl), icon.Animated(animOn), icon.Label("Alert SF"))
			pulsoIconEl = icon.New(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)), icon.XL, icon.Animate(icon.EffectAuto), icon.WithController(ctrl), icon.Animated(animOn), icon.Label("Heart Pulso"))
			icon.New(icon.SVG(svg), icon.SM, icon.Animate(icon.EffectBounce), icon.OnHover(true))
			icon.New(icon.SF("sparkles"), icon.MD, icon.Animate(icon.EffectBreathe), icon.OnHover(true))
		})
	}, 360, 120)
	defer tt.Close()
	tt.Frame()

	if b := svgIcon.Bounds(); b.W != 24 || b.H != 24 {
		t.Fatalf("svgIcon bounds = %vx%v, want 24x24", b.W, b.H)
	}
	if b := sfIcon.Bounds(); b.W != 24 || b.H != 24 {
		t.Fatalf("sfIcon bounds = %vx%v, want 24x24", b.W, b.H)
	}
	if b := pulsoIconEl.Bounds(); b.W != 32 || b.H != 32 {
		t.Fatalf("pulsoIconEl bounds = %vx%v, want 32x32", b.W, b.H)
	}

	// Imperative Play (one-shot), Start, Toggle, Stop across all 3 sources simultaneously.
	ctrl.Play()
	tt.Advance(200 * time.Millisecond)
	ctrl.Start()
	if !ctrl.Playing() {
		t.Fatal("expected ctrl.Playing() == true after Start")
	}
	tt.Advance(250 * time.Millisecond)
	ctrl.Toggle()
	if ctrl.Playing() {
		t.Fatal("expected ctrl.Playing() == false after Toggle")
	}
	tt.Advance(250 * time.Millisecond)
	ctrl.Stop()

	// Disable animations dynamically and verify ReduceMotion.
	animOn.Set(false)
	tt.Frame()
	animOn.Set(true)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
