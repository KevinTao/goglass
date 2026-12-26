package segmented_test

import (
	"bytes"
	"image"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

var page = sty.RGB(200, 210, 220)

func snapshot(img *image.RGBA) []byte {
	if img == nil {
		return nil
	}
	cp := make([]byte, len(img.Pix))
	copy(cp, img.Pix)
	return cp
}

func TestControlledOnSelectDoesNotMutateSelected(t *testing.T) {
	selected := ui.NewSignal(0)
	calls := 0
	last := -1
	reported := false

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			seg := segmented.New(selected, []segmented.Item{
				{Label: "Off"},
				{Label: "Proxy", Tint: sty.RGB(16, 185, 129)},
				{Label: "TUN", Tint: sty.RGB(168, 85, 247)},
			},
				segmented.Name("Proxy Mode"),
				segmented.OnSelect(func(i int) {
					calls++
					last = i
					// Intentionally do NOT mutate selected (strictly controlled).
				}),
			)
			seg.OnChange(func() { reported = true })
		})
	}, 420, 100)

	// Clicking the already-active item when idle does not fire OnSelect.
	if err := tt.Click("Off"); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Fatalf("clicking active idle item fired OnSelect %d times; want 0", calls)
	}

	// Clicking Proxy fires OnSelect(1), while selected stays 0.
	if err := tt.Click("Proxy"); err != nil {
		t.Fatal(err)
	}
	if calls != 1 || last != 1 || !reported {
		t.Fatalf("calls=%d last=%d reported=%v; want 1, 1, true", calls, last, reported)
	}
	if selected.Peek() != 0 {
		t.Fatalf("selected mutated to %d; want 0", selected.Peek())
	}
	// Checked state remains on Off (index 0).
	if a, ok := tt.AccessByRole(ui.RoleRadio, "Off"); !ok || !a.Checked {
		t.Errorf("Off radio = %+v (found=%v); want checked", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RoleRadio, "Proxy"); !ok || a.Checked {
		t.Errorf("Proxy radio = %+v (found=%v); want unchecked", a, ok)
	}
}

func TestRadioGroupAccessibilityAndKeyboard(t *testing.T) {
	selected := ui.NewSignal(0)
	last := -1
	calls := 0

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(selected, segmented.Labels("Off", "Proxy", "TUN"),
				segmented.Name("Takeover"),
				segmented.OnSelect(func(i int) {
					calls++
					last = i
					selected.Set(i)
				}),
			)
		})
	}, 420, 100)

	if a, ok := tt.AccessByRole(ui.RoleRadioGroup, "Takeover"); !ok {
		t.Fatalf("expected RoleRadioGroup named Takeover, got %+v", a)
	}
	if _, ok := tt.AccessByRole(ui.RoleTabList, "Takeover"); ok {
		t.Fatalf("segmented must not expose RoleTabList")
	}

	// Tab into the group, arrow Right to Proxy, press Space to select.
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyRight)
	tt.Key(0, ui.KeySpace)
	if calls != 1 || last != 1 || selected.Peek() != 1 {
		t.Fatalf("after Right+Space: calls=%d last=%d selected=%d; want 1, 1, 1", calls, last, selected.Peek())
	}
	if a, ok := tt.AccessByRole(ui.RoleRadio, "Proxy"); !ok || !a.Checked {
		t.Errorf("Proxy radio = %+v (found=%v); want checked", a, ok)
	}

	// End + Enter selects TUN.
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if selected.Peek() != 2 {
		t.Fatalf("after End+Enter: selected=%d; want 2", selected.Peek())
	}
}

