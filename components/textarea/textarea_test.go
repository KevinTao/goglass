package textarea_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/textarea"
)

func TestTypingAndMaxLength(t *testing.T) {
	val := ui.NewSignal("")
	last := ""
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
			textarea.New(val,
				textarea.Name("Notes"),
				textarea.Placeholder("Write a note…"),
				textarea.Rows(3),
				textarea.MaxLength(10),
				textarea.OnChange(func(s string) { last = s }),
			).Style(sty.Width(280))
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
	if len(val.Peek()) > 10 {
		t.Errorf("value %q exceeded MaxLength 10", val.Peek())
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
			v := ui.NewSignal("line 1\nline 2")
			tt := ui.NewTester(func() {
				ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(20)).Children(func() {
					textarea.New(v, append([]textarea.Option{textarea.Name(tc.name)}, tc.opts...)...).Style(sty.Width(240))
				})
			}, 300, 160)
			tt.Advance(150 * time.Millisecond)
			if tt.Image() == nil {
				t.Fatalf("%s textarea drew nothing", tc.name)
			}
		})
	}
}
