package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sidebar"
)

func TestReaddedSubmenuUsesItsDefaultOpenState(t *testing.T) {
	selected := ui.NewSignal(0)
	items := []sidebar.Item{
		{Label: "Home"},
		{Label: "Projects", Children: []sidebar.Item{{Label: "Archived"}}},
	}
	var rail sidebar.Sidebar
	tt := ui.NewTester(func() {
		rail = sidebar.New(selected, items)
	}, 250, 220)
	if tt.HasText("Archived") {
		t.Fatal("the submenu should start closed")
	}

	items = items[:1]
	rail.SetSections([]sidebar.Section{{Items: items}}, nil)
	tt.Frame()
	items = append(items, sidebar.Item{Label: "Projects", DefaultOpen: true, Children: []sidebar.Item{{Label: "New project"}}})
	rail.SetSections([]sidebar.Section{{Items: items}}, nil)
	tt.Frame()
	if !tt.HasText("New project") {
		t.Fatal("the readded submenu inherited stale state")
	}
}

func TestItemIDsKeepSubmenuStateAcrossReorders(t *testing.T) {
	selected, toggled := ui.NewSignal(0), -1
	projects := sidebar.Item{Label: "Projects", Children: []sidebar.Item{{Label: "Project A"}}}
	teams := sidebar.Item{Label: "Teams", Children: []sidebar.Item{{Label: "Team B"}}}
	items := []sidebar.Item{{Label: "Home"}, projects, teams}
	ids := []string{"home", "projects", "project-a", "teams", "team-b"}
	var rail sidebar.Sidebar
	tt := ui.NewTester(func() {
		rail = sidebar.New(selected, items, sidebar.ItemIDs(ids), sidebar.OnToggle(func(i int, _ bool) { toggled = i }))
	}, 250, 220)
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	selected.Set(0)
	items[1], items[2] = items[2], items[1]
	ids = []string{"home", "teams", "team-b", "projects", "project-a"}
	rail.SetSections([]sidebar.Section{{Items: items}}, ids)
	tt.Frame()
	if !tt.HasText("Project A") || tt.HasText("Team B") {
		t.Fatalf("the open submenu should follow Projects after reordering, got %v", tt.Texts())
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 3 || toggled != 3 {
		t.Fatalf("selection and toggle should report the current index, got %d and %d", selected.Peek(), toggled)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	selected.Set(0)
	items, ids = items[:2], ids[:3]
	rail.SetSections([]sidebar.Section{{Items: items}}, ids)
	tt.Frame()
	items, ids = append(items, projects), append(ids, "projects", "project-a")
	rail.SetSections([]sidebar.Section{{Items: items}}, ids)
	tt.Frame()
	if tt.HasText("Project A") {
		t.Fatal("a reinserted ID should start with its default open state")
	}
}

func TestControlledSelectionRevealsNestedItem(t *testing.T) {
	selected := ui.NewSignal(0)
	open := ui.NewSignal(false)
	tt := ui.NewTester(func() {
		sidebar.New(selected, []sidebar.Item{{Label: "Folder", Open: open, Children: []sidebar.Item{{Label: "Nested"}}}})
	}, 220, 150)
	selected.Set(1)
	tt.Frame()
	if !open.Peek() || !tt.HasText("Nested") {
		t.Fatal("external selection did not reveal its parent")
	}
	open.Set(false)
	tt.Frame()
	if !open.Peek() || !tt.HasText("Nested") {
		t.Fatal("controlled submenu hid the current selection")
	}
	if err := tt.Click("Folder"); err != nil {
		t.Fatal(err)
	}
	if selected.Peek() != 0 || open.Peek() {
		t.Fatal("choosing the parent should allow closing the branch")
	}
}
