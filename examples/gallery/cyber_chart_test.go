package main

import (
	"errors"
	"image/png"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestCyberLineChartInGlassLab(t *testing.T) {
	app := newDemo()
	app.appearance.Set(appearanceDark)
	app.page.Set(pageIridescent)
	app.softwareLens = true

	tt := ui.NewTester(app.view, width, 1280)
	tt.SetScale(1)
	tt.Advance(250 * time.Millisecond)

	for _, text := range []string{
		"Glass Card", "Analytics Dashboard", "Audience overview", "Sample data  ·  Jan–Jul",
		"Views in July", "7.6M", "+38% vs June", "Followers", "Active users",
		"Views over time", "Baseline", "Profile summary", "1,289", "Optical Parameters",
	} {
		if !tt.HasText(text) {
			t.Errorf("3D Glass Lab missing text %q", text)
		}
	}
	chart, ok := tt.AccessNamed("Views over time chart")
	if !ok || !chart.Focusable || !strings.Contains(chart.Value, "Jul, Baseline 3M, Views 7.6M") {
		t.Fatalf("chart does not expose its initial data point: %+v", chart)
	}
	profile, ok := tt.Find("Profile summary")
	if !ok || profile.X <= chart.Bounds.X+chart.Bounds.W {
		t.Fatalf("profile should sit beside the chart: profile %+v, chart %+v", profile, chart.Bounds)
	}
	img := tt.Image()
	if img == nil {
		t.Fatal("3D Glass Lab rendered no image")
	}

	if out := os.Getenv("GOGLASS_CYBER_CHART_SHOT"); out != "" {
		f, err := os.Create(out)
		if err != nil {
			t.Fatalf("create snapshot: %v", err)
		}
		if err := png.Encode(f, img); err != nil {
			t.Fatalf("encode snapshot: %v", errors.Join(err, f.Close()))
		}
		if err := f.Close(); err != nil {
			t.Fatalf("close snapshot: %v", err)
		}
	}

	if err := tt.Click("3M"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("Sample data  ·  May–Jul") {
		t.Fatal("3M range did not update the date shown in the header")
	}
	chart, _ = tt.AccessNamed("Views over time chart")
	tt.ClickAt(ui.Point{X: chart.Bounds.X + chart.Bounds.W - 12, Y: chart.Bounds.Y + chart.Bounds.H/2})
	tt.Key(0, ui.KeyLeft)
	chart, _ = tt.AccessNamed("Views over time chart")
	if !strings.Contains(chart.Value, "Jun, Baseline 2.1M, Views 5.5M") {
		t.Fatalf("left arrow did not inspect June in the 3M range: %q", chart.Value)
	}
	tt.Key(0, ui.KeyLeft)
	tt.Key(0, ui.KeyLeft)
	chart, _ = tt.AccessNamed("Views over time chart")
	if !strings.HasPrefix(chart.Value, "May,") {
		t.Fatalf("chart selection moved past the start of the 3M range: %q", chart.Value)
	}

	tt.Resize(float32(minWidth), float32(1550))
	chart, _ = tt.AccessNamed("Views over time chart")
	profile, ok = tt.Find("Profile summary")
	if !ok || profile.Y <= chart.Bounds.Y+chart.Bounds.H || profile.X+profile.W > minWidth-40 {
		t.Fatalf("profile should stack below the chart at minimum width: profile %+v, chart %+v", profile, chart.Bounds)
	}
}
