package chart_test

import (
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"

	"github.com/kevintao/goglass/internal/chart"
)

func TestComputeScaleBasic(t *testing.T) {
	s := chart.ComputeScale(12, 87, 5, true, false, false, 0, 0)
	if s.Min != 0 {
		t.Fatalf("expected Min=0 with includeZero, got %v", s.Min)
	}
	if s.Max < 87 {
		t.Fatalf("expected Max>=87, got %v", s.Max)
	}
	if len(s.Ticks) < 2 {
		t.Fatalf("expected multiple ticks, got %v", s.Ticks)
	}
	if norm := s.Norm(s.Min); norm != 0 {
		t.Fatalf("expected Norm(Min)=0, got %v", norm)
	}
	if norm := s.Norm(s.Max); math.Abs(float64(norm-1)) > 1e-5 {
		t.Fatalf("expected Norm(Max)=1, got %v", norm)
	}
}

func TestComputeScaleEdgeCases(t *testing.T) {
	// All zeros
	s0 := chart.ComputeScale(0, 0, 5, true, false, false, 0, 0)
	if s0.Max <= s0.Min {
		t.Fatalf("expected positive span for all-zero data, got [%v, %v]", s0.Min, s0.Max)
	}

	// Negative values
	sn := chart.ComputeScale(-45, -10, 5, true, false, false, 0, 0)
	if sn.Max != 0 || sn.Min > -45 {
		t.Fatalf("expected negative scale covering [-45, 0], got [%v, %v]", sn.Min, sn.Max)
	}

	// Fixed min and max
	sf := chart.ComputeScale(10, 20, 5, false, true, true, 0, 100)
	if sf.Min != 0 || sf.Max != 100 || len(sf.Ticks) != 5 {
		t.Fatalf("expected fixed [0, 100] with 5 ticks, got %+v", sf)
	}

	// NaN fallback
	snan := chart.ComputeScale(math.NaN(), math.NaN(), 5, true, false, false, 0, 0)
	if snan.Max <= snan.Min {
		t.Fatalf("expected valid fallback scale for NaN, got %+v", snan)
	}
}

func TestFormatNumber(t *testing.T) {
	cases := []struct {
		in   float64
		want string
	}{
		{0, "0"},
		{math.Copysign(0, -1), "0"},
		{42, "42"},
		{12.5, "12.5"},
		{12500, "12.5k"},
		{2_500_000, "2.5M"},
		{1_000_000_000, "1B"},
		{math.NaN(), "—"},
	}
	for _, tc := range cases {
		if got := chart.FormatNumber(tc.in); got != tc.want {
			t.Errorf("FormatNumber(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestSeriesColor(t *testing.T) {
	custom := sty.RGB(255, 0, 0)
	if got := chart.SeriesColor(custom, nil, 0, false); got != custom {
		t.Fatalf("expected explicit color, got %v", got)
	}
	c0 := chart.SeriesColor(sty.Color{}, nil, 0, false)
	c1 := chart.SeriesColor(sty.Color{}, nil, 1, false)
	if c0 == c1 || c0.A == 0 || c1.A == 0 {
		t.Fatalf("expected distinct non-transparent palette colors, got %v and %v", c0, c1)
	}
}
