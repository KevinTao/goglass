package main

import (
	"math"
	"os"
	"slices"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestOverviewReactivity(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()

	app.feedbackIdx.Set(0)
	tt.Frame()
	for _, skin := range []int{skinLiquid, skinLens, skinSolid} {
		app.skin.Set(skin)
		tt.Frame()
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

// TestGalleryRenderMatrix reuses each mounted gallery across page changes so
// stale page content and writes during mounting are visible to the tester.
func TestGalleryRenderMatrix(t *testing.T) {
	if os.Getenv("GOGLASS_RENDER_MATRIX") != "1" {
		t.Skip("set GOGLASS_RENDER_MATRIX=1 to render every page and skin")
	}
	for _, appearance := range []int{appearanceLight, appearanceDark} {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(appearanceNames[appearance]+"/"+skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.appearance.Set(appearance)
				app.skin.Set(skin)
				tt := ui.NewTester(app.view, width, height)
				defer tt.Close()
				for i, name := range pageNames {
					app.page.Set(i)
					tt.Frame()
					tt.Advance(500 * time.Millisecond)
					if img := tt.Image(); img == nil || img.Bounds().Empty() {
						t.Fatalf("%s: empty render", name)
					}
					// Titles also appear in the sidebar. The note belongs only to the active page.
					if _, ok := tt.Find(pageNotes[i]); !ok {
						t.Fatalf("%s: missing page introduction", name)
					}
					tt.Scroll(ui.Point{X: width * .7, Y: height * .55}, 0, 900)
					tt.Advance(150 * time.Millisecond)
					if img := tt.Image(); img == nil || img.Bounds().Empty() {
						t.Fatalf("%s: empty render after scrolling", name)
					}
					if writes := tt.OwnedWrites(); len(writes) > 0 {
						t.Fatalf("%s: unexpected signal writes: %v", name, writes)
					}
				}
			})
		}
	}
}

// TestBackdrops checks that every backdrop draws a full gallery, and that the
// switcher chooses between them.
func TestBackdrops(t *testing.T) {
	for _, mode := range []int{backdropMesh, backdropGrid, backdropPhoto, backdropPrism} {
		app := newDemo()
		app.backdrop.Set(mode)
		tt := ui.NewTester(app.view, width, height)
		if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
			t.Errorf("%s: no Primary button", backdropNames[mode])
		}
		if tt.Image() == nil {
			t.Errorf("%s: nothing drawn", backdropNames[mode])
		}
	}
}

func TestBackdropSwitcher(t *testing.T) {
	app := newDemo()
	if app.photo == nil {
		t.Fatal("the sample photograph did not decode")
	}
	tt := ui.NewTester(app.view, width, height)
	if app.backdrop.Peek() != backdropPhoto {
		t.Errorf("the gallery starts on %s; want Photo", backdropNames[app.backdrop.Peek()])
	}
	for _, want := range []int{backdropMesh, backdropGrid, backdropPhoto, backdropPrism} {
		if err := tt.Click(backdropNames[want]); err != nil {
			t.Fatal(err)
		}
		if app.backdrop.Peek() != want {
			t.Errorf("clicking %s left the backdrop on %s", backdropNames[want], backdropNames[app.backdrop.Peek()])
		}
	}
}

// TestMeshAndPrismBackdrops checks that the embedded fluid mesh and geometric
// prism backdrops decode and render cleanly in both light and dark modes.
func TestMeshAndPrismBackdrops(t *testing.T) {
	app := newDemo()
	if app.mesh == nil || app.meshDark == nil {
		t.Fatal("the light or dark mesh backdrop did not decode")
	}
	if app.prism == nil || app.prismDark == nil {
		t.Fatal("the light or dark prism backdrop did not decode")
	}
	for _, tc := range []struct {
		name string
		mode int
		dark bool
	}{
		{"mesh-light", backdropMesh, false},
		{"mesh-dark", backdropMesh, true},
		{"prism-light", backdropPrism, false},
		{"prism-dark", backdropPrism, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Draw(func(p *ui.Painter, r ui.Rect) {
					backdrop(p, r, theme.FromUI(p.Theme()), tc.mode, app.activeMesh(tc.dark), nil, app.activePrism(tc.dark))
				})
			}, width, height)
			if tt.Image() == nil {
				t.Fatalf("%s backdrop drew nothing", tc.name)
			}
		})
	}
}

// TestPrismFollowsAppearance checks that Prism supports both Light and Dark
// appearances rather than forcing dark mode.
func TestPrismFollowsAppearance(t *testing.T) {
	for _, tc := range []struct {
		name       string
		appearance int
	}{
		{"light", appearanceLight},
		{"dark", appearanceDark},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := newDemo()
			app.appearance.Set(tc.appearance)
			app.backdrop.Set(backdropPrism)
			tt := ui.NewTester(app.view, width, height)
			if tt.Image() == nil {
				t.Fatalf("prism %s gallery drew nothing", tc.name)
			}
			if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
				t.Fatalf("no Primary button over prism %s backdrop", tc.name)
			}
		})
	}
}

// TestLiquidSkin checks the gallery on the glass plugin's panes: the same
// buttons, and they still take a click.
func TestLiquidSkin(t *testing.T) {
	app := newDemo()
	app.skin.Set(skinLiquid)
	tt := ui.NewTester(app.view, width, height)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
		t.Fatal("no Primary button")
	}
	// The counter sits at the bottom of the scrolling gallery.
	scrollToBottom(tt)
	if err := tt.Click("Clicked 0 times"); err != nil {
		t.Fatal(err)
	}
	if app.clicks.Peek() != 1 {
		t.Errorf("clicking the liquid button counted %d", app.clicks.Peek())
	}
}

// TestLensSkin checks the gallery on goglass's own Liquid Glass: the same
// buttons, drawn with the reference's optics, and they still take a click.
func TestLensSkin(t *testing.T) {
	app := newDemo()
	app.skin.Set(skinLens)
	tt := ui.NewTester(app.view, width, height)
	if _, ok := tt.AccessByRole(ui.RoleButton, "Primary"); !ok {
		t.Fatal("no Primary button")
	}
	scrollToBottom(tt)
	if err := tt.Click("Clicked 0 times"); err != nil {
		t.Fatal(err)
	}
	if app.clicks.Peek() != 1 {
		t.Errorf("clicking the lens button counted %d", app.clicks.Peek())
	}
}

// scrollToBottom scrolls the gallery's page to its end, where the counter and
// the footer are.
func scrollToBottom(tt *ui.Tester) {
	for range 10 {
		tt.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 800)
		tt.Frame()
	}
}

// TestOverviewComparison checks that the Overview page compares Solid, Liquid
// and Lens side by side across components.
func TestOverviewComparison(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(250 * time.Millisecond)
	for _, name := range []string{"Solid round", "Liquid round", "Lens round"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Errorf("overview missing %s button", name)
			continue
		}
		if math.Abs(float64(info.Bounds.W-info.Bounds.H)) > 0.01 {
			t.Errorf("%s is %v by %v; want a circle in a square", name, info.Bounds.W, info.Bounds.H)
		}
	}
	for _, name := range []string{"Solid select", "Liquid select", "Lens select"} {
		if _, ok := tt.AccessByRole(ui.RolePopUpButton, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
	for _, name := range []string{"Solid progress", "Liquid progress", "Lens progress"} {
		if _, ok := tt.AccessByRole(ui.RoleProgress, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
	for _, name := range []string{"Solid slider", "Liquid slider", "Lens slider"} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
	for _, name := range []string{"Solid switch", "Liquid switch", "Lens switch"} {
		if _, ok := tt.AccessByRole(ui.RoleSwitch, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
	for _, name := range []string{"Solid tabs", "Liquid tabs", "Lens tabs"} {
		if _, ok := tt.AccessByRole(ui.RoleTabList, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
	for _, name := range []string{"Solid sidebar", "Liquid sidebar", "Lens sidebar"} {
		if _, ok := tt.AccessByRole(ui.RoleTree, name); !ok {
			t.Errorf("overview missing %q", name)
		}
	}
}

// TestPillButtons checks the Buttons page's capsule buttons in the selected skin.
func TestPillButtons(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() { app.pillButtons(c) })
	}, 640, 140)
	for _, name := range []string{"Pill primary", "Pill outline", "Pill secondary", "Pill glass", "Pill destructive", "Pill continue"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Errorf("no %s button", name)
			continue
		}
		if info.Bounds.W <= info.Bounds.H {
			t.Errorf("%s is %v by %v; want a horizontal capsule", name, info.Bounds.W, info.Bounds.H)
		}
	}
}

// TestRoundButtons checks the Buttons page's round icon buttons in the selected skin.
func TestRoundButtons(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() { app.roundButtons(c) })
	}, 360, 140)
	for _, name := range []string{"Round glass", "Round primary", "Round outline", "Round destructive"} {
		info, ok := tt.AccessByRole(ui.RoleButton, name)
		if !ok {
			t.Errorf("no %s button", name)
			continue
		}
		if math.Abs(float64(info.Bounds.W-info.Bounds.H)) > 0.01 {
			t.Errorf("%s is %v by %v; want a circle in a square", name, info.Bounds.W, info.Bounds.H)
		}
	}
}