func TestPendingPreviewAndRevert(t *testing.T) {
	selected := ui.NewSignal(0)
	pending := ui.NewSignal(-1)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(selected, []segmented.Item{
				{Label: "Off"},
				{Label: "Proxy", Tint: sty.RGB(16, 185, 129)},
				{Label: "TUN", Tint: sty.RGB(168, 85, 247)},
			},
				segmented.Solid(true),
				segmented.Equal(true),
				segmented.Pending(pending),
			)
		})
	}, 420, 100)

	tt.Advance(250 * time.Millisecond)
	idlePix := snapshot(tt.Image())
	if idlePix == nil {
		t.Fatal("idle image is nil")
	}

	// Enter pending toward TUN (index 2).
	pending.Set(2)
	tt.Frame()
	tt.Advance(300 * time.Millisecond)
	// True Checked state is still Off (index 0).
	if a, ok := tt.AccessByRole(ui.RoleRadio, "Off"); !ok || !a.Checked {
		t.Errorf("Off should stay checked while pending; got %+v", a)
	}
	if a, ok := tt.AccessByRole(ui.RoleRadio, "TUN"); !ok || a.Checked {
		t.Errorf("TUN should remain unchecked while pending; got %+v", a)
	}
	pendingPix := snapshot(tt.Image())
	if bytes.Equal(idlePix, pendingPix) {
		t.Error("expected pending state to visually move capsule and render spinner/glow")
	}

	// Backend fails: pending reverts to -1, selected stays 0.
	pending.Set(-1)
	tt.Frame()
	tt.Advance(400 * time.Millisecond)
	revertedPix := snapshot(tt.Image())
	if bytes.Equal(pendingPix, revertedPix) {
		t.Error("expected capsule to spring back to selected after pending reverts")
	}
}

func TestRejectedShakeAndFlash(t *testing.T) {
	selected := ui.NewSignal(0)
	rejectSeq := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(selected, segmented.Labels("Off", "Proxy", "TUN"),
				segmented.Solid(true),
				segmented.Rejected(rejectSeq),
			)
		})
	}, 420, 100)

	tt.Advance(200 * time.Millisecond)
	beforePix := snapshot(tt.Image())

	// Trigger rejection feedback.
	rejectSeq.Set(rejectSeq.Peek() + 1)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	midPix := snapshot(tt.Image())
	if bytes.Equal(beforePix, midPix) {
		t.Error("expected Rejected(seq) to visibly flash/shake the control")
	}

	// After shake+flash duration elapses, control returns to rest.
	tt.Advance(450 * time.Millisecond)
	afterPix := snapshot(tt.Image())
	if bytes.Equal(midPix, afterPix) {
		t.Error("expected rejection flash/shake to settle after duration")
	}
}

func TestRejectedRespectsReduceMotion(t *testing.T) {
	rejectSeq := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(ui.NewSignal(0), segmented.Labels("Off", "Proxy", "TUN"),
				segmented.Solid(true),
				segmented.Rejected(rejectSeq),
			)
		})
	}, 420, 100)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(100 * time.Millisecond)
	beforePix := snapshot(tt.Image())

	rejectSeq.Set(rejectSeq.Peek() + 1)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	flashPix := snapshot(tt.Image())
	if bytes.Equal(beforePix, flashPix) {
		t.Error("expected destructive red rim flash to still render under ReduceMotion")
	}
}

func TestItemTintAndSkins(t *testing.T) {
	green := sty.RGB(16, 185, 129)
	purple := sty.RGB(168, 85, 247)

	for _, tc := range []struct {
		name string
		opt  segmented.Option
	}{
		{"frost", segmented.Solid(false)},
		{"solid", segmented.Solid(true)},
		{"liquid", segmented.Liquid(true)},
		{"lens", segmented.Lens(true)},
		{"custom", segmented.LiquidWith(func(t theme.Theme, tint sty.Color) (ui.Material, ui.Material) {
			return liquid.Material{Style: liquid.Regular}, liquid.Material{Style: liquid.Clear, Tint: tint}
		})},
	} {
		t.Run(tc.name, func(t *testing.T) {
			selected := ui.NewSignal(1)
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
					segmented.New(selected, []segmented.Item{
						{Label: "Off"},
						{Label: "Proxy", Tint: green},
						{Label: "TUN", Tint: purple},
					}, segmented.SM, segmented.Equal(true), tc.opt)
				})
			}, 420, 100)
			tt.Advance(300 * time.Millisecond)
			greenPix := snapshot(tt.Image())
			if greenPix == nil {
				t.Fatalf("%s drew nil image", tc.name)
			}

			selected.Set(2)
			tt.Frame()
			tt.Advance(350 * time.Millisecond)
			purplePix := snapshot(tt.Image())
			if bytes.Equal(greenPix, purplePix) {
				t.Errorf("%s: switching from green-tinted Proxy to purple-tinted TUN produced identical image", tc.name)
			}
		})
	}
}

