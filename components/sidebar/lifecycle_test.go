package sidebar_test

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/sidebar"
)

func TestReaddedSubmenuUsesItsDefaultOpenState(t *testing.T) {
	selected := 0
	items := []sidebar.Item{
		{Label: "Home"},
		{Label: "Projects", Children: []sidebar.Item{{Label: "Archived"}}},
	}
	tt := ui.NewTester(func(c *ui.Context) { sidebar.New(c, &selected, items) }, 250, 220)
	if tt.HasText("Archived") {
		t.Fatal("the submenu should start closed")
	}

	items = items[:1]
	tt.Frame()
	items = append(items, sidebar.Item{Label: "Projects", DefaultOpen: true, Children: []sidebar.Item{{Label: "New project"}}})
	tt.Frame()
	if !tt.HasText("New project") {
		t.Fatal("the readded submenu inherited stale state")
	}
}

func TestItemIDsKeepSubmenuStateAcrossReorders(t *testing.T) {
	selected, toggled := 0, -1
	projects := sidebar.Item{Label: "Projects", Children: []sidebar.Item{{Label: "Project A"}}}
	teams := sidebar.Item{Label: "Teams", Children: []sidebar.Item{{Label: "Team B"}}}
	items := []sidebar.Item{{Label: "Home"}, projects, teams}
	ids := []string{"home", "projects", "project-a", "teams", "team-b"}
	tt := ui.NewTester(func(c *ui.Context) {
		sidebar.New(c, &selected, items, sidebar.ItemIDs(ids), sidebar.OnToggle(func(i int, _ bool) { toggled = i }))
	}, 250, 220)
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	selected = 0
	items[1], items[2] = items[2], items[1]
	ids = []string{"home", "teams", "team-b", "projects", "project-a"}
	tt.Frame()
	if !tt.HasText("Project A") || tt.HasText("Team B") {
		t.Fatalf("the open submenu should follow Projects after reordering, got %v", tt.Texts())
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	if selected != 3 || toggled != 3 {
		t.Fatalf("selection and toggle should report the current index, got %d and %d", selected, toggled)
	}
	if err := tt.Click("Projects"); err != nil {
		t.Fatal(err)
	}
	selected = 0
	items, ids = items[:2], ids[:3]
	tt.Frame()
	items, ids = append(items, projects), append(ids, "projects", "project-a")
	tt.Frame()
	if tt.HasText("Project A") {
		t.Fatal("a reinserted ID should start with its default open state")
	}
}
