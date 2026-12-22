package main

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestDataBrowserWorkflow(t *testing.T) {
	app := newDemo()
	app.page.Set(pageDataBrowser)
	app.backdrop.Set(backdropGrid)
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	click := func(text string) {
		t.Helper()
		if err := tt.Click(text); err != nil {
			t.Fatal(err)
		}
	}
	openActions := func(region string) {
		t.Helper()
		click("Actions for api-gateway in " + region)
	}
	selectMenuItem := func(text string) {
		t.Helper()
		tt.Advance(300 * time.Millisecond)
		click(text)
	}

	const west, east = "svc-api-west", "svc-api-east"
	click("Search services")
	tt.Type("api-gateway")
	tt.Resize(float32(minWidth), float32(minHeight))
	if !tt.Focused("Search services") || app.dataBrowser.query.Peek() != "api-gateway" {
		t.Fatal("resizing lost the query or search focus")
	}
	if tt.HasText("auth-service") {
		t.Fatal("search kept a nonmatching service")
	}
	click("us-west-2")
	if app.dataBrowser.selectedID.Peek() != west {
		t.Fatalf("selected %q, want %s", app.dataBrowser.selectedID.Peek(), west)
	}
	click("Sort by Region")
	visible := app.dataBrowser.visibleServices()
	if visible[0].region != "eu-central-1" || app.dataBrowser.selectedID.Peek() != west {
		t.Fatalf("sort lost identity: first=%s selected=%s", visible[0].id, app.dataBrowser.selectedID.Peek())
	}
	openActions("us-west-2")
	selectMenuItem("View details")
	if !tt.HasText("Service ID: " + west) {
		t.Fatal("opened details for the wrong same-name service")
	}
	click("Remove service")
	if !tt.HasText("Remove service?") {
		t.Fatal("drawer action did not open a confirmation")
	}
	tt.Key(0, ui.KeyEscape)
	if tt.HasText("Remove service?") || !tt.HasText("Service ID: "+west) {
		t.Fatal("Escape should close only the confirmation")
	}
	click("Close")
	tt.Advance(300 * time.Millisecond)
	if tt.HasText("Service ID: " + west) {
		t.Fatal("drawer did not close")
	}

	if err := tt.RightClick("us-east-1"); err != nil {
		t.Fatal(err)
	}
	selectMenuItem("Remove service")
	if app.dataBrowser.removeID.Peek() != east {
		t.Fatalf("context menu targeted %s, want %s", app.dataBrowser.removeID.Peek(), east)
	}
	click("Cancel")
	tt.Advance(300 * time.Millisecond)
	if serviceIndex(app.dataBrowser.services.Peek(), east) < 0 {
		t.Fatal("cancel removed the service")
	}
	if !tt.Focused("Actions for api-gateway in us-east-1") {
		t.Fatal("cancel did not return keyboard focus to the record")
	}

	tt.Key(0, ui.KeyEnter)
	if !tt.HasText("Remove service") {
		t.Fatal("Enter did not open the focused row actions")
	}
	tt.Key(0, ui.KeyEnd)
	tt.Key(0, ui.KeyEnter)
	if app.dataBrowser.removeID.Peek() != east || !tt.HasText("Remove service?") {
		t.Fatal("keyboard menu activation did not confirm the focused record")
	}
	click("Confirm removal")
	tt.Advance(300 * time.Millisecond)
	if serviceIndex(app.dataBrowser.services.Peek(), east) >= 0 || serviceIndex(app.dataBrowser.services.Peek(), west) < 0 {
		t.Fatal("confirmation removed the wrong same-name service")
	}
	if app.dataBrowser.selectedID.Peek() != west || !tt.Focused("Actions for api-gateway in us-west-2") {
		t.Fatal("confirmed removal did not select and focus the next visible record")
	}
	if !tt.HasText("Service removed") || app.toasts.Len() != 1 {
		t.Fatal("expected one success toast")
	}

	click("Search services")
	tt.Key(ui.Ctrl, ui.KeyA)
	tt.Type("no-matching-service")
	if !tt.HasText("No matching services") {
		t.Fatal("missing empty search result state")
	}
}

