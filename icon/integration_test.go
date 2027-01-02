package icon_test

import (
	"testing"
	"time"

	"github.com/KevinTao/mygo-pulsoicon/icons"
	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/components/accordion"
	"github.com/kevintao/goglass/components/alert"
	"github.com/kevintao/goglass/components/badge"
	"github.com/kevintao/goglass/components/breadcrumb"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/choicecard"
	"github.com/kevintao/goglass/components/command"
	"github.com/kevintao/goglass/components/dropdown"
	"github.com/kevintao/goglass/components/empty"
	"github.com/kevintao/goglass/components/glasspair"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/components/listbox"
	"github.com/kevintao/goglass/components/menu"
	"github.com/kevintao/goglass/components/navigator"
	"github.com/kevintao/goglass/components/pulsoicon"
	"github.com/kevintao/goglass/components/segmented"
	"github.com/kevintao/goglass/components/sfsymbol"
	"github.com/kevintao/goglass/components/sidebar"
	"github.com/kevintao/goglass/components/stepper"
	"github.com/kevintao/goglass/components/steps"
	"github.com/kevintao/goglass/components/tabs"
	"github.com/kevintao/goglass/components/tagbar"
	"github.com/kevintao/goglass/components/toolbar"
	"github.com/kevintao/goglass/icon"
)

func TestAllIconComponentsSupportSFAndPulsoWithAnimation(t *testing.T) {
	sfAnim := icon.SFOnHover("bell.fill", sfsymbol.EffectWiggle)
	sfBreathe := icon.SF("sparkles", sfsymbol.Animate(sfsymbol.EffectBreathe))
	pulsoBell := icon.Pulso(icons.Bell())
	pulsoHeart := icon.Pulso(icons.Heart(), pulsoicon.Solid(true))

	text := ui.NewSignal("")
	tabIdx := ui.NewSignal(0)
	sideIdx := ui.NewSignal(0)
	segIdx := ui.NewSignal(0)
	ddIdx := ui.NewSignal(0)
	lbIdx := ui.NewSignal(0)
	ccIdx := ui.NewSignal(0)
	navIdx := ui.NewSignal(0)
	stepVal := ui.NewSignal(2.0)
	stepIdx := ui.NewSignal(1)
	cmdOpen := ui.NewSignal(false)
	tagSel := tagbar.NewSelection("a")

	var btn button.Button
	tt := ui.NewTester(func() {
		ui.ScrollView().Style(sty.Width(sty.Fill), sty.Height(sty.Fill)).Children(func() {
			ui.Column().Style(sty.Gap(8), sty.Padding(8)).Children(func() {
				btn = button.New("Notify", button.LeadingIcon(pulsoBell), button.TrailingIcon(sfAnim))
				input.New(text, input.LeadingIcon(pulsoBell), input.TrailingIcon(sfBreathe))
				badge.New("Live", badge.LeadingIcon(sfBreathe), badge.TrailingIcon(pulsoHeart))
				alert.New("Heads up", alert.IconSpec(sfBreathe))
				empty.New("Nothing here", empty.IconSpec(pulsoBell))
				menu.New("Actions", []menu.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				}, menu.LeadingIcon(sfAnim))
				tabs.New(tabIdx, []tabs.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				sidebar.New(sideIdx, []sidebar.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				segmented.New(segIdx, []segmented.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				dropdown.New(ddIdx, []dropdown.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				accordion.New([]accordion.Item{
					{Title: "Bell", LeadingIcon: pulsoBell, Body: func() { ui.Text("Body") }},
					{Title: "Spark", LeadingIcon: sfAnim, Body: func() { ui.Text("Body") }},
				})
				command.New(cmdOpen, []command.Item{
					{Label: "Bell", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				breadcrumb.New([]breadcrumb.Item{
					{Label: "Home", LeadingIcon: pulsoBell},
					{Label: "Spark", LeadingIcon: sfAnim},
				})
				toolbar.New([]toolbar.Action{
					{ID: "bell", Label: "Bell", IconSpec: pulsoBell, OnClick: func() {}},
					{ID: "spark", Label: "Spark", IconSpec: sfAnim, OnClick: func() {}},
				})
				listbox.New(lbIdx, []listbox.Item{
					{Label: "Bell", IconSpec: pulsoBell},
					{Label: "Spark", IconSpec: sfAnim},
				})
				glasspair.New(
					glasspair.Item{Label: "Like", IconSpec: pulsoHeart, OnClick: func() {}},
					glasspair.Item{Label: "Spark", IconSpec: sfAnim, OnClick: func() {}},
				)
				navigator.New(navIdx, []navigator.Item{
					{Label: "Bell", IconSpec: pulsoBell, Body: func() { ui.Text("A") }},
					{Label: "Spark", IconSpec: sfAnim, Body: func() { ui.Text("B") }},
				})
				stepper.New(stepVal, 0, 10, stepper.IconSpecs(pulsoBell, sfAnim))
				choicecard.New(ccIdx, []choicecard.Item{
					{Label: "One", SelectedIconSpec: pulsoHeart, UnselectedIconSpec: sfAnim},
					{Label: "Two"},
				}, choicecard.SelectedIconSpec(sfBreathe))
				steps.New(stepIdx, []steps.Item{
					{Title: "Done", CompletedIconSpec: pulsoHeart},
					{Title: "Active", IconSpec: sfBreathe},
					{Title: "Err", Status: steps.StatusError, ErrorIconSpec: pulsoBell},
				})
				tagbar.New(tagSel, []tagbar.Item{{ID: "a", Name: "Spring"}}, tagbar.WithIcons(tagbar.Icons{
					TagSpec:    pulsoBell,
					CheckSpec:  sfBreathe,
					SearchSpec: sfAnim,
				}))
			})
		})
	}, 640, 800)
	defer tt.Close()

	tt.Frame()
	// Hover the button to exercise both PulsoIcon and SFOnHover animations.
	tt.MoveTo(btn.Bounds().Center())
	tt.Advance(180 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 1, Y: 1})
	tt.Advance(300 * time.Millisecond)

	if len(tt.Untracked())+len(tt.OwnedWrites())+len(tt.StaticEffects()) != 0 {
		t.Fatalf("reactivity diagnostics: untracked=%v owned=%v static=%v", tt.Untracked(), tt.OwnedWrites(), tt.StaticEffects())
	}
}
