package stepper_test

import (
	"fmt"
	"math"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/stepper"
)

func TestIncrementDecrementAndBounds(t *testing.T) {
	val := ui.NewSignal(2.0)
	changes := 0
	var last float64

	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			stepper.New(val, 1, 3, stepper.OnChange(func(v float64) {
				changes++
				last = v
			}))
		})
	}, 400, 120)

	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != 3 || changes != 1 || last != 3 {
		t.Fatalf("expected val=3 changes=1 last=3, got %v %d %v", val.Peek(), changes, last)
	}

	// Clicking Increase again at upper bound should not change value.
	_ = tt.Click("Increase")
	if val.Peek() != 3 || changes != 1 {
		t.Fatalf("expected clamped at 3, got val=%v changes=%d", val.Peek(), changes)
	}

	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val.Peek() != 2 || changes != 2 {
		t.Fatalf("expected val=2 changes=2, got %v %d", val.Peek(), changes)
	}
}

func TestDecimalStepAndFormat(t *testing.T) {
	val := ui.NewSignal(0.1)
	tt := ui.NewTester(func() {
		ui.Row().Style(sty.Padding(20)).Children(func() {
			stepper.New(val, 0, 1, stepper.Step(0.2), stepper.Format(func(v float64) string {
				return fmt.Sprintf("%.0f%%", v*100)
			}))
		})
	}, 400, 120)

	if !tt.HasText("10%") {
		t.Fatalf("expected formatted 10%%: %v", tt.Texts())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if math.Abs(val.Peek()-0.3) > 1e-9 {
		t.Fatalf("expected 0.3 without float drift, got %v", val.Peek())
	}
	if !tt.HasText("30%") {
		t.Fatalf("expected formatted 30%%: %v", tt.Texts())
	}
}

func TestDisabledAndSkins(t *testing.T) {
	val := ui.NewSignal(5.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Padding(16), sty.Gap(8)).Children(func() {
			stepper.New(val, 0, 10, stepper.SM, stepper.Disabled(true), stepper.Solid(true))
			stepper.New(val, 0, 10, stepper.MD, stepper.Liquid(true))
			stepper.New(val, 0, 10, stepper.LG, stepper.Lens(true))
		})
	}, 400, 200)

	if !tt.HasText("5") || tt.Image() == nil {
		t.Fatal("expected stepper rendered")
	}
}

func TestPill(t *testing.T) {
	val := ui.NewSignal(3.0)
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16), sty.Gap(8)).Children(func() {
			stepper.New(val, 0, 10, stepper.MD, stepper.Pill(true), stepper.Solid(true))
			stepper.New(val, 0, 10, stepper.LG, stepper.Pill(true), stepper.Lens(true))
			stepper.New(val, 0, 10, stepper.MD, stepper.Pill(false))
		})
	}, 360, 180)
	if tt.Image() == nil || !tt.HasText("3") {
		t.Fatal("expected pill stepper rendered")
	}
}

func TestFractionalOriginWithIntegerStep(t *testing.T) {
	v := ui.NewSignal(0.5)
	tt := ui.NewTester(func() { stepper.New(v, 0.5, 5.5, stepper.Step(1)) }, 400, 120)
	defer tt.Close()
	if !tt.HasText("0.5") {
		t.Fatalf("expected 0.5, got %v", tt.Texts())
	}
	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if v.Peek() != 1.5 {
		t.Errorf("0.5 + 1 = %v, want 1.5", v.Peek())
	}
}
