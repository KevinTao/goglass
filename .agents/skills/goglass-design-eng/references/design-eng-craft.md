# Component craft and native behavior

Use [the component guide](../../../../COMPONENT_GUIDE.md) sections 1–2, 5 and 7–11
for public API, painting, lifecycle and delivery. Follow the local component family.

## API and ownership

- New controls live in `components/<name>`. Embed `ui.Element`, accept nil-safe
  functional options and centralize preset metrics in `metricsFor`. For sized
  controls expose `Size` as an option, `String()` and `Sizes`. Preserve existing
  call sites including untyped `nil` slices. Add reactive collection options
  alongside the original constructor. Reuse [values](../../../../internal/values/values.go).
- Document signal writeback in package and `New` GoDoc. [Tabs](../../../../components/tabs/tabs.go)
  writes selection. [Segmented](../../../../components/segmented/segmented.go)
  requests a change through `OnSelect`. Pending previews and rejected requests
  must respect the external value. Never replay an action on remount or reskin.
- For new components include an example, interaction and lifecycle tests,
  Gallery overview and dedicated page, `TestNewComponentsPages` coverage and
  component tables in the English, Chinese and Japanese READMEs.

## Reactivity and lifetime

1. Mount once. Bind changing props, measurements and animation progress through
   tracked getters, `ui.NewMemo` and `sty.Dynamic` (mygo/style). Use `ui.Show`
   or `ui.DynamicOn` for structural changes. Preserve scroll and animation owners.
   In custom painting track dependencies in an effect that calls `Repaint`.
2. Write signals in event handlers or a convergent `ui.Watch` apply callback.
   Keep builders, bindings, memo, effects and Watch computations read-only.
   Only the compute side of Watch tracks reads. Reserve `Peek` and `ui.Untrack`
   for deliberate snapshots. Avoid using `OwnedWrite` to silence diagnostics.
3. Trace the first run for omitted, static and dynamic options. Short circuits
   can skip a subscription. Skip fixed-target watches and `ui.AnimateTo` calls
   without dependencies. Test a real update and all three Tester diagnostics in
   [the audit guide](audit-and-break-ui.md).
4. Key rows by stable business ID. Check equal-length reorder and current callback
   indices. Prune instance caches on removal, clear retained slice tails, shrink
   large maps or slices after churn and release on empty data. Cancel timers and
   pending work via `ui.OnCleanup`. Keep I/O and decoding out of paint callbacks.

## Feedback, keyboard and accessibility

- In a tracked scope use [feedback.Read and feedback.Resolve](../../../../feedback/policy.go)
  with the local default, ceiling, availability and preferences. Respect `Hover`,
  `Gain` and `Static` independently. `Off`, `Subtle`, `Balanced` and `Full`
  configure decoration. Preserve required error, focus, disabled and selected cues.
  Test changing policy while hovered or held.
- Use `ui.ButtonBase()` for buttons or the appropriate native role for other
  controls. Expose meaningful names, range, selection and sorting where applicable.
  Handle disabled state in every input path. Check Tab order, visible keyboard
  focus (`face.FocusInset` inside clips), activation, arrows and Escape as relevant.
  A visual overlay must leave the semantic control reachable.
- Prefer native [Tooltip](../../../../vendor/github.com/egoist/mygo/ui/tooltip.go)
  for truncated details. Respect theme `TooltipDelay` and `TooltipWarm` so moving
  between nearby triggers skips repeated waiting. Keep essential labels accessible
  without hover.

## Type, layout and drawing

- Use [typography](../../../../typography/typography.go) roles. Bind `typography.Track(c)`
  once per view for themed overrides. Choose Display/Heading/Title by hierarchy,
  Body/Label/Caption for prose and controls, Editorial for display prose,
  Monospace for code, Numeric for tabular digits where the font supports `tnum`.
  Reserve room for changes in digit count, signs, icon slots and loading states.
  For intentional integer rolls use `motion.NumericText` and check rapid reversals.
- For single-line truncation use `sty.SingleLine(true)`, `sty.Ellipsis("…")`,
  `sty.Shrink(1)` and `sty.MinWidth(0)`. Allow parents to shrink too. Keep trailing
  actions reachable. Compare bounds before and after content, locale or font changes.
- Keep the layout box stable during decorative transforms. Animate measured layout
  only where siblings must move, such as `transition.Collapse`. Draw tracks at
  `ZIndex(0)`, nodes at 1, active lifted nodes at 2. Check ancestor clips.
  Use `ui.Path` with `FillPath` or `StrokePath` for diagonals, arrows and checks.
  Reserve `p.Line` for horizontal or vertical strokes.
