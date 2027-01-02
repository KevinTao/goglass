package photocard_test

import (
	"testing"
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/photocard"
	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/theme"
)

var testPlaySVG = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="currentColor"><polygon points="6 4 20 12 6 20 6 4"/></svg>`))

func TestComposableFrameViewportInfoAndOnMediaOverlay(t *testing.T) {
	bmp := sampleBitmap(40, 82, 128)
	title := ui.NewSignal("Kyoto Twilight")
	sub := ui.NewSignal("35mm · f/1.4")
	clicks := 0

	var captured *photocard.State
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.Frame(
				photocard.Lens(true),
				photocard.LG,
				photocard.Radius(16),
				photocard.FramePadding(5),
				photocard.Name("Kyoto card"),
				photocard.OnClick(func() { clicks++ }),
			).Style(sty.Width(220)).Children(func() {
				captured = photocard.Use(ui.Current())
				photocard.Viewport(bmp, photocard.ViewportAspectRatio(4.0/3.0)).Children(func() {
					photocard.Scrim(photocard.ScrimEdge(photocard.ScrimBottom), photocard.ScrimHeight(0.55))
					photocard.OverlaySlot(photocard.AnchorTopLeft, func(s *photocard.State) {
						photocard.Pill("RAW")
					})
					photocard.OverlaySlot(photocard.AnchorBottomCenter, func(s *photocard.State) {
						photocard.Info(
							photocard.InfoTitle(title),
							photocard.InfoSubtitle(sub),
							photocard.InfoOnMedia(true),
						)
					}, photocard.LayerInsetXY(6, 4))
				})
			})
		})
	}

	tt := ui.NewTester(view, 280, 260)
	defer tt.Close()
	if tt.Image() == nil {
		t.Fatal("composable Frame rendered nil image")
	}
	if captured == nil {
		t.Fatal("photocard.Use(ui.Current()) returned nil inside Frame")
	}
	if captured.Size() != photocard.LG {
		t.Fatalf("got Size=%v, want LG", captured.Size())
	}
	if captured.OuterRadius() != 16 || captured.FramePadding() != 5 || captured.InnerRadius() != 11 {
		t.Fatalf("unexpected geometry: outer=%v pad=%v inner=%v", captured.OuterRadius(), captured.FramePadding(), captured.InnerRadius())
	}
	for _, want := range []string{"RAW", "Kyoto Twilight", "35mm · f/1.4"} {
		if !tt.HasText(want) {
			t.Errorf("missing text %q in %v", want, tt.Texts())
		}
	}

	// Reactive title update inside overlaid Info.
	title.Set("Arashiyama Dawn")
	tt.Frame()
	if !tt.HasText("Arashiyama Dawn") {
		t.Errorf("overlaid Info title did not update reactively: %v", tt.Texts())
	}

	// Clicking the card triggers Frame's OnClick.
	tt.Click("Kyoto card")
	if clicks != 1 {
		t.Fatalf("got clicks=%d, want 1", clicks)
	}
}

func TestRepeatableLayersAndStateLinkage(t *testing.T) {
	bmp := sampleBitmap(70, 90, 110)
	selected := ui.NewSignal(false)
	showExtra := ui.NewSignal(false)
	skinSig := ui.NewSignal(theme.SkinSolid)

	var st *photocard.State
	playClicks := 0
	cardClicks := 0

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(bmp,
				photocard.Skin(skinSig),
				photocard.Selected(selected),
				photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) { photocard.Pill("HEIC") }),
				photocard.OnClick(func() { cardClicks++ }),
				photocard.Layer(photocard.AnchorTopCenter, func(s *photocard.State) {
					st = s
					photocard.Pill("LIVE", photocard.PillNumeric(true))
				}),
				photocard.Layer(photocard.AnchorCenter, func(s *photocard.State) {
					photocard.IconButton(icon.SVG(testPlaySVG),
						photocard.IconButtonLabel("Play clip"),
						photocard.IconButtonOnClick(func() { playClicks++ }),
					)
				}, photocard.LayerVisibility(photocard.OnHover), photocard.LayerInteractive(true)),
				photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
					photocard.Pill("SYNCED")
				}, photocard.LayerWhen(func(s *photocard.State) bool {
					return showExtra.Get()
				})),
			).Style(sty.Width(220))
		})
	}

	tt := ui.NewTester(view, 280, 260)
	defer tt.Close()

	if st == nil {
		t.Fatal("Layer callback did not receive *State")
	}
	// Built-in Badge coexists with custom repeatable Layers.
	if !tt.HasText("HEIC") || !tt.HasText("LIVE") {
		t.Fatalf("expected built-in HEIC badge and custom LIVE layer, got %v", tt.Texts())
	}
	if tt.HasText("SYNCED") {
		t.Fatalf("LayerWhen should hide SYNCED initially, got %v", tt.Texts())
	}

	// Hover updates State.Hovered and HoverProgress.
	if st.Hovered() {
		t.Fatal("expected Hovered()=false before hover")
	}
	tt.Hover("Photo")
	tt.Advance(220 * time.Millisecond)
	if !st.Hovered() {
		t.Fatal("expected Hovered()=true after hovering card")
	}
	if st.HoverProgress() < 0.9 {
		t.Fatalf("expected HoverProgress() near 1 after hover animation, got %v", st.HoverProgress())
	}

	// Clicking the custom IconButton inside Layer fires only the button, not the card.
	tt.Click("Play clip")
	if playClicks != 1 {
		t.Fatalf("expected playClicks=1, got %d", playClicks)
	}
	if cardClicks != 0 {
		t.Fatalf("overlay IconButton click leaked to card OnClick: cardClicks=%d", cardClicks)
	}

	// LayerWhen mounts dynamically when signal flips.
	showExtra.Set(true)
	tt.Frame()
	if !tt.HasText("SYNCED") {
		t.Fatalf("expected SYNCED after LayerWhen flipped true, got %v", tt.Texts())
	}

	// Selected state propagates reactively through State.
	selected.Set(true)
	tt.Advance(220 * time.Millisecond)
	if !st.Selected() || st.SelectionProgress() < 0.9 {
		t.Fatalf("expected Selected()=true and SelectionProgress()~1, got %v / %v", st.Selected(), st.SelectionProgress())
	}

	// Skin switches in place across Solid -> Liquid -> Lens -> Solid.
	for _, want := range []theme.Skin{theme.SkinLiquid, theme.SkinLens, theme.SkinSolid} {
		skinSig.Set(want)
		tt.Frame()
		if st.Skin() != want {
			t.Fatalf("State.Skin()=%v, want %v", st.Skin(), want)
		}
	}
}

func TestCustomMediaViewport(t *testing.T) {
	status := ui.NewSignal("VIDEO PREVIEW")
	view := func() {
		ui.Themed(theme.Light().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(nil,
				photocard.Solid(true),
				photocard.Title("Clip_04.MOV"),
				photocard.Media(func(s *photocard.State) {
					ui.Box().Style(
						sty.Width(sty.Fill),
						sty.Height(sty.Fill),
						sty.Background(sty.RGB(24, 34, 48)),
						sty.Align(sty.Center),
						sty.Justify(sty.Center),
					).Children(func() {
						ui.Text(status).Style(sty.FontSize(12), sty.TextColor(sty.RGB(255, 255, 255)))
					})
				}),
				photocard.Layer(photocard.AnchorBottomRight, func(s *photocard.State) {
					photocard.Pill("01:24", photocard.PillNumeric(true))
				}),
			).Style(sty.Width(220))
		})
	}

	tt := ui.NewTester(view, 280, 260)
	defer tt.Close()
	if tt.Image() == nil {
		t.Fatal("custom Media viewport rendered nil image")
	}
	for _, want := range []string{"VIDEO PREVIEW", "01:24", "Clip_04.MOV"} {
		if !tt.HasText(want) {
			t.Errorf("missing %q in %v", want, tt.Texts())
		}
	}
	status.Set("PLAYING")
	tt.Frame()
	if !tt.HasText("PLAYING") {
		t.Errorf("custom Media reactive text did not update: %v", tt.Texts())
	}
}

func TestOverlayPrimitivesStandaloneAndReduceTransparency(t *testing.T) {
	active := ui.NewSignal(false)
	clicks := 0
	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			// Outside any PhotoCard Frame, primitives degrade cleanly.
			if photocard.Use(ui.Current()) != nil {
				t.Errorf("expected Use(c)==nil outside Frame")
			}
			photocard.Viewport(nil, photocard.ViewportHeight(140)).Style(sty.Width(200)).Children(func() {
				photocard.Scrim(photocard.ScrimEdge(photocard.ScrimTop))
				photocard.OverlaySlot(photocard.AnchorTopLeft, func(s *photocard.State) {
					photocard.Pill("STANDALONE", photocard.PillTint(sty.RGB(48, 120, 220)))
				})
				photocard.OverlaySlot(photocard.AnchorTopRight, func(s *photocard.State) {
					photocard.IconButton(icon.SVG(testPlaySVG),
						photocard.IconButtonLabel("Toggle play"),
						photocard.IconButtonActive(active),
						photocard.IconButtonOnClick(func() {
							clicks++
							active.Set(!active.Peek())
						}),
					)
				})
			})
		})
	}

	tt := ui.NewTester(view, 260, 200)
	defer tt.Close()
	if tt.Image() == nil {
		t.Fatal("standalone Viewport + primitives rendered nil image")
	}
	if !tt.HasText("STANDALONE") {
		t.Fatalf("missing STANDALONE pill in %v", tt.Texts())
	}

	tt.Click("Toggle play")
	tt.Frame()
	if clicks != 1 || !active.Peek() {
		t.Fatalf("expected standalone IconButton toggle, clicks=%d active=%v", clicks, active.Peek())
	}

	// Verify ReduceTransparency + HighContrast rendering paths.
	tt.SetPreferences(ui.Preferences{ReduceTransparency: true, HighContrast: true, ReduceMotion: true})
	tt.Frame()
	if tt.Image() == nil {
		t.Fatal("rendered nil image under ReduceTransparency + HighContrast")
	}
}

func TestBottomReplacesShortcutInfoArea(t *testing.T) {
	bmp := sampleBitmap(60, 90, 120)
	selected := ui.NewSignal(false)
	var bottomState *photocard.State

	view := func() {
		ui.Themed(theme.Dark().UI()).Style(sty.Width(sty.Fill), sty.Height(sty.Fill), sty.Padding(16)).Children(func() {
			photocard.New(bmp,
				photocard.Name("Custom bottom card"),
				photocard.Title("IGNORED_SHORTCUT_TITLE"),
				photocard.Subtitle("IGNORED_SHORTCUT_SUB"),
				photocard.Selected(selected),
				photocard.Bottom(func(s *photocard.State) {
					bottomState = s
					ui.Row().Style(sty.Width(sty.Fill), sty.Padding(6, 4), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
						ui.Text(func() string {
							if s.Selected() {
								return "CUSTOM_SELECTED"
							}
							return "CUSTOM_IDLE"
						}).Style(sty.FontSize(12))
						ui.Text("CUSTOM_META").Style(sty.FontSize(11))
					})
				}),
			).Style(sty.Width(220))
		})
	}

	tt := ui.NewTester(view, 280, 260)
	defer tt.Close()
	if bottomState == nil {
		t.Fatal("Bottom callback did not receive *State")
	}
	if tt.HasText("IGNORED_SHORTCUT_TITLE") || tt.HasText("IGNORED_SHORTCUT_SUB") {
		t.Fatalf("Bottom should completely replace shortcut Title/Subtitle, got %v", tt.Texts())
	}
	if !tt.HasText("CUSTOM_IDLE") || !tt.HasText("CUSTOM_META") {
		t.Fatalf("missing custom Bottom content in %v", tt.Texts())
	}

	selected.Set(true)
	tt.Frame()
	if !tt.HasText("CUSTOM_SELECTED") {
		t.Fatalf("Bottom did not react to State.Selected(): %v", tt.Texts())
	}
}
