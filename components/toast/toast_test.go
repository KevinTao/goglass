package toast_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/toast"
)

func TestStackShowDismissAndExpire(t *testing.T) {
	var stack toast.Stack
	stack.Push(toast.Item{
		Title:       "Saved",
		Description: "Changes synced.",
		Variant:     toast.Success,
		Duration:    500 * time.Millisecond,
	})
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			toast.Show(&stack, toast.BottomRight)
		})
	}, 480, 300)

	if !tt.HasText("Saved") {
		t.Fatalf("toast not shown: %v", tt.Texts())
	}
	tt.Advance(600 * time.Millisecond)
	if stack.Len() != 0 {
		t.Errorf("toast did not auto-expire after 600ms; len=%d", stack.Len())
	}
}

func TestInlineNewAndAction(t *testing.T) {
	acted, dismissed := false, false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
			toast.New("Build failed",
				toast.Description("Check logs."),
				toast.Destructive,
				toast.Action("Retry", func() { acted = true }),
				toast.OnDismiss(func() { dismissed = true }),
			)
		})
	}, 420, 140)

	if err := tt.Click("Retry"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if !acted || !dismissed {
		t.Errorf("acted=%v dismissed=%v; want true, true", acted, dismissed)
	}
}

func TestPill(t *testing.T) {
	for _, pill := range []bool{true, false} {
		tt := ui.NewTester(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
				toast.New("Saved changes", toast.Success, toast.Pill(pill), toast.Action("Undo", func() {}))
				toast.New("Copied link", toast.Info, toast.Pill(pill), toast.Lens(true))
			})
		}, 420, 180)
		if tt.Image() == nil || !tt.HasText("Saved changes") {
			t.Fatalf("pill=%v: toast did not render cleanly", pill)
		}
	}
}

func TestPushingAnotherToastPreservesDeadline(t *testing.T) {
	for _, action := range []bool{true, false} {
		var stack toast.Stack
		item := toast.Item{Title: "First", Duration: time.Second}
		if action {
			item.ActionLabel = "Undo"
			item.OnAction = func() {}
		}
		stack.Push(item)
		tt := ui.NewTester(func() { toast.Show(&stack) }, 550, 350)
		defer tt.Close()
		tt.Advance(750 * time.Millisecond)
		stack.Push(toast.Item{Title: "Second", Duration: -1})
		tt.Frame()
		tt.Advance(600 * time.Millisecond)
		if stack.Len() != 1 {
			t.Errorf("action=%v after 1.35s len=%v texts=%v", action, stack.Len(), tt.Texts())
		}
	}
}
