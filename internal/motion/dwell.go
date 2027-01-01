package motion

import (
	"github.com/egoist/mygo/ui"

	pub "github.com/kevintao/goglass/motion"
)

type Dwell = pub.Dwell

// HoverReady delays only magnification. A quick pass still gets immediate
// color feedback. Losing eligibility cancels both pending and active dwell.
func HoverReady(c *ui.Context, eligible func() bool) func() bool {
	var dwell Dwell
	ready := ui.NewSignal(false)
	ui.Watch(eligible, func(ok, _ bool) {
		dwell.Update(ok, c.After, func() { ready.Set(true) })
		if !ok {
			ready.Set(false)
		}
	})
	ui.OnCleanup(dwell.Clear)
	return ready.Get
}
