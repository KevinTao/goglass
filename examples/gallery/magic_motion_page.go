package main

import (
	"fmt"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/motion/fx"
	"github.com/kevintao/goglass/theme"
)

type feedEvent struct {
	id     string
	title  string
	detail string
	tag    string
}

type magicMotionDemo struct {
	dockLast   *ui.Signal[string]
	feedItems  []feedEvent
	feedRev    *ui.Signal[int]
	feedNextID int
}

func newMagicMotionDemo() magicMotionDemo {
	return magicMotionDemo{
		dockLast: ui.NewSignal("Hover across icons or click one"),
		feedItems: []feedEvent{
			{id: "ev-3", title: "Refraction cache warmed", detail: "120fps glass pipeline ready", tag: "Optics"},
			{id: "ev-2", title: "Snapshot synced", detail: "48 items verified in 14ms", tag: "Sync"},
			{id: "ev-1", title: "Workspace connected", detail: "Native Metal renderer active", tag: "System"},
		},
		feedRev:    ui.NewSignal(0),
		feedNextID: 4,
	}
}

func (m *magicMotionDemo) pushFeedEvent() {
	templates := []struct {
		title, detail, tag string
	}{
		{"Glass lens calibrated", "Edge refraction & specular updated", "Optics"},
		{"Background index complete", "2,400 photos ready for scrub", "Library"},
		{"Theme palette resolved", "Light & Dark Oklab ramps synced", "Theme"},
		{"Keychain check passed", "Local session token refreshed", "Security"},
	}
	tpl := templates[(m.feedNextID-1)%len(templates)]
	ev := feedEvent{
		id:     fmt.Sprintf("ev-%d", m.feedNextID),
		title:  fmt.Sprintf("%s #%d", tpl.title, m.feedNextID),
		detail: tpl.detail,
		tag:    tpl.tag,
	}
	m.feedNextID++
	next := make([]feedEvent, 0, min(len(m.feedItems)+1, 5))
	next = append(next, ev)
	for i := 0; i < len(m.feedItems) && len(next) < 5; i++ {
		next = append(next, m.feedItems[i])
	}
	m.feedItems = next
	m.feedRev.Set(m.feedRev.Peek() + 1)
}

func (m *magicMotionDemo) trimFeedEvent() {
	if len(m.feedItems) <= 1 {
		return
	}
	m.feedItems = m.feedItems[:len(m.feedItems)-1]
	m.feedRev.Set(m.feedRev.Peek() + 1)
}

func (app *demo) magicMotionPage(c *ui.Context) {
	m := &app.magicMotion
	readTheme := theme.Track(c)
	fgColor := func() sty.Color { return readTheme().Foreground }
	mutedColor := func() sty.Color { return readTheme().MutedText }
	accentColor := func() sty.Color { return readTheme().Accent }

	group := func(title, hint string, body func()) {
		ui.Column().Style(sty.Width(sty.Fill), sty.Gap(10)).Children(func() {
			ui.Column().Style(sty.Width(sty.Fill), sty.Gap(3)).Children(func() {
				ui.Text(title).Style(sty.FontSize(14), sty.FontWeight(600), sty.TextColor(fgColor))
				ui.Text(hint).Style(sty.FontSize(12), sty.TextColor(app.note()))
			})
			body()
		})
	}

	// 1. Proximity Dock (fx.Dock) — experimental
	group("Proximity dock", "Glide the pointer across the Liquid Glass tray for continuous spring magnification.",
		func() {
			dockItems := []fx.DockItem{
				{Label: "Overview", Icon: iconGrid, Color: sty.RGB(59, 130, 246), OnClick: func() { m.dockLast.Set("Opened Overview") }},
				{Label: "Appearance", Icon: iconSun, Color: sty.RGB(245, 158, 11), OnClick: func() { m.dockLast.Set("Opened Appearance") }},
				{Label: "Optics", Icon: iconSparkle, Color: sty.RGB(139, 92, 246), OnClick: func() { m.dockLast.Set("Opened Optics") }},
				{Label: "Cards", Icon: iconCard, Color: sty.RGB(16, 185, 129), OnClick: func() { m.dockLast.Set("Opened Cards") }},
				{Label: "Tabs", Icon: iconTabs, Color: sty.RGB(236, 72, 153), OnClick: func() { m.dockLast.Set("Opened Tabs") }},
				{Label: "Settings", Icon: iconSettings, Color: sty.RGB(100, 116, 139), OnClick: func() { m.dockLast.Set("Opened Settings") }},
			}
			ui.Column().Style(sty.Gap(10), sty.Align(sty.Start)).Children(func() {
				fx.Dock(dockItems,
					fx.DockIconSize(42),
					fx.DockMagnification(64),
					fx.DockDistance(136),
					fx.DockLens(!app.softwareLens),
				)
				badge.New(m.dockLast.Get, append(app.badgeOptions(), badge.SM)...)
			})
		})

	// 2. Spring Feed List (fx.AnimatedList)
	group("Spring feed list", "Push new events to watch incoming rows spring in while existing rows glide down.",
		func() {
			ui.Column().Style(sty.Width(380), sty.Gap(10)).Children(func() {
				ui.Row().Style(sty.Gap(8), sty.Wrap(true)).Children(func() {
					button.New("Push Event", app.buttonOptions(button.Primary, button.SM)...).OnClick(func() {
						m.pushFeedEvent()
					})
					button.New("Trim Oldest", app.buttonOptions(button.Glass, button.SM)...).OnClick(func() {
						m.trimFeedEvent()
					})
				})

				fx.AnimatedList(func() []feedEvent {
					m.feedRev.Get()
					return m.feedItems
				}, func(ev feedEvent) string { return ev.id }, func(ev feedEvent) {
					ui.Row().Style(
						sty.Width(sty.Fill),
						sty.Height(52),
						sty.Padding(0, 14),
						sty.Radius(12),
						sty.Background(accentColor),
						sty.Align(sty.Center),
						sty.Justify(sty.SpaceBetween),
					).Children(func() {
						ui.Column().Style(sty.Gap(2)).Children(func() {
							ui.Text(ev.title).Style(sty.FontSize(13), sty.FontWeight(600), sty.TextColor(fgColor))
							ui.Text(ev.detail).Style(sty.FontSize(11), sty.TextColor(mutedColor))
						})
						badge.New(ev.tag, append(app.badgeOptions(), badge.SM)...)
					})
				}, fx.ListRowHeight(52), fx.ListGap(8))
			})
		})
}
