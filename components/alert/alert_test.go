package alert_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/alert"
)

func TestVariantsActionAndDismiss(t *testing.T) {
	acted, dismissed := false, false
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20), sty.Gap(10)).Children(func() {
			for _, v := range alert.Variants {
				alert.New(v.String()+" alert", v, alert.Description("Details."))
			}
			alert.New("Quota warning",
				alert.Warning,
				alert.Action("Upgrade", func() { acted = true }),
				alert.OnDismiss(func() { dismissed = true }),
			)
		})
	}, 460, 480)
	tt.Advance(150 * time.Millisecond)

	if err := tt.Click("Upgrade"); err != nil {
		t.Fatal(err)
	}
	if err := tt.Click("Dismiss"); err != nil {
		t.Fatal(err)
	}
	if !acted || !dismissed {
		t.Errorf("acted=%v dismissed=%v; want true, true", acted, dismissed)
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []alert.Option
	}{
		{"solid", []alert.Option{alert.Lens(true), alert.Solid(true)}},
		{"liquid", []alert.Option{alert.Liquid(true)}},
		{"lens", []alert.Option{alert.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					alert.New("Heads up", append([]alert.Option{alert.Info, alert.Description("Glass callout.")}, tc.opts...)...).Style(sty.Width(300))
				})
			}, 360, 140)
			tt.Advance(150 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s alert drew nothing", tc.name)
			}
		})
	}
}
