# Motion review and stress testing

Select the requested scope and relevant scenarios. Start with the component,
its caller and tests. For review, audit or discovery alone, report findings
without editing. When fixes are requested, reproduce, change and rerun.

## Choose a mode

| Mode | Evidence to collect |
| --- | --- |
| Review | Check the diff against input semantics, origin, timing, exit, interruption, preferences and performance. Prioritize reproducible regressions over taste. |
| Audit | Inventory triggers and drivers in scope. Group shared causes and prioritize by severity, exposure and affected components. Give each fix a location and acceptance test. |
| Find | Identify unexplained state or spatial changes. Suggest minimal feedback and list frequent operations best kept immediate. |
| Remove | Trace decorative loops, redundant fades and waits. Preserve status visibility, focus, callbacks, cleanup and unmounting when removing a driver. |
| Interrupt | Reverse early, midway and near rest. Grab during return, pause before release, cancel and disable mid-drag. Check position continuity, no stale completions, final focus and exactly one valid discrete commit. |
| Performance | Compare an identical scenario before and after. Inspect subtree rebuilds, repeated measurement, allocations, material sampling and frames requested after rest. Separate software evidence from device measurements. |

For findings include severity, file and line, reproduction, expected vs observed
behavior, cause, proposed or applied fix and verification. For an explicit verdict
use Pass for verified scope, Block for a demonstrated blocker and Untested for
missing evidence. Explain any residual risk. Duration or spring choice alone
does not establish a defect.

## Stress relevant inputs

Exercise the actual data path using temporary fixtures or `ui.NewTester`. Compare
ordinary and extreme values on the same mounted control. Keep stress data out
of production defaults.

- **Content** — empty and missing fields, `A`, long unbroken URLs, CJK with Latin
  and emoji, negative values, digit growth and changing units. Check truncation,
  accessible full names, reserved badge space and trailing actions.
- **Collections** — zero, one, many, equal-length reorder, shrink, remove and
  reinsert. Verify virtualization where used, stable IDs, current callbacks,
  focus and cache release. Resize while open and check collision flips.
- **Input** — rapid toggles, press inside and release outside, drag past bounds,
  stale velocity after a pause, rejected controlled updates, keyboard navigation
  and Escape. Inspect outgoing content for stray input or accessibility nodes.
- **Appearance** — Light and Dark, supported skins and custom materials. Toggle
  Surface and Highlight independently, including during a press. Test a sampling
  ancestor, a Flat intermediate layer and an independent popup. Exercise
  `ReduceMotion`, `ReduceTransparency`, `HighContrast` and feedback Off/Full.
- **Cost** — check zero local glass draws for a Flat surface, no resting glass
  draw for a Flat selection, at most one lifted lens per interaction per frame
  and no residual animation frames. Count the outer face and explicit Glass
  highlights separately. GPU claims require a fixed device, scale, window, refresh
  rate and comparable idle, scroll, drag and release traces. Record sampled area,
  offscreen passes, P95 frame time and dropped frames where available.

## Verification commands

Use `tt.Press`, `tt.Move`, `tt.Advance` and `tt.Frame` to observe intermediate and
settled states. Change props and `tt.SetPreferences` after mount. Assert content,
geometry, focus, node identity, callback counts and `tt.AccessByRole` as relevant.
For default, constant and dynamic props check that `tt.Untracked()`,
`tt.OwnedWrites()` and `tt.StaticEffects()` stay empty. See
[guide section 10](../../../../COMPONENT_GUIDE.md) for examples.

From the repo root choose focused commands for the change. Adapt package names.

```bash
# Gesture, reversal and popup geometry
go test -count=1 ./motion/... ./transition ./components/popup ./components/tagbar ./internal/morph

# Reactive updates and live preference changes
go test -count=1 -run '^(TestOverviewReactivity|TestFeedbackChangesWhileHovered|TestDisableOpenDropdownBlocksSelection)$' ./examples/gallery ./components/button ./components/dropdown

# Material, selection and inheritance
go test -count=1 ./internal/face ./internal/lifted ./liquid ./theme ./feedback .
go test -count=1 -run '^TestSurface' ./components/button ./examples/surface
go test -count=1 -run '^TestGallery(Surface|Highlight)Picker$' ./examples/gallery
```

For new components run `go test ./...` and `go vet ./...`. For broad visual
regressions opt into the relevant matrices. A skipped test supplies no evidence.

```bash
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestGallery(Render|Surface)Matrix$' ./examples/gallery
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestReleaseGlassSettlesOnce$' .
```
