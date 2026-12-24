package lifted_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/tabs"
)

// Read the actual rendered text so a stale selection binding or cached
// foreground cannot silently break preview while the pane moves correctly.
func TestPreviewFollowsTheLensBeforeCommit(t *testing.T) {
	for _, kind := range []string{"tabs", "segmented"} {
		t.Run(kind, func(t *testing.T) {
			active := ui.NewSignal(0)
			changes := 0
			role := ui.RoleTab
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Padding(24), sty.Background(sty.RGB(220, 230, 240))).Children(func() {
					if kind == "tabs" {
						tabs.New(active, tabs.Labels("First", "Second", "Third"), tabs.Solid(true), tabs.OnChange(func(int) { changes++ }))
					} else {
						role = ui.RoleRadio
						segmented.New(active, segmented.Labels("First", "Second", "Third"), segmented.Solid(true), segmented.OnSelect(func(int) { changes++ }))
					}
				})
			}, 340, 100)
			defer tt.Close()
			tt.SetScale(2)
			tt.Advance(time.Second)
			bounds := func(name string) ui.Rect {
				item, ok := tt.AccessByRole(role, name)
				if !ok {
					t.Fatal("missing", name)
				}
				return item.Bounds
			}
			ink := func(label string) uint8 {
				r := bounds(label)
				img := tt.Image()
				darkest := uint8(255)
				for y := int(2*r.Y) + 10; y < int(2*(r.Y+r.H))-10; y++ {
					for x := int(2*r.X) + 8; x < int(2*(r.X+r.W))-8; x++ {
						darkest = min(darkest, img.RGBAAt(x, y).R)
					}
				}
				return darkest
			}
			tt.Press(bounds("First").Center(), 0)
			tt.Advance(300 * time.Millisecond)
			for _, label := range []string{"Third", "Second"} {
				tt.MoveTo(bounds(label).Center())
				tt.Advance(350 * time.Millisecond)
				if a, b := ink("First"), ink(label); int(a)-int(b) < 30 || active.Peek() != 0 || changes != 0 {
					t.Fatalf("preview %s: first=%d preview=%d selected=%d changes=%d", label, a, b, active.Peek(), changes)
				}
			}
			tt.CancelPress()
			tt.MoveTo(ui.Point{})
			tt.Advance(time.Second)
			if ink("First") >= ink("Second") || changes != 0 || active.Peek() != 0 {
				t.Fatal("cancel did not restore the committed item")
			}
		})
	}
}

func TestProgrammaticChoiceDoesNotLiftTray(t *testing.T) {
	active := ui.NewSignal(0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(20)).Children(func() {
			tabs.New(active, tabs.Labels("First", "Second"))
		})
	}, 300, 100)
	defer tt.Close()
	width := func() float32 {
		list, ok := tt.AccessByRole(ui.RoleTabList, "Sections")
		if !ok {
			t.Fatal("missing tab list")
		}
		return list.Bounds.W
	}
	tt.Advance(time.Second)
	before := width()
	active.Set(1)
	for range 24 {
		tt.Frame()
		if w := width(); w != before {
			t.Fatalf("selection alone grew the tray from %g to %g", before, w)
		}
	}
}
