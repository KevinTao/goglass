package accordion_test

import (
	"bytes"
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
)

func TestKeyboardFocusAndReducedMotion(t *testing.T) {
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		accordion.New([]accordion.Item{{Title: "Header", Open: open,
			Body: func() { ui.Text("Body text") },
		}}).Style(sty.Width(220))
	}, 320, 240)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	before := bytes.Clone(tt.Image().Pix)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Header") || bytes.Equal(before, tt.Image().Pix) {
		t.Fatal("keyboard focus should draw a visible ring on the accordion header")
	}
	tt.Key(0, ui.KeyEnter)
	start, ok := tt.Find("Body text")
	if !open.Peek() || !ok {
		t.Fatal("Enter should open the focused header")
	}
	tt.Advance(300 * time.Millisecond)
	end, ok := tt.Find("Body text")
	if !ok || start.Y != end.Y {
		t.Fatalf("reduced motion should keep the expanded content in place, y changed from %v to %v", start.Y, end.Y)
	}
}

func TestSingleAndMultipleToggle(t *testing.T) {
	toggled := -1
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			accordion.New([]accordion.Item{
				{Title: "First", DefaultOpen: true, Body: func() { ui.Text("Body 1") }},
				{Title: "Second", Badge: "2", Body: func() { ui.Text("Body 2") }},
			}, accordion.OnToggle(func(i int, open bool) { toggled = i })).Style(sty.Width(320))
		})
	}, 380, 240)
	if !tt.HasText("Body 1") || tt.HasText("Body 2") {
		t.Fatalf("initial state wrong: %v", tt.Texts())
	}
	if err := tt.Click("Second"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(200 * time.Millisecond)
	if toggled != 1 || tt.HasText("Body 1") || !tt.HasText("Body 2") {
		t.Errorf("after clicking Second: toggled=%d texts=%v", toggled, tt.Texts())
	}
}

func TestFacesAndMultiple(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []accordion.Option
	}{
		{"solid", []accordion.Option{accordion.Lens(true), accordion.Solid(true)}},
		{"liquid", []accordion.Option{accordion.Liquid(true)}},
		{"lens", []accordion.Option{accordion.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					opts := append([]accordion.Option{accordion.Multiple(true), accordion.Small(true)}, tc.opts...)
					accordion.New([]accordion.Item{
						{Title: "A", DefaultOpen: true, Body: func() { ui.Text("Content A") }},
						{Title: "B", DefaultOpen: true, Body: func() { ui.Text("Content B") }},
					}, opts...).Style(sty.Width(260))
				})
			}, 320, 220)
			tt.Advance(150 * time.Millisecond)
			if !tt.HasText("Content A") || !tt.HasText("Content B") || tt.Image() == nil {
				t.Fatalf("%s accordion failed", tc.name)
			}
		})
	}
}

func TestRemovingOpenSignalDetachesController(t *testing.T) {
	old := ui.NewSignal(false)
	var a accordion.Accordion
	tt := ui.NewTester(func() {
		a = accordion.New([]accordion.Item{{Title: "One", Open: old}}, accordion.ItemIDs([]string{"A"}))
	}, 420, 260)
	defer tt.Close()
	a.SetItems([]accordion.Item{{Title: "Two"}}, []string{"A"})
	tt.Frame()
	if err := tt.Click("Two"); err != nil {
		t.Fatal(err)
	}
	if old.Peek() {
		t.Errorf("writes to detached external signal")
	}
}
