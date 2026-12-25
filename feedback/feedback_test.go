package feedback

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestPolicyInheritanceCeilingAndAccessibility(t *testing.T) {
	base := ui.NewSignal(Policy{Hover: Medium, Accent: Weak})
	over := With(base.Get, Policy{Hover: Strong})

	// Inherits Accent=Weak, overrides Hover=Strong.
	p := over()
	if p.Hover != Strong || p.Accent != Weak {
		t.Fatalf("merged policy = %+v; want Hover=Strong Accent=Weak", p)
	}

	// Region ceiling clamps Strong down to Medium.
	r := Resolve(p, Medium, Medium, true, ui.Preferences{})
	if r.Hover != Medium || r.Gain != 0.35 || r.Static {
		t.Fatalf("resolved = %+v; want Hover=Medium Gain=0.35 Static=false", r)
	}

	// Disallowed region forces Hover=None while preserving Accent gain.
	rDis := Resolve(p, Strong, Strong, false, ui.Preferences{})
	if rDis.Hover != None {
		t.Fatalf("disallowed hover = %v; want None", rDis.Hover)
	}

	// ReduceMotion zeroes gain and clamps hover to Weak + Static.
	rRM := Resolve(Policy{Hover: Strong, Accent: Strong}, Strong, Strong, true, ui.Preferences{ReduceMotion: true})
	if rRM.Hover != Weak || rRM.Gain != 0 || !rRM.Static {
		t.Fatalf("ReduceMotion = %+v; want Hover=Weak Gain=0 Static=true", rRM)
	}

	// HighContrast / ReduceTransparency forces Static + <= Weak.
	rHC := Resolve(Policy{Hover: Strong, Accent: Strong}, Strong, Strong, true, ui.Preferences{HighContrast: true})
	if rHC.Hover != Weak || !rHC.Static || rHC.Gain != 1 {
		t.Fatalf("HighContrast = %+v; want Hover=Weak Static=true Gain=1", rHC)
	}
}

func TestPaintFadeAxisAndOutlineScale(t *testing.T) {
	strong := Resolve(Policy{Hover: Strong, Accent: Strong}, Strong, Strong, true, ui.Preferences{})
	pt := strong.Paint(1, true)
	if pt.Fill != 0.35 || pt.Peak != 0.24 || pt.Ink != 0 {
		t.Fatalf("Strong Paint = %+v; want Fill=0.35 Peak=0.24 Ink=0", pt)
	}
	if strong.Fade(true, false).Duration != 100*time.Millisecond || strong.Fade(false, false).Duration != 150*time.Millisecond {
		t.Fatalf("unexpected Strong fade durations: enter=%v exit=%v", strong.Fade(true, false).Duration, strong.Fade(false, false).Duration)
	}
	if strong.Fade(true, true).Duration != 80*time.Millisecond || strong.Fade(false, true).Duration != 100*time.Millisecond {
		t.Fatalf("unexpected dense fade durations")
	}

	weak := Resolve(Policy{Hover: Weak, Accent: Weak}, Strong, Strong, true, ui.Preferences{})
	pw := weak.Paint(1, true)
	if pw.Ink != 0.65 || pw.Fill != 0 || pw.Peak != 0 {
		t.Fatalf("Weak Paint = %+v; want Ink=0.65 Fill=0 Peak=0", pw)
	}

	if got := strong.Axis(1.015, 1.04, true, false); got != 1.015 {
		t.Fatalf("ready hover Axis = %v; want 1.015", got)
	}
	if got := weak.Axis(1.015, 1.04, true, true); got < 1.013 || got > 1.015 {
		t.Fatalf("weak accent pressed Axis = %v; want ~1.014", got)
	}
	if got := OutlineScale(120, 0.015, 2); got < 1.0149 || got > 1.0151 {
		t.Fatalf("OutlineScale(120,0.015,2) = %v; want 1.015", got)
	}
	if got := OutlineScale(400, 0.05, 1); got > 1.0051 {
		t.Fatalf("OutlineScale clearance cap failed: %v", got)
	}

	edge, focus, invalid := sty.RGB(100, 100, 100), sty.RGB(0, 120, 255), sty.RGB(255, 0, 0)
	if got := FieldInk(edge, focus, invalid, true, true, true, 1); got != invalid {
		t.Fatalf("invalid FieldInk = %v; want invalid", got)
	}
	if got := FieldInk(edge, focus, invalid, false, true, true, 1); got != focus {
		t.Fatalf("focused FieldInk = %v; want focus", got)
	}
	if got := FieldInk(edge, focus, invalid, false, false, false, 1); got != edge {
		t.Fatalf("non-editable FieldInk = %v; want edge", got)
	}
}
