package photocard

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestFavoriteConfirmation(t *testing.T) {
	for _, mode := range []Feedback{Stamp, Pop, Pulse, None, 99} {
		active, disabled := ui.NewSignal(false), ui.NewSignal(false)
		var a *favoriteAction
		accept := false
		submits := 0
		tt := ui.NewTester(func() {
			a = newFavoriteAction(config{animated: true, feedback: mode, disabled: disabled.Get, favorite: active.Get, onFavorite: func(v bool) {
				submits++
				if accept {
					active.Set(v)
				}
			}})
			ui.ButtonBase().Label("Request").OnClick(a.click).Style(sty.Width(60), sty.Height(40))
		}, 100, 80)
		click := func() {
			t.Helper()
			if err := tt.Click("Request"); err != nil {
				t.Fatal(err)
			}
		}
		click()
		tt.Frame()
		active.Set(true)
		tt.Frame()
		active.Set(false)
		tt.Frame()
		if a.scale != nil && (!a.scale.Settled() || a.scale.Peek() != 1) {
			t.Fatal("unconfirmed or external change animated")
		}
		accept = true
		click()
		tt.Advance(48 * time.Millisecond)
		if submits != 2 || !active.Peek() {
			t.Fatal(submits, active.Peek())
		}
		if mode == None || mode == 99 {
			if a.scale != nil {
				t.Fatal("unexpected animation")
			}
			tt.Close()
			continue
		}
		if a.scale.Peek() == 1 || a.scale.Settled() {
			t.Fatal("no intermediate frame", mode, a.scale.Peek())
		}
		click()
		tt.Advance(30 * time.Millisecond)
		if active.Peek() || a.fade.Peek() <= 0 || a.fade.Peek() >= 1 || a.scale.Peek() != 1 {
			t.Fatal("reverse", mode, a.fade.Peek(), a.scale.Peek())
		}
		click()
		tt.Advance(time.Second)
		if submits != 4 || a.fade.Peek() != 0 || a.scale.Peek() != 1 || !a.fade.Settled() || !a.scale.Settled() {
			t.Fatal("not settled", submits)
		}
		tt.SetReduceMotion(true)
		click()
		if a.fade.Peek() != 0 || a.scale.Peek() != 1 || active.Peek() {
			t.Fatal("reduced motion")
		}
		tt.SetReduceMotion(false)
		click()
		tt.Frame()
		disabled.Set(true)
		tt.Frame()
		click()
		if submits != 6 || !a.scale.Settled() {
			t.Fatal("disabled", submits)
		}
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
			t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
		tt.Close()
	}
}

func TestFavoriteKeyboardAndPointer(t *testing.T) {
	active := ui.NewSignal(false)
	skin := ui.NewSignal(theme.SkinSolid)
	count := 0
	tt := ui.NewTester(func() {
		New(nil, Interactive(false), Favorite(active), Skin(skin), FavoriteFeedback(Stamp), FavoriteLabels("收藏", "取消收藏"),
			FavoriteIcons(circleIcon, checkIcon), FavoriteColor(sty.RGB(90, 100, 220)), OnFavorite(func(next bool) { count++; active.Set(next) })).Style(sty.Width(180))
	}, 200, 200)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "收藏")
	if !ok || !btn.Focused {
		t.Fatal("keyboard", tt.AccessAll())
	}
	tt.Key(0, ui.KeySpace)
	tt.Advance(50 * time.Millisecond)
	for _, s := range []theme.Skin{theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
		skin.Set(s)
		tt.Frame()
		after, ok := tt.AccessByRole(ui.RoleButton, "取消收藏")
		if !ok || !after.Selected || !after.Focused || after.Bounds != btn.Bounds || count != 1 {
			t.Fatal("lost focus or moved button", after, btn, count)
		}
	}
	tt.ClickAt(btn.Bounds.Center())
	if count != 2 || active.Peek() {
		t.Fatal(count)
	}
	for _, p := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}, {ReduceMotion: true}, {}} {
		tt.SetPreferences(p)
		tt.Frame()
		if tt.Image() == nil {
			t.Fatal("missing image")
		}
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestFavoriteFocusFromCard(t *testing.T) {
	fav := ui.NewSignal(false)
	clicks := 0
	tt := ui.NewTester(func() {
		New(nil, Title("Cover"), OnClick(func() { clicks++ }), Favorite(fav), OnFavorite(fav.Set), FavoriteFeedback(Stamp)).Style(sty.Width(180))
	}, 200, 200)
	defer tt.Close()
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	tt.Frame()
	btn, ok := tt.AccessByRole(ui.RoleButton, "Favorite photo")
	if !ok || !btn.Focused || btn.Bounds.W == 0 {
		t.Fatal("favorite skipped", tt.AccessAll())
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(65 * time.Millisecond)
	if !fav.Peek() || clicks != 0 {
		t.Fatal(fav.Peek(), clicks)
	}
}
