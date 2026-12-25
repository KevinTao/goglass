package motion

import "time"

// Dwell manages the 50ms hover dwell gate for Strong-tier hover swell so quick
// pointer fly-overs never trigger spurious magnification.
type Dwell struct {
	eligible bool
	epoch    uint64
	cancel   func()
}

// Clear cancels any pending dwell timer and invalidates queued callbacks.
func (d *Dwell) Clear() {
	d.eligible = false
	d.epoch++
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}

// Update arms the 50ms dwell timer when ok becomes true and clears it
// immediately when ok is false. Moving while already eligible does not restart
// the timer.
func (d *Dwell) Update(ok bool, after func(time.Duration, func()) func(), fire func()) {
	if !ok {
		d.Clear()
		return
	}
	if d.eligible {
		return
	}
	d.eligible = true
	id := d.epoch
	d.cancel = after(50*time.Millisecond, func() {
		if d.eligible && id == d.epoch {
			d.cancel = nil
			fire()
		}
	})
}
