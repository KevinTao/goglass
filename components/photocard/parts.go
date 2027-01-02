package photocard

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/internal/values"
)

// Content builds custom children inside a PhotoCard Frame with direct access to
// its reactive State. Useful when composing Viewport, OverlaySlot, Scrim, and
// Info in a custom layout.
func Content(build func(*State)) Option {
	return optionFunc(func(cfg *config) { cfg.content = build })
}

// Media replaces the default image rendering inside New's photo viewport with
// custom content (for example a video surface, collage, or custom canvas),
// clipped to the viewport's concentric inner radius while keeping all frame
// optics, overlays, and info slots intact.
func Media(build func(*State)) Option {
	return optionFunc(func(cfg *config) { cfg.media = build })
}

// Bottom replaces New's default bottom info strip (Title, Subtitle, Trailing,
// Footer) with a fully custom bottom section built by the caller. When Bottom
// is unset, Title/Subtitle/Trailing/Footer act as a shortcut that renders the
// built-in Info strip; when Bottom is set, the caller owns the entire bottom
// area and can stack arbitrary components with direct access to *State.
func Bottom(build func(*State)) Option {
	return optionFunc(func(cfg *config) { cfg.bottom = build })
}

// Frame builds the concentric glass PhotoCard shell without prescribing its
// inner layout. Descendants can read the card's reactive State via
// Use(ui.Current()) or via Content(func(*State)), and compose Viewport,
// OverlaySlot, Scrim, Pill, IconButton, and Info freely.
//
//	photocard.Frame(
//		photocard.Lens(true),
//		photocard.Selected(sel),
//		photocard.OnClick(open),
//	).Children(func() {
//		photocard.Viewport(bmp).Children(func() {
//			photocard.Scrim(photocard.ScrimVisibility(photocard.OnHover))
//			photocard.OverlaySlot(photocard.AnchorBottomLeft, func(s *photocard.State) {
//				photocard.Info(photocard.InfoTitle("Kyoto"), photocard.InfoOnMedia(true))
//			})
//		})
//	})
func Frame(opts ...Option) PhotoCard {
	el, st, _ := buildFrame(opts)
	if !el.Valid() {
		return PhotoCard{Element: el}
	}
	if st != nil && st.frameContent != nil {
		el.Children(func() { st.frameContent(st) })
	}
	return PhotoCard{Element: el}
}

// ViewportOption configures a composable photo Viewport.
type ViewportOption interface{ applyViewport(*viewportConfig) }

type viewportOptionFunc func(*viewportConfig)

func (f viewportOptionFunc) applyViewport(c *viewportConfig) { f(c) }

type viewportConfig struct {
	aspectRatio float32
	height      float32
	fit         ui.Fit
	radius      *float32
	darkImage   ui.ImageSource
	placeholder func()
	media       func(*State)
	border      bool
	children    func(*State)
}

// ViewportAspectRatio sets the viewport's width/height ratio (default 4/3).
// Ignored when ViewportHeight is positive.
func ViewportAspectRatio(ratio float32) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) {
		if ratio > 0 {
			c.aspectRatio = ratio
		}
	})
}

// ViewportHeight pins the viewport to a fixed height in DIPs instead of
// deriving it from ViewportAspectRatio.
func ViewportHeight(height float32) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.height = height })
}

// ViewportFit selects how src fills the viewport (default ui.Cover).
func ViewportFit(fit ui.Fit) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.fit = fit })
}

// ViewportRadius overrides the viewport's rounded corner radius in DIPs
// (defaults to the enclosing PhotoCard's InnerRadius).
func ViewportRadius(radius float32) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) {
		if radius >= 0 {
			r := radius
			c.radius = &r
		}
	})
}

// ViewportDarkImage supplies an alternate image source for dark themes.
func ViewportDarkImage(src ui.ImageSource) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.darkImage = src })
}

// ViewportPlaceholder builds custom content when src is nil and ViewportMedia
// is not set.
func ViewportPlaceholder(build func()) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.placeholder = build })
}

// ViewportMedia replaces image/placeholder painting with custom clipped UI
// content (for example a video player, collage, or canvas).
func ViewportMedia(build func(*State)) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.media = build })
}

// ViewportBorder toggles the subtle inner seating hairline around the viewport
// (default true).
func ViewportBorder(enabled bool) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.border = enabled })
}

// ViewportChildren builds overlay children inside the viewport with direct
// access to the enclosing PhotoCard State. Callers may also chain .Children(...)
// directly on the returned ui.Element.
func ViewportChildren(build func(*State)) ViewportOption {
	return viewportOptionFunc(func(c *viewportConfig) { c.children = build })
}

