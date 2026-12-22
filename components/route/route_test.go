package route_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/route"
	"github.com/kevintao/goglass/liquid"
	"github.com/kevintao/goglass/theme"
)

var sampleIcon = []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2"><circle cx="12" cy="12" r="9"/></svg>`)

func sampleNodes() []route.Node {
	return []route.Node{
		{
			ID:       "local",
			Title:    "Local",
			Subtitle: "Shanghai · Direct",
			Kind:     route.KindOrigin,
			Status:   route.StatusActive,
			Icon:     sampleIcon,
			Tooltip:  "Origin workstation",
		},
		{
			ID:       "entry",
			Title:    "HK IPLC 01",
			Subtitle: "VLESS",
			Badge:    "24 ms",
			Kind:     route.KindHop,
			Status:   route.StatusActive,
			Tooltip:  "Hong Kong IPLC ingress",
		},
		{
			ID:        "exit",
			Title:     "Tokyo Exit",
			Subtitle:  "Shadowsocks",
			Badge:     "48 ms",
			BadgeTint: sty.Oklch(0.55, 0.16, 150),
			Kind:      route.KindTerminal,
			Status:    route.StatusActive,
			Tooltip:   "Tokyo landing node",
		},
	}
}

func TestRenderAndAccessibility(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			route.New(sampleNodes(), route.Name("Proxy Chain"), route.ShowIndex(true))
		})
	}, 640, 160)

	if tt.Image() == nil {
		t.Fatal("expected route to render an image")
	}
	for _, want := range []string{"Local", "Shanghai · Direct", "HK IPLC 01", "24 ms", "Tokyo Exit", "48 ms", "1"} {
		if !tt.HasText(want) {
			t.Errorf("expected text %q in rendered route, got %v", want, tt.Texts())
		}
	}
	if _, ok := tt.AccessByRole(ui.RoleNavigation, "Proxy Chain"); !ok {
		t.Errorf("expected RoleNavigation named Proxy Chain")
	}
	if _, ok := tt.AccessByRole(ui.RoleGroup, "HK IPLC 01 (24 ms)"); !ok {
		t.Errorf("expected non-interactive hop to have RoleGroup")
	}
}

func TestOnSelectAndDisabled(t *testing.T) {
	selected := ui.NewSignal(-1)
	clicks := 0
	nodes := sampleNodes()
	nodes[1].Disabled = true

	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			route.New(nodes,
				route.Selected(selected),
				route.OnSelect(func(i int) {
					selected.Set(i)
					clicks++
				}),
			)
		})
	}, 640, 160)

	if _, ok := tt.AccessByRole(ui.RoleButton, "Local"); !ok {
		t.Fatal("expected enabled origin node to have RoleButton when OnSelect is set")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "HK IPLC 01 (24 ms)"); ok {
		t.Fatal("disabled node should not have RoleButton")
	}
	if err := tt.Click("Tokyo Exit (48 ms)"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 2 || clicks != 1 {
		t.Fatalf("expected selected=2 clicks=1, got selected=%d clicks=%d", selected.Peek(), clicks)
	}
}

func TestVerticalOrientation(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			route.New(sampleNodes(), route.Direction(route.Vertical))
		})
	}, 400, 320)

	a, okA := tt.AccessByRole(ui.RoleGroup, "Local")
	b, okB := tt.AccessByRole(ui.RoleGroup, "HK IPLC 01 (24 ms)")
	cNode, okC := tt.AccessByRole(ui.RoleGroup, "Tokyo Exit (48 ms)")
	if !okA || !okB || !okC {
		t.Fatalf("missing route nodes in accessibility tree")
	}
	if !(a.Bounds.Y < b.Bounds.Y && b.Bounds.Y < cNode.Bounds.Y) {
		t.Errorf("expected vertical stacking (Y0 < Y1 < Y2), got Y=%v, %v, %v", a.Bounds.Y, b.Bounds.Y, cNode.Bounds.Y)
	}
}

