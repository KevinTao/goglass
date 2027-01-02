// Package diagnostics builds individual views for network diagnostics. The
// caller supplies the data, callbacks, and layout. Each view can stand alone
// or be placed in a card, toolbar, or another container.
//
//	ui.Column().Style(sty.Gap(8)).Children(func() {
//		diagnostics.PublicIP("203.0.113.93")
//		diagnostics.SiteChecks("Site checks", "Checked at 14:02", func() {
//			sitecheck.New("Google", sitecheck.Normal, 846*time.Millisecond)
//		})
//	})
package diagnostics

import (
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/internal/values"
	"github.com/kevintao/goglass/theme"
)

// PublicIP displays a caller-supplied public egress IP address. Accepts a
// static string, signal, memo, or getter.
func PublicIP[V ui.StringValue](ip V) ui.Element {
	return Field("Public egress IP", ip)
}

// Location displays a caller-supplied location. Accepts a static string,
// signal, memo, or getter.
func Location[V ui.StringValue](location V) ui.Element {
	return Field("Location", location)
}

// Field displays a label above its value. Use it for custom field labels.
// Both label and value accept static strings, signals, memos, or getters.
func Field[L, V ui.StringValue](label L, value V) ui.Element {
	c := ui.Current()
	readTheme := theme.Track(c)
	readLabel := values.String(label)
	readValue := values.String(value)

	return ui.Column().Style(sty.Gap(2)).Children(func() {
		ui.Text(readLabel).Style(sty.FontSize(12), sty.TextColor(func() sty.Color { return readTheme().MutedText }))
		ui.Text(readValue).Style(sty.FontSize(17), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
	})
}

// SiteChecks displays an optional title and check time above caller-built
// content. Pass an empty title or check time to omit that text. Both title and
// checked accept static strings, signals, memos, or getters. The callback
// chooses how to build and arrange the results and may be nil.
func SiteChecks[T, C ui.StringValue](title T, checked C, content func()) ui.Element {
	c := ui.Current()
	readTheme := theme.Track(c)
	readTitle := values.String(title)
	readChecked := values.String(checked)

	return ui.Column().Style(sty.Gap(8)).Children(func() {
		ui.Show(func() bool { return readTitle() != "" || readChecked() != "" }, func() {
			ui.Row().Style(sty.Align(sty.Center), sty.Justify(sty.SpaceBetween), sty.Gap(8)).Children(func() {
				ui.Show(func() bool { return readTitle() != "" }, func() {
					ui.Text(readTitle).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(func() sty.Color { return readTheme().Foreground }))
				})
				ui.Show(func() bool { return readChecked() != "" }, func() {
					// Keep the check time aligned as the digits and theme change.
					ui.Text(readChecked).Style(sty.FontSize(12), sty.FontFeatures("tnum, calt=0"), sty.TextColor(func() sty.Color { return readTheme().MutedText })).Role(ui.RoleStatus)
				})
			})
		})
		if content != nil {
			content()
		}
	})
}

var (
	refreshIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M20 6v5h-5M20 11a8 8 0 1 0-2 6"/></svg>`))
	chevronIcon = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 18 6-6-6-6"/></svg>`))
)

// Refresh builds a round icon button. Use button.OnClick and button.Loading
// to wire it to the app's check action and busy state.
func Refresh(opts ...button.Option) button.Button {
	return button.New("", append([]button.Option{
		button.Secondary, button.IconSM, button.Circle(true), button.Name("Recheck"), button.Leading(refreshIcon),
	}, opts...)...)
}

// Details builds a labeled action with a trailing arrow. Use button.OnClick
// to open the app's chosen detail view.
func Details[V ui.StringValue](label V, opts ...button.Option) button.Button {
	return button.New(label, append([]button.Option{
		button.Ghost, button.SM, button.Trailing(chevronIcon),
	}, opts...)...)
}