// Viewport renders the concentric inner photo viewport. Inside a PhotoCard
// Frame, it automatically inherits InnerRadius and theme tokens. Callers can
// nest Scrim, OverlaySlot, Pill, IconButton, or custom elements inside its
// children.
func Viewport(src ui.ImageSource, opts ...ViewportOption) ui.Element {
	cfg := viewportConfig{
		aspectRatio: 4.0 / 3.0,
		fit:         ui.Cover,
		border:      true,
	}
	for _, o := range opts {
		if o != nil {
			o.applyViewport(&cfg)
		}
	}
	c := ui.Current()
	st := Use(c)
	readTheme := st.themeReader(c)
	innerRadius := st.InnerRadius()
	if cfg.radius != nil {
		innerRadius = *cfg.radius
	}

	photoBox := ui.Box().Style(sty.Width(sty.Fill), sty.Radius(innerRadius), sty.ZIndex(1))
	if cfg.height > 0 {
		photoBox.Style(sty.Height(cfg.height))
	} else {
		photoBox.Style(sty.AspectRatio(cfg.aspectRatio))
	}

	ui.Effect(func() { readTheme(); photoBox.Repaint() })
	photoBox.Draw(func(p *ui.Painter, r ui.Rect) {
		t := ui.Untrack(readTheme)
		photoBg := photoMatColor(t)
		photoEdge := sty.RGB(255, 255, 255).Alpha(0.06)
		if !t.Dark {
			photoEdge = sty.RGB(0, 0, 0).Alpha(0.08)
		}
		p.Clip(r, innerRadius, func() {
			p.Fill(r, photoBg, 0)
			if cfg.media == nil {
				if src != nil {
					image := src
					if p.Theme().Dark && cfg.darkImage != nil {
						image = cfg.darkImage
					}
					p.Image(image, r, cfg.fit)
				} else if cfg.placeholder == nil {
					drawPlaceholderIcon(p, r, t)
				}
			}
		})
		if cfg.border {
			p.Border(r, photoEdge, t.Hairline, innerRadius)
		}
	})

	if cfg.media != nil {
		photoBox.Children(func() {
			ui.Box().Style(
				sty.Position(sty.Absolute),
				sty.Top(0), sty.Left(0), sty.Right(0), sty.Bottom(0),
				sty.Radius(innerRadius),
				sty.Overflow(sty.Clip),
				sty.ZIndex(1),
			).Children(func() {
				cfg.media(st)
			})
		})
	} else if src == nil && cfg.placeholder != nil {
		photoBox.Children(func() {
			ui.Box().Style(
				sty.Width(sty.Fill),
				sty.Height(sty.Fill),
				sty.Align(sty.Center),
				sty.Justify(sty.Center),
				sty.ZIndex(1),
			).Children(cfg.placeholder)
		})
	}

	if cfg.children != nil {
		photoBox.Children(func() { cfg.children(st) })
	}

	return photoBox
}

// InfoOption configures a composable PhotoCard Info caption strip.
type InfoOption interface{ applyInfo(*infoConfig) }

type infoOptionFunc func(*infoConfig)

func (f infoOptionFunc) applyInfo(c *infoConfig) { f(c) }

type infoConfig struct {
	title         func() string
	subtitle      func() string
	trailing      func()
	footer        func()
	padY, padX    *float32
	onMedia       bool
	titleStyle    []sty.Attr
	subtitleStyle []sty.Attr
	size          *Size
}

// InfoTitle sets the primary caption line in Info. Supports reactive ui.StringValue.
func InfoTitle[V ui.StringValue](title V) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.title = values.String(title) })
}

// InfoSubtitle sets the secondary metadata line in Info. Supports reactive ui.StringValue.
func InfoSubtitle[V ui.StringValue](subtitle V) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.subtitle = values.String(subtitle) })
}

// InfoTrailing builds a right-aligned slot beside the title/subtitle column.
func InfoTrailing(build func()) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.trailing = build })
}

// InfoFooter builds an extra row below the title/subtitle row (or standalone
// when Title/Subtitle are omitted).
func InfoFooter(build func()) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.footer = build })
}

// InfoPadding overrides the vertical and horizontal padding of Info in DIPs.
func InfoPadding(y, x float32) InfoOption {
	return infoOptionFunc(func(c *infoConfig) {
		vy, vx := y, x
		c.padY, c.padX = &vy, &vx
	})
}

