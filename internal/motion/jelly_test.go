package motion

import (
	"math"
	"testing"
	"time"
)

func TestSlideSpringScalesAndCaps(t *testing.T) {
	short := SlideSpring(0)
	mid := SlideSpring(160)
	far := SlideSpring(600)

	if short.Spring.Duration != 380*time.Millisecond {
		t.Errorf("SlideSpring(0) = %v; want 380ms", short.Spring.Duration)
	}
	if mid.Spring.Duration != 420*time.Millisecond {
		t.Errorf("SlideSpring(160) = %v; want 420ms", mid.Spring.Duration)
	}
	if far.Spring.Duration != 460*time.Millisecond {
		t.Errorf("SlideSpring(600) = %v; want capped 460ms", far.Spring.Duration)
	}
	if short.Spring.Bounce <= 0 || short.Spring.Bounce > 0.25 {
		t.Errorf("SlideSpring(0) bounce = %v; want subtle settle bounce in (0, 0.25]", short.Spring.Bounce)
	}
	if SlideSpring(-160).Spring.Duration != mid.Spring.Duration {
		t.Errorf("SlideSpring(-160) should match SlideSpring(160)")
	}
}

func TestSoftRubberBand(t *testing.T) {
	if got := Soft(0, 10); got != 0 {
		t.Errorf("Soft(0, 10) = %v; want 0", got)
	}
	if got := Soft(10, 0); got != 0 {
		t.Errorf("Soft(10, 0) = %v; want 0", got)
	}
	pos := Soft(100, 10)
	neg := Soft(-100, 10)
	if pos <= 0 || pos >= 10 {
		t.Errorf("Soft(100, 10) = %v; want in (0, 10)", pos)
	}
	if math.Abs(float64(pos+neg)) > 1e-5 {
		t.Errorf("Soft should be odd-symmetric: pos=%v neg=%v", pos, neg)
	}
	if Soft(20, 10) <= Soft(5, 10) {
		t.Errorf("Soft should be monotonically increasing")
	}
}

func TestVelocityDeformAndStretchSize(t *testing.T) {
	s0, l0 := VelocityDeform(0, PaneDeform)
	if s0 != 0 || l0 != 0 {
		t.Errorf("VelocityDeform(0) = (%v, %v); want (0, 0)", s0, l0)
	}

	sPos, lPos := VelocityDeform(2000, PaneDeform)
	if sPos != PaneDeform.StretchMax {
		t.Errorf("high velocity stretch = %v; want capped %v", sPos, PaneDeform.StretchMax)
	}
	if lPos != PaneDeform.LeadMax {
		t.Errorf("high velocity lead = %v; want capped %v", lPos, PaneDeform.LeadMax)
	}

	sNeg, lNeg := VelocityDeform(-2000, PaneDeform)
	if sNeg != PaneDeform.StretchMax || lNeg != -PaneDeform.LeadMax {
		t.Errorf("negative high velocity = (%v, %v); want (%v, %v)", sNeg, lNeg, PaneDeform.StretchMax, -PaneDeform.LeadMax)
	}

	sSw, lSw := VelocityDeform(1000, SwitchDeform)
	if sSw != SwitchDeform.StretchMax || lSw != 0 {
		t.Errorf("SwitchDeform(1000) = (%v, %v); want (%v, 0)", sSw, lSw, SwitchDeform.StretchMax)
	}

	sw, sh := StretchSize(100, 40, 0.2)
	if math.Abs(float64(sw-120)) > 1e-4 {
		t.Errorf("StretchSize width = %v; want 120", sw)
	}
	if sh >= 40 || sh <= 0 {
		t.Errorf("StretchSize height = %v; want compressed in (0, 40)", sh)
	}
}

func TestVelocityShoulder(t *testing.T) {
	for _, spec := range []DeformSpec{PaneDeform, KnobDeform, SwitchDeform, PaginationDeform} {
		speed := spec.StretchMax / spec.StretchFactor
		lo, _ := VelocityDeform(.5*speed, spec)
		mid, _ := VelocityDeform(speed, spec)
		hi, _ := VelocityDeform(2*speed, spec)
		if !(lo < mid && mid < hi && hi == spec.StretchMax) {
			t.Fatalf("stretch should still respond around the former hard cap: %g %g %g", lo, mid, hi)
		}
	}
}
