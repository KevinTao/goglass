package motion

import (
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestNumericTextRollingAndFormat(t *testing.T) {
	val := ui.NewSignal(99)
	var num Numeric

	tt := ui.NewTester(func() {
		num = NumericText(val.Get,
			NumericFormat(func(v int) string { return fmt.Sprintf("$%d", v) }),
			NumericAnimation(Timed(120*time.Millisecond, ui.Linear)),
		)
	}, 240, 80)
	defer tt.Close()

	if num.Text() != "$99" {
		t.Fatalf("initial text = %q, want $99", num.Text())
	}
	if _, ok := tt.AccessNamed("$99"); !ok {
		t.Fatalf("missing accessible label $99: %v", tt.AccessAll())
	}

	// Cross a digit-width boundary (99 -> 100).
	val.Set(100)
	tt.Advance(50 * time.Millisecond)
	if num.Text() != "$100" {
		t.Fatalf("mid-roll text = %q, want $100", num.Text())
	}
	tt.Advance(150 * time.Millisecond)
	if _, ok := tt.AccessNamed("$100"); !ok {
		t.Fatalf("missing updated accessible label $100: %v", tt.AccessAll())
	}

	// Count down under ReduceMotion settles immediately.
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	val.Set(42)
	tt.Frame()
	if num.Text() != "$42" {
		t.Fatalf("reduced text = %q, want $42", num.Text())
	}

	assertClean(t, tt)
}

func TestNumericColumnsPreservePrefixAndPlaceValue(t *testing.T) {
	for _, tc := range []struct {
		prev, curr string
		want       []numericGlyph
	}{
		{"¥99", "¥100", []numericGlyph{{"¥", "¥"}, {"", "1"}, {"9", "0"}, {"9", "0"}}},
		{"￥1,001", "￥101", []numericGlyph{{"￥", "￥"}, {"0", "1"}, {"0", "0"}, {"1", "1"}}},
		{"9%", "19%", []numericGlyph{{"", "1"}, {"9", "9"}, {"%", "%"}}},
		{"-42", "42", []numericGlyph{{"4", "4"}, {"2", "2"}}},
	} {
		s := numericColumns(tc.prev, tc.curr, 1)
		if !slices.Equal(s.glyphs, tc.want) {
			t.Errorf("%s -> %s got %v want %v", tc.prev, tc.curr, s.glyphs, tc.want)
		}
	}
}

func TestNumericReversalKeepsGlyphPositions(t *testing.T) {
	value := ui.NewSignal(12)
	tt := ui.NewTester(func() {
		NumericText(value.Get, NumericAnimation(Timed(320*time.Millisecond, ui.Linear)), NumericTravel(20))
	}, 240, 100)
	defer tt.Close()
	tt.Frame()
	value.Set(13)
	tt.Advance(100 * time.Millisecond)
	before, ok := tt.Find("2")
	if !ok {
		t.Fatal("outgoing digit missing")
	}
	value.Set(12)
	tt.Frame()
	after, ok := tt.Find("2")
	if !ok || math.Abs(float64(before.Y-after.Y)) > 2 {
		t.Fatalf("digit jumped when direction reversed, before=%v after=%v", before, after)
	}
	tt.Advance(400 * time.Millisecond)
	if _, ok := tt.Find("3"); ok {
		t.Fatal("outgoing digit still mounted")
	}
	assertClean(t, tt)
}
