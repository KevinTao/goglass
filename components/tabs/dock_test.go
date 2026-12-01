package tabs

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestDockedRadiiSquareTheBorderSide checks that a docked bar squares the
// corners on the border it meets and keeps the others rounded, and that a
// floating bar is rounded on all four.
func TestDockedRadiiSquareTheBorderSide(t *testing.T) {
	const r = 12
	if got := barRadii(Floating, r); got != [4]float32{r, r, r, r} {
		t.Errorf("a floating bar's radii are %v; want all %v", got, r)
	}
	if got := barRadii(Top, r); got != [4]float32{0, 0, r, r} {
		t.Errorf("a top-docked bar's radii are %v; want its upper corners square", got)
	}
	if got := barRadii(Bottom, r); got != [4]float32{r, r, 0, 0} {
		t.Errorf("a bottom-docked bar's radii are %v; want its lower corners square", got)
	}
}

// TestScaleOriginFollowsTheBorder checks that a docked bar grows from the
// border it fuses with, so a press never lifts it off the frame.
func TestScaleOriginFollowsTheBorder(t *testing.T) {
	for side, want := range map[Side]float32{Floating: 0.5, Top: 0, Bottom: 1} {
		if got := scaleOrigin(side); got != want {
			t.Errorf("%v grows from %v; want %v", side, got, want)
		}
	}
}

// bloomState is a three-tab bar pushed to the last tab and held down, without
// the lean a slide gives the pane, so that the bloom reaches the tray's edges.
func bloomState(side Side) (*state, ui.Rect) {
	s, bar := paneState(2)
	s.side, s.stretch, s.lead = side, 0, 0
	return s, bar
}

// TestDockedPaneStopsAtTheBorder checks that a bloomed pane is cut at the
// border its bar fuses with, on whichever side that is.
func TestDockedPaneStopsAtTheBorder(t *testing.T) {
	for _, side := range []Side{Top, Bottom} {
		s, bar := bloomState(side)
		box := paneBox(bar, s)
		switch side {
		case Top:
			if box.Y < bar.Y-0.01 {
				t.Errorf("top docked, the bloomed pane starts at %v, past the border %v", box.Y, bar.Y)
			} else if box.Y > bar.Y+0.01 {
				t.Errorf("top docked, the bloomed pane starts at %v, short of the border %v", box.Y, bar.Y)
			}
		case Bottom:
			if bottom, edge := box.Y+box.H, bar.Y+bar.H; bottom > edge+0.01 {
				t.Errorf("bottom docked, the bloomed pane ends at %v, past the border %v", bottom, edge)
			} else if bottom < edge-0.01 {
				t.Errorf("bottom docked, the bloomed pane ends at %v, short of the border %v", bottom, edge)
			}
		}
	}
}

// TestFloatingPaneStillBloomsPastTheBar checks that docking is what cuts the
// bloom: a floating bar keeps the pane standing past its edge.
func TestFloatingPaneStillBloomsPastTheBar(t *testing.T) {
	s, bar := bloomState(Floating)
	box := paneBox(bar, s)
	if box.Y >= bar.Y {
		t.Errorf("the floating bar's bloomed pane starts at %v, inside the bar's %v", box.Y, bar.Y)
	}
	if bottom, edge := box.Y+box.H, bar.Y+bar.H; bottom <= edge {
		t.Errorf("the floating bar's bloomed pane ends at %v, inside the bar's %v", bottom, edge)
	}
}

// TestFlushDockedSquaresThePaneAtTheBorder checks that only the corners on the
// side where the pane has reached the border are squared.
func TestFlushDockedSquaresThePaneAtTheBorder(t *testing.T) {
	bar := ui.Rect{X: 20, Y: 20, W: 260, H: 32}
	pane := ui.Rect{X: 90, Y: 20, W: 80, H: 36}
	radii := [4]float32{13, 13, 13, 13}
	flushDocked(&radii, pane, bar, Top)
	if radii[0] != 0 || radii[1] != 0 || radii[2] != 13 || radii[3] != 13 {
		t.Errorf("a top-docked pane flush with the border has radii %v; want only its upper corners square", radii)
	}
	radii = [4]float32{13, 13, 13, 13}
	pane.Y = bar.Y + bar.H - pane.H
	flushDocked(&radii, pane, bar, Bottom)
	if radii[0] != 13 || radii[1] != 13 || radii[2] != 0 || radii[3] != 0 {
		t.Errorf("a bottom-docked pane flush with the border has radii %v; want only its lower corners square", radii)
	}
	// A pane inside the bar keeps all four corners.
	radii = [4]float32{13, 13, 13, 13}
	flushDocked(&radii, ui.Rect{X: 90, Y: 26, W: 80, H: 26}, bar, Top)
	if radii != [4]float32{13, 13, 13, 13} {
		t.Errorf("a pane inside the bar has radii %v; want it untouched", radii)
	}
}

// TestSideIsAnOption checks that a Side configures the bar as an Option does,
// including the floating default.
func TestSideIsAnOption(t *testing.T) {
	for _, side := range []Side{Floating, Top, Bottom} {
		cfg := config{}
		side.apply(&cfg)
		if cfg.side != side {
			t.Errorf("%v configured the bar as %v", side, cfg.side)
		}
	}
	if got := Top.String(); got != "top" {
		t.Errorf("Top reads %q; want \"top\"", got)
	}
}
