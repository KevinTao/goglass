# Fluid interfaces, gestures and choreography

## Choose the driver

| Interaction | Native path |
| --- | --- |
| Immediate status, keyboard repeat, typing | Update directly. For color or scrim feedback use `motion.Color` or `motion.FastFade`. |
| Simple reveal, swap, spatial enter and exit | [fx.Show or fx.Switch](../../../../motion/fx/fx.go) with composable poses. Keep the driver mounted while closed. |
| In-window view change | [transition.New](../../../../transition/transition.go) follows the host's open state. Choose Fade, ScaleFade, Slide, Reveal or Collapse. Match shared photos with `transition.SharedElement` and stable IDs. |
| Stack and edge-swipe back | [page.NewStack and page.NavigationStack](../../../../motion/page/navigation.go). Reuse [page.NewZoomNamespace](../../../../motion/page/zoom.go) for matched elements. |
| Detented sheet | [page.Sheet](../../../../motion/page/sheet.go) with `SheetDetents` (height fractions), `SheetDetentSignal`, `SheetDismissible` and coordinated stack scale, offset, radius and scrim. |
| Anchored popup | Reuse the component's `PopupMotion` or [popup.New / NewAnchor](../../../../components/popup/popup.go). See morph guidance below. |

## Direct manipulation

1. Acknowledge pointer-down immediately. Keep the native hit target and pointer
   capture stable as the visible layer moves. Track in window coordinates and
   preserve the grab offset. Separate preview from commit. For Tabs and Segmented
   use [LiftGate](../../../../internal/lifted/strip.go) for the short tap, hold
   (`motion.BloomDelay`), cross-item tap and release. `motion.PressHold` is a
   separate bar feedback minimum.
2. On re-grab stop the running spring at its live position. Save this position
   and the initial pointer coordinate. Apply their delta directly via `Jump` or
   scrubber `Update`. Derive secondary effects from the same progress. Reserve
   `motion.Interactive`, `Track` and `Follow` for intentionally softened visuals.
   Keep stepped business values legal. Apply `motion.ClampRubber` or `Soft` only
   to visual overshoot where resistance is meaningful.
3. Track motion using [gesture.VelocityTracker](../../../../motion/gesture/scrubber.go)
   with `Reset`, `Add` and `Release`, `e.Window` and `ctx.Now()`. Release handles
   duplicate samples and pauses. It returns DIP/s. Convert velocity to the same
   axis, sign and units as the animated value before projection and spring handoff.
4. For normalized transitions use `gesture.NewScrubber`. Call `Begin()`, save
   `Peek()`, then `Update(start + delta/travel)` with positive travel and oriented
   delta. `Decide(velocity/travel)` projects internally. On cancellation return
   to the valid starting state without a fling. `Cancel(0)` targets zero,
   `Finish(0)` targets one. `Jump` suppresses pending completions.
5. For multiple stops use `motion.NearestDetent` on the live value, with the
   same velocity passed into the settling spring. It already calls `motion.Project`.
   Use `DecelFast` for short snaps and `DecelNormal` for long coasts. For a sheet
   growing upward, normalize by the positive container height in DIPs.

```go
func settleSheet(frac *ui.Animated, vy, height float32, stops []float32) int {
	if height <= 0 || len(stops) == 0 {
		return -1
	}
	velocity := -vy / height
	idx, target := motion.NearestDetent(frac.Peek(), velocity, stops, motion.DecelFast)
	anim := motion.Smooth
	if velocity == 0 {
		frac.Stop()
	}
	anim.Spring.Velocity = velocity
	frac.Animate(target, anim)
	return idx
}
```

Ignore a -1 result. Map valid indices back to the caller, accounting for a zero
dismissal stop. On pointer cancel or disable clear capture-related state and
restore the valid detent. Respect the component's commit contract, including
continuous sliders. A discrete selection commits once, independent of settling.

## Timing, reversal and coordination

- Use [presets](../../../../motion/motion.go) as a starting point. Choose Smooth
  for containers, Snappy or Toggle for controls, Pop for panels, Slide for edge
  arrivals. Pair SlideSpring(distance) for position with SlideSize for dimensions.
  Keep strong recoil (PressBack, FollowBack, Jelly, SurfaceTension) local to the
  interaction. Spring duration describes the period. Check actual settlement.
- For short timed entrances try `curve.EaseOutCubic.Easing()` or `EaseOutCirc`,
  often 120–240 ms. Avoid a slow start or scaling a panel from zero. A restrained
  scale around 0.96 plus opacity works for small reveals. Preserve deliberate
  morph timings. `motion.WithCurve` converts a spring into timed easing.
- Give one element the primary movement. Coordinate supporting light, scrim and
  content from its progress. Use `curve.Interval` for overlapping windows,
  `transition.Stagger` for a bounded group (spread is a fraction) and
  [motion.Phases](../../../../motion/phase.go) for discrete sequences.
  Keep the first response immediate. Fade outgoing text before incoming text
  occupies the same space. Avoid per-item timers and prolonged list cascades.
- For asymmetric poses use `fx.Asymmetric` with `fx.Animation` and
  `fx.ExitAnimation`. Reversal must retrace the current pose. Timed transitions
  and springs have different velocity behavior. Use `OnInterrupt` for the
  superseded direction and `OnComplete` only for the latest settled endpoint.
  Keep the outgoing subtree inert and hidden from assistive technology.
- Under `ReduceMotion`, `transition.New` settles immediately. `fx.Show` maps
  spatial styles to opacity, but a motion-sensitive driver can still snap.
  Sheets retain their actual detent position. Stop decorative loops and
  `p.RepaintNext()` requests once inactive. Keep non-spatial fades independent.

## Popups and morphs

- Use the resolved placement after collision flipping. For a simple panel below
  a centered trigger use `fx.ScaleFrom(0.96, 0.5, 0)`, above it use origin Y=1.
  `fx.Scale` uses the center, suited to a centered dialog. For host-managed
  in-window dismissal use `transition.OnEscape` and `transition.FocusTarget`.
  Check outside dismissal, Escape, focus return and reopening during exit.
- Inspect [popup.Motion](../../../../components/popup/motion.go) and the
  [popup guide](../../../../docs/popup-motion-guide.zh-CN.md). Liquid, Drop and
  IOS presets have different geometry and timing. Check whether the consumer
  renders a full morph or applies just the panel transition. Preserve explicit
  overrides and the host's default.
- [TagBar](../../../../components/tagbar/tagbar.go) uses IOSMorph with
  [MorphPull](../../../../components/popup/ios_morph.go) by default. Pass the
  full-size painted child to MorphPull. Keep its measuring parent fixed. Reuse
  [internal/morph](../../../../internal/morph/) for shape, connection and rebound.
  Check both directions, anchor reflow, connected edges and restoration. Use
  `popup.ManualProgress` to inspect geometry and real clock tests for reversal.
