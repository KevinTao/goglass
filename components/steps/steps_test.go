package steps_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/steps"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

func sampleItems() []steps.Item {
	return []steps.Item{
		{Title: "Profile Info", Description: "Basic details"},
		{Title: "Experience"},
		{Title: "Preferences"},
		{Title: "Finish"},
	}
}

func TestRenderAndStatusLabels(t *testing.T) {
	active := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, sampleItems(), steps.Label("Onboarding"))
		})
	}, 640, 220)

	if tt.Image() == nil {
		t.Fatal("expected steps to render an image")
	}
	for _, want := range []string{"Profile Info", "Experience", "Preferences", "Finish", "3", "4"} {
		if !tt.HasText(want) {
			t.Errorf("expected text %q in rendered steps, got %v", want, tt.Texts())
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Onboarding"); !ok {
		t.Errorf("expected RoleNavigation named Onboarding")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Step 3: Preferences (current)"); !ok {
		t.Errorf("expected accessible group for current step 3")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "Step 1: Profile Info (completed)"); !ok {
		t.Errorf("expected accessible group for completed step 1")
	}
}

func TestClickableAndOnChange(t *testing.T) {
	active := ui.NewSignal(2)
	changes := 0
	last := -1
	var seenChanged bool

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			s := steps.New(active, sampleItems(),
				steps.Clickable(true),
				steps.OnChange(func(idx int) {
					changes++
					last = idx
				}),
			)
			s.OnChange(func() { seenChanged = true })
		})
	}, 640, 220)

	if err := tt.Click("Step 1: Profile Info (completed)"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != 0 || changes != 1 || last != 0 || !seenChanged {
		t.Fatalf("expected active=0 changes=1 last=0 changed=true, got active=%d changes=%d last=%d changed=%v",
			active.Peek(), changes, last, seenChanged)
	}

	// Clicking the already-active step should not fire OnChange.
	if err := tt.Click("Step 1: Profile Info (current)"); err != nil {
		t.Fatal(err)
	}
	if changes != 1 {
		t.Fatalf("clicking active step should not trigger OnChange, got changes=%d", changes)
	}

	if err := tt.Click("Step 4: Finish"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != 3 || changes != 2 || last != 3 {
		t.Fatalf("expected active=3 changes=2 last=3, got active=%d changes=%d last=%d", active.Peek(), changes, last)
	}
}

func TestClickableCompletedOnly(t *testing.T) {
	active := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, sampleItems(), steps.ClickableCompleted(true))
		})
	}, 640, 220)

	// Completed step 2 is a button.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Step 2: Experience (completed)"); !ok {
		t.Fatal("expected completed step to be clickable button")
	}
	// Upcoming step 4 is not a button.
	if _, ok := tt.AccessByRole(ui.RoleButton, "Step 4: Finish"); ok {
		t.Fatal("upcoming step should not be a button under ClickableCompleted")
	}
	if err := tt.Click("Step 2: Experience (completed)"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != 1 {
		t.Fatalf("expected active=1 after clicking completed step, got %d", active.Peek())
	}
}

func TestCalloutContentPerItemAndCallback(t *testing.T) {
	active := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		items := []steps.Item{
			{Title: "Profile Info", Content: func() { ui.Text("Profile Form") }},
			{Title: "Experience", Content: func() { ui.Text("Experience Form") }},
			{Title: "Preferences", Content: func() { ui.Text("Job Types") }},
			{Title: "Finish", Content: func() { ui.Text("All Done") }},
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, items, steps.Clickable(true), steps.CardWidth(340), steps.CardPadding(18))
		})
	}, 640, 380)

	if !tt.HasText("Job Types") {
		t.Fatalf("expected active step content 'Job Types', got %v", tt.Texts())
	}
	if tt.HasText("Profile Form") {
		t.Fatalf("did not expect inactive step content 'Profile Form'")
	}

	if err := tt.Click("Step 1: Profile Info (completed)"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Profile Form") {
		t.Fatalf("expected step 1 content after click, got %v", tt.Texts())
	}

	// Test Content(func(int)) callback fallback.
	active2 := ui.NewSignal(1)
	tt2 := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active2, sampleItems(), steps.Content(func(idx int) {
				ui.Text("Dynamic step panel")
			}))
		})
	}, 640, 340)
	if !tt2.HasText("Dynamic step panel") {
		t.Fatalf("expected dynamic content panel, got %v", tt2.Texts())
	}
}

