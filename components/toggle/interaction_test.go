package toggle

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

func TestCatchAndReverseLiveThumb(t *testing.T) {
	on := ui.NewSignal(false)
	var s state
	var el ui.Element
	m := metricsFor(MD)
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(16)).Children(func() {
			c := ui.Current()
			el = ui.ButtonBase().Style(sty.Width(m.width), sty.Height(m.height))
			sw := Switch{Element: el, on: on}
			sw.updateAndPaint(c, theme.Track(c), m, &s)
		})
	}, 160, 80)
	defer tt.Close()
	tt.Advance(time.Second)
	pt := el.Bounds().Center()
	tt.MoveTo(pt)
	tt.Frame()
	if s.hoverS != 1 {
		t.Errorf("quick hover scaled thumb to %v", s.hoverS)
	}
	tt.Advance(150 * time.Millisecond)
	if s.hoverS <= 1 {
		t.Error("missing sustained hover feedback")
	}
	on.Set(true)
	tt.Frame()
	tt.Advance(40 * time.Millisecond)
	before := s.pos
	if before <= 0 || before >= .9 {
		t.Fatalf("expected a moving thumb, got %v", before)
	}
	tt.Press(pt, 0)
	caught := s.pos
	tt.Advance(120 * time.Millisecond)
	if s.pos != caught {
		t.Errorf("thumb escaped grab: %v -> %v", caught, s.pos)
	}
	pt.X -= 6
	tt.MoveTo(pt)
	want := max(0, caught-6/(m.width-2*m.inset-m.knobW))
	if abs(s.pos-want) > .001 {
		t.Errorf("reversal started from wrong offset: got %v, want %v", s.pos, want)
	}
	tt.CancelPress()
	tt.MoveTo(ui.Point{})
	tt.Advance(time.Second)
	if !on.Peek() || s.pos != 1 || s.stretch != 0 || s.bloom != 0 || tt.Timers() != 0 {
		t.Errorf("cancel failed to restore the external state: %+v", s)
	}
	if len(tt.OwnedWrites())+len(tt.StaticEffects())+len(tt.Untracked()) != 0 {
		t.Errorf("reactive diagnostics: %v %v %v", tt.OwnedWrites(), tt.StaticEffects(), tt.Untracked())
	}
}