// InfoOnMedia switches Info's text palette to high-contrast light ink suited
// for overlaying directly on top of a photo and dark Scrim regardless of theme.
func InfoOnMedia(onMedia bool) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.onMedia = onMedia })
}

// InfoTitleStyle appends local style attributes to the title text after defaults.
func InfoTitleStyle(attrs ...sty.Attr) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.titleStyle = append(c.titleStyle, attrs...) })
}

// InfoSubtitleStyle appends local style attributes to the subtitle text after defaults.
func InfoSubtitleStyle(attrs ...sty.Attr) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.subtitleStyle = append(c.subtitleStyle, attrs...) })
}

// InfoSize overrides the typography and spacing preset (defaults to the
// enclosing PhotoCard's Size).
func InfoSize(s Size) InfoOption {
	return infoOptionFunc(func(c *infoConfig) { c.size = &s })
}

// Info renders the structured caption strip (Title, Subtitle, Trailing, Footer).
// It can be placed below Viewport inside a Frame, or overlaid inside Viewport
// (with InfoOnMedia(true) over a Scrim) for full-bleed photo cards.
func Info(opts ...InfoOption) ui.Element {
	cfg := infoConfig{}
	for _, o := range opts {
		if o != nil {
			o.applyInfo(&cfg)
		}
	}
	c := ui.Current()
	st := Use(c)
	readTheme := st.themeReader(c)
	sz := st.Size()
	if cfg.size != nil {
		sz = *cfg.size
	}
	m := metricsFor(sz)

	hasInfo := func() bool {
		return (cfg.title != nil && cfg.title() != "") ||
			(cfg.subtitle != nil && cfg.subtitle() != "") ||
			cfg.trailing != nil ||
			cfg.footer != nil
	}
	hasHeaderRow := func() bool {
		return (cfg.title != nil && cfg.title() != "") ||
			(cfg.subtitle != nil && cfg.subtitle() != "") ||
			cfg.trailing != nil
	}

	padTop, padRight, padBottom, padLeft := m.infoPadY+1, m.infoPadX, m.infoPadY-1, m.infoPadX
	if cfg.padY != nil && cfg.padX != nil {
		padTop, padBottom = *cfg.padY, *cfg.padY
		padLeft, padRight = *cfg.padX, *cfg.padX
	}

	titleColor := func() sty.Color {
		if cfg.onMedia {
			return sty.RGB(255, 255, 255)
		}
		return readTheme().Foreground
	}
	subColor := func() sty.Color {
		if cfg.onMedia {
			return sty.RGB(255, 255, 255).Alpha(0.78)
		}
		return readTheme().MutedText
	}

	var col ui.Element
	ui.Show(hasInfo, func() {
		col = ui.Column().Style(sty.Width(sty.Fill), sty.Gap(4), sty.Padding(padTop, padRight, padBottom, padLeft), sty.ZIndex(1)).Children(func() {
			ui.Show(hasHeaderRow, func() {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(6)).Children(func() {
					ui.Column().Style(sty.Grow(1), sty.Shrink(1), sty.MinWidth(0), sty.Gap(m.infoGap)).Children(func() {
						if cfg.title != nil {
							ui.Show(func() bool { return cfg.title() != "" }, func() {
								el := ui.Text(cfg.title).Style(
									sty.FontSize(m.titleFont),
									sty.FontWeight(500),
									sty.LineHeight(1.3),
									sty.TextColor(titleColor),
									sty.SingleLine(true),
									sty.Ellipsis("…"),
									sty.Shrink(1),
									sty.MinWidth(0),
								)
								if len(cfg.titleStyle) > 0 {
									el.Style(cfg.titleStyle...)
								}
							})
						}
						if cfg.subtitle != nil {
							ui.Show(func() bool { return cfg.subtitle() != "" }, func() {
								el := ui.Text(cfg.subtitle).Style(
									sty.FontSize(m.subFont),
									sty.LineHeight(1.25),
									sty.TextColor(subColor),
									sty.SingleLine(true),
									sty.Ellipsis("…"),
									sty.Shrink(1),
									sty.MinWidth(0),
								)
								if len(cfg.subtitleStyle) > 0 {
									el.Style(cfg.subtitleStyle...)
								}
							})
						}
					})
					if cfg.trailing != nil {
						ui.Row().Style(sty.Shrink(0), sty.Align(sty.Center)).Children(cfg.trailing)
					}
				})
			})
			if cfg.footer != nil {
				ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center)).Children(cfg.footer)
			}
		})
	})
	return col
}