func TestFacesThemesSizesAndOverrides(t *testing.T) {
	for _, s := range steps.Sizes {
		if s.String() == "" {
			t.Errorf("empty String() for size %d", s)
		}
	}

	for _, dark := range []bool{false, true} {
		th := theme.Light()
		if dark {
			th = theme.Dark()
		}
		active := ui.NewSignal(2)
		items := []steps.Item{
			{Title: "Account", Status: steps.StatusCompleted},
			{Title: "Billing", Status: steps.StatusError},
			{Title: "Prefs", Content: func() { ui.Text("") }},
			{Title: "Done", Disabled: true},
		}

		tt := ui.NewTester(func() {
			items[2].Content = func() { ui.Text("Callout body") }
			ui.Themed(th.UI()).Children(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(16)).Children(func() {
					steps.New(active, items, steps.SM, steps.Solid(true), steps.Tint(sty.RGB(37, 99, 235)))
					steps.New(active, items, steps.MD, steps.Liquid(true))
					steps.New(active, items, steps.LG, steps.Lens(true))
					steps.New(active, items, steps.MD, steps.LiquidWith(liquid.Material{Style: liquid.Clear}))
				})
			})
		}, 720, 900)

		if tt.Image() == nil {
			t.Fatalf("dark=%v: expected rendered image", dark)
		}
	}
}

func TestEdgeCasesAndDisabled(t *testing.T) {
	// Empty items and nil active should not panic.
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(12)).Children(func() {
			steps.New(nil, nil)
			neg := ui.NewSignal(-3)
			steps.New(neg, sampleItems(), steps.Disabled(true), steps.Clickable(true))
			over := ui.NewSignal(99)
			steps.New(over, sampleItems(), steps.ShowNumbers(false))
		})
	}, 600, 360)

	if tt.Image() == nil {
		t.Fatal("expected edge-case steps to render cleanly")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Step 1: Profile Info (current)"); ok {
		t.Fatal("disabled steps should not expose clickable buttons")
	}
}

func TestTransitionAnimationsAndRipple(t *testing.T) {
	active := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, sampleItems(), steps.Clickable(true))
		})
	}, 640, 220)

	// Advance to Step 3: triggers completed checkmark draw on Step 2 and active
	// checkmark draw and a ripple on Step 3.
	if err := tt.Click("Step 3: Preferences"); err != nil {
		t.Fatal(err)
	}
	if active.Peek() != 2 {
		t.Fatalf("expected active=2, got %d", active.Peek())
	}
	// Mid-animation frame (checkmark drawing in & ripple expanding).
	tt.Advance(180 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("expected mid-transition frame to render")
	}
	// Settled frame (active step number restored).
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("3") {
		t.Fatalf("expected active step number '3', got %v", tt.Texts())
	}
}

func TestCardPopupMode(t *testing.T) {
	active := ui.NewSignal(0)
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		items := []steps.Item{
			{Title: "Profile", Content: func() { ui.Text("Profile Popup Body") }},
			{Title: "Settings", Content: func() { ui.Text("Settings Popup Body") }},
			{Title: "Review", Content: func() { ui.Text("Review Popup Body") }},
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, items,
				steps.CardPopup,
				steps.PopupOpen(open),
				steps.CardWidth(300),
			)
		})
	}, 640, 420)

	// Hidden initially.
	if open.Peek() || tt.HasText("Profile Popup Body") {
		t.Fatalf("expected popup hidden initially, open=%v texts=%v", open.Peek(), tt.Texts())
	}

	// Clicking step 2 activates it and opens its liquid popup card.
	if err := tt.Click("Step 2: Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if active.Peek() != 1 || !open.Peek() || !tt.HasText("Settings Popup Body") {
		t.Fatalf("expected step 2 popup open, active=%d open=%v texts=%v", active.Peek(), open.Peek(), tt.Texts())
	}

	// Clicking active step 2 again closes the popup.
	if err := tt.Click("Step 2: Settings (current)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if open.Peek() {
		t.Fatalf("expected popup to close on second click")
	}
}

