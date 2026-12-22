package toolbar_test

import (
	"slices"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/toolbar"
)

var dotIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 12 12"><circle cx="6" cy="6" r="3" fill="currentColor"/></svg>`))

func TestToolbarKeyboardAndOverflow(t *testing.T) {
	var commands []string
	run := func(label string) func() { return func() { commands = append(commands, label) } }
	actions := []toolbar.Action{
		{ID: "open", Label: "Open", OnClick: run("open")},
		{ID: "info", Label: "Details", Icon: dotIcon, IconOnly: true, OnClick: run("info")},
		{ID: "remove", Label: "Remove service", Disabled: true, OnClick: run("remove")},
	}
	tt := ui.NewTester(func() {
		ui.Column().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Button("Before")
			toolbar.New(actions, toolbar.Name("Service actions")).Style(sty.Width(sty.Fill))
			ui.Button("After")
		})
	}, 420, 150)

	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Service actions"); !ok {
		t.Fatal("toolbar name or role missing")
	}
	tt.Key(0, ui.KeyTab)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("Open") {
		t.Fatal("Tab did not enter the action group")
	}
	tt.Key(0, ui.KeyRight)
	if !tt.Focused("Details") {
		t.Fatal("Right did not focus the named icon button")
	}
	tt.Key(0, ui.KeyHome)
	if !tt.Focused("Open") {
		t.Fatal("Home did not focus the first action")
	}
	tt.Key(0, ui.KeyEnd)
	if !tt.Focused("Details") {
		t.Fatal("End should skip the disabled action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyTab)
	if !tt.Focused("After") || !slices.Equal(commands, []string{"info"}) {
		t.Fatalf("toolbar should be one Tab stop and execute once. Commands: %v", commands)
	}

	tt.Resize(float32(124), float32(150))
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	items := tt.Menu()
	if !slices.Equal(items, []string{"Details", "Remove service"}) {
		t.Fatalf("unexpected overflow items: %v", items)
	}
	if _, visible := tt.AccessByRole(ui.RoleButton, "Details"); visible {
		t.Fatal("icon action is exposed in the toolbar and the overflow menu")
	}
	if err := tt.ChooseMenuItem("Remove service"); err == nil {
		t.Fatal("disabled overflow action was selectable")
	}
	if err := tt.ChooseMenuItem("Details"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !slices.Equal(commands, []string{"info", "info"}) {
		t.Fatalf("overflow should run the same action once: %v", commands)
	}
}
