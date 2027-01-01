package tagbar_test

import (
	"fmt"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/tagbar"
	"github.com/kevintao/goglass/theme"
)

func items() []tagbar.Item {
	tags := []tagbar.Item{{ID: "dark", Name: "Dark", Group: "Light", Count: 42}, {ID: "mist", Name: "Mist", Group: "Places", Count: 12}, {ID: "sun", Name: "Sunset", Group: "Light", Count: 32}}
	for i := range 61 {
		tags = append(tags, tagbar.Item{ID: fmt.Sprint(i), Name: fmt.Sprintf("Location %02d", i), Group: "Places", Count: i})
	}
	return tags
}

func click(t *testing.T, tt *ui.Tester, label string) {
	t.Helper()
	if err := tt.Click(label); err != nil {
		t.Fatalf("%s: %v %v", label, err, tt.Texts())
	}
	tt.Advance(460 * time.Millisecond)
}
func checkReactive(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if r := tt.Untracked(); len(r) > 0 {
		t.Errorf("untracked %v", r)
	}
	if w := tt.OwnedWrites(); len(w) > 0 {
		t.Errorf("writes %v", w)
	}
	if e := tt.StaticEffects(); len(e) > 0 {
		t.Errorf("static %v", e)
	}
}

func TestMorphPullStaysConnected(t *testing.T) {
	var bar *tagbar.TagBar
	tt := ui.NewTesterWith(func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill),
			sty.Background(sty.RGB(255, 0, 0)), sty.Padding(12)).Children(func() {
			bar = tagbar.New(nil, items()[:8], tagbar.Surface(theme.SurfaceFlat))
		})
	}, 540, 320, ui.TesterOptions{Dark: true})
	defer tt.Close()
	tt.Advance(time.Second)
	r := bar.LayoutBounds()
	start := tt.Now()
	// Inspect the centre line against red. The ends are meant to recede,
	// but the shrinking bar and the growing panel must stay connected.
	check := func(frames int) {
		t.Helper()
		for range frames {
			tt.Frame()
			img := tt.Image()
			x := int(r.X + r.W/2)
			for y := int(r.Y + r.H/2); y < int(r.Y+r.H)-2; y++ {
				p := img.RGBAAt(x, y)
				if int(p.R)-int(p.G) > 200 {
					t.Fatalf("gap at y=%d after %v: %v", y, tt.Now().Sub(start), p)
				}
			}
		}
	}
	bar.Open()
	check(5)
	im := tt.Image()
	edge := im.RGBAAt(int(r.X+12), int(r.Y+r.H/2))
	body := im.RGBAAt(int(r.X+r.W/2), int(r.Y+r.H+20))
	if int(edge.R)-int(edge.G) < 200 || int(body.R)-int(body.G) > 200 {
		t.Fatalf("expected a contracted bar and a growing drop, edge=%v body=%v", edge, body)
	}
	bar.Close()
	check(3)
	bar.Open()
	check(20)
	bar.Close()
	check(15)
}

func TestFloating(t *testing.T) {
	sel := tagbar.NewSelection("mist")
	var bar *tagbar.TagBar
	tt := ui.NewTester(func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(18), sty.Gap(10)).Children(func() {
			bar = tagbar.New(sel, items(), tagbar.Lens(true))
			ui.Text("Photos")
		})
	}, 700, 560)
	defer tt.Close()
	tt.Advance(time.Second)
	before, _ := tt.Find("Photos")
	hidden := 0
	for _, it := range items() {
		if _, ok := tt.AccessByRole(ui.RoleButton, it.Name); !ok {
			hidden++
		}
	}
	if bar.Bounds().H != 52 || hidden == 0 || hidden == len(items()) || !tt.HasText(fmt.Sprintf("+%d", hidden)) {
		t.Fatalf("unexpected bar: %v %v", bar.Bounds(), tt.Texts())
	}
	click(t, tt, "All tags")
	after, _ := tt.Find("Photos")
	if before != after {
		t.Fatalf("anchor moved: %v -> %v", before, after)
	}
	if _, ok := tt.Find("Location 60"); !ok {
		t.Fatalf("not expanded: %v", tt.Texts())
	}
	if !tt.Focused("Search tags") {
		t.Fatal("search not focused after morph")
	}
	tt.Type("Location 60")
	tt.Advance(100 * time.Millisecond)
	if _, ok := tt.Find("Location 59"); ok {
		checkReactive(t, tt)
		t.Fatal("search did not filter", tt.Texts())
	}
	click(t, tt, "Location 60")
	if !slices.Equal(sel.Peek().IDs, []string{"60"}) {
		t.Fatal(sel.Peek())
	}
	tt.Resize(320, 560)
	tt.Advance(time.Second)
	if bar.Bounds().H != 52 {
		t.Fatal("bar grew on narrow layout")
	}
	if _, ok := tt.Find("Location 60"); !ok {
		t.Fatalf("selected tag hidden %v", tt.Texts())
	}
	click(t, tt, "All tags")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	if _, ok := tt.Find("Combine"); ok {
		t.Fatal("escape did not dismiss")
	}
	checkReactive(t, tt)
}

