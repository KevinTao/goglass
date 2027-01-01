---
name: goglass-design-eng
description: >-
  Build, polish, review or debug native goglass components and Gallery examples
  in Go + mygo. Use for glass surfaces, selection highlights, motion,
  gestures, popups, reactivity, accessibility and rendering cost.
  适用于组件开发与审查、玻璃材质与高亮、动效编排、拖拽与弹层、响应式更新和交互回归。
---

# goglass design engineering

Start with the target component, its tests and the closest working example. Use
[COMPONENT_GUIDE.md](../../../COMPONENT_GUIDE.md) for project conventions and
[CONTRIBUTING.md](../../../CONTRIBUTING.md) for delivery. Check live signatures,
defaults and behavior in Go and vendored mygo. Flag conflicts between the guide
and implementation when they affect the task.

Use [apple-design](https://aiforui.dev/skills/apple-design) for spatial continuity,
direct manipulation, material depth and type. The other
[Emil skills](https://github.com/emilkowalski/skills) inform component polish,
choreography and testing. These references already adapt them to Go. No upstream
installation, browser runtime or network lookup is needed for normal use.

## Choose the relevant guidance

| Task | Read |
| --- | --- |
| New control, public options, state ownership, accessibility, reactivity, text or layout stability | [Component craft](references/design-eng-craft.md) |
| Drag, flick, spring, sheet, navigation, choreography, Popup or TagBar morph | [Fluid interfaces](references/fluid-interfaces.md) |
| Skin, Surface, Highlight, stacked panes, lens handoff or backdrop cost | [Surfaces and optics](references/surfaces-and-optics.md) |
| Review, audit, find or remove motion, investigate jank, interrupt or stress test | [Audit and break UI](references/audit-and-break-ui.md) |

Combine only the relevant sections. For a new component also use guide sections
1–2 and 11. For review-only requests report findings. When asked to fix or build,
implement the scoped changes and verify them.

## Shared decisions

- Keep the native `mygo/ui` and `mygo/style` model. Use public packages for
  consumer examples. Inside goglass, reuse existing `internal/*` helpers.
  [internal/motion](../../../internal/motion/motion.go) re-exports only a subset
  of [motion](../../../motion/motion.go). Check the import before using a preset.
- Identify the owner of committed state, transient feedback and focus. Keep
  identity, hit targets and callbacks stable through style and preference changes.
  Respond immediately. Animate only when the change helps explain cause, position
  or state. Keep typing, key repeat and frequent commands responsive.
- Resolve decorative feedback with `feedback.Source` and system preferences.
  `ReduceMotion` removes decorative travel, lift and loops. Keep functional
  position changes. Use `motion.Color` or `motion.FastFade` for independent
  non-spatial feedback. Respect the driver's snap or fade behavior.
  `ReduceTransparency` and `HighContrast` require readable opaque fallback,
  visible selection and independent focus cues.
- Verify changed behavior with focused Go tests and relevant visual or interaction
  checks. Include a mid-flight reversal for interruptible motion. For new components
  follow the full delivery checklist. Distinguish observed results from untested
  cases, especially GPU performance. See [verification commands](references/audit-and-break-ui.md).
