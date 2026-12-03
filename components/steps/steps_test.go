package steps_test

import (
	"testing"
	"time"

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
	active := 2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, sampleItems(), steps.Label("Onboarding"))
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
	active := 2
	changes := 0
	last := -1
	var seenChanged bool

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			s := steps.New(c, &active, sampleItems(),
				steps.Clickable(true),
				steps.OnChange(func(idx int) {
					changes++
					last = idx
				}),
			)
			if s.Changed() {
				seenChanged = true
			}
		})
	}, 640, 220)

	if err := tt.Click("Step 1: Profile Info (completed)"); err != nil {
		t.Fatal(err)
	}
	if active != 0 || changes != 1 || last != 0 || !seenChanged {
		t.Fatalf("expected active=0 changes=1 last=0 changed=true, got active=%d changes=%d last=%d changed=%v",
			active, changes, last, seenChanged)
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
	if active != 3 || changes != 2 || last != 3 {
		t.Fatalf("expected active=3 changes=2 last=3, got active=%d changes=%d last=%d", active, changes, last)
	}
}

func TestClickableCompletedOnly(t *testing.T) {
	active := 2
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, sampleItems(), steps.ClickableCompleted(true))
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
	if active != 1 {
		t.Fatalf("expected active=1 after clicking completed step, got %d", active)
	}
}

func TestCalloutContentPerItemAndCallback(t *testing.T) {
	active := 2
	tt := ui.NewTester(func(c *ui.Context) {
		items := []steps.Item{
			{Title: "Profile Info", Content: func() { ui.Text(c, "Profile Form") }},
			{Title: "Experience", Content: func() { ui.Text(c, "Experience Form") }},
			{Title: "Preferences", Content: func() { ui.Text(c, "Job Types") }},
			{Title: "Finish", Content: func() { ui.Text(c, "All Done") }},
		}
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, items, steps.Clickable(true), steps.CardWidth(340), steps.CardPadding(18))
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
	active2 := 1
	tt2 := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active2, sampleItems(), steps.Content(func(idx int) {
				ui.Text(c, "Dynamic step panel")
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
		active := 2
		items := []steps.Item{
			{Title: "Account", Status: steps.StatusCompleted},
			{Title: "Billing", Status: steps.StatusError},
			{Title: "Prefs", Content: func() { ui.Text(nil, "") }},
			{Title: "Done", Disabled: true},
		}

		tt := ui.NewTester(func(c *ui.Context) {
			items[2].Content = func() { ui.Text(c, "Callout body") }
			ui.Themed(c, th.UI()).Children(func() {
				ui.Column(c).Fill().Padding(16).Gap(16).Children(func() {
					steps.New(c, &active, items, steps.SM, steps.Solid(true), steps.Tint(ui.RGB(37, 99, 235)))
					steps.New(c, &active, items, steps.MD, steps.Liquid(true))
					steps.New(c, &active, items, steps.LG, steps.Lens(true))
					steps.New(c, &active, items, steps.MD, steps.LiquidWith(liquid.Material{Style: liquid.Clear}))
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
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(12).Children(func() {
			steps.New(c, nil, nil)
			neg := -3
			steps.New(c, &neg, sampleItems(), steps.Disabled(true), steps.Clickable(true))
			over := 99
			steps.New(c, &over, sampleItems(), steps.ShowNumbers(false))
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
	active := 1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, sampleItems(), steps.Clickable(true))
		})
	}, 640, 220)

	// Advance to Step 3: triggers completed checkmark draw on Step 2 and active
	// checkmark draw + ripple + glass outer ring on Step 3.
	if err := tt.Click("Step 3: Preferences"); err != nil {
		t.Fatal(err)
	}
	if active != 2 {
		t.Fatalf("expected active=2, got %d", active)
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
	active := 0
	open := false
	tt := ui.NewTester(func(c *ui.Context) {
		items := []steps.Item{
			{Title: "Profile", Content: func() { ui.Text(c, "Profile Popup Body") }},
			{Title: "Settings", Content: func() { ui.Text(c, "Settings Popup Body") }},
			{Title: "Review", Content: func() { ui.Text(c, "Review Popup Body") }},
		}
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, items,
				steps.CardPopup,
				steps.PopupOpen(&open),
				steps.CardWidth(300),
			)
		})
	}, 640, 420)

	// Hidden initially.
	if open || tt.HasText("Profile Popup Body") {
		t.Fatalf("expected popup hidden initially, open=%v texts=%v", open, tt.Texts())
	}

	// Clicking step 2 activates it and opens its liquid popup card.
	if err := tt.Click("Step 2: Settings"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(800 * time.Millisecond)
	if active != 1 || !open || !tt.HasText("Settings Popup Body") {
		t.Fatalf("expected step 2 popup open, active=%d open=%v texts=%v", active, open, tt.Texts())
	}

	// Clicking active step 2 again closes the popup.
	if err := tt.Click("Step 2: Settings (current)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(500 * time.Millisecond)
	if open {
		t.Fatalf("expected popup to close on second click")
	}
}

func TestCustomNodeIconsLabelsAndBadges(t *testing.T) {
	starSVG := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><path d="M12 2l3 7h7l-5.5 4.2L18.5 21 12 16.8 5.5 21l2-7.8L2 9h7z"/></svg>`))
	active := 1
	tt := ui.NewTester(func(c *ui.Context) {
		items := []steps.Item{
			{Title: "Done", CompletedIcon: starSVG},
			{Title: "Alpha", Label: "A"},
			{Title: "Custom", Badge: func(st steps.Status) { ui.Text(c, "★") }},
			{Title: "Failed", Status: steps.StatusError, ErrorIcon: starSVG},
		}
		ui.Column(c).Fill().Padding(24).Children(func() {
			steps.New(c, &active, items, steps.CompletedIcon(starSVG), steps.ErrorIcon(starSVG))
		})
	}, 640, 220)

	if !tt.HasText("A") || !tt.HasText("★") {
		t.Fatalf("expected custom label 'A' and custom badge '★', got %v", tt.Texts())
	}
}
