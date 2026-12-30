package datepicker

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/theme"
)

// DayState describes one day in the open calendar. Date is in the picker's
// location, normally at midnight (noon for a skipped midnight). Today is
// sampled when the panel opens. Current is the keyboard cursor, independent
// of the committed Selected day.
type DayState struct {
	Date                                        time.Time
	InMonth, Today, Disabled, Selected, Current bool
}

// DayMeta supplies optional decoration. Tint colors the dot and falls back
// to the theme accent. Description defaults to Subtitle. MyGo also announces Tooltip.
type DayMeta struct {
	Subtitle             string
	Indicator            bool
	Tint                 sty.Color
	Tooltip, Description string
}

// DayDecoration opts into 40 DIP calendar rows (normally 28). The callback
// can read reactive values and should only consult prepared application data.
// It receives existing local days including disabled and adjacent dates.
// Nil restores the compact calendar. The last option wins. Metadata never
// adds a focus target or changes bounds, selection or writeback.
func DayDecoration(read func(DayState) DayMeta) Option {
	return optionFunc(func(c *config) { c.decoration = read })
}

func decorateCell(cell ui.Element, number func(), meta func() DayMeta, th func() theme.Theme, selected func() bool, state DayState) {
	c := ui.Current()
	cell.Tooltip(func() string { return meta().Tooltip }).Description(func() string {
		d := meta()
		text := d.Description
		if text == "" {
			text = d.Subtitle
		}
		if text == d.Tooltip {
			return ""
		}
		return text
	})
	size := cell.Size()
	cell.Children(func() {
		ui.Column().IgnoreInput(true).AccessHidden(true).Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Justify(sty.Center)).Children(func() {
			number()
			ui.Show(func() bool { return size.Get().Width >= 32 && meta().Subtitle != "" }, func() {
				ui.Text(func() string { return meta().Subtitle }).Style(sty.Width(sty.Fill), sty.TextAlign(sty.Center), sty.FontSize(10), sty.LineHeight(1.15), sty.SingleLine(true), sty.TextColor(func() sty.Color {
					t := th()
					switch {
					case state.Disabled:
						return t.MutedText
					case selected():
						return t.PrimaryText
					case !state.InMonth:
						return t.MutedText
					default:
						return t.Foreground
					}
				}))
			})
			ui.Show(func() bool { return meta().Indicator }, func() {
				ui.Box().Style(sty.Width(4), sty.Height(4), sty.Radius(2), sty.Background(func() sty.Color {
					t := th()
					switch {
					case state.Disabled:
						return t.MutedText
					case selected():
						return t.PrimaryText
					case state.Today || c.Preferences().HighContrast:
						return t.Foreground
					case meta().Tint.A != 0:
						return meta().Tint
					default:
						return t.Progress
					}
				}))
			})
		})
	})
	if state.Today && !state.Disabled {
		cell.DrawOver(func(p *ui.Painter, r ui.Rect) {
			t := ui.Untrack(th)
			ink := t.Progress
			if ui.Untrack(selected) {
				ink = t.PrimaryText
			}
			p.Fill(ui.Rect{X: r.X + r.W/2 - 5, Y: r.Y + 1, W: 10, H: 2}, ink, 1)
		})
	}
}