func TestAutoOrientationResponsive(t *testing.T) {
	// 2 nodes in narrow container should stay horizontal.
	twoNodes := sampleNodes()[:2]
	ttTwo := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(twoNodes, route.Direction(route.Auto), route.AutoVerticalBelow(460))
		})
	}, 360, 200)
	a2, okA2 := ttTwo.AccessByRole(ui.RoleGroup, "Local")
	b2, okB2 := ttTwo.AccessByRole(ui.RoleGroup, "HK IPLC 01 (24 ms)")
	if !okA2 || !okB2 {
		t.Fatalf("missing 2-node route entries")
	}
	if a2.Bounds.X >= b2.Bounds.X {
		t.Errorf("expected 2 nodes to stay horizontal in narrow container: X0=%v X1=%v", a2.Bounds.X, b2.Bounds.X)
	}

	// 3 nodes in narrow container (< 460) should switch to vertical.
	ttNarrow := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(sampleNodes(), route.Direction(route.Auto), route.AutoVerticalBelow(460))
		})
	}, 360, 320)
	ttNarrow.Advance(30 * time.Millisecond)
	aN, okAN := ttNarrow.AccessByRole(ui.RoleGroup, "Local")
	bN, okBN := ttNarrow.AccessByRole(ui.RoleGroup, "HK IPLC 01 (24 ms)")
	if !okAN || !okBN {
		t.Fatalf("missing narrow 3-node entries")
	}
	if aN.Bounds.Y >= bN.Bounds.Y {
		t.Errorf("expected 3 nodes in narrow container to switch vertical: Y0=%v Y1=%v", aN.Bounds.Y, bN.Bounds.Y)
	}

	// 3 nodes in wide container (>= 460) should stay horizontal.
	ttWide := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(sampleNodes(), route.Direction(route.Auto), route.AutoVerticalBelow(460))
		})
	}, 680, 180)
	aW, okAW := ttWide.AccessByRole(ui.RoleGroup, "Local")
	bW, okBW := ttWide.AccessByRole(ui.RoleGroup, "HK IPLC 01 (24 ms)")
	if !okAW || !okBW {
		t.Fatalf("missing wide 3-node entries")
	}
	if aW.Bounds.X >= bW.Bounds.X {
		t.Errorf("expected 3 nodes in wide container to stay horizontal: X0=%v X1=%v", aW.Bounds.X, bW.Bounds.X)
	}
}

func TestMaxVisibleCollapseAndExpand(t *testing.T) {
	fiveNodes := []route.Node{
		{ID: "n0", Title: "Origin", Kind: route.KindOrigin, Status: route.StatusActive},
		{ID: "n1", Title: "Hop A", Kind: route.KindHop, Status: route.StatusActive},
		{ID: "n2", Title: "Hop B", Kind: route.KindHop, Status: route.StatusWarning},
		{ID: "n3", Title: "Hop C", Kind: route.KindHop, Status: route.StatusActive},
		{ID: "n4", Title: "Exit", Kind: route.KindTerminal, Status: route.StatusActive},
	}

	// With OnExpand callback.
	expanded := false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(fiveNodes,
				route.MaxVisible(2),
				route.OnExpand(func() { expanded = true }),
			)
		})
	}, 640, 160)

	if !tt.HasText("+3") {
		t.Fatalf("expected +3 collapse capsule, got %v", tt.Texts())
	}
	if tt.HasText("Hop B") {
		t.Fatalf("middle hop should be hidden while collapsed")
	}
	if err := tt.Click("Expand 3 hidden hops"); err != nil {
		t.Fatal(err)
	}
	if !expanded {
		t.Fatal("expected OnExpand callback to fire on +3 click")
	}

	// Without OnExpand: expands in place automatically.
	ttAuto := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(fiveNodes, route.MaxVisible(2))
		})
	}, 760, 160)
	if !ttAuto.HasText("+3") {
		t.Fatalf("expected +3 before click, got %v", ttAuto.Texts())
	}
	if err := ttAuto.Click("Expand 3 hidden hops"); err != nil {
		t.Fatal(err)
	}
	if !ttAuto.HasText("Hop B") {
		t.Fatalf("expected hidden hops to appear after in-place expand, got %v", ttAuto.Texts())
	}
}

