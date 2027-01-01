package motion

import (
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/feedback"
)

// PressFeedback resolves a decorative press independently of selection and focus.
// Keep the original animation alive when the policy changes while held.
func PressFeedback(el ui.Element, scale float32, src feedback.Source) func() float32 {
	c := ui.Current()
	press := PressScale(el, scale)
	return func() float32 {
		gain := feedback.Resolve(feedback.Read(src), feedback.None, feedback.None, true, c.Preferences()).Gain
		return 1 + (press.Get()-1)*gain
	}
}