func TestPressScaleExample(t *testing.T) {
	for _, tc := range []struct {
		label string
		scale float32 // 0: the default press growth
	}{
		{"Primary", 0}, {"Default press", 0}, {"Press scale 97%", 0.97},
	} {
		t.Run(tc.label, func(t *testing.T) {
			app := newDemo()
			tt := ui.NewTester(func() {
				c := ui.Current()
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					app.variants(c)
					app.pressExample(c)
				})
			}, 760, 240)
			info, ok := tt.AccessByRole(ui.RoleButton, tc.label)
			if !ok {
				t.Fatal("missing button")
			}
			before := info.Bounds
			tt.Press(ui.Point{X: before.X + before.W/2, Y: before.Y + before.H/2}, 0)
			tt.Advance(300 * time.Millisecond)
			info, ok = tt.AccessByRole(ui.RoleButton, tc.label)
			if !ok {
				t.Fatal("missing button")
			}
			if tc.scale == 0 {
				if info.Bounds.W <= before.W {
					t.Errorf("pressed width %v, want more than the default's %v", info.Bounds.W, before.W)
				}
				return
			}
			if math.Abs(float64(info.Bounds.W-before.W*tc.scale)) > 0.1 {
				t.Errorf("pressed width %v, want %v", info.Bounds.W, before.W*tc.scale)
			}
		})
	}
}

func TestLensSwitcherAtMinimumWindowWidth(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, minWidth, height)
	info, ok := tt.AccessByRole(ui.RoleTab, "Lens")
	if !ok {
		t.Fatal("Lens tab is missing")
	}
	r := info.Bounds
	tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
	if app.skin.Peek() != skinLens || app.backdrop.Peek() != backdropPhoto {
		t.Fatalf("clicking Lens selected skin %s and backdrop %s", skinNames[app.skin.Peek()], backdropNames[app.backdrop.Peek()])
	}
}

// TestModeBar checks the mode bar in the top-right corner: it chooses the face
// of every component, and it wears the face it chooses itself.
func TestModeBar(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	mode, ok := tt.AccessByRole(ui.RoleTabList, "Glass")
	if !ok {
		t.Fatal("no mode bar")
	}
	if mode.Bounds.X+mode.Bounds.W < width-60 {
		t.Errorf("the mode bar ends at %v, not at the window's right edge, %v", mode.Bounds.X+mode.Bounds.W, width)
	}
	for _, want := range []int{skinLiquid, skinLens, skinSolid} {
		info, ok := tt.AccessByRole(ui.RoleTab, skinNames[want])
		if !ok {
			t.Fatalf("no %s tab", skinNames[want])
		}
		r := info.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		if app.skin.Peek() != want {
			t.Fatalf("clicking %s selected skin %s", skinNames[want], skinNames[app.skin.Peek()])
		}
		// The bar is drawn again in the face it just chose, and still reads
		// as the same bar.
		if _, ok := tt.AccessByRole(ui.RoleTabList, "Glass"); !ok {
			t.Fatalf("the mode bar is gone after choosing %s", skinNames[want])
		}
		if a, ok := tt.AccessByRole(ui.RoleTab, skinNames[want]); !ok || !a.Selected {
			t.Errorf("%s reads as %+v, found %v; want it selected", skinNames[want], a, ok)
		}
		// The navigation wears the same face: it is still there and takes a
		// click in every mode.
		if _, ok := tt.AccessByRole(ui.RoleTree, "Components"); !ok {
			t.Fatalf("the sidebar is gone after choosing %s", skinNames[want])
		}
	}
}

// TestSidebarNavigates checks that the sidebar switches the page the gallery
// shows, and that only that page's sections are built.
func TestSidebarNavigates(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	if app.page.Peek() != pageOverview {
		t.Fatalf("the gallery starts on page %s", pageNames[app.page.Peek()])
	}
	if a, ok := tt.AccessByRole(ui.RoleTree, "Components"); !ok {
		t.Fatal("no navigation sidebar")
	} else if a.Bounds.X > 60 {
		t.Errorf("the sidebar starts at %v; want it at the window's left edge", a.Bounds.X)
	}
	scrollToSidebarItem(t, tt, "Cards")
	tt.Frame()
	if err := tt.Click("Cards"); err != nil {
		t.Fatal(err)
	}
	if app.page.Peek() != pageCards {
		t.Fatalf("clicking Cards chose page %s", pageNames[app.page.Peek()])
	}
	if !tt.HasText("Deploy") {
		t.Error("the Cards page does not show the card")
	}
	if tt.HasText("Variants") {
		t.Error("the Cards page still shows the buttons")
	}
	scrollToSidebarItem(t, tt, "Tab bars")
	tt.Frame()
	if err := tt.Click("Tab bars"); err != nil {
		t.Fatal(err)
	}
	if app.page.Peek() != pageTabBars || !tt.HasText("Showing") {
		t.Errorf("clicking Tab bars chose %s and shows %v", pageNames[app.page.Peek()], tt.HasText("Showing"))
	}
	scrollToSidebarItem(t, tt, "Progress")
	tt.Frame()
	if err := tt.Click("Progress"); err != nil {
		t.Fatal(err)
	}
	if app.page.Peek() != pageProgress || !tt.HasText("Animated") {
		t.Errorf("clicking Progress chose %s and shows %v", pageNames[app.page.Peek()], tt.HasText("Animated"))
	}
	if tt.HasText("Showing") {
		t.Error("the Progress page still shows the tab bars")
	}
	scrollToSidebarItem(t, tt, "Glass Etching")
	tt.Frame()
	if err := tt.Click("Glass Etching"); err != nil {
		t.Fatal(err)
	}
	if app.page.Peek() != pageEtching || !tt.HasText("水印参数") {
		t.Error("Glass Etching did not open the watermark controls")
	}
}

// TestSidebarShowcase checks the Sidebar page in the selected skin: full
// sidebar with badges & controlled submenu, collapsed rail, and sizes.
func TestSidebarShowcase(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSidebar)
	tt := ui.NewTester(app.view, width, height)
	for _, name := range []string{"Full sidebar", "Collapsed sidebar", "SM sidebar", "MD sidebar", "LG sidebar"} {
		if _, ok := tt.AccessByRole(ui.RoleTree, name); !ok {
			t.Errorf("no %s", name)
		}
	}
	if a, ok := tt.AccessByRole(ui.RoleTreeItem, "Projects"); !ok || !a.Expanded {
		t.Errorf("Projects reads as %+v, found %v; want an open submenu", a, ok)
	}
	if _, ok := tt.AccessByRole(ui.RoleTreeItem, "Website"); !ok {
		t.Error("no Website under the open Projects submenu")
	}
}

