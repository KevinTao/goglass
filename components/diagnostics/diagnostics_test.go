package diagnostics_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/diagnostics"
	"github.com/kevintao/goglass/components/sitecheck"
)

func TestFieldsInCallerOrder(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(8), sty.Gap(16)).Children(func() {
			diagnostics.Location("California, US")
			diagnostics.PublicIP("203.0.113.93")
		})
	}, 360, 100)
	for _, dark := range []bool{false, true} {
		tt.SetDark(dark)
		location, hasLocation := tt.Find("California, US")
		ip, hasIP := tt.Find("203.0.113.93")
		if !hasLocation || !hasIP || location.X+location.W > ip.X || tt.Image() == nil {
			t.Fatalf("dark=%v: want location before IP, got %v and %v", dark, location, ip)
		}
	}
}

func TestChecksAndActionsWithoutFields(t *testing.T) {
	checking := ui.NewSignal(false)
	var detailClicks int
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(8), sty.Gap(8)).Children(func() {
			ui.Row().Style(sty.Gap(8)).Children(func() {
				diagnostics.Details("Inspect results", button.OnClick(func() { detailClicks++ }))
				diagnostics.Refresh(button.Name("Refresh checks"), button.Loading(checking),
					button.OnClick(func() { checking.Set(true) }))
			})
			diagnostics.SiteChecks("", "", func() {
				ui.Row().Style(sty.Align(sty.Center), sty.Gap(8)).Children(func() {
					ui.Text("Example")
					sitecheck.Result(sitecheck.Normal, 42*time.Millisecond)
				})
			})
		})
	}, 340, 140)

	details, hasDetails := tt.AccessByRole(ui.RoleButton, "Inspect results")
	refresh, hasRefresh := tt.AccessByRole(ui.RoleButton, "Refresh checks")
	if !hasDetails || !hasRefresh || details.Bounds.X >= refresh.Bounds.X {
		t.Fatal("want details to the left of refresh in the caller's toolbar")
	}
	if !tt.HasText("Example") || !tt.HasText("42 ms · Normal") || tt.HasText("Public egress IP") || tt.HasText("Location") || tt.HasText("Site checks") {
		t.Fatalf("want only the custom check content and actions, got %v", tt.Texts())
	}
	if err := tt.Click("Inspect results"); err != nil {
		t.Fatal(err)
	}
	if detailClicks != 1 {
		t.Fatal("details action did not run")
	}
	if err := tt.Click("Refresh checks"); err != nil {
		t.Fatal(err)
	}
	if state, ok := tt.AccessByRole(ui.RoleButton, "Refresh checks"); !ok || !state.Busy || !state.Disabled {
		t.Fatalf("want a busy, disabled refresh button, got %+v", state)
	}
}

func TestCheckTimeWithoutTitleOrResults(t *testing.T) {
	tt := ui.NewTester(func() {
		diagnostics.SiteChecks("", "Checked at 14:02", nil)
	}, 220, 60)
	if _, ok := tt.AccessByRole(ui.RoleStatus, "Checked at 14:02"); !ok {
		t.Fatalf("want the optional check time exposed as a status, got %v", tt.AccessAll())
	}
}

func TestReactiveStringsUpdateInPlace(t *testing.T) {
	ip := ui.NewSignal("203.0.113.93")
	loc := ui.NewSignal("California, US")
	checked := ui.NewSignal("Checked at 14:02")
	var builds int

	tt := ui.NewTester(func() {
		builds++
		ui.Column().Style(sty.Padding(8), sty.Gap(8)).Children(func() {
			diagnostics.PublicIP(ip)
			diagnostics.Location(loc)
			diagnostics.SiteChecks("Site checks", checked, nil)
		})
	}, 320, 180)
	defer tt.Close()

	if !tt.HasText("203.0.113.93") || !tt.HasText("California, US") || !tt.HasText("Checked at 14:02") {
		t.Fatalf("initial reactive diagnostics texts missing: %v", tt.Texts())
	}
	ip.Set("198.51.100.7")
	loc.Set("Tokyo, JP")
	checked.Set("Checked at 14:05")
	tt.Frame()

	if !tt.HasText("198.51.100.7") || !tt.HasText("Tokyo, JP") || !tt.HasText("Checked at 14:05") {
		t.Fatalf("updated reactive diagnostics texts missing: %v", tt.Texts())
	}
	if builds != 1 {
		t.Fatalf("diagnostics rebuilt %d times, want 1", builds)
	}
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