func TestCustomNodeIconsLabelsAndBadges(t *testing.T) {
	starSVG := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2l3 7h7l-5.5 4.2L18.5 21 12 16.8 5.5 21l2-7.8L2 9h7z"/></svg>`))
	active := ui.NewSignal(1)
	tt := ui.NewTester(func() {
		items := []steps.Item{
			{Title: "Done", CompletedIcon: starSVG},
			{Title: "Alpha", Label: "A"},
			{Title: "Custom", Badge: func(st steps.Status) { ui.Text("★") }},
			{Title: "Failed", Status: steps.StatusError, ErrorIcon: starSVG},
		}
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			steps.New(active, items, steps.CompletedIcon(starSVG), steps.ErrorIcon(starSVG))
		})
	}, 640, 220)

	if !tt.HasText("A") || !tt.HasText("★") {
		t.Fatalf("expected custom label 'A' and custom badge '★', got %v", tt.Texts())
	}
}

func TestPendingSolidRimAboveBlur(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		tt := ui.NewTester(func() {
			ui.Current().SetTheme(th.UI())
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12), sty.Background(th.Background)).Children(func() {
				steps.New(ui.NewSignal(0), []steps.Item{{Title: "Now"}, {Title: "Later"}}, steps.Solid(true))
			})
		}, 264, 124)
		tt.SetScale(2)
		tt.Advance(time.Second)
		node, ok := tt.AccessByRole(ui.RoleGroup, "Step 2: Later")
		if !ok {
			t.Fatal("missing pending node")
		}
		img := tt.Image()
		x := int((node.Bounds.X + node.Bounds.W/2) * 2)
		y := int((node.Bounds.Y + node.Bounds.H/2) * 2)
		// The medium circle is 38 DIP across. Sample just inside its seam.
		for _, dir := range []int{-1, 1} {
			edge := y + 38*dir
			if dir > 0 {
				edge--
			}
			crest := int(img.RGBAAt(x, edge-dir).R)
			fill := int(img.RGBAAt(x, edge-10*dir).R)
			if crest <= fill+4 {
				t.Errorf("dark=%v direction=%d: reflection=%d fill=%d", th.Dark, dir, crest, fill)
			}
		}
		tt.Close()
	}
}

// An opaque glass fallback drawn after the node would cover its status tint.
func TestGlassStepFallbackKeepsStatus(t *testing.T) {
	for _, pref := range []ui.Preferences{{ReduceTransparency: true}, {HighContrast: true}} {
		skin := ui.NewSignal(theme.SkinSolid)
		tt := ui.NewTester(func() {
			steps.New(ui.NewSignal(1), sampleItems(), steps.Skin(skin))
		}, 640, 180)
		tt.SetScale(2)
		tt.SetPreferences(pref)
		tt.Advance(time.Second)
		item, ok := tt.AccessByRole(ui.RoleGroup, "Step 2: Experience (current)")
		if !ok {
			t.Fatal("missing current step")
		}
		c := item.Bounds.Center()
		x, y := int((c.X+12)*2), int(c.Y*2)
		want := tt.Image().RGBAAt(x, y)
		for _, sk := range []theme.Skin{theme.SkinLiquid, theme.SkinLens} {
			skin.Set(sk)
			tt.Advance(time.Second)
			if got := tt.Image().RGBAAt(x, y); got != want {
				t.Errorf("%v: got %v, want status color %v under %+v", sk, got, want, pref)
			}
		}
		tt.Close()
	}
}