// TestSidebarGroups checks that the gallery's navigation is split into headed
// groups.
func TestSidebarGroups(t *testing.T) {
	app := newDemo()
	app.page.Set(pageIridescent)
	tt := ui.NewTester(func() { app.sidebarRail(ui.Current()) }, 240, 1600)

	var groups []string
	groupOf := make(map[string]string)
	for _, node := range tt.AccessAll() {
		switch node.Role {
		case ui.RoleHeading:
			groups = append(groups, node.Name)
		case ui.RoleTreeItem:
			if len(groups) == 0 {
				t.Fatalf("sidebar page %q has no group", node.Name)
			}
			if _, exists := groupOf[node.Name]; exists {
				t.Errorf("duplicate sidebar page %q", node.Name)
			}
			groupOf[node.Name] = groups[len(groups)-1]
		}
	}
	wantGroups := []string{
		"Start", "Compositions", "Actions & Layout", "Form & Inputs", "Navigation", "Overlays & Menus",
		"Display & Feedback", "Data & Charts", "Media & Photo", "Icons & Type",
		"Foundation", "Experiments",
	}
	if !slices.Equal(groups, wantGroups) {
		t.Errorf("sidebar groups = %v, want %v", groups, wantGroups)
	}
	for _, page := range pageNames {
		if _, ok := groupOf[page]; !ok {
			t.Errorf("page %q is missing from the sidebar", page)
		}
	}
	for page, want := range map[string]string{
		"Overview": "Start", "Daily Ritual": "Compositions", "Data Browser": "Compositions",
		"Form Settings": "Compositions", "Site Checks": "Compositions",
		"Buttons": "Actions & Layout", "Fields": "Form & Inputs",
		"Sidebar": "Navigation", "Liquid Popup": "Overlays & Menus", "Toast": "Display & Feedback",
		"Line Chart": "Data & Charts", "Time bar": "Media & Photo", "Icons": "Icons & Type",
		"Motion": "Foundation",
		"3D Glass Lab": "Experiments", "Lighting": "Experiments", "Glass Etching": "Experiments",
	} {
		if got := groupOf[page]; got != want {
			t.Errorf("%q is in %q, want %q", page, got, want)
		}
	}
	if row, ok := tt.AccessByRole(ui.RoleTreeItem, "3D Glass Lab"); !ok || !row.Selected {
		t.Fatal("the initial page is not selected in the sidebar")
	}
	if err := tt.Click("Site Checks"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyDown)
	if app.page.Peek() != pageButtons {
		t.Errorf("Down from Site Checks chose %q, want Buttons", pageNames[app.page.Peek()])
	}
}

// TestTabBars checks the Tab bars page in the selected skin: horizontal,
// stacked, equal-width with badges, and sizes.
func TestTabBars(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() { app.tabBars(c) })
	}, 620, 460)
	for _, name := range []string{
		"Row tabs", "Stacked stacked tabs", "Equal tabs",
		"SM tabs", "MD tabs", "LG tabs",
	} {
		if _, ok := tt.AccessByRole(ui.RoleTabList, name); !ok {
			t.Errorf("no tab bar named %q", name)
		}
	}
	rowBar, _ := tt.AccessByRole(ui.RoleTabList, "Row tabs")
	stackedBar, _ := tt.AccessByRole(ui.RoleTabList, "Stacked stacked tabs")
	if stackedBar.Bounds.H <= rowBar.Bounds.H {
		t.Errorf("the stacked bar is %v tall, the row's %v; want it taller", stackedBar.Bounds.H, rowBar.Bounds.H)
	}
	if app.tab.Peek() != 0 {
		t.Fatalf("the bars start on tab %d", app.tab.Peek())
	}
	if err := tt.Click("Analytics"); err != nil {
		t.Fatal(err)
	}
	if app.tab.Peek() != 1 {
		t.Errorf("clicking Analytics chose tab %d; want 1", app.tab.Peek())
	}
	if !tt.HasText("Showing") || !tt.HasText("Analytics") {
		t.Error("the bar does not show the tab chosen")
	}
}

// TestDockedTabBarsFit checks the gallery's docked bars hold all their tabs
// inside the tray: the demo's window frame gives the bar its own width, so the
// tray's clip never cuts the last tab.
func TestDockedTabBarsFit(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(func() {
		c := ui.Current()
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() { app.tabBars(c) })
	}, 700, 1500)
	tt.SetScale(1)
	tt.Frame()
	for _, name := range []string{"Top docked tabs", "Bottom docked tabs"} {
		list, ok := tt.AccessByRole(ui.RoleTabList, name)
		if !ok {
			t.Errorf("no tab bar named %q", name)
			continue
		}
		bar := list.Bounds
		tabs := 0
		for _, a := range tt.AccessAll() {
			if a.Role != ui.RoleTab || a.Bounds.W <= 0 {
				continue
			}
			// Only the tabs of this bar: the page holds several with the same
			// labels, so the row is told by both its axes.
			if a.Bounds.X < bar.X || a.Bounds.X >= bar.X+bar.W ||
				a.Bounds.Y < bar.Y || a.Bounds.Y >= bar.Y+bar.H {
				continue
			}
			tabs++
			if right := a.Bounds.X + a.Bounds.W; right > bar.X+bar.W+0.5 {
				t.Errorf("%s: the tab %q runs %v past the tray's edge", name, a.Name, right-(bar.X+bar.W))
			}
		}
		if tabs != len(tabItems) {
			t.Errorf("%s holds %d tabs in its tray; want %d", name, tabs, len(tabItems))
		}
	}
}

// TestSelects checks the Selects page in the selected skin: features, sizes and
// states.
func TestSelects(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSelects)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(250 * time.Millisecond)
	for _, name := range []string{"Clearable select", "Searchable select", "Short popup select"} {
		if _, ok := tt.AccessByRole(ui.RolePopUpButton, name); !ok {
			t.Errorf("no %q", name)
		}
	}
	sel, ok := tt.AccessByRole(ui.RolePopUpButton, "Clearable select")
	if !ok {
		t.Fatal("no Clearable select")
	}
	tt.ClickAt(ui.Point{X: sel.Bounds.X + 20, Y: sel.Bounds.Y + sel.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	large, ok := tt.AccessByRole(ui.RoleListItem, "Large")
	if !ok {
		t.Fatal("the popup shows no Large option")
	}
	tt.ClickAt(ui.Point{X: large.Bounds.X + large.Bounds.W/2, Y: large.Bounds.Y + large.Bounds.H/2})
	tt.Advance(250 * time.Millisecond)
	if app.featureChoices[0].Peek() != 2 {
		t.Errorf("clicking Large chose %d; want 2", app.featureChoices[0].Peek())
	}
	for _, name := range []string{"SM size", "MD size", "LG size"} {
		if _, ok := tt.AccessByRole(ui.RolePopUpButton, name); !ok {
			t.Errorf("no %q", name)
		}
	}
	if _, ok := tt.AccessByRole(ui.RolePopUpButton, "Placeholder"); !ok {
		t.Error("no placeholder select")
	} else if !tt.HasText("Choose a size") {
		t.Error("the placeholder select shows no placeholder")
	}
	if a, ok := tt.AccessByRole(ui.RolePopUpButton, "Disabled"); !ok || !a.Disabled {
		t.Errorf("the disabled select reads as %+v, found %v", a, ok)
	}
	if a, ok := tt.AccessByRole(ui.RolePopUpButton, "Invalid"); !ok || !a.Invalid {
		t.Errorf("the invalid select reads as %+v, found %v", a, ok)
	}
}

// TestProgressShowcase checks the Progress page in the selected skin: animated,
// reversed, tinted, unknown length and sizes.
func TestProgressShowcase(t *testing.T) {
	app := newDemo()
	app.page.Set(pageProgress)
	tt := ui.NewTester(app.view, width, height)
	for _, name := range []string{"Animated progress", "Reversed progress", "Tinted progress"} {
		if _, ok := tt.AccessByRole(ui.RoleProgress, name); !ok {
			t.Errorf("no %q bar", name)
		}
	}
	if info, ok := tt.AccessByRole(ui.RoleProgress, "Unknown progress"); !ok {
		t.Error("no Unknown progress bar")
	} else if info.Now >= info.Min {
		t.Errorf("Unknown progress reads %v; want a value below the minimum", info.Now)
	}
	for _, name := range []string{"SM progress", "MD progress", "LG progress"} {
		if _, ok := tt.AccessByRole(ui.RoleProgress, name); !ok {
			t.Errorf("no %q bar", name)
		}
	}
}

// TestSliders checks the Slider page in the selected skin: value tooltip,
// sizes, steps with ticks, disabled and tinted states.
func TestSliders(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSlider)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(300 * time.Millisecond)
	for _, name := range []string{
		"Brightness slider",
		"SM size slider", "MD size slider", "LG size slider",
		"Disabled slider", "Step 10 slider", "Step 25 slider", "Tinted slider",
	} {
		if _, ok := tt.AccessByRole(ui.RoleSlider, name); !ok {
			t.Errorf("no %q", name)
		}
	}
	if stepped, ok := tt.AccessByRole(ui.RoleSlider, "Step 25 slider"); !ok {
		t.Error("no Step 25 slider")
	} else if stepped.Step != 25 {
		t.Errorf("the Step 25 slider reads a step of %v; want 25", stepped.Step)
	}
	bright, ok := tt.AccessByRole(ui.RoleSlider, "Brightness slider")
	if !ok {
		t.Fatal("no Brightness slider")
	}
	r := bright.Bounds
	const pad = 11 // MD's knob is 22 DIPs wide
	y := r.Y + r.H/2
	tt.Press(ui.Point{X: r.X + pad + (r.W-2*pad)*0.2, Y: y}, 0)
	tt.Advance(100 * time.Millisecond)
	tt.Release(ui.Point{X: r.X + pad + (r.W-2*pad)*0.2, Y: y})
	tt.Advance(400 * time.Millisecond)
	if math.Abs(app.sliderTipVal.Peek()-20) > 1 {
		t.Errorf("dragging the Brightness slider to 20 left it at %v", app.sliderTipVal.Peek())
	}
}