func TestSkinsSizesEdgesAndStatuses(t *testing.T) {
	nodes := []route.Node{
		{ID: "a", Title: "Client", Kind: route.KindOrigin, Status: route.StatusIdle},
		{ID: "b", Title: "Gateway", Kind: route.KindHop, Status: route.StatusPending},
		{ID: "c", Title: "Worker", Kind: route.KindHop, Status: route.StatusWarning},
		{ID: "d", Title: "Database", Kind: route.KindTerminal, Status: route.StatusError},
	}
	edges := []route.Edge{
		{Label: "gRPC", Status: route.StatusActive},
		{Label: "TLS", Dashed: true},
		{Label: "timeout", Status: route.StatusError},
	}

	skins := []route.Option{
		route.Solid(true),
		route.Liquid(true),
		route.Lens(true),
		route.LiquidWith(liquid.Material{Style: liquid.Clear}),
	}
	for _, s := range route.Sizes {
		for _, sk := range skins {
			tt := ui.NewTester(func() {
				ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
					ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
						route.New(nodes,
							s,
							sk,
							route.Edges(edges),
							route.MinNodeWidth(100),
							route.MaxNodeWidth(200),
							route.Accent(sty.Oklch(0.68, 0.16, 155)),
							route.Animated(true),
						)
					})
				})
			}, 720, 180)
			if tt.Image() == nil {
				t.Fatalf("nil image for size %v", s)
			}
			tt.Advance(100 * time.Millisecond)
		}
	}
}

func TestReducedPreferencesAndEmptyNodes(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(nil)
			route.New(sampleNodes(), route.Lens(true), route.Animated(true))
		})
	}, 640, 180)
	tt.SetPreferences(ui.Preferences{
		ReduceMotion:       true,
		ReduceTransparency: true,
	})
	tt.Advance(20 * time.Millisecond)
	if tt.Image() == nil {
		t.Fatal("expected valid render under ReduceMotion + ReduceTransparency")
	}
}

func TestPressGrowAndDragFollow(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(24)).Children(func() {
			route.New(sampleNodes(), route.OnSelect(func(int) {}))
		})
	}, 640, 160)

	rest, ok := tt.AccessByRole(ui.RoleButton, "HK IPLC 01 (24 ms)")
	if !ok {
		t.Fatal("missing HK IPLC 01 button")
	}
	cx := rest.Bounds.X + rest.Bounds.W/2
	cy := rest.Bounds.Y + rest.Bounds.H/2

	// Press and hold: node should grow (like button), not shrink.
	tt.Press(ui.Point{X: cx, Y: cy}, 0)
	tt.Advance(180 * time.Millisecond)
	pressed, _ := tt.AccessByRole(ui.RoleButton, "HK IPLC 01 (24 ms)")
	if pressed.Bounds.W <= rest.Bounds.W {
		t.Errorf("expected pressed node to grow wider than rest (%v), got %v", rest.Bounds.W, pressed.Bounds.W)
	}

	// Drag to the right: node should follow and deform toward the pointer.
	tt.MoveTo(ui.Point{X: cx + 28, Y: cy})
	tt.Advance(160 * time.Millisecond)
	dragged, _ := tt.AccessByRole(ui.RoleButton, "HK IPLC 01 (24 ms)")
	if dragged.Bounds.X+dragged.Bounds.W/2 <= pressed.Bounds.X+pressed.Bounds.W/2 {
		t.Errorf("expected dragged node center to lean right (> %v), got %v",
			pressed.Bounds.X+pressed.Bounds.W/2, dragged.Bounds.X+dragged.Bounds.W/2)
	}

	tt.Release(ui.Point{X: cx + 28, Y: cy})
	tt.Advance(400 * time.Millisecond)
}

