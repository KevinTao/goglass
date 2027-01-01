package morph

import (
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

func TestRecordingLandmarks(t *testing.T) {
	source := Endpoint{ui.Rect{X: 121, Y: 15, W: 164, H: 44}, 22}
	dest := Endpoint{ui.Rect{X: 37, Y: 15, W: 251, H: 146}, 34}
	for _, tc := range []struct {
		ms   int
		back bool
		want ui.Rect
		tail float32
	}{
		{54, false, ui.Rect{X: 112, Y: 26, W: 104, H: 80}, 15},
		{114, false, ui.Rect{X: 64, Y: 35, W: 190, H: 133}, 0},
		{257, false, ui.Rect{X: 34, Y: 16, W: 258, H: 148}, 0},
		{216, true, ui.Rect{X: 120, Y: 9, W: 129, H: 74}, 64},
		{430, true, ui.Rect{X: 120, Y: 14, W: 166, H: 46}, 0},
	} {
		d := OpenDuration
		if tc.back {
			d = CloseDuration
		}
		f := DefaultStyle().Resolve(source, dest, Down, float32(tc.ms)/float32(d.Milliseconds()), tc.back)
		checkRect(t, f.Bounds, tc.want)
		if math.Abs(float64(f.Bounds.W-f.Body.W-tc.tail)) > 1 {
			t.Errorf("tail at %d ms: %+v", tc.ms, f)
		}
	}
}

func checkRect(t *testing.T, got, want ui.Rect) {
	t.Helper()
	for _, d := range []float32{got.X - want.X, got.Y - want.Y, got.W - want.W, got.H - want.H} {
		if !(d >= -1 && d <= 1) {
			t.Fatalf("got %+v, want %+v within 1 DIP", got, want)
		}
	}
}

func TestLocalGeometry(t *testing.T) {
	style := DefaultStyle()
	for _, pair := range [][2]ui.Rect{
		{{X: 33, Y: 80, W: 28, H: 28}, {X: 33, Y: 80, W: 280, H: 150}},
		{{X: 55, Y: 32, W: 200, H: 48}, {X: 55, Y: 32, W: 200, H: 110}},
		{{X: 50, Y: 65, W: 205, H: 56}, {X: 15, Y: 65, W: 240, H: 100}},
		{{X: 60, Y: 120, W: 90, H: 32}, {X: 60, Y: 120, W: 64, H: 32}},
	} {
		a, b := pair[0], pair[1]
		for _, dir := range []Direction{Down, Up, Right, Left} {
			from, to := Endpoint{dir.world(a), 10}, Endpoint{dir.world(b), 20}
			for _, back := range []bool{false, true} {
				for i := 0; i <= 100; i++ {
					phase := float32(i) / 100
					f := style.Resolve(from, to, dir, phase, back)
					base := style.Resolve(Endpoint{a, 10}, Endpoint{b, 20}, Down, phase, back)
					checkRect(t, dir.local(f.Bounds), base.Bounds)
					checkRect(t, dir.local(f.Body), base.Body)
					checkRect(t, dir.local(f.Tail), base.Tail)
					if f.Body.W <= 0 || f.Body.H <= 0 || f.Merge > 0 && (f.Tail.W <= 0 || f.Tail.H <= 0) {
						t.Fatalf("degenerate frame: %+v", f)
					}
					if i == 0 || i == 100 {
						want := from
						if (i == 100) != back {
							want = to
						}
						if f.Bounds != want.Bounds || f.Radius != want.Radius {
							t.Fatalf("endpoint %+v, want %+v", f, want)
						}
					}
				}
			}
			drop := dir.local(style.Resolve(from, to, dir, .1286, false).Bounds)
			if drop.W >= a.W {
				t.Fatalf("missing contraction: %+v", drop)
			}
			if a.W == a.H && (!a.Contains(ui.Point{X: drop.X + drop.W/2, Y: drop.Y + drop.H/2}) || drop.H > 2*drop.W) {
				t.Errorf("icon detached: %+v", drop)
			}
		}
	}
}

func TestTransitionReversal(t *testing.T) {
	var clock Transition
	now := time.Now()
	clock.Play(now, true)
	clock.Advance(now.Add(OpenDuration), OpenDuration, false)
	now = now.Add(OpenDuration)
	clock.Play(now, false)
	now = now.Add(216 * time.Millisecond)
	clock.Advance(now, CloseDuration, false)
	phase := clock.Time
	clock.Play(now, true)
	if !clock.Returning || clock.Time != phase || !clock.Running() {
		t.Fatal("interrupted return switched paths")
	}
	clock.Advance(now.Add(217*time.Millisecond), CloseDuration, false)
	if clock.Progress() != 1 || clock.Running() {
		t.Fatal("did not settle back at the menu")
	}
}

func TestMorphSettings(t *testing.T) {
	from := Endpoint{ui.Rect{X: 20, Y: 10, W: 180, H: 40}, 20}
	to := Endpoint{ui.Rect{X: 20, Y: 10, W: 250, H: 140}, 26}
	style := DefaultStyle()
	resolve := func(phase float32) Frame { return style.Resolve(from, to, Down, phase, false) }
	if resolve(.0952).Merge <= 0 || resolve(.6119).Bounds.W <= to.Bounds.W {
		t.Fatal("expected a trailing lobe and overshoot by default")
	}
	style.Tail = 0
	style.Bounce = 0
	style.Contraction = 0
	if f := resolve(.0952); f.Merge != 0 || f.Bounds.W != from.Bounds.W {
		t.Fatalf("tail and contraction were disabled: %+v", f)
	}
	if f := resolve(.6119); f.Bounds.W > to.Bounds.W || f.Bounds.H > to.Bounds.H {
		t.Fatalf("bounce was disabled: %+v", f)
	}
}

// A positive merge alone is insufficient: a tail inside the main
// rounded rect still looks like a scale animation. Check the silhouette
// in both directions with the gallery's icon, pill and toolbar sizes.
func TestLiquidTrailAtEveryPlacement(t *testing.T) {
	for _, tc := range []struct {
		name           string
		dir            Direction
		source, target ui.Rect
	}{
		{"bottom start", Down, ui.Rect{W: 28, H: 28}, ui.Rect{W: 156, H: 120}},
		{"bottom center", Down, ui.Rect{X: 64, W: 72, H: 28}, ui.Rect{W: 200, H: 158}},
		{"bottom end", Down, ui.Rect{X: 116, W: 120, H: 36}, ui.Rect{W: 236, H: 158}},
		{"right", Right, ui.Rect{W: 85, H: 32}, ui.Rect{W: 280, H: 194}},
		{"left", Left, ui.Rect{X: 120, W: 124, H: 38}, ui.Rect{W: 244, H: 158}},
		{"top start", Up, ui.Rect{Y: 134, W: 57, H: 24}, ui.Rect{W: 190, H: 158}},
		{"top center", Up, ui.Rect{X: 90, Y: 84, W: 36, H: 36}, ui.Rect{W: 216, H: 120}},
		{"top end", Up, ui.Rect{X: 208, Y: 160, W: 96, H: 36}, ui.Rect{W: 304, H: 196}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			short := min(tc.source.W, tc.source.H)
			from, to := Endpoint{tc.source, short / 2}, Endpoint{tc.target, 23}
			for _, back := range []bool{false, true} {
				phase := float32(.115)
				if back {
					phase = .34
				}
				s := DefaultStyle()
				f := s.Resolve(from, to, tc.dir, phase, back)
				body, bar := tc.dir.local(f.Body), tc.dir.local(f.Tail)
				if f.Merge <= 0 || max(f.Bounds.W-f.Body.W, f.Bounds.H-f.Body.H) < .15*short {
					t.Errorf("missing exposed tail on return=%t: %+v", back, f)
				}
				if body.Y+body.H/2 <= bar.Y+bar.H/2 || bar.Y+bar.H <= body.Y || bar.X+bar.W <= body.X || body.X+body.W <= bar.X {
					t.Errorf("tail detached or leading the drop on return=%t: %+v", back, f)
				}
				s.Tail = 0
				if plain := s.Resolve(from, to, tc.dir, phase, back); plain.Merge != 0 || plain.Bounds != plain.Body {
					t.Errorf("trail still visible with Tail=0: %+v", plain)
				}
			}
			// The liquid wake follows the recorded asymmetric tail timing:
			// it snaps cleanly into the drop before panel content fades in,
			// and stays absent during closing contraction until re-absorption.
			s := DefaultStyle()
			if openBloom := s.Resolve(from, to, tc.dir, .1714, false); openBloom.Merge != 0 || openBloom.Bounds != openBloom.Body {
				t.Errorf("opening wake did not snap before bloom: %+v", openBloom)
			}
			if closeShrink := s.Resolve(from, to, tc.dir, .25, true); closeShrink.Merge != 0 || closeShrink.Bounds != closeShrink.Body {
				t.Errorf("closing wake appeared too early: %+v", closeShrink)
			}
		})
	}
}

