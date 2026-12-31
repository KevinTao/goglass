package listbox

import (
	"fmt"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/theme"
)

var sampleSVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="8"/></svg>`))

func sampleItems() []Item {
	return []Item{
		{ID: "sg-3", Label: "Singapore 03 TR", Badge: "SG", Meta: "366 ms"},
		{ID: "sg-1", Label: "Singapore 01", Badge: "SG", Meta: "362 ms"},
		{ID: "hk-13", Label: "Hong Kong 13", Badge: "HK", Meta: "368 ms"},
		{ID: "hk-6", Label: "Hong Kong 06", Badge: "HK", Meta: "353 ms"},
		{ID: "jp-3", Label: "Japan 03", Icon: sampleSVG, Meta: "361 ms", Disabled: true},
		{ID: "us-1", Label: "United States 01", Icon: sampleSVG, RawIcon: true, Meta: "362 ms"},
	}
}

func TestListboxRenderAndSelect(t *testing.T) {
	items := sampleItems()
	sel := ui.NewSignal(0)
	var gotSelect = -1
	var changedCount int

	tt := ui.NewTester(func() {
		lb := New(sel, items,
			Name("Proxy nodes"),
			Columns(3),
			OnSelect(func(i int) { gotSelect = i }),
		)
		lb.OnChange(func() { changedCount++ })
	}, 720, 260)

	if tt.Image() == nil {
		t.Fatal("expected rendered image")
	}
	for _, want := range []string{"Singapore 03 TR", "366 ms", "Hong Kong 13", "United States 01"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q", want)
		}
	}

	if _, ok := tt.AccessByRole(ui.RoleList, "Proxy nodes"); !ok {
		t.Fatal("missing RoleListBox container")
	}
	if opt, ok := tt.AccessByRole(ui.RoleListItem, "Singapore 03 TR"); !ok || !opt.Selected || !opt.Selectable || opt.Description != "366 ms" {
		t.Fatalf("expected Singapore 03 TR selected with description 366 ms, got ok=%v opt=%+v", ok, opt)
	}

	// Click an enabled option.
	if err := tt.Click("Hong Kong 13"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 2 || gotSelect != 2 || changedCount != 1 {
		t.Fatalf("expected sel=2 gotSelect=2 changedCount=1, got sel=%d gotSelect=%d changedCount=%d", sel.Peek(), gotSelect, changedCount)
	}
	if opt, ok := tt.AccessByRole(ui.RoleListItem, "Hong Kong 13"); !ok || !opt.Selected {
		t.Fatalf("expected Hong Kong 13 selected after click")
	}

	// Clicking a disabled option must not change selection.
	if opt, ok := tt.AccessByRole(ui.RoleListItem, "Japan 03"); !ok || !opt.Disabled {
		t.Fatalf("expected Japan 03 disabled in accessibility tree")
	}
	_ = tt.Click("Japan 03")
	if sel.Peek() != 2 {
		t.Fatalf("clicking disabled item changed sel to %d", sel.Peek())
	}
}

func TestListboxSkinsThemesAndSizes(t *testing.T) {
	items := sampleItems()
	skins := []struct {
		name string
		opt  Option
	}{
		{"solid", Solid(true)},
		{"liquid", Liquid(true)},
		{"lens", Lens(true)},
		{"custom", LiquidWith(glass.Blur{Radius: 12})},
		{"frameless", Frameless(true)},
	}

	for _, dark := range []bool{false, true} {
		for _, sk := range skins {
			for _, sz := range Sizes {
				name := fmt.Sprintf("dark=%v/%s/%s", dark, sk.name, sz.String())
				t.Run(name, func(t *testing.T) {
					sel := ui.NewSignal(1)
					th := theme.Light().UI()
					if dark {
						th = theme.Dark().UI()
					}
					tt := ui.NewTester(func() {
						ui.Themed(th).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
							New(sel, items, sz, sk.opt, Pill(sz == SM), Tint(sty.RGB(80, 160, 255)))
						})
					}, 680, 240)
					if tt.Image() == nil {
						t.Fatal("expected rendered image")
					}
					if !tt.HasText("Singapore 01") {
						t.Fatal("expected item text")
					}
				})
			}
		}
	}
}

func TestListboxFilterAndEmpty(t *testing.T) {
	items := sampleItems()
	sel := ui.NewSignal(0)
	query := ui.NewSignal("hong kong")
	var lb Listbox
	var selectedIdx = -1

	tt := ui.NewTester(func() {
		lb = New(sel, items,
			Filter(query),
			EmptyText("No matching nodes"),
			OnSelect(func(i int) { selectedIdx = i }),
		)
	}, 640, 200)

	if !tt.HasText("Hong Kong 13") || !tt.HasText("Hong Kong 06") {
		t.Fatal("expected matching Hong Kong items")
	}
	if tt.HasText("Singapore 03 TR") {
		t.Fatal("non-matching item should be hidden")
	}

	// Clicking filtered item reports its original index (3 for Hong Kong 06).
	if err := tt.Click("Hong Kong 06"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 3 || selectedIdx != 3 {
		t.Fatalf("expected original index 3, got sel=%d cb=%d", sel.Peek(), selectedIdx)
	}

	// Filter to zero results shows EmptyText.
	query.Set("antarctica")
	tt.Frame()
	if !tt.HasText("No matching nodes") {
		t.Fatal("expected EmptyText when filter matches nothing")
	}

	// Empty slice also renders safely.
	items = nil
	lb.SetItems(items)
	query.Set("")
	tt.Frame()
	if !tt.HasText("No matching nodes") {
		t.Fatal("expected EmptyText when items is nil")
	}
}

func TestListboxAutoColumnsAndVirtualScroll(t *testing.T) {
	items := make([]Item, 120)
	for i := range items {
		items[i] = Item{
			ID:    fmt.Sprintf("node-%03d", i),
			Label: fmt.Sprintf("Node %03d", i),
			Meta:  fmt.Sprintf("%d ms", 20+i),
		}
	}
	sel := ui.NewSignal(0)
	scroll := ui.NewScrollState()
	var st *listboxState

	tt := ui.NewTester(func() {
		lb := New(sel, items,
			MinColumnWidth(180),
			MaxHeight(180),
			Scroll(scroll),
		)
		st = lb.state
	}, 640, 260)

	tt.Frame()
	if st.cols < 2 {
		t.Fatalf("expected multiple auto columns on 640px width, got %d", st.cols)
	}
	// First item is visible; last item should be virtualized out before scrolling.
	if !tt.HasText("Node 000") {
		t.Fatal("expected Node 000 visible at top")
	}
	if tt.HasText("Node 119") {
		t.Fatal("expected Node 119 virtualized off-screen before scrolling")
	}

	// Scroll down to bottom and verify last item becomes visible.
	scroll.ScrollTo(0, 5000)
	tt.Frame()
	if !tt.HasText("Node 119") {
		t.Fatal("expected Node 119 visible after scrolling to bottom")
	}
}

func TestListboxKeyboardNavigation(t *testing.T) {
	items := sampleItems()
	sel := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		New(sel, items, Columns(3), Animated(false))
	}, 720, 260)

	if err := tt.Click("Singapore 03 TR"); err != nil {
		t.Fatal(err)
	}
	// Focus is on index 0; Right moves to index 1.
	tt.Key(0, ui.KeyRight)
	if sel.Peek() != 1 {
		t.Fatalf("expected KeyRight to select 1, got %d", sel.Peek())
	}
	// The cell below index 1 is disabled and has no successor.
	tt.Key(0, ui.KeyDown)
	if !tt.Focused("Singapore 01") || sel.Peek() != 1 {
		t.Fatalf("expected focus and selection to remain on index 1, got %d", sel.Peek())
	}
	tt.Key(0, ui.KeyLeft)
	// Down from index 0 moves by +3 to index 3.
	tt.Key(0, ui.KeyDown)
	if sel.Peek() != 3 {
		t.Fatalf("expected KeyDown to select 3, got %d", sel.Peek())
	}
}

func TestKeyboardSkipsDisabledVirtualRows(t *testing.T) {
	items := make([]Item, 80)
	for i := range items {
		items[i] = Item{Label: fmt.Sprintf("Row %d", i), Disabled: i > 0 && i < 78}
	}
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		New(sel, items, Columns(1), MaxHeight(120), Animated(false))
	}, 330, 220)
	defer tt.Close()
	if err := tt.Click("Row 0"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int{78, 79, 78, 0} {
		if want > sel.Peek() {
			tt.Key(0, ui.KeyDown)
		} else {
			tt.Key(0, ui.KeyUp)
		}
		tt.Frame()
		if sel.Peek() != want || !tt.Focused(items[want].Label) {
			t.Fatalf("expected focus and selection on %d, got selection %d", want, sel.Peek())
		}
	}
}

func TestListboxMotionAndPreferences(t *testing.T) {
	items := sampleItems()
	sel := ui.NewSignal(0)

	tt := ui.NewTester(func() {
		New(sel, items, Columns(3))
	}, 720, 240)

	opt, ok := tt.AccessByRole(ui.RoleListItem, "Singapore 01")
	if !ok {
		t.Fatal("missing Singapore 01")
	}
	cx := opt.Bounds.X + opt.Bounds.W/2
	cy := opt.Bounds.Y + opt.Bounds.H/2
	tt.MoveTo(ui.Point{X: cx, Y: cy})
	tt.Advance(60 * time.Millisecond)
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(40 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("expected image mid-press")
	}

	// ReduceMotion & ReduceTransparency must render cleanly.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true, ReduceTransparency: true})
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("expected image under reduced preferences")
	}
}

func TestListboxNilSelectedFiresCallback(t *testing.T) {
	items := sampleItems()
	got := -1
	tt := ui.NewTester(func() {
		New(nil, items, Columns(3), OnSelect(func(i int) { got = i }))
	}, 720, 240)
	if err := tt.Click("Hong Kong 06"); err != nil {
		t.Fatal(err)
	}
	if got != 3 {
		t.Fatalf("expected callback index 3, got %d", got)
	}
}

func TestListboxCustomSlotsAndChildButton(t *testing.T) {
	sel := ui.NewSignal(0)
	pinged := 0
	var renderSelected []bool

	tt := ui.NewTester(func() {
		renderSelected = renderSelected[:0]
		items := []Item{
			{
				ID:    "node-a",
				Label: "Singapore 03",
				Meta:  "366 ms",
				Leading: func() {
					badge.New("SG", badge.SM, badge.Secondary)
				},
				Trailing: func() {
					button.New("Ping A", button.Ghost, button.XS).OnClick(func() { pinged++ })
				},
			},
			{
				ID:    "node-b",
				Label: "Tokyo 01",
				Meta:  "120 ms",
				Trailing: func() {
					button.New("Ping B", button.Ghost, button.XS).OnClick(func() { pinged++ })
				},
			},
			{
				ID:    "node-c",
				Label: "Custom Node",
				Render: func(selected bool) {
					renderSelected = append(renderSelected, selected)
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0)).Children(func() {
						ui.Text("Custom Title").Style(sty.FontSize(13), sty.SingleLine(true))
						if selected {
							ui.Text("Active").Style(sty.FontSize(11), sty.SingleLine(true))
						} else {
							ui.Text("Idle").Style(sty.FontSize(11), sty.SingleLine(true))
						}
					})
				},
			},
		}
		New(sel, items, Columns(1), RowHeight(48))
	}, 420, 260)

	if !tt.HasText("SG") || !tt.HasText("Ping B") || !tt.HasText("Custom Title") || !tt.HasText("Idle") {
		t.Fatalf("missing custom slot content: %v", tt.Texts())
	}

	// Clicking the child button inside item 1's Trailing slot must fire the
	// button without changing the listbox's selection.
	if err := tt.Click("Ping B"); err != nil {
		t.Fatal(err)
	}
	if pinged != 1 {
		t.Fatalf("expected child button click count 1, got %d", pinged)
	}
	if sel.Peek() != 0 {
		t.Fatalf("clicking child button should not select row 1, got sel=%d", sel.Peek())
	}

	// Clicking the custom Render item selects it and updates its selected flag.
	if err := tt.Click("Custom Node"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 2 {
		t.Fatalf("expected sel=2 after clicking Custom Node, got %d", sel.Peek())
	}
	if !tt.HasText("Active") {
		t.Fatal("expected Render callback to receive selected=true")
	}
}

func TestListboxStickySectionHeaders(t *testing.T) {
	sel := ui.NewSignal(0)
	sc := ui.NewScrollState()
	items := []Item{
		{ID: "a1", Section: "Section A", Label: "Alpha 1"},
		{ID: "a2", Section: "Section A", Label: "Alpha 2"},
		{ID: "a3", Section: "Section A", Label: "Alpha 3"},
		{ID: "a4", Section: "Section A", Label: "Alpha 4"},
		{ID: "b1", Section: "Section B", Label: "Beta 1"},
		{ID: "b2", Section: "Section B", Label: "Beta 2"},
		{ID: "b3", Section: "Section B", Label: "Beta 3"},
		{ID: "b4", Section: "Section B", Label: "Beta 4"},
	}

	tt := ui.NewTester(func() {
		New(sel, items,
			Columns(2),
			RowHeight(100),
			MaxHeight(220),
			Scroll(sc),
			Highlight(false),
			StickyHeaders(true),
		)
	}, 460, 260)

	hdrA, ok := tt.AccessByRole(ui.RoleHeading, "Section A")
	if !ok {
		t.Fatalf("missing Section A heading: %v", tt.Texts())
	}
	topY := hdrA.Bounds.Y

	// Scroll halfway through Section A: Section A heading must remain pinned at topY.
	sc.ScrollTo(0, 70)
	tt.Frame()
	hdrA, ok = tt.AccessByRole(ui.RoleHeading, "Section A")
	if !ok {
		t.Fatal("Section A heading disappeared while scrolling inside Section A")
	}
	if hdrA.Bounds.Y < topY-1 || hdrA.Bounds.Y > topY+1 {
		t.Fatalf("expected Section A heading pinned near y=%.1f, got %.1f", topY, hdrA.Bounds.Y)
	}

	// Scroll well into Section B: Section B heading must now be pinned at topY.
	sc.ScrollTo(0, 290)
	tt.Frame()
	hdrB, ok := tt.AccessByRole(ui.RoleHeading, "Section B")
	if !ok {
		t.Fatalf("Section B heading missing after scroll: %v", tt.Texts())
	}
	if hdrB.Bounds.Y < topY-1 || hdrB.Bounds.Y > topY+1 {
		t.Fatalf("expected Section B heading pinned near y=%.1f, got %.1f", topY, hdrB.Bounds.Y)
	}

	if err := tt.Click("Beta 2"); err != nil {
		t.Fatal(err)
	}
	if sel.Peek() != 5 {
		t.Fatalf("expected sel=5 after clicking Beta 2, got %d", sel.Peek())
	}
}

func TestOverscanForRow(t *testing.T) {
	if got := overscanForRow(30); got != 3 {
		t.Fatalf("compact SM rowStride=30 overscan = %d, want 3", got)
	}
	if got := overscanForRow(37); got != 3 {
		t.Fatalf("compact MD rowStride=37 overscan = %d, want 3", got)
	}
	if got := overscanForRow(228); got != 1 {
		t.Fatalf("tall PhotoCard rowStride=228 overscan = %d, want 1", got)
	}
}

func TestListboxSectionHeaderOffset(t *testing.T) {
	sel := ui.NewSignal(0)
	sc := ui.NewScrollState()
	const offset float32 = 12
	items := []Item{
		{ID: "a1", Section: "Section A", Label: "Alpha 1"},
		{ID: "a2", Section: "Section A", Label: "Alpha 2"},
		{ID: "a3", Section: "Section A", Label: "Alpha 3"},
		{ID: "a4", Section: "Section A", Label: "Alpha 4"},
		{ID: "b1", Section: "Section B", Label: "Beta 1"},
		{ID: "b2", Section: "Section B", Label: "Beta 2"},
	}

	tt := ui.NewTester(func() {
		New(sel, items,
			Frameless(true),
			Columns(2),
			RowHeight(100),
			MaxHeight(220),
			Scroll(sc),
			Highlight(false),
			StickyHeaders(true),
			SectionHeaderOffset(offset),
		)
	}, 460, 260)

	hdrA, ok := tt.AccessByRole(ui.RoleHeading, "Section A")
	if !ok {
		t.Fatalf("missing Section A heading: %v", tt.Texts())
	}
	if hdrA.Bounds.Y < offset-1 || hdrA.Bounds.Y > offset+1 {
		t.Fatalf("expected Section A heading at y=%.1f, got %.1f", offset, hdrA.Bounds.Y)
	}

	// Scroll down 50 DIP: Section A heading stays pinned at y=offset while
	// Alpha 1 scrolls past the floating header above y=offset.
	sc.ScrollTo(0, 50)
	tt.Frame()
	hdrA, ok = tt.AccessByRole(ui.RoleHeading, "Section A")
	if !ok {
		t.Fatal("Section A heading disappeared while scrolling")
	}
	if hdrA.Bounds.Y < offset-1 || hdrA.Bounds.Y > offset+1 {
		t.Fatalf("expected Section A heading pinned at y=%.1f, got %.1f", offset, hdrA.Bounds.Y)
	}
	alpha1, ok := tt.AccessByRole(ui.RoleListItem, "Alpha 1")
	if !ok {
		t.Fatal("Alpha 1 missing while partially scrolled past top margin")
	}
	if alpha1.Bounds.Y >= hdrA.Bounds.Y {
		t.Fatalf("expected Alpha 1 (y=%.1f) to scroll above floating header (y=%.1f)", alpha1.Bounds.Y, hdrA.Bounds.Y)
	}
}

func TestSectionHeaderClickScrollsToSectionStart(t *testing.T) {
	items := []Item{
		{Section: "Section A", Label: "Alpha 1"},
		{Section: "Section A", Label: "Alpha 2"},
		{Section: "Section A", Label: "Alpha 3"},
		{Section: "Section A", Label: "Alpha 4"},
		{Section: "Section B", Label: "Beta 1"},
		{Section: "Section B", Label: "Beta 2"},
		{Section: "Section B", Label: "Beta 3"},
		{Section: "Section B", Label: "Beta 4"},
		{Section: "Section B", Label: "Beta 5"},
		{Section: "Section B", Label: "Beta 6"},
		{Section: "Section B", Label: "Beta 7"},
		{Section: "Section B", Label: "Beta 8"},
	}

	for _, tc := range []struct {
		name     string
		offset   float32
		animated bool
	}{
		{name: "no offset immediate", offset: 0, animated: false},
		{name: "with offset immediate", offset: 40, animated: false},
		{name: "with offset smooth", offset: 40, animated: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			sc := ui.NewScrollState()
			tt := ui.NewTester(func() {
				New(nil, items,
					Frameless(true),
					Columns(2),
					RowHeight(60),
					MaxHeight(260),
					Scroll(sc),
					Highlight(false),
					StickyHeaders(true),
					SectionHeaderOffset(tc.offset),
					Animated(tc.animated),
				)
			}, 460, 300)
			defer tt.Close()

			tt.Frame()

			// 1. Scroll partway into Section A, then click its sticky header -> scrolls back to 0.
			sc.ScrollTo(0, 70)
			tt.Frame()
			if sc.Y() < 60 {
				t.Fatalf("expected scroll Y >= 60, got %.1f", sc.Y())
			}

			if err := tt.Click("Section A"); err != nil {
				t.Fatalf("click Section A header: %v", err)
			}
			if tc.animated {
				for range 30 {
					tt.Advance(30 * time.Millisecond)
				}
			} else {
				tt.Frame()
			}
			if sc.Y() > 1 {
				t.Fatalf("clicking Section A header expected scroll Y ~0, got %.1f", sc.Y())
			}

			// 2. Click visible Section B header -> scrolls Section B's header to y=offset.
			if err := tt.Click("Section B"); err != nil {
				t.Fatalf("click Section B header: %v", err)
			}
			if tc.animated {
				for range 30 {
					tt.Advance(30 * time.Millisecond)
				}
			} else {
				tt.Frame()
			}
			hdrB, ok := tt.AccessByRole(ui.RoleHeading, "Section B")
			if !ok {
				t.Fatal("Section B heading missing after scroll")
			}
			if sc.Y() < 100 {
				t.Fatalf("clicking Section B header expected scroll Y >= 100, got %.1f", sc.Y())
			}
			if hdrB.Bounds.Y < tc.offset-1 || hdrB.Bounds.Y > tc.offset+1 {
				t.Fatalf("expected Section B heading at y=%.1f after click, got %.1f", tc.offset, hdrB.Bounds.Y)
			}
		})
	}
}

func TestSectionHeaderKeepsSurfaceAndCustomContent(t *testing.T) {
	items := []Item{
		{ID: "1", Section: "立春", Label: "Item 1"},
		{ID: "2", Section: "立春", Label: "Item 2"},
	}

	var actionClicks int
	var framedChild ui.Element
	sel := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(20, 40, 80))).Children(func() {
			New(sel, items,
				Frameless(true),
				MaxHeight(200),
				SectionHeader(func(title string, count int) {
					framedChild = ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
						ui.Text("节气 · "+title).Style(sty.Grow(1), sty.Shrink(1), sty.TextColor(sty.RGB(200, 210, 220)))
						ui.ButtonBase().Label("More").OnClick(func() { actionClicks++ }).Children(func() {
							ui.Text("More")
						})
					})
				}),
			)
		})
	}, 360, 220)
	defer tt.Close()
	tt.Frame()

	hdr, ok := tt.AccessByRole(ui.RoleHeading, "立春")
	if !ok {
		t.Fatal("missing section heading")
	}
	// Default framed SectionHeader keeps the standard horizontal padding (10 DIP for MD).
	cb := framedChild.LayoutBounds()
	if cb.X < hdr.Bounds.X+8 || cb.W > hdr.Bounds.W-16 {
		t.Fatalf("expected framed SectionHeader to keep horizontal padding: hdr=%+v child=%+v", hdr.Bounds, cb)
	}
	// Header background pixel at the left padding region must differ from the
	// underlying blue backdrop because the built-in glass surface is rendered.
	img := tt.Image()
	px := img.RGBAAt(int(hdr.Bounds.X+4), int(hdr.Bounds.Y+hdr.Bounds.H/2))
	if px.R == 20 && px.G == 40 && px.B == 80 {
		t.Fatalf("expected built-in header surface to paint over backdrop, got raw backdrop pixel %+v", px)
	}

	if err := tt.Click("More"); err != nil {
		t.Fatalf("clicking custom trailing button in SectionHeader: %v", err)
	}
	if actionClicks != 1 {
		t.Fatalf("expected actionClicks=1, got %d", actionClicks)
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestSectionHeaderSkinOverrideAndFramedToggle(t *testing.T) {
	items := []Item{
		{ID: "1", Section: "Spring", Label: "Item 1"},
		{ID: "2", Section: "Spring", Label: "Item 2"},
	}

	sel := ui.NewSignal(0)
	hdrSkin := ui.NewSignal(theme.SkinSolid)
	hdrFramed := ui.NewSignal(false)
	var customBox ui.Element

	tt := ui.NewTester(func() {
		ui.Box().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Background(sty.RGB(20, 40, 80))).Children(func() {
			New(sel, items,
				Frameless(true),
				MaxHeight(200),
				SectionHeaderFramed(hdrFramed),
				SectionHeaderSkin(hdrSkin),
				SectionHeader(func(title string, count int) {
					customBox = ui.Row().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Align(sty.Center)).Children(func() {
						ui.Text(title)
					})
				}),
			)
		})
	}, 360, 220)
	defer tt.Close()
	tt.Frame()

	hdr, ok := tt.AccessByRole(ui.RoleHeading, "Spring")
	if !ok {
		t.Fatal("missing section heading")
	}
	// When SectionHeaderFramed(false), outer padding is 0 so custom skin fills edge-to-edge.
	cb := customBox.LayoutBounds()
	if cb.X != hdr.Bounds.X || cb.W != hdr.Bounds.W {
		t.Fatalf("expected unframed SectionHeader child to fill edge-to-edge: hdr=%+v child=%+v", hdr.Bounds, cb)
	}
	// With SectionHeaderFramed(false) and no custom background, backdrop shows through untouched.
	img := tt.Image()
	px := img.RGBAAt(int(hdr.Bounds.X+hdr.Bounds.W-4), int(hdr.Bounds.Y+hdr.Bounds.H/2))
	if px.R != 20 || px.G != 40 || px.B != 80 {
		t.Fatalf("expected unframed SectionHeader to hide built-in surface, got pixel %+v", px)
	}

	// Re-enable framing and cycle through all three skins: Solid -> Liquid -> Lens.
	hdrFramed.Set(true)
	tt.Frame()
	cb = customBox.LayoutBounds()
	if cb.X < hdr.Bounds.X+8 || cb.W > hdr.Bounds.W-16 {
		t.Fatalf("expected re-framed SectionHeader to restore padding: hdr=%+v child=%+v", hdr.Bounds, cb)
	}

	for _, sk := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
		hdrSkin.Set(sk)
		tt.Frame()
		if tt.Image() == nil {
			t.Fatalf("empty render for header skin %v", sk)
		}
	}

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
