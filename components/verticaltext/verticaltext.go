// Package verticaltext sets a short label in one upright column. The full
// string is read as one name. A cover button can own that name instead.
//
//	verticaltext.New("江南纪行", verticaltext.GlyphGap(3),
//		verticaltext.MaxGlyphs(6), verticaltext.TextStyle(sty.FontSize(14)),
//	).Style(sty.Width(26))
package verticaltext

import (
	"math"
	"slices"
	"unicode"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/go-text/typesetting/segmenter"

	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// VerticalText is a noninteractive label without its own surface.
type VerticalText struct{ ui.Element }

// Option configures a column before New builds it.
type Option interface{ apply(*config) }
type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }

type config struct {
	gap        func() float32
	limit      func() int
	style      []sty.Attr
	align      sty.Alignment
	overflow   OverflowMode
	latin      Latin
	decorative bool
}

// GlyphGap sets extra DIPs between rows. Negative and nonfinite values use zero.
func GlyphGap[V values.Float32Value](v V) Option {
	read := values.Float32(v)
	return optionFunc(func(c *config) {
		c.gap = func() float32 {
			if n := read(); n > 0 && !math.IsInf(float64(n), 0) {
				return n
			}
			return 0
		}
	})
}

// MaxGlyphs limits grapheme clusters, including the ellipsis. Nonpositive
// values leave the short label unlimited (default).
func MaxGlyphs[V values.IntValue](v V) Option {
	return optionFunc(func(c *config) { c.limit = values.Int(v) })
}

// TextStyle overrides the 14 DIP theme foreground typography of each row.
func TextStyle(attrs ...sty.Attr) Option {
	return optionFunc(func(c *config) { c.style = attrs })
}

// Align places rows horizontally at sty.Start, sty.Center (default) or
// sty.End. Other alignments use the center.
func Align(a sty.Alignment) Option {
	if a != sty.Start && a != sty.End {
		a = sty.Center
	}
	return optionFunc(func(c *config) { c.align = a })
}

// OverflowMode controls truncation at MaxGlyphs.
type OverflowMode uint8

const (
	Ellipsis OverflowMode = iota
	Truncate
)

// Overflow selects Ellipsis (default and fallback) or Truncate.
func Overflow(mode OverflowMode) Option {
	return optionFunc(func(c *config) { c.overflow = mode })
}

// Latin controls how ASCII letters and digits occupy rows.
type Latin uint8

const (
	Upright Latin = iota
	Pairs
)

// LatinMode selects one cluster per row (Upright, the default and fallback)
// or horizontal Pairs of ASCII letters and digits. Each still counts separately.
func LatinMode(mode Latin) Option {
	return optionFunc(func(c *config) { c.latin = mode })
}

// Decorative hides the label from assistive technology. Use it when the
// parent already supplies the full name.
func Decorative(v bool) Option {
	return optionFunc(func(c *config) { c.decorative = v })
}

// New reads static or reactive text without writing it back. Empty text
// renders no rows. Line breaks occupy a space. A shorter layout clips the
// column from the bottom without changing MaxGlyphs or the accessible name.
func New[V ui.StringValue](text V, opts ...Option) VerticalText {
	read := values.String(text)
	cfg := config{align: sty.Center, limit: values.Int(0), gap: values.Float32(0)}
	for _, opt := range opts {
		if opt != nil {
			opt.apply(&cfg)
		}
	}
	th := theme.Track(ui.Current())
	el := ui.Column().IgnoreInput(true).Style(sty.Align(cfg.align), sty.Gap(cfg.gap), sty.Overflow(sty.Clip))
	if cfg.decorative {
		el.AccessHidden(true)
	} else {
		el.Role(ui.RoleText).Label(read).AccessHidden(func() bool { return read() == "" })
	}
	rows := ui.NewMemoFunc(func() []string {
		return split(read(), cfg.limit(), cfg.overflow, cfg.latin)
	}, slices.Equal)
	el.Children(func() {
		ui.DynamicOn(func() int { return len(rows.Get()) }, func(n int) {
			for i := range n {
				ui.Text(func() string {
					if lines := rows.Get(); i < len(lines) {
						return lines[i]
					}
					return ""
				}).AccessHidden(true).Style(sty.FontSize(14), sty.LineHeight(1.1),
					sty.TextColor(func() sty.Color { return th().Foreground })).Style(cfg.style...).
					Style(sty.SingleLine(true), sty.Shrink(0))
			}
		})
	})
	return VerticalText{el}
}

func split(text string, limit int, overflow OverflowMode, latin Latin) []string {
	var seg segmenter.Segmenter
	seg.Init([]rune(text))
	it := seg.GraphemeIterator()
	var rows []string
	for it.Next() {
		if limit > 0 && len(rows) == limit {
			if overflow != Truncate {
				rows[limit-1] = "…"
			}
			break
		}
		g := it.Grapheme().Text
		if unicode.IsSpace(g[0]) {
			rows = append(rows, "\u00a0")
		} else {
			rows = append(rows, string(g))
		}
	}
	if latin == Pairs {
		out := rows[:0]
		for _, s := range rows {
			if n := len(out); n > 0 && alnum(out[n-1]) && alnum(s) {
				out[n-1] += s
			} else {
				out = append(out, s)
			}
		}
		clear(rows[len(out):])
		return out
	}
	return rows
}

func alnum(s string) bool {
	return len(s) == 1 && ('a' <= s[0] && s[0] <= 'z' || 'A' <= s[0] && s[0] <= 'Z' || '0' <= s[0] && s[0] <= '9')
}
