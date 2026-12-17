package photocard_test

import (
	"fmt"
	"testing"
	"time"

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

	view := func(c *ui.Context) {
		ui.Themed(c, theme.Dark().UI()).Fill().Padding(16).Children(func() {
			ui.Row(c).Gap(12).Children(func() {
				for i := range items {
					it := &items[i]
					c.Key(it.id)
					photocard.New(c, it.bmp,
						photocard.Title(it.title),
						photocard.Badge("RAW"),
						photocard.Selected(it.selected),
						photocard.Favorite(it.favorite),
						photocard.OnSelect(func(v bool) { it.selected = v }),
						photocard.OnFavorite(func(v bool) { it.favorite = v }),
					).Width(160)
				}
			})
		})
	}

	tt := ui.NewTester(view, 560, 260)
	if !tt.HasText("IMG_0001.DNG") || !tt.HasText("IMG_0003.DNG") {
		t.Fatalf("initial grid missing items: %v", tt.Texts())
	}

	// Reorder items in place.
	items[0], items[2] = items[2], items[0]
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("IMG_0001.DNG") || !tt.HasText("IMG_0003.DNG") {
		t.Fatalf("reordered grid missing items: %v", tt.Texts())
	}

	// Empty the slice completely (0 items).
	items = nil
	tt.Frame()
	if tt.Image() == nil {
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
	tt.Frame()
	if !tt.HasText("NEW_00.JPG") || !tt.HasText("NEW_03.JPG") {
		t.Fatalf("repopulated grid missing items: %v", tt.Texts())
	}
}
