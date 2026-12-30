package page

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/motion"
)

func assertClean(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) > 0 {
		t.Fatalf("reactive hygiene violations: untracked=%v owned=%v static=%v",
			tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}

func TestNavigationStackPushPopAndAccessibility(t *testing.T) {
	ctrl := NewStack("root")
	live := map[string]int{}

	tt := ui.NewTester(func() {
		NavigationStack(ctrl, func(route string) {
			live[route]++
			ui.OnCleanup(func() { live[route]-- })
			ui.ButtonBase().Label(route).Style(sty.Width(160), sty.Height(40))
		},
			NavPushAnimation(motion.Timed(120*time.Millisecond, ui.Linear)),
			NavPopAnimation(motion.Timed(100*time.Millisecond, ui.Linear)),
		)
	}, 360, 240)
	defer tt.Close()

	if ctrl.Depth() != 1 || ctrl.CanPop() || ctrl.Top() != "root" || live["root"] != 1 {
		t.Fatalf("initial: depth=%d canPop=%v top=%q live=%v", ctrl.Depth(), ctrl.CanPop(), ctrl.Top(), live)
	}
	if _, ok := tt.AccessNamed("root"); !ok {
		t.Fatalf("root missing from accessibility")
	}

	// Push detail page: root stays mounted underneath (for parallax) but hidden from a11y.
	ctrl.Push("detail")
	tt.Advance(60 * time.Millisecond)
	if ctrl.Depth() != 2 || !ctrl.CanPop() || ctrl.Top() != "detail" || live["detail"] != 1 {
		t.Fatalf("after push: depth=%d top=%q live=%v", ctrl.Depth(), ctrl.Top(), live)
	}
	if _, ok := tt.AccessNamed("root"); ok {
		t.Fatalf("covered root should be hidden from accessibility")
	}
	if _, ok := tt.AccessNamed("detail"); !ok {
		t.Fatalf("active detail page missing from accessibility")
	}

	tt.Advance(120 * time.Millisecond)

	// Push a third page then PopToRoot.
	ctrl.Push("settings")
	tt.Advance(160 * time.Millisecond)
	if ctrl.Depth() != 3 || ctrl.Top() != "settings" {
		t.Fatalf("after second push: depth=%d top=%q", ctrl.Depth(), ctrl.Top())
	}

	ctrl.PopToRoot()
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if ctrl.Depth() != 1 || ctrl.Top() != "root" || live["detail"] != 0 || live["settings"] != 0 || live["root"] != 1 {
		t.Fatalf("after PopToRoot: depth=%d top=%q live=%v", ctrl.Depth(), ctrl.Top(), live)
	}
	if _, ok := tt.AccessNamed("root"); !ok {
		t.Fatalf("root accessibility should be restored after pop")
	}

	// ReduceMotion push/pop settles immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	ctrl.Push("reduced")
	tt.Frame()
	if live["reduced"] != 1 || ctrl.Top() != "reduced" {
		t.Fatalf("reduced push: top=%q live=%v", ctrl.Top(), live)
	}
	ctrl.Pop()
	tt.Frame()
	tt.Frame()
	if live["reduced"] != 0 || ctrl.Top() != "root" {
		t.Fatalf("reduced pop: top=%q live=%v", ctrl.Top(), live)
	}

	assertClean(t, tt)
}

func TestSheetDetentsDismissAndAccessibility(t *testing.T) {
	open := ui.NewSignal(false)
	detent := ui.NewSignal(0)
	sheetLive := 0
	var detentEvents []int

	tt := ui.NewTester(func() {
		Sheet(open,
			func() {
				ui.ButtonBase().Label("BackgroundAction").Style(sty.Width(160), sty.Height(40))
			},
			func() {
				sheetLive++
				ui.OnCleanup(func() { sheetLive-- })
				ui.ButtonBase().Label("SheetAction").Style(sty.Width(160), sty.Height(40))
			},
			SheetDetents(0.45, 0.90),
			SheetDetentSignal(detent),
			SheetAnimation(motion.Timed(120*time.Millisecond, ui.Linear)),
			SheetOnDetentChange(func(i int) { detentEvents = append(detentEvents, i) }),
		)
	}, 360, 480)
	defer tt.Close()

	if sheetLive != 0 {
		t.Fatalf("sheet should not be mounted initially, live=%d", sheetLive)
	}
	if _, ok := tt.AccessNamed("BackgroundAction"); !ok {
		t.Fatalf("background action should be accessible when closed")
	}

	// Open sheet -> background becomes inert/hidden, sheet becomes accessible.
	open.Set(true)
	tt.Advance(180 * time.Millisecond)
	if sheetLive != 1 {
		t.Fatalf("sheet should be mounted when open, live=%d", sheetLive)
	}
	if _, ok := tt.AccessNamed("BackgroundAction"); ok {
		t.Fatalf("background should be hidden from accessibility while sheet is open")
	}
	if _, ok := tt.AccessNamed("SheetAction"); !ok {
		t.Fatalf("sheet action missing from accessibility")
	}

	// Switch detent programmatically 0 -> 1.
	detent.Set(1)
	tt.Advance(180 * time.Millisecond)
	if len(detentEvents) != 1 || detentEvents[0] != 1 {
		t.Fatalf("detentEvents = %v, want [1]", detentEvents)
	}

	// Escape key dismisses sheet when dismissible.
	tt.Focus("SheetAction")
	tt.Key(0, ui.KeyEscape)
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if open.Peek() || sheetLive != 0 {
		t.Fatalf("after Escape: open=%v sheetLive=%d", open.Peek(), sheetLive)
	}
	if _, ok := tt.AccessNamed("BackgroundAction"); !ok {
		t.Fatalf("background accessibility should be restored after dismiss")
	}

	assertClean(t, tt)
}

func TestNavigationInteractivePopKeepsPage(t *testing.T) {
	ctrl := NewStack("root")
	var root, detail ui.Element
	builds := 0
	tt := ui.NewTester(func() {
		NavigationStack(ctrl, func(route string) {
			if route == "root" {
				root = ui.Box().Style(sty.Width(40), sty.Height(40))
			} else {
				builds++
				detail = ui.Box().Style(sty.Width(40), sty.Height(40))
			}
		})
	}, 360, 480)
	defer tt.Close()
	ctrl.Push("detail")
	tt.Advance(time.Second)
	if x := root.Bounds().X; x < -109 || x > -107 {
		t.Errorf("covered root should shift by 30%% of width, x=%v", x)
	}
	start, end := ui.Point{X: 10, Y: 120}, ui.Point{X: 250, Y: 120}
	tt.Press(start, 0)
	tt.MoveTo(end)
	if x := detail.Bounds().X; x < 230 || x > 250 {
		t.Fatalf("expected page under pointer, x=%v", x)
	}
	if x := root.Bounds().X; x < -37 || x > -35 {
		t.Errorf("root parallax should track the drag, x=%v", x)
	}
	tt.CancelPress()
	tt.Advance(time.Second)
	if ctrl.Top() != "detail" || detail.Bounds().X != 0 {
		t.Errorf("canceled gesture popped page, top=%s x=%v", ctrl.Top(), detail.Bounds().X)
		return
	}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Advance(200 * time.Millisecond)
	tt.Release(end)
	if ctrl.Top() != "root" || builds != 1 || !detail.Valid() {
		t.Fatalf("pop must retain outgoing page, top=%s builds=%d live=%v", ctrl.Top(), builds, detail.Valid())
	}
	tt.Advance(time.Second)
	if detail.Valid() {
		t.Fatal("outgoing page never removed")
	}
	assertClean(t, tt)
}

func TestNavigationPopDuringPush(t *testing.T) {
	ctrl := NewStack(0)
	builds := 0
	var detail ui.Element
	tt := ui.NewTester(func() {
		NavigationStack(ctrl, func(route int) {
			if route == 1 {
				builds++
				detail = ui.Box().Style(sty.Width(80), sty.Height(50))
			}
		}, NavPushAnimation(motion.Timed(240*time.Millisecond, ui.Linear)))
	}, 360, 480)
	defer tt.Close()
	ctrl.Push(1)
	tt.Advance(100 * time.Millisecond)
	ctrl.Pop()
	tt.Frame()
	if builds != 1 || !detail.Valid() {
		t.Fatalf("reconstructed page during pop, builds=%d live=%v", builds, detail.Valid())
	}
	tt.Advance(time.Second)
	if detail.Valid() {
		t.Fatal("page never disposed")
	}
	assertClean(t, tt)
}

func TestSheetDragAndReducedDetents(t *testing.T) {
	open, idx := ui.NewSignal(true), ui.NewSignal(0)
	var action ui.Element
	var events []int
	tt := ui.NewTester(func() {
		Sheet(open, nil, func() { action = ui.ButtonBase().Label("action").Style(sty.Width(100), sty.Height(40)) },
			SheetDetents(.5, .9), SheetDetentSignal(idx), SheetOnDetentChange(func(i int) { events = append(events, i) }))
	}, 360, 480)
	defer tt.Close()
	initial := action.Bounds().Y
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if y := action.Bounds().Y; y != initial {
		t.Errorf("ReduceMotion moved resting panel from %v to %v", initial, y)
	}
	tt.SetPreferences(ui.Preferences{})
	tt.Frame()
	start, end := ui.Point{X: 140, Y: 250}, ui.Point{X: 140, Y: 58}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.CancelPress()
	tt.Advance(time.Second)
	if idx.Peek() != 0 || len(events) != 0 || action.Bounds().Y != initial {
		t.Fatalf("cancel changed detent, idx=%d events=%v y=%v", idx.Peek(), events, action.Bounds().Y)
	}
	tt.Press(start, 0)
	tt.MoveTo(end)
	tt.Release(end)
	tt.Advance(time.Second)
	if idx.Peek() != 1 || len(events) != 1 || events[0] != 1 {
		t.Fatalf("dragged detent idx=%d events=%v", idx.Peek(), events)
	}
	tt.Press(end, 0)
	tt.MoveTo(start)
	open.Set(false)
	tt.Frame()
	if _, ok := tt.AccessNamed("action"); ok {
		t.Error("closing sheet remains accessible")
	}
	tt.Release(start)
	tt.Advance(time.Second)
	if action.Valid() || open.Peek() {
		t.Fatal("programmatic close during drag did not dismiss")
	}
	assertClean(t, tt)
}
