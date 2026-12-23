package route_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/route"
	"github.com/kevintao/goglass/theme"
)

func TestRouteReactiveSelectionAndBadgePreserveCapsule(t *testing.T) {
	selected := ui.NewSignal(0)
	badge := ui.NewSignal("24 ms")
	skin := ui.NewSignal(theme.SkinSolid)

	var built route.Route
	tester := ui.NewTester(func() {
		built = route.New([]route.Node{
			{ID: "local", Title: "Local", Kind: route.KindOrigin, Status: route.StatusActive},
			{ID: "relay", Title: "HK Relay", BadgeFunc: badge.Get, Kind: route.KindHop, Status: route.StatusActive},
			{ID: "exit", Title: "Tokyo", Kind: route.KindTerminal, Status: route.StatusActive},
		},
			route.Selected(selected),
			route.OnSelect(selected.Set),
			route.Skin(skin),
		)
	}, 520, 120)
	defer tester.Close()

	rootID := built.Element.ID()
	selected.Set(1)
	tester.Advance(50 * time.Millisecond)
	badge.Set("18 ms")
	skin.Set(theme.SkinLiquid)
	tester.Advance(50 * time.Millisecond)

	if built.Element.ID() != rootID {
		t.Fatalf("route root rebuilt on reactive updates: got %v want %v", built.Element.ID(), rootID)
	}
}

func TestDisabledFuncOverridesStaticDisabled(t *testing.T) {
	off := ui.NewSignal(true)
	called := false
	tt := ui.NewTester(func() {
		route.New([]route.Node{
			{Title: "Origin", Kind: route.KindOrigin, Disabled: true, DisabledFunc: off.Get},
			{Title: "Exit", Kind: route.KindTerminal},
		}, route.OnSelect(func(index int) { called = index == 0 }))
	}, 520, 120)
	defer tt.Close()
	tt.Frame()
	off.Set(false)
	tt.Frame()
	if err := tt.Click("Origin"); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Error("Origin cannot be activated after enable")
	}
}