func TestRecordingInterpolation(t *testing.T) {
	for _, back := range []bool{false, true} {
		track := opening
		if back {
			track = closing
		}
		for i, k := range track {
			if got := sampleAt(k.at, back); got != k {
				t.Fatalf("key %d: %+v, want %+v", i, got, k)
			}
			if i == 0 {
				continue
			}
			a := track[i-1]
			for j := 1; j < 20; j++ {
				f := sampleAt(mix(a.at, k.at, float32(j)/20), back)
				if f.content < 0 || f.content > 1 || f.source < 0 || f.source > 1 || f.tail < 0 || f.grow < min(a.grow, k.grow)-1e-6 || f.grow > max(a.grow, k.grow)+1e-6 {
					t.Fatalf("overshoot between keys %d and %d: %+v", i-1, i, f)
				}
			}
		}
	}
}

func TestDropFilament(t *testing.T) {
	for _, width := range []float32{44, 112, 252} {
		from := Endpoint{ui.Rect{X: -width / 2, W: width, H: 44}, 22}
		to := Endpoint{ui.Rect{X: -152, Y: 64, W: 304, H: 304}, 31}
		at := func(ms float32) DropFrame { return ResolveDrop(from, to, Down, ms/560, true) }
		prev := at(247)
		for ms := float32(248); ms <= 314; ms++ {
			f := at(ms)
			if f.Neck > prev.Neck+.001 || prev.Neck-f.Neck > 4 || f.gap < prev.gap-.001 {
				t.Fatalf("width %v, %vms: neck %g → %g, gap %g → %g", width, ms, prev.Neck, f.Neck, prev.gap, f.gap)
			}
			prev = f
		}
		if f := at(300); !f.Joined() || f.Neck > 7 || f.gap < 7 || f.Body.Y <= f.Bar.Y+f.Bar.H {
			t.Fatalf("missing stretched filament: %+v", f)
		}
		if at(314).Joined() || at(560).Body != to.Bounds {
			t.Fatal("failed to detach and settle")
		}
	}
}

