package photocard_test

import (
	"fmt"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/theme"
)

type photoItem struct {
	id       string
	title    string
	selected bool
	favorite bool
	bmp      *ui.Bitmap
}

func TestLifecycleDynamicGridAndReorder(t *testing.T) {
	items := []photoItem{
		{id: "p1", title: "IMG_0001.DNG", selected: true, bmp: sampleBitmap(40, 80, 120)},
		{id: "p2", title: "IMG_0002.DNG", favorite: true, bmp: sampleBitmap(120, 60, 80)},
		{id: "p3", title: "IMG_0003.DNG", bmp: sampleBitmap(60, 120, 90)},
	}

	rows := ui.NewSignalFunc(items, nil)
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			ui.Row().Style(sty.Gap(12)).Children(func() {
				ui.For(rows, func(it photoItem) string { return it.id }, func(it photoItem) {
					selected, favorite := ui.NewSignal(it.selected), ui.NewSignal(it.favorite)

					photocard.New(it.bmp,
						photocard.Title(it.title),
						photocard.Badge("RAW"),
						photocard.Selected(selected),
						photocard.Favorite(favorite),
						photocard.OnSelect(func(v bool) { selected.Set(v) }),
						photocard.OnFavorite(func(v bool) { favorite.Set(v) }),
					).Style(sty.Width(160))
				})
			})
		})
	}

	tt := ui.NewTester(view, 560, 260)
	if !tt.HasText("IMG_0001.DNG") || !tt.HasText("IMG_0003.DNG") {
		t.Fatalf("initial grid missing items: %v", tt.Texts())
	}

	// Reorder items in place.
	items[0], items[2] = items[2], items[0]
	rows.Set(items)
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("IMG_0001.DNG") || !tt.HasText("IMG_0003.DNG") {
		t.Fatalf("reordered grid missing items: %v", tt.Texts())
	}

	// Empty the slice completely (0 items).
	items = nil
	rows.Set(items)
	tt.Frame()
	if tt.HasText("IMG_0001.DNG") || tt.Image() == nil {
		t.Fatal("empty grid rendered nil image")
	}

	// Repopulate with new IDs and verify fresh state.
	for i := 0; i < 4; i++ {
		items = append(items, photoItem{
			id:    fmt.Sprintf("new-%d", i),
			title: fmt.Sprintf("NEW_%02d.JPG", i),
			bmp:   sampleBitmap(uint8(40+i*30), 90, 130),
		})
	}
	rows.Set(items)
	tt.Frame()
	if !tt.HasText("NEW_00.JPG") || !tt.HasText("NEW_03.JPG") {
		t.Fatalf("repopulated grid missing items: %v", tt.Texts())
	}
}

func TestFavoriteCommitLifetime(t *testing.T) {
	id := ui.NewSignal("A")
	active, disabled, mounted := ui.NewSignal(false), ui.NewSignal(false), ui.NewSignal(true)
	var pending photocard.FavoriteCommit
	tt := ui.NewTester(func() {
		ui.Show(mounted.Get, func() {
			photocard.New(nil, photocard.FavoriteID(id), photocard.Favorite(active), photocard.Disabled(disabled),
				photocard.FavoriteFeedback(photocard.Stamp),
				photocard.OnFavorite(func(bool) { t.Fatal("superseded handler") }),
				photocard.OnFavoriteRequest(func(next bool, commit photocard.FavoriteCommit) {
					if !next {
						t.Fatal("unexpected request")
					}
					pending = commit
				})).Style(sty.Width(160))
		})
	}, 200, 200)
	defer tt.Close()
	request := func() photocard.FavoriteCommit {
		t.Helper()
		pending = nil
		tt.Frame()
		if err := tt.Click("Favorite photo"); err != nil || pending == nil {
			t.Fatal(err)
		}
		return pending
	}
	stale := func(commit photocard.FavoriteCommit) {
		t.Helper()
		if commit(func() { t.Fatal("stale write") }) {
			t.Fatal("stale commit accepted")
		}
	}
	first := request()
	second := request()
	stale(first)
	if !second(func() { active.Set(true) }) || !active.Peek() {
		t.Fatal("current confirmation rejected")
	}
	stale(second)
	active.Set(false)
	for _, invalidate := range []func(){
		func() { id.Set("B") },
		func() { active.Set(true); tt.Frame(); active.Set(false) },
		func() { disabled.Set(true); tt.Frame(); disabled.Set(false) },
		func() { mounted.Set(false); tt.Frame(); mounted.Set(true) },
	} {
		commit := request()
		invalidate()
		tt.Frame()
		stale(commit)
	}
	reject := request()
	if reject(nil) {
		t.Fatal("rejection applied")
	}
	stale(reject)
}
