package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestSurfaceExample(t *testing.T) {
	tt := ui.NewTester(view, width, height)
	defer tt.Close()
	tt.Advance(time.Second)
	check := func(flat, glass bool) {
		t.Helper()
		if tt.HasText("按钮使用 Flat") != flat || tt.HasText("按钮使用 Glass") != glass {
			t.Fatalf("unexpected policy labels, want flat=%t glass=%t", flat, glass)
		}
	}
	click := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(500 * time.Millisecond)
	}
	check(true, true)
	click("Glass 增加一次")
	for _, family := range []string{"Solid", "Liquid", "Lens"} {
		click(family)
		click("Flat")
		check(true, false)
		click("Glass")
		check(false, true)
		click("Auto")
		check(true, true)
		if !tt.HasText("点击次数   1") {
			t.Fatal("lost click count")
		}
	}
	click("Glass 重置")
	if tt.HasText("点击次数   1") {
		t.Fatal("reset did not clear count")
	}
	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactive diagnostics: %v %v %v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
