// Package diagnostics builds individual views for network diagnostics. The
// caller supplies the data, callbacks, and layout. Each view can stand alone
// or be placed in a card, toolbar, or another container.
//
//	ui.Column(c).Gap(8).Children(func() {
//		diagnostics.PublicIP(c, "203.0.113.93")
//		diagnostics.SiteChecks(c, "Site checks", "Checked at 14:02", func() {
//			sitecheck.New(c, "Google", sitecheck.Normal, 846*time.Millisecond)
//		})
//	})
package diagnostics

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/theme"
)

// PublicIP displays a caller-supplied public egress IP address.
func PublicIP(c *ui.Context, ip string) ui.Element {
	return Field(c, "Public egress IP", ip)
}

// Location displays a caller-supplied location.
func Location(c *ui.Context, location string) ui.Element {
	return Field(c, "Location", location)
}

// Field displays a label above its value. Use it for custom field labels.
func Field(c *ui.Context, label, value string) ui.Element {
	t := theme.Resolve(c)
	return ui.Column(c).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.MutedText)
		ui.Text(c, value).FontSize(17).FontWeight(600).TextColor(t.Foreground)
	})
}

// SiteChecks displays an optional title and check time above caller-built
// content. Pass an empty title or check time to omit that text. The callback
// chooses how to build and arrange the results and may be nil.
func SiteChecks(c *ui.Context, title, checked string, content func()) ui.Element {
	t := theme.Resolve(c)
	return ui.Column(c).Gap(8).Children(func() {
		if title != "" || checked != "" {
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				if title != "" {
					ui.Text(c, title).FontSize(13).FontWeight(600).TextColor(t.Foreground)
				}
				if checked != "" {
					ui.Text(c, checked).Key("checked-at").FontSize(12).TextColor(t.MutedText).Role(ui.RoleStatus)
				}
			})
		}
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
func Refresh(c *ui.Context, opts ...button.Option) button.Button {
	return button.New(c, "", append([]button.Option{
		button.Secondary, button.IconSM, button.Circle(true), button.Name("Recheck"), button.Leading(refreshIcon),
	}, opts...)...)
}

// Details builds a labeled action with a trailing arrow. Use button.OnClick
// to open the app's chosen detail view.
func Details(c *ui.Context, label string, opts ...button.Option) button.Button {
	return button.New(c, label, append([]button.Option{
		button.Ghost, button.SM, button.Trailing(chevronIcon),
	}, opts...)...)
}