func TestCollapseExpandAnimation(t *testing.T) {
	fiveNodes := []route.Node{
		{ID: "n0", Title: "Origin", Kind: route.KindOrigin, Status: route.StatusActive},
		{ID: "n1", Title: "Hop A", Kind: route.KindHop, Status: route.StatusActive},
		{ID: "n2", Title: "Hop B", Kind: route.KindHop, Status: route.StatusWarning},
		{ID: "n3", Title: "Hop C", Kind: route.KindHop, Status: route.StatusActive},
		{ID: "n4", Title: "Exit", Kind: route.KindTerminal, Status: route.StatusActive},
	}

	maxVis := ui.NewSignal(2)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			route.New(fiveNodes,
				route.SM,
				route.MaxVisible(maxVis),
				route.OnExpand(func() { maxVis.Set(0) }),
				route.Animated(true),
			)
		})
	}, 760, 160)

	// Measure Exit's X position and "+3" vertical center while collapsed.
	exitCollapsed, ok := tt.AccessByRole(ui.RoleGroup, "Exit")
	if !ok {
		t.Fatal("missing Exit node while collapsed")
	}
	colRest, ok := tt.AccessByRole(ui.RoleButton, "Expand 3 hidden hops")
	if !ok {
		t.Fatal("missing +3 button while collapsed")
	}
	colRestCenterY := colRest.Bounds.Y + colRest.Bounds.H/2

	// Trigger expand by clicking "+3".
	if err := tt.Click("Expand 3 hidden hops"); err != nil {
		t.Fatal(err)
	}
	// Early expand frame: "+3" overlay should remain vertically aligned (no jitter).
	tt.Advance(64 * time.Millisecond)
	colMid, ok := tt.AccessByRole(ui.RoleButton, "Expand 3 hidden hops")
	if !ok {
		t.Fatal("missing +3 button in the early expand frame")
	}
	colMidCenterY := colMid.Bounds.Y + colMid.Bounds.H/2
	if diff := colMidCenterY - colRestCenterY; diff > 1.5 || diff < -1.5 {
		t.Errorf("+3 capsule jittered vertically during expand: restCenterY=%v midCenterY=%v", colRestCenterY, colMidCenterY)
	}
	if diff := colMid.Bounds.H - colRest.Bounds.H; diff > 1 || diff < -1 {
		t.Errorf("+3 capsule changed height during expand: rest=%v mid=%v", colRest.Bounds.H, colMid.Bounds.H)
	}
	// Mid-expand animation: Exit should have glided partway right (still moving).
	tt.Advance(16 * time.Millisecond)
	exitMid, ok := tt.AccessByRole(ui.RoleGroup, "Exit")
	if !ok {
		t.Fatal("missing Exit node mid-expand")
	}
	// Settled expanded state: Exit should be further right than mid-expand.
	tt.Advance(600 * time.Millisecond)
	exitExpanded, ok := tt.AccessByRole(ui.RoleGroup, "Exit")
	if !ok {
		t.Fatal("missing Exit node after expand")
	}
	if !(exitCollapsed.Bounds.X < exitMid.Bounds.X && exitMid.Bounds.X < exitExpanded.Bounds.X) {
		t.Errorf("expected smooth animated expansion (X collapsed < mid < expanded), got %v < %v < %v",
			exitCollapsed.Bounds.X, exitMid.Bounds.X, exitExpanded.Bounds.X)
	}

	// Trigger collapse back to MaxVisible(2).
	maxVis.Set(2)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	exitCollapseMid, ok := tt.AccessByRole(ui.RoleGroup, "Exit")
	if !ok {
		t.Fatal("missing Exit node mid-collapse")
	}
	tt.Advance(600 * time.Millisecond)
	exitReCollapsed, ok := tt.AccessByRole(ui.RoleGroup, "Exit")
	if !ok {
		t.Fatal("missing Exit node after re-collapse")
	}
	if !(exitExpanded.Bounds.X > exitCollapseMid.Bounds.X && exitCollapseMid.Bounds.X > exitReCollapsed.Bounds.X) {
		t.Errorf("expected smooth animated collapse (X expanded > mid > collapsed), got %v > %v > %v",
			exitExpanded.Bounds.X, exitCollapseMid.Bounds.X, exitReCollapsed.Bounds.X)
	}
	if !tt.HasText("+3") {
		t.Fatalf("expected +3 capsule after re-collapse, got %v", tt.Texts())
	}
}