func TestDataBrowserConfirmRemovalResolvesIDAgain(t *testing.T) {
	b := newDataBrowserDemo()
	target := b.services.Peek()[0].id
	b.requestRemoval(target)
	b.services.Set(b.services.Peek()[1:])
	next := b.services.Peek()[0].id
	if _, removed := b.confirmRemoval(target); removed {
		t.Fatal("removed a service after the original target disappeared")
	}
	if b.services.Peek()[0].id != next || b.confirmOpen.Peek() {
		t.Fatal("confirmation affected the replacement record or stayed open")
	}
}

func TestDataBrowserToolbarResizesWithSearch(t *testing.T) {
	app := newDemo()
	app.page.Set(pageDataBrowser)
	app.backdrop.Set(backdropGrid)
	app.dataBrowser.query.Set("api-gateway")
	app.dataBrowser.selectedID.Set("svc-api-west")
	tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{
		Preferences: ui.Preferences{ReduceMotion: true},
	})
	if _, ok := tt.AccessByRole(ui.RoleToolbar, "Service actions"); !ok {
		t.Fatal("missing named toolbar")
	}
	if _, ok := tt.AccessByRole(ui.RoleButton, "Remove selected service"); !ok {
		t.Fatal("wide window did not show the removal action")
	}
	if err := tt.Click("Search services"); err != nil {
		t.Fatal(err)
	}
	tt.Resize(float32(minWidth), float32(minHeight))
	if !tt.Focused("Search services") || app.dataBrowser.query.Peek() != "api-gateway" {
		t.Fatal("narrowing the toolbar lost the search focus or query")
	}
	if err := tt.Click("More"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Remove selected service"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Remove service?") || app.dataBrowser.removeID.Peek() != "svc-api-west" {
		t.Fatal("overflow did not use the selected record's removal action")
	}
	tt.Key(0, ui.KeyEscape)
	if app.dataBrowser.confirmOpen.Peek() || app.dataBrowser.query.Peek() != "api-gateway" {
		t.Fatal("Escape did not close confirmation before touching the query")
	}
	if err := tt.Click("Search services"); err != nil {
		t.Fatal(err)
	}
	tt.Compose("服务", 2)
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if app.dataBrowser.query.Peek() != "api-gateway" {
		t.Fatal("candidate keys changed the committed query during composition")
	}
	tt.Compose("", 0)
	tt.Key(0, ui.KeyEscape)
	if app.dataBrowser.query.Peek() != "" || !tt.Focused("Search services") {
		t.Fatal("Escape did not clear the query while keeping search focus")
	}
}

func TestDataBrowserScrollEdgeModes(t *testing.T) {
	for _, reduceTransparency := range []bool{false, true} {
		for mode, name := range scrollEdgeNames {
			app := newDemo()
			app.page.Set(pageDataBrowser)
			app.backdrop.Set(backdropGrid)
			app.dataBrowser.scrollEdge.Set(mode)
			tt := ui.NewTesterWith(app.view, width, height, ui.TesterOptions{
				Preferences: ui.Preferences{ReduceMotion: true, ReduceTransparency: reduceTransparency},
			})
			if tt.Image() == nil {
				t.Fatalf("mode=%s reduceTransparency=%v: nil image", name, reduceTransparency)
			}
			// Header sort must remain clickable even when scroll-edge fade is active.
			if err := tt.Click("Sort by Region"); err != nil {
				t.Fatalf("mode=%s reduceTransparency=%v: header sort blocked: %v", name, reduceTransparency, err)
			}
			if app.dataBrowser.sortCol.Peek() != 1 {
				t.Fatalf("mode=%s: sortCol = %d; want 1", name, app.dataBrowser.sortCol.Peek())
			}
			// First visible row must remain clickable.
			first := app.dataBrowser.visibleServices()[0]
			if err := tt.Click(first.name); err != nil {
				t.Fatalf("mode=%s: first row click blocked: %v", name, err)
			}
			if app.dataBrowser.selectedID.Peek() != first.id {
				t.Fatalf("mode=%s: selectedID = %q; want %q", name, app.dataBrowser.selectedID.Peek(), first.id)
			}
		}
	}
}
