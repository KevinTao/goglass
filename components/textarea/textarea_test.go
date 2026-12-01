package textarea_test

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/textarea"
)

func TestTypingAndMaxLength(t *testing.T) {
	val := ""
	last := ""
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(20).Children(func() {
			textarea.New(c, &val,
				textarea.Name("Notes"),
				textarea.Placeholder("Write a note…"),
				textarea.Rows(3),
				textarea.MaxLength(10),
				textarea.OnChange(func(s string) { last = s }),
			).Width(280)
		})
	}, 340, 180)
	if !tt.HasText("0 / 10") {
		t.Fatalf("expected counter 0 / 10, got %v", tt.Texts())
	}
	if err := tt.Click("Notes"); err != nil {
		t.Fatal(err)
	}
	tt.Type("hello world!")
	tt.Frame()
	if len(val) > 10 {
		t.Errorf("value %q exceeded MaxLength 10", val)
	}
	if last == "" {
		t.Error("OnChange did not run")
	}
}

func TestFaces(t *testing.T) {
	for _, tc := range []struct {
		name string
		opts []textarea.Option
	}{
		{"solid", []textarea.Option{textarea.Lens(true), textarea.Solid(true)}},
		{"liquid", []textarea.Option{textarea.Liquid(true)}},
		{"lens", []textarea.Option{textarea.Lens(true)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := "line 1\nline 2"
			tt := ui.NewTester(func(c *ui.Context) {
				ui.Column(c).Fill().Padding(20).Children(func() {
					textarea.New(c, &v, append([]textarea.Option{textarea.Name(tc.name)}, tc.opts...)...).Width(240)
				})
			}, 300, 160)
			tt.Advance(150 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s textarea drew nothing", tc.name)
			}
		})
	}
}
