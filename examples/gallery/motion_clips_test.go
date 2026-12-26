package main

import (
	"image"
	"path/filepath"
	"testing"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestRecordingPreservesFirstCaptureError(t *testing.T) {
	tt := ui.NewTester(func() { ui.Text("Frame") }, 32, 32)
	defer tt.Close()
	dir := t.TempDir()
	r := clipRecorder{tt: tt, crop: image.Rect(0, 0, 10, 10), dir: filepath.Join(dir, "missing")}
	r.step(1)
	first := r.err
	if first == nil {
		t.Fatal("missing frame directory should fail")
	}
	r.dir = dir
	r.step(1)
	if r.err != first || len(r.frames) != 0 {
		t.Fatalf("recording resumed after error: %v, %v", r.err, r.frames)
	}
}

func TestClipTargetIgnoresNamesOutsideCrop(t *testing.T) {
	tt := ui.NewTester(func() {
		ui.Row().Children(func() {
			for range 2 {
				ui.ButtonBase().Label("Overview").Style(sty.Width(100), sty.Height(40))
			}
		})
	}, 240, 60)
	defer tt.Close()
	r := clipRecorder{tt: tt, crop: image.Rect(100, 0, 200, 60)}
	if x, _, ok := r.target("Overview"); !ok || x != 150 {
		t.Errorf("target x = %v, err = %v", x, r.err)
	}
	if _, _, ok := r.target("Missing"); ok || r.err == nil {
		t.Error("missing target should stop recording")
	}
}