func TestSelectionDraft(t *testing.T) {
	for _, th := range []theme.Theme{theme.Light(), theme.Dark()} {
		for _, skin := range []theme.Skin{theme.SkinSolid, theme.SkinLiquid, theme.SkinLens} {
			t.Run(fmt.Sprintf("%s/dark=%t", skin, th.Dark), func(t *testing.T) {
				sel := tagbar.NewSelection("dark")
				var bar *tagbar.TagBar
				tt := ui.NewTesterWith(func() {
					ui.Themed(th.UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
						bar = tagbar.New(sel, items(), tagbar.Skin(skin), tagbar.Rows(2))
					})
				}, 600, 520, ui.TesterOptions{Dark: th.Dark, ReduceMotion: true, Preferences: ui.Preferences{ReduceTransparency: th.Dark, HighContrast: th.Dark}})
				defer tt.Close()
				tt.Advance(time.Second)
				click(t, tt, "All tags")
				if !tt.Focused("Search tags") {
					t.Fatal("expected immediate focus with reduced motion")
				}
				click(t, tt, "Combine")
				click(t, tt, "Places")
				click(t, tt, "Mist")
				if !slices.Equal(sel.Peek().IDs, []string{"dark"}) {
					t.Fatal("draft changed the filter")
				}
				click(t, tt, "Match all")
				click(t, tt, "Apply")
				if got := sel.Peek(); !slices.Equal(got.IDs, []string{"dark", "mist"}) || !got.Any {
					t.Fatal(got)
				}
				click(t, tt, "All tags")
				click(t, tt, "Combine")
				click(t, tt, "Mist")
				tt.ClickAt(ui.Point{X: 250, Y: 475})
				tt.Advance(time.Second)
				if ui.Untrack(bar.Expanded) || len(sel.Peek().IDs) != 2 {
					t.Fatal("outside click should cancel the draft")
				}
				click(t, tt, "All tags")
				click(t, tt, "Clear")
				if len(sel.Peek().IDs) != 0 {
					t.Fatal("selection was not cleared")
				}
				checkReactive(t, tt)
			})
		}
	}
}

func TestLiveItems(t *testing.T) {
	data := ui.NewSignalFunc([]tagbar.Item{}, slices.Equal[[]tagbar.Item])
	skin := ui.NewSignal(theme.SkinSolid)
	sel := tagbar.NewSelection()
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			tagbar.New(sel, data, tagbar.Skin(skin), tagbar.Rows(1))
		})
	}, 580, 440)
	defer tt.Close()
	tt.Advance(time.Second)
	click(t, tt, "All tags")
	if !tt.HasText("No matching tags") {
		t.Fatal(tt.Texts())
	}
	data.Set(items())
	tt.Advance(50 * time.Millisecond)
	tt.Type("locatioN 50")
	skin.Set(theme.SkinLens)
	tt.Advance(time.Second)
	if !tt.HasText("Location 50") || tt.HasText("Location 51") {
		t.Fatal("skin change lost the filter")
	}
	tt.Resize(350, 440)
	tt.Advance(time.Second)
	if !tt.Focused("Search tags") {
		t.Fatal("focus lost")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Advance(time.Second)
	if !slices.Equal(sel.Peek().IDs, []string{"50"}) {
		t.Fatal(sel.Peek())
	}
	data.Set([]tagbar.Item{{ID: "50", Name: "这是一个很长的标签名称，用于测试收起时的省略效果", Count: 100000}})
	tt.Advance(time.Second)
	if _, ok := tt.AccessByRole(ui.RoleButton, data.Peek()[0].Name); !ok {
		t.Fatal("missing updated chip")
	}
	click(t, tt, "All tags")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(time.Second)
	checkReactive(t, tt)
}