func TestDragToSelectFiresOnSelectOnce(t *testing.T) {
	selected := ui.NewSignal(0)
	calls := 0
	last := -1

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(selected, segmented.Labels("Off", "Proxy", "TUN"),
				segmented.Equal(true),
				segmented.OnSelect(func(i int) {
					calls++
					last = i
				}),
			)
		})
	}, 420, 100)

	offRect, ok := tt.Find("Off")
	if !ok {
		t.Fatal("Off not found")
	}
	tunRect, ok := tt.Find("TUN")
	if !ok {
		t.Fatal("TUN not found")
	}

	tt.Press(ui.Point{X: offRect.X + offRect.W/2, Y: offRect.Y + offRect.H/2}, 0)
	tt.MoveTo(ui.Point{X: tunRect.X + tunRect.W/2, Y: tunRect.Y + tunRect.H/2})
	tt.Release(ui.Point{X: tunRect.X + tunRect.W/2, Y: tunRect.Y + tunRect.H/2})

	if calls != 1 || last != 2 {
		t.Fatalf("drag Off->TUN: calls=%d last=%d; want 1, 2", calls, last)
	}
	if selected.Peek() != 0 {
		t.Fatalf("drag mutated selected to %d; want 0", selected.Peek())
	}
}

func TestDisabledItemAndControl(t *testing.T) {
	selected := ui.NewSignal(0)
	calls := 0

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(page), sty.Padding(20)).Children(func() {
			segmented.New(selected, []segmented.Item{
				{Label: "Off"},
				{Label: "TUN", Disabled: true},
			}, segmented.OnSelect(func(i int) { calls++ }))
		})
	}, 360, 100)

	if a, ok := tt.AccessByRole(ui.RoleRadio, "TUN"); !ok || !a.Disabled {
		t.Fatalf("expected disabled TUN radio, got %+v", a)
	}
	if err := tt.Click("TUN"); err != nil {
		t.Fatal(err)
	}
	if calls != 0 {
		t.Errorf("clicking disabled item fired OnSelect %d times", calls)
	}
}

func TestSizesAndStrings(t *testing.T) {
	for _, s := range segmented.Sizes {
		if s.String() == "" {
			t.Errorf("size %d has empty String()", s)
		}
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
				segmented.New(ui.NewSignal(0), segmented.Labels("A", "B"), s)
			})
		}, 300, 90)
		tt.Advance(100 * time.Millisecond)
		if tt.Image() == nil {
			t.Errorf("size %s drew nil image", s)
		}
	}
}

func TestPill(t *testing.T) {
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
				segmented.New(ui.NewSignal(0), segmented.Labels("Day", "Week", "Month"), segmented.Solid(true), segmented.Pill(pill))
				segmented.New(ui.NewSignal(1), segmented.Labels("Day", "Week", "Month"), segmented.Lens(true), segmented.Pill(pill))
			})
		}, 340, 140)
		tt.Advance(200 * time.Millisecond)
		if tt.Image() == nil || !tt.HasText("Week") {
			t.Fatalf("pill=%v: segmented did not render cleanly", pill)
		}
	}
}

func TestSelectionRequestNotifiesNativeChangeWithoutMutating(t *testing.T) {
	selected := ui.NewSignal(0)
	requested := 0
	tt := ui.NewTester(func() { segmented.New(selected, segmented.Labels("First", "Second")).OnChange(func() { requested++ }) }, 300, 80)
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	if requested != 1 || selected.Peek() != 0 {
		t.Fatalf("requests=%d selection=%d, want one request and unchanged selection", requested, selected.Peek())
	}
}

func TestDragAfterReenable(t *testing.T) {
	off := ui.NewSignal(true)
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		segmented.New(sel, segmented.Labels("A", "B"), segmented.Disabled(off), segmented.OnSelect(sel.Set))
	}, 400, 200)
	defer tt.Close()
	tt.Frame()
	off.Set(false)
	tt.Frame()
	a, ok := tt.Find("A")
	if !ok {
		t.Fatal("A not found")
	}
	b, ok := tt.Find("B")
	if !ok {
		t.Fatal("B not found")
	}
	end := ui.Point{X: b.X + b.W/2, Y: b.Y + b.H/2}
	tt.Press(ui.Point{X: a.X + a.W/2, Y: a.Y + a.H/2}, 0)
	tt.Frame()
	tt.MoveTo(end)
	tt.Frame()
	tt.Release(end)
	tt.Frame()
	if sel.Peek() != 1 {
		t.Errorf("dragging to B after enable left selected at %d", sel.Peek())
	}
}