func TestPullReboundsOverAnchor(t *testing.T) {
	style := DefaultStyle()
	style.Pull = true
	for _, width := range []float32{160, 334, 804, 1800} {
		for _, dir := range []Direction{Down, Up} {
			a := ui.Rect{X: 14, Y: 14, W: width, H: 52}
			b := ui.Rect{X: 14, Y: 14, W: width, H: 230}
			from, to := Endpoint{dir.world(a), 20}, Endpoint{dir.world(b), 21}
			resolve := func(p float32) Frame { return style.Resolve(from, to, dir, p, false) }

			mid := resolve(.3)
			bar, body := dir.local(mid.Tail), dir.local(mid.Body)
			if bar.W >= a.W || bar.H >= a.H || body.Y <= a.Y+a.H/2 || body.Y+body.H <= a.Y+a.H {
				t.Fatalf("expected a shrinking bar feeding the drop: %+v", mid)
			}
			if peak := dir.local(resolve(.66).Body); peak.Y >= a.Y || peak.W <= b.W {
				t.Fatalf("missing rebound: %+v", peak)
			}
			checkRect(t, resolve(1).Bounds, to.Bounds)
			prev := resolve(0)
			for i := 1; i <= 200; i++ {
				p := float32(i) / 200
				f := resolve(p)
				back := style.Resolve(from, to, dir, 1-p, true)
				checkRect(t, back.Bounds, f.Bounds)
				if f.Merge > 0 {
					bar, body := dir.local(f.Tail), dir.local(f.Body)
					if bar.Y+bar.H <= body.Y || bar.Y >= body.Y+body.H {
						t.Fatalf("disconnected at %g: %+v", p, f)
					}
				}
				if math.Abs(float64(f.Bounds.W-prev.Bounds.W)) > float64(width)*.025 || math.Abs(float64(f.Bounds.H-prev.Bounds.H)) > 6 {
					t.Fatalf("jump at %g: %+v -> %+v", p, prev.Bounds, f.Bounds)
				}
				prev = f
			}
		}
	}
}