// TestModules checks the navigator's page: the spine of each module, the one
// open showing its content, and a click opening another.
func TestModules(t *testing.T) {
	app := newDemo()
	app.page.Set(pageModules)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(400 * time.Millisecond)
	open, ok := tt.AccessByRole(ui.RoleTab, "Overview")
	if !ok || !open.Selected {
		t.Fatalf("Overview reads as %+v, found %v; want it open", open, ok)
	}
	before, _ := tt.AccessByRole(ui.RoleTabList, "Module navigator")
	if err := tt.Click("Reports"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(400 * time.Millisecond)
	if app.module.Peek() != 1 {
		t.Errorf("clicking Reports opened module %d; want 1", app.module.Peek())
	}
	// The navigator keeps the room it had: a panel's width never widens it.
	if after, _ := tt.AccessByRole(ui.RoleTabList, "Module navigator"); math.Abs(float64(after.Bounds.W-before.Bounds.W)) > 0.5 {
		t.Errorf("the navigator is %v wide after the choice; want its %v", after.Bounds.W, before.Bounds.W)
	}
	if a, ok := tt.AccessByRole(ui.RoleTabList, "Module navigator"); !ok || a.Bounds.W <= 0 {
		t.Errorf("the navigator reads as %+v, found %v", a, ok)
	}
}

// TestStackedModules checks the navigator's stacked sample: more modules than
// the row holds stand in a deck, and a spine opens from its strip.
func TestStackedModules(t *testing.T) {
	app := newDemo()
	app.page.Set(pageModules)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(400 * time.Millisecond)

	// The sample sits below the page's first two navigators: scroll it into reach.
	for range 3 {
		tt.Scroll(ui.Point{X: width / 2, Y: height / 2}, 0, 400)
		tt.Frame()
	}
	list, ok := tt.AccessByRole(ui.RoleTabList, "Stacked modules")
	if !ok || list.Bounds.W <= 0 {
		t.Fatalf("no stacked navigator: %+v, %v", list.Bounds, ok)
	}
	first, ok := tt.AccessByRole(ui.RoleTab, "总览")
	if !ok || !first.Selected {
		t.Fatalf("the first module reads as %+v, found %v", first, ok)
	}
	// Beyond the open pane the spines lie closer than a pane is wide: a deck,
	// not a row of cards.
	second, _ := tt.AccessByRole(ui.RoleTab, "报表")
	third, _ := tt.AccessByRole(ui.RoleTab, "设置")
	if step, width := third.Bounds.X-second.Bounds.X, second.Bounds.W; step >= width {
		t.Errorf("the third spine starts %v after the second; want a deck closer than %v", step, width)
	}

	second, _ = tt.AccessByRole(ui.RoleTab, "报表")
	tt.ClickAt(ui.Point{X: second.Bounds.X + 20, Y: second.Bounds.Y + second.Bounds.H/2})
	tt.Advance(400 * time.Millisecond)
	if app.deck.Peek() != 1 {
		t.Errorf("the click opened module %d; want 1", app.deck.Peek())
	}
}

// TestSwitches checks the Switch page in the selected skin: sizes, states, and
// settings rows.
func TestSwitches(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSwitch)
	tt := ui.NewTester(app.view, width, height)
	tt.Advance(250 * time.Millisecond)
	for _, name := range []string{
		"SM size switch", "MD size switch", "LG size switch",
		"Off switch", "On switch", "Disabled switch", "Tinted switch",
		"Notifications", "Auto-update", "Reduce blur",
	} {
		if _, ok := tt.AccessByRole(ui.RoleSwitch, name); !ok {
			t.Errorf("no %q", name)
		}
	}
	if err := tt.Click("Off switch"); err != nil {
		t.Fatal(err)
	}
	if !app.switchStates[0].Peek() {
		t.Error("clicking Off switch did not turn it on")
	}
}

