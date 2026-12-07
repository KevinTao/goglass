package stepper_test

import (
	"fmt"
	"math"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/stepper"
)

func TestIncrementDecrementAndBounds(t *testing.T) {
	val := 2.0
	changes := 0
	var last float64

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Children(func() {
			stepper.New(c, &val, 1, 3, stepper.OnChange(func(v float64) {
				changes++
				last = v
			}))
		})
	}, 400, 120)

	if err := tt.Click("Increase"); err != nil {
		t.Fatal(err)
	}
	if val != 3 || changes != 1 || last != 3 {
		t.Fatalf("expected val=3 changes=1 last=3, got %v %d %v", val, changes, last)
	}

	// Clicking Increase again at upper bound should not change value.
	_ = tt.Click("Increase")
	if val != 3 || changes != 1 {
		t.Fatalf("expected clamped at 3, got val=%v changes=%d", val, changes)
	}

	if err := tt.Click("Decrease"); err != nil {
		t.Fatal(err)
	}
	if val != 2 || changes != 2 {
		t.Fatalf("expected val=2 changes=2, got %v %d", val, changes)
	}
}

func TestDecimalStepAndFormat(t *testing.T) {
	val := 0.1
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Padding(20).Children(func() {
			stepper.New(c, &val, 0, 1, stepper.Step(0.2), stepper.Format(func(v float64) string {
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
	if math.Abs(val-0.3) > 1e-9 {
		t.Fatalf("expected 0.3 without float drift, got %v", val)
	}
	if !tt.HasText("30%") {
		t.Fatalf("expected formatted 30%%: %v", tt.Texts())
	}
}

func TestDisabledAndSkins(t *testing.T) {
	val := 5.0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Padding(16).Gap(8).Children(func() {
			stepper.New(c, &val, 0, 10, stepper.SM, stepper.Disabled(true), stepper.Solid(true))
			stepper.New(c, &val, 0, 10, stepper.MD, stepper.Liquid(true))
			stepper.New(c, &val, 0, 10, stepper.LG, stepper.Lens(true))
		})
	}, 400, 200)

	if !tt.HasText("5") || tt.Image() == nil {
		t.Fatal("expected stepper rendered")
	}
}

func TestPill(t *testing.T) {
	val := 3.0
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(16).Gap(8).Children(func() {
			stepper.New(c, &val, 0, 10, stepper.MD, stepper.Pill(true), stepper.Solid(true))
			stepper.New(c, &val, 0, 10, stepper.LG, stepper.Pill(true), stepper.Lens(true))
			stepper.New(c, &val, 0, 10, stepper.MD, stepper.Pill(false))
		})
	}, 360, 180)
	if tt.Image() == nil || !tt.HasText("3") {
		t.Fatal("expected pill stepper rendered")
	}
}
