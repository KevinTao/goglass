package popup_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/dialog"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/popover"
	"github.com/kevintao/goglass/components/popup"
	"github.com/kevintao/goglass/components/tagbar"
)

func f32(v float32) *float32 { return &v }
func f64(v float64) *float64 { return &v }
func bptr(v bool) *bool      { return &v }

func TestMotionPresetsAndCustomInPopup(t *testing.T) {
	customFrameCalls := 0
	customApplyCalls := 0

	cases := []struct {
		name   string
		motion popup.Motion
	}{
		{"liquid_preset", popup.LiquidPreset},
		{"drop_preset", popup.DropPreset},
		{"ios_preset", popup.IOSPreset},
		{
			"liquid_tuned",
			popup.LiquidMorphMotion(popup.LiquidMotion{
				OpenDuration:  300 * time.Millisecond,
				CloseDuration: 200 * time.Millisecond,
				Bounce:        f64(0.32),
				Gap:           f32(16),
				Merge:         f32(48),
				PinchStart:    f32(0.55),
				PinchEnd:      f32(0.92),
				LeadPower:     0.85,
				SizeStart:     f32(0.12),
				Refraction:    f32(18),
				Bezel:         14,
				Dispersion:    f32(0.12),
				ExcludeAnchor: bptr(true),
			}),
		},
		{
			"drop_tuned",
			popup.DropMorphMotion(popup.DropMotion{
				OpenDuration:  320 * time.Millisecond,
				CloseDuration: 240 * time.Millisecond,
				Gap:           f32(14),
				Refraction:    f32(16),
				Bezel:         12,
				Dispersion:    f32(0.10),
			}),
		},
		{
			"ios_tuned",
			popup.IOSMorphMotion(popup.IOSMotion{
				OpenDuration:  280 * time.Millisecond,
				CloseDuration: 220 * time.Millisecond,
				Bounce:        f64(0.18),
				Gap:           f32(4),
				Contraction:   f32(0.30),
				Tail:          f32(0.8),
				Blur:          f32(10),
				Curve:         ui.EaseOut,
			}),
		},
		{
			"custom_frame",
			popup.CustomMorphMotion(popup.CustomMotion{
				OpenDuration:  200 * time.Millisecond,
				CloseDuration: 150 * time.Millisecond,
				Frame: func(fc popup.FrameContext) float32 {
					customFrameCalls++
					fc.Panel.Style(sty.Opacity(fc.Progress), sty.Scale(0.9+0.1*fc.Progress))
					return 0
				},
			}),
		},
		{
			"custom_apply",
			popup.CustomMorphMotion(popup.CustomMotion{
				OpenDuration:  200 * time.Millisecond,
				CloseDuration: 150 * time.Millisecond,
				Apply: func(panel ui.Element, p float32, open bool) {
					customApplyCalls++
					panel.Style(sty.Opacity(p), sty.Translate(0, (1-p)*-12))
				},
			}),
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			open := ui.NewSignal(false)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
					btn := button.New("Open", button.MD, button.OnClick(func() { open.Set(!open.Peek()) }))
					popup.New(btn, open, func() {
						ui.Text("Popup Body")
					}, popup.WithMotion(tc.motion), popup.Width(200))
				})
			}, 420, 360)
			defer tt.Close()

			open.Set(true)
			tt.Advance(600 * time.Millisecond)
			if !tt.HasText("Popup Body") {
				t.Fatalf("%s: expected popup body after open", tc.name)
			}
			open.Set(false)
			tt.Advance(600 * time.Millisecond)
			if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
				t.Fatalf("%s: reactivity issues untracked=%v ownedWrites=%v staticEffects=%v",
					tc.name, tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
			}
		})
	}

	if customFrameCalls == 0 {
		t.Fatal("expected custom Frame callback to be invoked")
	}
	if customApplyCalls == 0 {
		t.Fatal("expected custom Apply callback to be invoked")
	}
}

func TestPopupMotionAcrossComponents(t *testing.T) {
	customHits := 0
	custom := popup.CustomMorphMotion(popup.CustomMotion{
		OpenDuration: 180 * time.Millisecond,
		Apply: func(panel ui.Element, p float32, open bool) {
			customHits++
			panel.Style(sty.Opacity(p), sty.Scale(0.92+0.08*p))
		},
	})

	// 1. TagBar with DropPreset
	t.Run("tagbar_drop", func(t *testing.T) {
		sel := tagbar.NewSelection()
		var bar *tagbar.TagBar
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				bar = tagbar.New(sel, []tagbar.Item{{ID: "a", Name: "Alpha"}}, tagbar.PopupMotion(popup.DropPreset))
			})
		}, 480, 320)
		defer tt.Close()
		bar.Open()
		tt.Advance(600 * time.Millisecond)
		if !ui.Untrack(bar.Expanded) {
			t.Fatal("expected tagbar expanded with DropPreset")
		}
	})

	// 2. Popover & Dialog with system presets & custom motion
	t.Run("popover_and_dialog", func(t *testing.T) {
		popOpen := ui.NewSignal(false)
		dlgOpen := ui.NewSignal(false)
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				btn := button.New("Trigger", button.MD)
				popover.New(btn.Element, popOpen, func() { ui.Text("PopContent") }, popover.PopupMotion(popup.IOSPreset))
				dialog.New(dlgOpen, dialog.Title("Confirm"), dialog.PopupMotion(custom), dialog.Content(func() { ui.Text("DlgContent") }))
			})
		}, 480, 360)
		defer tt.Close()

		popOpen.Set(true)
		dlgOpen.Set(true)
		tt.Advance(500 * time.Millisecond)
		if !tt.HasText("PopContent") || !tt.HasText("DlgContent") {
			t.Fatalf("missing overlay contents: %v", tt.Texts())
		}
		if customHits == 0 {
			t.Fatal("expected custom motion Apply to run on dialog")
		}
	})

	// 3. Dropdown with LiquidPreset
	t.Run("dropdown_liquid", func(t *testing.T) {
		sel := ui.NewSignal(0)
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				dropdown.New(sel, []dropdown.Item{{Label: "One"}, {Label: "Two"}}, dropdown.PopupMotion(popup.LiquidPreset))
			})
		}, 320, 240)
		defer tt.Close()
		if err := tt.Click("One"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(400 * time.Millisecond)
		if !tt.HasText("Two") {
			t.Fatalf("expected dropdown option Two visible: %v", tt.Texts())
		}
	})
}