func TestSiteCheckRecheckAndDetails(t *testing.T) {
	app := newDemo()
	app.page.Set(pageSiteChecks)
	tt := ui.NewTester(app.view, minWidth, minHeight)
	if recheck, ok := tt.AccessByRole(ui.RoleButton, "Recheck"); !ok || recheck.Bounds.W != recheck.Bounds.H {
		t.Fatalf("want a named recheck icon button with equal width and height, got %+v", recheck)
	}
	if err := tt.Click("Recheck"); err != nil {
		t.Fatal(err)
	}
	if busy, ok := tt.AccessByRole(ui.RoleButton, "Recheck"); !ok || !busy.Busy || !busy.Disabled {
		t.Fatalf("want a busy, disabled recheck button, got %+v", busy)
	}
	if err := tt.Click("View diagnostic details"); err != nil {
		t.Fatal(err)
	}
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Diagnostic details"); !ok {
		t.Fatal("diagnostic details dialog did not open")
	}
	if !tt.HasText("Checked at 14:02") {
		t.Fatal("the previous check time should remain visible while rechecking")
	}
	if _, ok := tt.AccessByRole(ui.RoleCell, "1736 ms"); !ok {
		t.Fatal("the dialog should show the previous results while rechecking")
	}

	tt.Advance(diagnosticCheckDuration)
	if !tt.HasText("Checked at 14:03") {
		t.Fatal("the open dialog did not show the completed check time")
	}
	for _, name := range []string{"GitHub", "Google", "YouTube", "Netflix", "692 ms", "1490 ms", "512 ms", "—", "Normal", "Slow", "Timeout"} {
		if _, ok := tt.AccessByRole(ui.RoleCell, name); !ok {
			t.Errorf("missing %q from the updated details table", name)
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleCell, "1736 ms"); ok {
		t.Error("the dialog still shows the previous result")
	}

	tt.Key(0, ui.KeyEscape)
	if _, ok := tt.AccessByRole(ui.RoleDialog, "Diagnostic details"); ok {
		t.Fatal("Escape did not close the dialog")
	}
	for _, want := range []struct{ name, result string }{
		{"GitHub", "692 ms · Normal"},
		{"Google", "1490 ms · Slow"},
		{"YouTube", "Timeout"},
		{"Netflix", "512 ms · Normal"},
	} {
		if tile, ok := tt.AccessByRole(ui.RoleGroup, want.name); !ok || tile.Description != want.result {
			t.Errorf("want %s tile with %q, got %+v", want.name, want.result, tile)
		}
	}

	if err := tt.Click("Recheck"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(diagnosticCheckDuration)
	if !tt.HasText("Checked at 14:04") || !tt.HasText("1736 ms · Slow") {
		t.Fatal("a second recheck did not advance the clock and cycle to the next sample")
	}
}

// TestNewComponentsPages checks dedicated component pages in the gallery.
func TestNewComponentsPages(t *testing.T) {
	t.Run("photo albums", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.skin.Set(skin)
				tt := ui.NewTester(app.view, width, height)
				defer tt.Close()
				scrollToSidebarItem(t, tt, "Vertical Text")
				tt.Advance(200 * time.Millisecond)
				if err := tt.Click("Vertical Text"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(time.Second)
				click := func(name string) {
					t.Helper()
					if err := tt.Click(name); err != nil {
						t.Fatal(err)
					}
					tt.Frame()
				}
				if _, ok := tt.AccessByRole(ui.RoleButton, "山海之间的漫长夏日"); !ok || !tt.HasText("…") {
					t.Fatal("missing full cover name or ellipsis")
				}
				click("江南纪行")
				if !tt.HasText("Opened · 江南纪行") {
					t.Fatal("cover did not open")
				}
				if err := tt.Focus("西湖2026"); err != nil {
					t.Fatal(err)
				}
				tt.Key(0, ui.KeyEnter)
				tt.Frame()
				if !tt.HasText("Opened · 西湖2026") {
					t.Fatal("keyboard did not open cover")
				}
				click("Rename")
				if !tt.HasText("é") {
					t.Fatal("lost combining mark")
				}
				app.page.Set(pageEmpty)
				tt.Advance(time.Second)
				if !tt.HasText("No photos in this album") {
					t.Fatal("missing illustrated empty state")
				}
				app.page.Set(pageTimeBar)
				tt.Advance(time.Second)
				scrollToText(tt, "Seasonal timeline")
				tt.Advance(time.Second)
				rail, ok := tt.AccessByRole(ui.RoleSlider, "Seasonal timeline")
				if !ok || rail.Max != 364 {
					t.Fatal(rail)
				}
				tt.ClickAt(rail.Bounds.Center())
				tt.Key(0, ui.KeyEnd)
				tt.Frame()
				if !tt.HasText("Winter · Feb 28") {
					t.Fatal("seasonal seek failed", rail.Bounds)
				}
				app.page.Set(pagePhotoCard)
				tt.Advance(time.Second)
				scrollToText(tt, "Favorite feedback")
				tt.Advance(time.Second)
				click("Favorite Stamp")
				if _, ok := tt.AccessByRole(ui.RoleButton, "Unfavorite Stamp"); !ok {
					t.Fatal("missing confirmed stamp")
				}
				if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
					t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
				}
			})
		}
	})
	t.Run("site checks", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.skin.Set(skin)
				tt := ui.NewTester(app.view, minWidth, minHeight)
				defer tt.Close()
				// Keep this page reachable as the Basics group grows.
				entry, ok := tt.AccessByRole(ui.RoleTreeItem, "Site Checks")
				if !ok {
					t.Fatal("missing Site Checks sidebar entry")
				}
				tt.Scroll(ui.Point{X: 100, Y: minHeight / 2}, 0, entry.UnclippedBounds.Center().Y-minHeight/2)
				if err := tt.Click("Site Checks"); err != nil {
					t.Fatal(err)
				}
				if app.page.Peek() != pageSiteChecks || !tt.HasText("Network diagnostics") {
					t.Fatalf("missing site checks card on %q", pageNames[app.page.Peek()])
				}
				for _, field := range []string{"Public egress IP", "203.0.113.93", "Location", "California, US", "Checked at 14:02"} {
					if !tt.HasText(field) {
						t.Errorf("missing diagnostic field %q", field)
					}
				}
				sites := [...]struct{ name, result string }{
					{"GitHub", "1736 ms · Slow"},
					{"Google", "846 ms · Normal"},
					{"YouTube", "677 ms · Normal"},
					{"Netflix", "Timeout"},
				}
				var tiles [len(sites)]ui.Rect
				for i, want := range sites {
					tile, ok := tt.AccessByRole(ui.RoleGroup, want.name)
					if !ok || tile.Description != want.result || !tt.HasText(want.result) {
						t.Fatalf("missing %s site check with result %q", want.name, want.result)
					}
					tiles[i] = tile.Bounds
				}
				sameRow := func(a, b float32) bool { return math.Abs(float64(a-b)) < 1 }
				if !sameRow(tiles[0].Y, tiles[1].Y) || !sameRow(tiles[2].Y, tiles[3].Y) || tiles[0].Y+1 >= tiles[2].Y {
					t.Errorf("want two rows of tiles at minimum window width, got %v", tiles)
				}
				tt.Resize(float32(width), float32(height))
				var rowY float32
				for i, want := range sites {
					tile, ok := tt.AccessByRole(ui.RoleGroup, want.name)
					if !ok {
						t.Fatalf("missing %s after resizing", want.name)
					}
					if i == 0 {
						rowY = tile.Bounds.Y
					}
					if !sameRow(tile.Bounds.Y, rowY) {
						t.Errorf("want %s on the first row at default window width", want.name)
					}
				}
			})
		}
	})
	t.Run("glass pair", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.skin.Set(skin)
				app.page.Set(pageGlassPair)
				tt := ui.NewTester(app.view, width, height)
				defer tt.Close()
				if tt.Image() == nil {
					t.Fatal("glass pair page rendered nil image")
				}
				for _, want := range []string{"Drop Morph Dropdown", "Filter", "Sort", "Liquid Fusion Playground", "Share", "Delete"} {
					if !tt.HasText(want) {
						t.Errorf("missing %q on glass pair page", want)
					}
				}
				// Click Filter pill button to open Drop Morph dropdown, then pick Favorites.
				if err := tt.Click("Filter"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(600 * time.Millisecond)
				if !tt.HasText("Filter items") || !tt.HasText("Favorites") {
					t.Fatalf("expected Drop Morph filter dropdown to open, texts=%v", tt.Texts())
				}
				if err := tt.Click("Favorites"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(600 * time.Millisecond)
				if app.glassPair.dropFilterOpen.Peek() {
					t.Error("expected filter dropdown to close after selection")
				}
				if app.glassPair.dropFilterSel.Peek() != 1 {
					t.Errorf("filter selection = %d, want 1 (Favorites)", app.glassPair.dropFilterSel.Peek())
				}
				// Click Sort pill button to open the second Drop Morph dropdown.
				if err := tt.Click("Sort"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(600 * time.Millisecond)
				if !tt.HasText("Sort by") || !tt.HasText("File size") {
					t.Fatalf("expected Drop Morph sort dropdown to open, texts=%v", tt.Texts())
				}
				if err := tt.Click("File size"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(600 * time.Millisecond)
				if app.glassPair.dropSortSel.Peek() != 2 {
					t.Errorf("sort selection = %d, want 2 (File size)", app.glassPair.dropSortSel.Peek())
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
			})
		}
	})
	t.Run("photo card", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.skin.Set(skin)
				app.page.Set(pagePhotoCard)
				tt := ui.NewTester(app.view, width, height)
				if tt.Image() == nil {
					t.Fatal("photo card page rendered nil image")
				}
				for _, want := range []string{"DSC04821.ARW", "RAW", "2 selected"} {
					if !tt.HasText(want) {
						t.Errorf("missing %q on photo card page", want)
					}
				}
				if err := tt.Click("Clear selection"); err != nil {
					t.Fatal(err)
				}
				if !tt.HasText("0 selected") {
					t.Errorf("expected 0 selected after clearing, got %v", tt.Texts())
				}
				if !app.photoCards.lighting.Peek() {
					t.Fatal("expected photo card lighting to default to true")
				}
				if err := tt.Click("Lighting"); err != nil {
					t.Fatal(err)
				}
				if app.photoCards.lighting.Peek() {
					t.Error("clicking Lighting switch did not toggle lighting off")
				}
			})
		}
	})
	t.Run("checkbox", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageCheckbox)
		tt := ui.NewTester(app.view, width, height)
		if _, ok := tt.AccessByRole(ui.RoleCheckBox, "Email notifications"); !ok {
			t.Fatal("missing Email notifications checkbox")
		}
	})
	t.Run("radio", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageRadio)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Starter"); err != nil {
			t.Fatal(err)
		}
		if app.radioVert.Peek() != 0 {
			t.Errorf("clicking Starter set radioVert=%d; want 0", app.radioVert.Peek())
		}
	})
	t.Run("badge", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageBadge)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Online") || !tt.HasText("Go") {
			t.Fatalf("missing badge texts: %v", tt.Texts())
		}
	})
	t.Run("dialog", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageDialog)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Open dialog"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(200 * time.Millisecond)
		if _, ok := tt.AccessByRole(ui.RoleDialog, "Edit profile"); !ok {
			t.Fatal("dialog did not open")
		}
	})
	t.Run("toast", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageToast)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Success toast"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(100 * time.Millisecond)
		if app.toasts.Len() != 1 || !tt.HasText("Build deployed") {
			t.Errorf("toast stack len=%d, hasText=%v", app.toasts.Len(), tt.HasText("Build deployed"))
		}
	})
	t.Run("gauge", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageGauge)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			for _, name := range []string{"Speedometer", "Speed", "Revolutions", "Fuel"} {
				if _, ok := tt.AccessByRole(ui.RoleProgress, name); !ok {
					t.Fatalf("%s: missing %s gauge", skinNames[skin], name)
				}
			}
		}
		app := newDemo()
		app.page.Set(pageGauge)
		tt := ui.NewTester(app.view, width, height)
		scrollToText(tt, "Drag or use the keys")
		info, ok := tt.AccessByRole(ui.RoleSlider, "Throttle")
		if !ok {
			t.Fatal("missing interactive Throttle gauge")
		}
		r := info.Bounds
		tt.ClickAt(ui.Point{X: r.X + r.W/2, Y: r.Y + r.H/2})
		tt.Frame()
		tt.Key(0, ui.KeyEnd)
		tt.Frame()
		if app.gaugeThrottle.Peek() != 100 {
			t.Errorf("End left the throttle at %v; want 100", app.gaugeThrottle.Peek())
		}
		if app.gaugeNote.Peek() == "" {
			t.Error("OnChange did not run for the throttle gauge")
		}
	})
	t.Run("textarea", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageTextArea)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Multiline & character counter") {
			t.Fatalf("missing textarea section: %v", tt.Texts())
		}
	})
	t.Run("menu", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageMenu)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Actions"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(150 * time.Millisecond)
		if !tt.HasText("New file") || !tt.HasText("⌘N") {
			t.Fatalf("menu did not open: %v", tt.Texts())
		}
	})
	t.Run("popover", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pagePopover)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Quick filters"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(150 * time.Millisecond)
		if !app.popoverOpen.Peek() || !tt.HasText("View filters") {
			t.Fatalf("popover did not open: open=%v texts=%v", app.popoverOpen.Peek(), tt.Texts())
		}
	})
	t.Run("accordion", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageAccordion)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Tool calls"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(150 * time.Millisecond)
		if !tt.HasText("read_file(gallery.go), run_command(go test)") {
			t.Fatalf("accordion did not open Tool calls: %v", tt.Texts())
		}
	})
	t.Run("alert", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageAlert)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Deployment succeeded") {
			t.Fatalf("missing alert text: %v", tt.Texts())
		}
	})
	t.Run("avatar", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageAvatar)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("AL") || !tt.HasText("+2") {
			t.Fatalf("missing avatar initials/group: %v", tt.Texts())
		}
	})
	t.Run("skeleton", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageSkeleton)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Card skeleton") || tt.Image() == nil {
			t.Fatalf("skeleton page failed")
		}
	})
	t.Run("breadcrumb", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageBreadcrumb)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("goglass"); err != nil {
			t.Fatal(err)
		}
		if app.crumbDepth.Peek() != 1 {
			t.Errorf("clicking goglass set crumbDepth=%d; want 1", app.crumbDepth.Peek())
		}
	})
	t.Run("separator", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageSeparator)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("OR") || tt.Image() == nil {
			t.Fatalf("separator page failed")
		}
	})
	t.Run("drawer", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageDrawer)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Open right drawer"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(250 * time.Millisecond)
		if !app.drawerRightOpen.Peek() || !tt.HasText("Layer Inspector") {
			t.Fatalf("drawer did not open: open=%v texts=%v", app.drawerRightOpen.Peek(), tt.Texts())
		}
	})
	t.Run("command", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageCommand)
		tt := ui.NewTester(app.view, width, height)
		if err := tt.Click("Open command palette"); err != nil {
			t.Fatal(err)
		}
		tt.Advance(250 * time.Millisecond)
		if !app.cmdOpen.Peek() || !tt.HasText("Go to Overview") {
			t.Fatalf("command palette did not open: open=%v texts=%v", app.cmdOpen.Peek(), tt.Texts())
		}
	})
	t.Run("stepper", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageStepper)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Zoom (step 0.25)") || !tt.HasText("100%") {
			t.Fatalf("stepper page missing content: %v", tt.Texts())
		}
	})
	t.Run("steps", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageSteps)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			for _, want := range []string{"Profile Info", "Experience", "Preferences", "Finish", "Job Types", "Preferred Location"} {
				if !tt.HasText(want) {
					t.Errorf("skin=%s missing text %q", skinNames[skin], want)
				}
			}
			if skin == skinSolid {
				if err := tt.Click("Continue"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(300 * time.Millisecond)
				if app.stepsActive.Peek() != 3 || !tt.HasText("Ready to submit") {
					t.Errorf("clicking Continue did not advance to Finish: active=%d", app.stepsActive.Peek())
				}
			}
		}
	})
	t.Run("route", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageRoute)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			for _, want := range []string{"HK IPLC 01", "Tokyo Exit", "+3", "Build & Test"} {
				if !tt.HasText(want) {
					t.Errorf("skin=%s missing text %q", skinNames[skin], want)
				}
			}
			if skin == skinSolid {
				if err := tt.Click("Tokyo Exit (48 ms)"); err != nil {
					t.Fatal(err)
				}
				if app.routeSelected.Peek() != 2 {
					t.Errorf("clicking Tokyo Exit did not select hop 2: got %d", app.routeSelected.Peek())
				}
			}
		}
	})
	t.Run("table", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageTable)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("api-gateway") || !tt.HasText("No matching clusters in this region") {
			t.Fatalf("table page missing content: %v", tt.Texts())
		}
	})
	t.Run("data browser", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageDataBrowser)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, minWidth, minHeight)
			if _, ok := tt.AccessByRole(ui.RoleMenuButton, "Actions for api-gateway in us-west-2"); !ok {
				t.Errorf("skin=%s missing data browser row actions", skinNames[skin])
			}
			if err := tt.Click("Filter by date"); err != nil {
				t.Fatal(err)
			}
			for _, name := range []string{"Start date", "End date"} {
				if _, ok := tt.AccessByRole(ui.RolePopUpButton, name); !ok {
					t.Errorf("skin=%s missing date picker %q", skinNames[skin], name)
				}
			}
		}
	})
	t.Run("form settings", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageSettingsForm)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, minWidth, minHeight)
			if _, ok := tt.AccessByRole(ui.RoleTextField, "Alert email (required)"); !ok {
				t.Errorf("skin=%s missing labeled settings input", skinNames[skin])
			}
		}
	})
	t.Run("listbox", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageListbox)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			if tt.Image() == nil || !tt.HasText("Singapore 01") || !tt.HasText("DSC04821.ARW") || !tt.HasText("2026-12-18 · Tokyo Dusk") {
				t.Fatalf("skin=%s listbox page missing content", skinNames[skin])
			}
			if skin == skinSolid {
				if err := tt.Click("Singapore 02"); err != nil {
					t.Fatal(err)
				}
				if app.listboxSel.Peek() != 1 {
					t.Fatalf("expected listboxSel=1 after click, got %d", app.listboxSel.Peek())
				}
				if err := tt.Click("Favorite Singapore 02"); err != nil {
					t.Fatal(err)
				}
				if !app.listboxFavs["SG-02"] {
					t.Fatal("expected Favorite Singapore 02 to toggle SG-02 into favorites")
				}
				if app.listboxSel.Peek() != 1 {
					t.Fatalf("toggling favorite should preserve listboxSel=1, got %d", app.listboxSel.Peek())
				}
				tt.Scroll(ui.Point{X: width / 2, Y: height - 40}, 0, 400)
				tt.Frame()
				if err := tt.Click("Mojave_Dunes.HEIC"); err != nil {
					t.Fatal(err)
				}
				if app.listboxPhotoSel.Peek() != 1 {
					t.Fatalf("expected listboxPhotoSel=1 after clicking PhotoCard item, got %d", app.listboxPhotoSel.Peek())
				}
			}
		}
	})
	t.Run("empty", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pageEmpty)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("No deployments yet") || !tt.HasText("Inbox zero") {
			t.Fatalf("empty page missing content: %v", tt.Texts())
		}
	})
	t.Run("pagination", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pagePagination)
		tt := ui.NewTester(app.view, width, height)
		if !tt.HasText("Showing page 4 of 16") {
			t.Fatalf("pagination page missing content: %v", tt.Texts())
		}
	})
	t.Run("capsule", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			app := newDemo()
			app.page.Set(pageCapsule)
			app.skin.Set(skin)
			tt := ui.NewTester(app.view, width, height)
			for _, want := range []string{"Weekly activity", "89%", "67%", "83%", "Auto-tint & tints", "4.2h"} {
				if !tt.HasText(want) {
					t.Errorf("skin=%s missing text %q", skinNames[skin], want)
				}
			}
			if skin == skinSolid {
				if err := tt.Click("-15%"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(900 * time.Millisecond)
				if !tt.HasText("74%") {
					t.Errorf("clicking -15%% did not update 89%% capsule to 74%%")
				}
			}
		}
	})
	for _, tc := range []struct {
		name   string
		page   int
		title  string
		legend string
		action string
		check  func(*demo) bool
	}{
		{"linechart", pageLineChart, "Monthly Revenue vs Cost", "Toggle Revenue", "Smooth", func(app *demo) bool { return !app.lineChartSmooth.Peek() }},
		{"barchart", pageBarChart, "Active Users by Platform", "Toggle Desktop", "Stacked", func(app *demo) bool { return app.barChartMode.Peek() == 1 }},
		{"piechart", pagePieChart, "Cloud Infrastructure Spend", "Toggle Compute", "Rose", func(app *demo) bool { return app.pieChartMode.Peek() == 2 }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
				t.Run(skinNames[skin], func(t *testing.T) {
					app := newDemo()
					app.page.Set(tc.page)
					app.skin.Set(skin)
					tt := ui.NewTester(app.view, width, height)
					tt.SetPreferences(ui.Preferences{ReduceMotion: true})
					if tt.Image() == nil || !tt.HasText(tc.title) {
						t.Fatalf("missing chart %q", tc.title)
					}
					if legend, ok := tt.AccessNamed(tc.legend); !ok || !legend.Checked {
						t.Fatalf("expected %q to start visible", tc.legend)
					}
					if err := tt.Click(tc.legend); err != nil {
						t.Fatal(err)
					}
					if legend, ok := tt.AccessNamed(tc.legend); !ok || legend.Checked {
						t.Fatalf("expected %q to hide its data", tc.legend)
					}
					if err := tt.Click(tc.action); err != nil {
						t.Fatal(err)
					}
					if !tc.check(app) {
						t.Fatalf("%q did not change the chart mode", tc.action)
					}
				})
			}
		})
	}
	t.Run("popup", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.page.Set(pagePopup)
				app.skin.Set(skin)
				tt := ui.NewTester(app.view, width, height)
				if err := tt.Click("Share"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(900 * time.Millisecond)
				if _, ok := tt.AccessByRole(ui.RolePopup, "Share document"); !ok || tt.Image() == nil {
					t.Fatal("Share should open the Liquid Popup panel")
				}
				if err := tt.Click("Copy link"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(600 * time.Millisecond)
				if app.popupShare.Peek() || !tt.HasText("Link copied") {
					t.Fatal("Copy link should dismiss the popup and show a toast")
				}
				if _, visible := tt.AccessByRole(ui.RolePopup, "Share document"); visible {
					t.Fatal("dismissed popup should leave the accessibility tree")
				}
			})
		}
	})
	t.Run("popup groups fusion", func(t *testing.T) {
		for _, skin := range []int{skinSolid, skinLiquid, skinLens} {
			t.Run(skinNames[skin], func(t *testing.T) {
				app := newDemo()
				app.page.Set(pagePopup)
				app.skin.Set(skin)
				tt := ui.NewTester(app.view, width, height)
				scrollToText(tt, "Groups fusion")
				if err := tt.Click("Groups fusion"); err != nil {
					t.Fatal(err)
				}
				tt.Advance(900 * time.Millisecond)
				if !app.popupGroups.Peek() {
					t.Fatal("Groups fusion should open its popup state")
				}
				if _, ok := tt.AccessByRole(ui.RolePopup, "Groups fusion"); !ok || tt.Image() == nil {
					t.Fatal("Groups fusion should open the Liquidum Groups popup")
				}
			})
		}
	})
	t.Run("popup groups toggle", func(t *testing.T) {
		app := newDemo()
		app.page.Set(pagePopup)
		tt := ui.NewTester(app.view, width, height)
		scrollToText(tt, "Liquidum Groups union")
		if err := tt.Click("Liquidum Groups union"); err != nil {
			t.Fatal(err)
		}
		if !app.popupTune.groups.Peek() {
			t.Fatal("the Liquidum Groups union toggle did not reach popupTune")
		}
	})
}

