package photocard

import (
	"time"

	sty "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/kevintao/goglass/icon"
	"github.com/kevintao/goglass/internal/motion"
	"github.com/kevintao/goglass/internal/values"
)

// Feedback selects how the built-in heart acknowledges an accepted request.
type Feedback uint8

const (
	None Feedback = iota
	Pulse
	Pop
	Stamp
)

// FavoriteFeedback selects the icon-only confirmation. The default is Pop.
// Unknown modes, Animated(false) and ReduceMotion disable confirmation motion.
// Removing a favorite fades the filled icon over its outline.
func FavoriteFeedback(mode Feedback) Option {
	return optionFunc(func(c *config) { c.feedback = mode })
}

// FavoriteLabels names the add and remove actions. Empty strings keep
// "Favorite photo" and "Unfavorite photo", respectively.
func FavoriteLabels(add, remove string) Option {
	return optionFunc(func(c *config) { c.addLabel, c.removeLabel = add, remove })
}

// FavoriteID identifies the photo in a recycled card. A change cancels
// pending confirmations. Unnecessary for rows keyed by stable photo ID.
func FavoriteID[V ui.StringValue](id V) Option {
	return optionFunc(func(c *config) { c.favoriteID = values.String(id) })
}

// FavoriteCommit runs apply once on the UI thread if this request is still
// current. Pass nil to reject. It returns true only if apply actually changed
// Favorite to the requested state. Never call it from a worker goroutine.
type FavoriteCommit func(apply func()) bool

// OnFavoriteRequest is the asynchronous alternative to OnFavorite. The last
// handler option wins. On success pass the caller's state update to commit
// in a UI event. Superseded, disabled, externally changed or unmounted cards
// discard stale commits without running the update.
//
//	photocard.OnFavoriteRequest(func(next bool, commit photocard.FavoriteCommit) {
//	    save(next, func(ok bool) { // delivered on the UI thread
//	        if ok { commit(func() { favorite.Set(next) }) } else { commit(nil) }
//	    })
//	})
func OnFavoriteRequest(fn func(next bool, commit FavoriteCommit)) Option {
	return optionFunc(func(c *config) { c.onFavoriteRequest = fn; c.onFavorite = nil })
}

type favoriteState struct {
	id                       string
	active, disabled, reduce bool
}

type favoriteAction struct {
	click       func()
	scale, fade *ui.Animated
}

func newFavoriteAction(cfg config) *favoriteAction {
	c := ui.Current()
	a := &favoriteAction{}
	if cfg.animated && cfg.feedback >= Pulse && cfg.feedback <= Stamp {
		a.scale = ui.NewAnimated(1, motion.Toggle)
		a.fade = ui.NewAnimated(0, motion.Timed(motion.Color.Duration, ui.EaseOut))
	}
	read := func() favoriteState {
		s := favoriteState{active: cfg.favorite(), disabled: cfg.disabled(), reduce: c.Preferences().ReduceMotion}
		if cfg.favoriteID != nil {
			s.id = cfg.favoriteID()
		}
		return s
	}
	var revision uint64
	var current favoriteState
	// Remember our own accepted write before the watch flushes. All other
	// changes invalidate pending work and settle any interrupted animation.
	ui.Watch(read, func(s, _ favoriteState) {
		if s != current {
			if s.id != current.id || s.active != current.active || s.disabled != current.disabled {
				revision++
			}
			current = s
			if a.scale != nil {
				a.scale.Jump(1)
				a.fade.Jump(0)
			}
		}
	})
	ui.OnCleanup(func() { revision++ })
	a.click = func() {
		before := ui.Untrack(read)
		if before.disabled {
			return
		}
		next := !before.active
		revision++
		token := revision
		commit := func(apply func()) bool {
			if revision != token {
				return false
			}
			revision++
			now := ui.Untrack(read)
			if apply == nil || now.disabled || now.id != before.id || now.active != before.active {
				return false
			}
			apply()
			after := ui.Untrack(read)
			if after.disabled || after.id != before.id || after.active != next {
				return false
			}
			current = after
			if a.scale != nil && !after.reduce {
				a.play(cfg.feedback, next)
			}
			return true
		}
		if cfg.onFavoriteRequest != nil {
			cfg.onFavoriteRequest(next, commit)
		} else {
			commit(func() { cfg.onFavorite(next) })
		}
	}
	return a
}

func (a *favoriteAction) play(mode Feedback, add bool) {
	a.fade.Jump(0)
	if !add {
		a.scale.Jump(1)
		a.fade.Jump(1)
		a.fade.Set(0)
		return
	}
	switch mode {
	case Stamp:
		a.scale.Play([]ui.Keyframe{
			{Value: 1.12},
			{At: 65 * time.Millisecond, Value: .94, Ease: ui.EaseOut},
			{At: 120 * time.Millisecond, Value: 1.03, Ease: ui.EaseOut},
			{At: 180 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		})
	case Pulse:
		a.scale.Play([]ui.Keyframe{
			{Value: 1},
			{At: 90 * time.Millisecond, Value: 1.12, Ease: ui.EaseOut},
			{At: 210 * time.Millisecond, Value: 1, Ease: ui.EaseOut},
		})
	case Pop:
		a.scale.Jump(1.24)
		a.scale.Set(1)
	}
}

func (a *favoriteAction) icon(ic, filled icon.Spec, size float32, enabled bool) {
	el := ic.Mount(icon.MountOptions{Size: size})
	if a == nil || a.scale == nil {
		return
	}
	el.Style(sty.Scale(a.scale.Get))
	if !enabled {
		if !filled.IsSet() {
			filled = icon.SVG(heartFilledIcon)
		}
		ui.Show(func() bool { return a.fade.Get() > 0 }, func() {
			filled.Mount(icon.MountOptions{Size: size}).Style(sty.Position(sty.Absolute), sty.Opacity(a.fade.Get))
		})
	}
}
