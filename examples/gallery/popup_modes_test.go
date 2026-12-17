package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestPopupAnimationSwitch(t *testing.T) {
	for _, name := range pageNames {
		if name == "iOS Popup" || name == "Liquid Button" || name == "Card Pull" {
			t.Fatalf("duplicate popup page %s", name)
		}
	}
	app := newDemo()
	app.page = pagePopup
	tt := ui.NewTester(app.view, minWidth, minHeight)
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(50 * time.Millisecond)
	}
	click("Share")
	if !app.popupShare {
		t.Fatal("missing default liquid popup")
	}
	click("Drop Morph")
	if app.popupMode != popupDrop || app.popupShare {
		t.Fatal("did not switch from Liquid to Drop")
	}
	click("Short")
	click("Quick transfer")
	if !app.cardPull.Running() {
		t.Fatal("drop did not start")
	}
	click("iOS Morph")
	if app.popupMode != popupIOS || app.cardPull.Open || app.cardPull.Running() {
		t.Fatal("left a drop in flight")
	}
	click("Open menu")
	if !app.iosPopup.Open {
		t.Fatal("missing calendar")
	}
	click("Liquid Morph")
	if app.popupMode != popupLiquid || app.iosPopup.Open {
		t.Fatal("left calendar open")
	}
	click("Drop Morph")
	if app.cardPull.shape != pullShort || app.cardPull.Open {
		t.Fatal("switching should preserve the chosen shape only")
	}
}