func TestPickerPage(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	if err := tt.Click("Picker"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if app.page.Peek() != pagePicker {
		t.Fatal("Picker navigation failed")
	}
	for _, label := range []string{"Flat rating", "Glass rating", "Flat color tag", "Glass color tag", "View mode"} {
		if _, ok := tt.AccessByRole(ui.RoleRadioGroup, label); !ok {
			t.Fatalf("missing picker %s", label)
		}
	}
	target, ok := tt.AccessByRole(ui.RoleRadio, "3 of 5")
	if !ok {
		t.Fatal("no third star")
	}
	tt.ClickAt(target.Bounds.Center())
	tt.Advance(time.Second)
	if app.picker.rating.Peek() != 3 || !tt.HasText("3 / 5") {
		t.Fatal("glass readout did not follow flat selection")
	}
	icon, ok := tt.AccessByRole(ui.RoleRadio, "Chart")
	if !ok {
		t.Fatal("no custom chart item")
	}
	tt.ClickAt(icon.Bounds.Center())
	app.picker.variant.Set("flat")
	tt.Advance(time.Second)
	if app.picker.view.Peek() != 3 {
		t.Fatal("custom choice not retained")
	}
}

func TestTagBarGallery(t *testing.T) {
	app := newDemo()
	app.page.Set(pageTagBar)
	app.skin.Set(skinLens)
	app.appearance.Set(appearanceDark)
	app.backdrop.Set(backdropMesh)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	tt.SetScale(1)
	tt.Advance(time.Second)
	click := func(s string) {
		t.Helper()
		if err := tt.Click(s); err != nil {
			t.Fatal(err)
		}
		tt.Advance(500 * time.Millisecond)
	}
	if !tt.HasText("6 photos · 64 tags") {
		t.Fatal(tt.Texts())
	}
	click("Merge tags")
	tt.Type("Mist")
	click("Mist")
	click("Preview")
	if !tt.HasText("8 distinct items after merging") {
		t.Fatal(tt.Texts())
	}
	click("Keep Mist")
	click("Confirm merge")
	if !tt.HasText("8 photos · 63 tags") || !tt.HasText("Mist") {
		t.Fatal(tt.Texts())
	}
	click("Undo")
	if !tt.HasText("6 photos · 64 tags") {
		t.Fatal("undo lost associations")
	}
	click("New tag")
	tt.Type("  mist  ")
	click("Save")
	if !tt.HasText("A tag with this name already exists.") || len(app.tags.tags.Peek()) != 64 {
		t.Fatal("duplicate name should not create a new tag")
	}
	click("Cancel")
	click("New tag")
	tt.Type("Test tag")
	click("Save")
	if !tt.HasText("0 photos · 65 tags") {
		t.Fatal(tt.Texts())
	}
	click("Assign photos")
	click("DSC_1426")
	click("Done")
	if !tt.HasText("1 photo · 65 tags") {
		t.Fatal(tt.Texts())
	}
	click("Edit tag")
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Type("Edited tag")
	click("Save")
	if !tt.HasText("Edited tag") {
		t.Fatalf("rename: %v", tt.Texts())
	}
	click("Edit tag")
	click("Delete")
	click("Delete tag")
	if len(app.tags.tags.Peek()) != 64 {
		t.Fatal("tag was not removed")
	}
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

func TestAlbumToolsPages(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	for _, page := range []int{pageTypography, pageTransitions, pageFilmstrip} {
		name := pageNames[page]
		scrollToSidebarItem(t, tt, name)
		tt.Advance(250 * time.Millisecond)
		click(name)
		tt.Advance(500 * time.Millisecond)
		if app.page.Peek() != page || !tt.HasText(pageNotes[page]) {
			t.Fatal(name, app.page.Peek())
		}
		switch page {
		case pageTypography:
			label, ok := tt.AccessByRole(ui.RoleText, "山海之间")
			click("Resize title")
			after, _ := tt.AccessByRole(ui.RoleText, "山海之间")
			if !ok || after.Bounds.H <= label.Bounds.H || !tt.HasText("No edits yet") {
				t.Fatal(label, after)
			}
		case pageTransitions:
			click("Toggle photo")
			tt.Advance(95 * time.Millisecond)
			if err := tt.Focus("Toggle photo"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEscape)
			tt.Advance(300 * time.Millisecond)
			if !tt.HasText("Shared · 0%") {
				t.Fatal(tt.Texts())
			}
			click("Toggle zoom fallback")
			click("Toggle photo")
			tt.Advance(300 * time.Millisecond)
			if !tt.HasText("Fade · 100%") {
				t.Fatal(tt.Texts())
			}
			scrollToText(tt, "Effects")
			click("Toggle effects")
			tt.Advance(80 * time.Millisecond)
			click("Toggle effects")
		case pageFilmstrip:
			scrollDown(tt)
			tt.Advance(300 * time.Millisecond)
			if err := tt.Focus("Lightbox photos"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnd)
			tt.Advance(300 * time.Millisecond)
			if app.filmstrip.active.Peek() != 2399 {
				t.Fatal("chapter changed navigation")
			}
		}
		for _, pref := range []ui.Preferences{{HighContrast: true}, {ReduceTransparency: true}, {ReduceMotion: true}, {}} {
			tt.SetPreferences(pref)
			tt.Frame()
		}
		if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
			t.Fatal(name, tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
		}
	}
}

func TestSFSymbolPage(t *testing.T) {
	app := newDemo()
	app.page.Set(pageIconsView)
	app.iconsTab.Set(0)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()

	tt.Frame()
	if _, ok := tt.Find("Interactive Playground"); !ok {
		t.Fatal("missing Interactive Playground section")
	}
	if _, ok := tt.Find("Rendering Modes"); !ok {
		t.Fatal("missing Rendering Modes section")
	}

	if err := tt.Click("heart.fill"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("40 DIP"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Primary"); err != nil {
		t.Fatal(err)
	}
	scrollToText(tt, "Symbol Effects & Animations")
	if err := tt.Click("Bounce"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Wiggle"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Replace"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleImage, "heart.fill"); !ok {
		t.Fatalf("expected active symbol label heart.fill, got %v", tt.AccessAll())
	}
	if img := tt.Image(); img == nil || img.Bounds().Empty() {
		t.Fatal("empty render on SF Symbols page")
	}

	for _, skin := range []int{skinLiquid, skinLens, skinSolid} {
		app.skin.Set(skin)
		tt.Frame()
	}
	for _, appearance := range []int{appearanceDark, appearanceLight} {
		app.appearance.Set(appearance)
		tt.Frame()
	}

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestPulsoIconPage(t *testing.T) {
	app := newDemo()
	app.page.Set(pageIconsView)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("PulsoIcon"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Interactive Playground"); !ok {
		t.Fatal("missing Interactive Playground section")
	}
	if _, ok := tt.Find("Hover Micro-Animations"); !ok {
		t.Fatal("missing Hover Micro-Animations section")
	}

	if err := tt.Click("Heart"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("28 DIP"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Primary"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Play Once"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Variant: Outline"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()

	if _, ok := tt.AccessByRole(ui.RoleImage, "Heart"); !ok {
		t.Fatalf("expected active PulsoIcon label Heart, got %v", tt.AccessAll())
	}
	if img := tt.Image(); img == nil || img.Bounds().Empty() {
		t.Fatal("empty render on PulsoIcon page")
	}

	for _, skin := range []int{skinLiquid, skinLens, skinSolid} {
		app.skin.Set(skin)
		tt.Frame()
	}
	for _, appearance := range []int{appearanceDark, appearanceLight} {
		app.appearance.Set(appearance)
		tt.Frame()
	}

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestSVGIconTab(t *testing.T) {
	app := newDemo()
	app.page.Set(pageIconsView)
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()

	tt.Frame()
	if err := tt.Click("SVG"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Find("Hover Effects"); !ok {
		t.Fatal("missing Hover Effects section on SVG tab")
	}
	if err := tt.Click("Sun"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Rotate"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Play Once"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(150 * time.Millisecond)
	tt.Frame()

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity issues: untracked=%v ownedWrites=%v staticEffects=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestPhotoLibraryPages(t *testing.T) {
	app := newDemo()
	tt := ui.NewTester(app.view, width, height)
	defer tt.Close()
	tt.SetLocale("en-US")
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(350 * time.Millisecond)
	}
	open := func(page int) {
		t.Helper()
		name := pageNames[page]
		scrollToSidebarItem(t, tt, name)
		tt.Advance(250 * time.Millisecond)
		click(name)
		if app.page.Peek() != page || !tt.HasText(pageNotes[page]) {
			t.Fatal(name, app.page.Peek())
		}
	}
	open(pagePhotoGallery)
	if !tt.HasText("8 / 10,000") {
		t.Fatal(tt.Texts())
	}
	click("Summer")
	if !tt.HasText("2501 / 10,000") {
		t.Fatal(tt.Texts())
	}
	click("Reverse reading")
	if err := tt.Focus("Year review photos"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("2502 / 10,000") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Focus("Year index"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnd)
	tt.Advance(400 * time.Millisecond)
	if !tt.HasText("10000 / 10,000") {
		t.Fatal(tt.Texts())
	}
	click("Empty / restore")
	if !tt.HasText("No photos") {
		t.Fatal(tt.Texts())
	}
	click("Empty / restore")
	if !tt.HasText("10000 / 10,000") {
		t.Fatal("lost position", tt.Texts())
	}
	open(pagePicker)
	scrollToText(tt, "Grouped palette")
	tt.Advance(300 * time.Millisecond)
	click("Change columns")
	if !tt.HasText("#E87A72") {
		t.Fatal("missing hex")
	}
	click("Warm / all")
	if _, ok := tt.AccessByRole(ui.RoleRadio, "竹青"); ok {
		t.Fatal("filter")
	}
	click("琥珀")
	if n, ok := tt.AccessByRole(ui.RoleRadio, "琥珀"); !ok || !n.Checked {
		t.Fatal(n)
	}
	open(pageDatePicker)
	click("Archive date")
	if !tt.HasText("February 2024") {
		t.Fatal(tt.Texts())
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyEnter)
	tt.Advance(300 * time.Millisecond)
	if !tt.HasText("No photos") || !tt.Focused("Archive date") {
		t.Fatal(tt.Texts())
	}
	click("Toggle counts")
	if !tt.HasText("Counts off") {
		t.Fatal(tt.Texts())
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatal(tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