func TestModularOptionsSlotsAndCallbacks(t *testing.T) {
	sel := tagbar.NewSelection()
	var bar *tagbar.TagBar
	var changes []tagbar.Selection
	var openEvents []bool
	trailingClicks := 0

	customItems := []tagbar.Item{
		{ID: "a", Name: "Spring", Group: "Season", Count: 12},
		{ID: "b", Name: "Summer", Group: "Season", Count: 8},
		{ID: "c", Name: "Autumn", Group: "Season", Count: 5},
	}

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(12)).Children(func() {
			bar = tagbar.New(sel, customItems,
				tagbar.SM,
				tagbar.Height(46),
				tagbar.ChipHeight(28),
				tagbar.ChipGap(8),
				tagbar.ChipMaxWidth(150),
				tagbar.ChipRadius(8),
				tagbar.Padding(2, 12),
				tagbar.Framed(false),
				tagbar.PopupSkin(theme.SkinLens),
				tagbar.PopupRadius(16),
				tagbar.PopupPadding(12),
				tagbar.PopupDuration(180*time.Millisecond, 140*time.Millisecond),
				tagbar.Tint(sty.RGB(255, 100, 80)),
				tagbar.ShowTitle(false),
				tagbar.ShowCounts(false),
				tagbar.ShowSearch(false),
				tagbar.ShowGroups(false),
				tagbar.AllowCombine(false),
				tagbar.AllowClear(false),
				tagbar.PrioritizeSelected(false),
				tagbar.WithLabels(tagbar.Labels{
					All:               "全部",
					AllTags:           "全部标签",
					SearchPlaceholder: "搜索标签",
					Empty:             "没有匹配的标签",
					Close:             "关闭标签",
				}),
				tagbar.Leading(func() { ui.Text("Lead") }),
				tagbar.Trailing(func() {
					ui.ButtonBase().Label("Sort").OnClick(func() { trailingClicks++ }).Children(func() {
						ui.Text("Sort")
					})
				}),
				tagbar.PanelFooter(func() { ui.Text("CustomFooter") }),
				tagbar.ChipContent(func(it tagbar.Item, active bool) {
					prefix := "#"
					if active {
						prefix = "*"
					}
					ui.Text(prefix + it.Name)
				}),
				tagbar.OnChange(func(s tagbar.Selection) { changes = append(changes, s) }),
				tagbar.OnOpenChange(func(open bool) { openEvents = append(openEvents, open) }),
			)
		})
	}, 640, 480)
	defer tt.Close()
	tt.Advance(time.Second)

	if bar.Bounds().H != 46 {
		t.Fatalf("expected custom bar height 46, got %v", bar.Bounds().H)
	}
	if _, ok := tt.AccessByRole(ui.RoleText, "Tags"); ok {
		t.Fatal("ShowTitle(false) should hide built-in title text")
	}
	if !tt.HasText("Lead") || !tt.HasText("#Spring") {
		t.Fatalf("missing leading or custom chip content: %v", tt.Texts())
	}
	if tt.HasText("12") {
		t.Fatal("ShowCounts(false) and ChipContent should hide default counts")
	}

	// Clicking trailing slot works independently.
	click(t, tt, "Sort")
	if trailingClicks != 1 {
		t.Fatalf("expected trailingClicks=1, got %d", trailingClicks)
	}

	// Programmatic Select & Clear trigger OnChange and respect PrioritizeSelected(false).
	bar.Select("c")
	tt.Frame()
	if !slices.Equal(sel.Peek().IDs, []string{"c"}) || len(changes) != 1 {
		t.Fatalf("unexpected selection/changes: %+v %+v", sel.Peek(), changes)
	}
	if !tt.HasText("*Autumn") {
		t.Fatalf("expected active ChipContent *Autumn: %v", tt.Texts())
	}

	// Open via Toggle and check localized labels, hidden groups/combine/clear, custom footer.
	bar.Toggle()
	tt.Advance(500 * time.Millisecond)
	if !ui.Untrack(bar.Expanded) {
		t.Fatal("expected Toggle to open popup")
	}
	if !tt.HasText("CustomFooter") {
		t.Fatalf("missing PanelFooter: %v", tt.Texts())
	}
	if tt.HasText("Season") || tt.HasText("Combine") || tt.HasText("Clear") {
		t.Fatalf("expected groups/combine/clear to be hidden: %v", tt.Texts())
	}

	// SetQuery filters to empty state with localized empty text.
	bar.SetQuery("nonexistent")
	tt.Advance(100 * time.Millisecond)
	if !tt.HasText("没有匹配的标签") {
		t.Fatalf("expected localized empty text: %v", tt.Texts())
	}

	bar.Toggle()
	tt.Advance(500 * time.Millisecond)
	if ui.Untrack(bar.Expanded) {
		t.Fatal("expected second Toggle to close popup")
	}
	if !slices.Equal(openEvents, []bool{true, false}) {
		t.Fatalf("expected openEvents [true false], got %v", openEvents)
	}

	bar.Clear()
	tt.Frame()
	if len(sel.Peek().IDs) != 0 || len(changes) != 2 {
		t.Fatalf("expected cleared selection and 2 change events, got %+v %+v", sel.Peek(), changes)
	}

	checkReactive(t, tt)
}
