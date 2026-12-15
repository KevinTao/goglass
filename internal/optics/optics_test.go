package optics

import (
	"math"
	"testing"
)

func TestResolveDispersionSemantics(t *testing.T) {
	if v, r := ResolveDispersion(-1, true); v != 0 || r != "disabled (<0)" {
		t.Errorf("negative dispersion = (%v, %q); want (0, disabled (<0))", v, r)
	}
	if v, r := ResolveDispersion(0, true); v != 0.40 || r != "default (clear)" {
		t.Errorf("zero clear dispersion = (%v, %q); want (0.40, default (clear))", v, r)
	}
	if v, r := ResolveDispersion(0, false); v != 0.32 || r != "default (regular)" {
		t.Errorf("zero regular dispersion = (%v, %q); want (0.32, default (regular))", v, r)
	}
	if v, r := ResolveDispersion(0.75, false); v != 0.75 || r != "requested" {
		t.Errorf("explicit dispersion = (%v, %q); want (0.75, requested)", v, r)
	}
	if v, r := ResolveDispersion(1.8, true); v != 1 || r != "clamped to 1.0" {
		t.Errorf("overflow dispersion = (%v, %q); want (1, clamped to 1.0)", v, r)
	}
}

func TestBaseRimAndLight(t *testing.T) {
	if rim, shade := BaseRim(false, false); rim != 0 || shade != 0 {
		t.Errorf("BaseRim(false, false) = (%v, %v); want (0, 0)", rim, shade)
	}
	if rim, shade := BaseRim(true, false); rim != 0.55 || shade != 0.30 {
		t.Errorf("BaseRim(true, false) = (%v, %v); want (0.55, 0.30)", rim, shade)
	}
	if rim, shade := BaseRim(true, true); rim != 0.36 || shade != 0.24 {
		t.Errorf("BaseRim(true, true) = (%v, %v); want (0.36, 0.24)", rim, shade)
	}
	if lx, ly := ResolveLight(0, 0); lx != 0 || ly != -1 {
		t.Errorf("ResolveLight(0, 0) = (%v, %v); want (0, -1)", lx, ly)
	}
	lx, ly := ResolveLight(0, 0.5)
	if math.Abs(float64(lx-ly)) > 1e-5 || lx >= 0 {
		t.Errorf("ResolveLight(0, 0.5) = (%v, %v); want -135 deg unit vector", lx, ly)
	}
}
