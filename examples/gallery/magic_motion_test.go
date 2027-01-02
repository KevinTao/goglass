package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestMagicMotionGalleryPage(t *testing.T) {
	app := newDemo()
	app.page.Set(pageMagicMotion)

	tt := ui.NewTester(func() {
		app.view()
	}, 1180, 900)
	defer tt.Close()

	tt.Frame()

	// Exercise AnimatedList multiple consecutive pushes and trim.
	for range 4 {
		app.magicMotion.pushFeedEvent()
		tt.Advance(140 * time.Millisecond)
	}
	app.magicMotion.trimFeedEvent()
	tt.Advance(240 * time.Millisecond)

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactive hygiene violations on Magic Motion page: untracked=%v owned=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
