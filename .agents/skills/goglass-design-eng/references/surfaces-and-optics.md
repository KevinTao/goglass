# Glass surfaces, selection and optics

Use [the component guide](../../../../COMPONENT_GUIDE.md) sections 3–4, 6.2 and
10.2–10.3. Start by identifying which layer owns each effect.

| Decision | Scope | Default behavior |
| --- | --- | --- |
| `Skin` | Material family | Solid uses theme tokens and may blur. Liquid uses frosted glass. Lens adds optical refraction. Check each component's default and `LiquidWith` custom path. |
| `Surface` | Backdrop sampling on the outer face | Auto shares a sampling ancestor for built-in skins. Flat suppresses local sampling. Glass explicitly retains the skin's own path. |
| `Highlight` | Resting selection or knob | Use `values.RestingHighlight` where applicable. Built-in glass typically rests Flat. Preserve Solid and custom defaults. Check `listbox.SelectionHighlight` and its separate enable switch. |
| Lift | Transient interaction | One local lens during an eligible press, drag or switch. Restore the requested rest state after release. |

Keep all four decisions independent. A change in one must preserve the others,
focus, scroll, pointer capture, animation progress, selection and callback counts.

## Surface inheritance and accessibility

1. Bind [face.SurfacePolicy](../../../../internal/face/surface.go) once before
   copying config into closures. Use `values.Surface` for the optional reader.
   Resolve accessibility first, then explicit component choice (including Auto),
   `theme.WithSurface` default, then Auto. Auto respects custom `LiquidWith`.
2. Use `face.InlineSurface` for a control or `face.ContainerSurface` with
   `SurfacePolicy.Column` for child content. Pass a reader reporting actual local
   sampling. Preserve ancestor coverage through intermediate Flat or frameless
   layers. A zero-blur Solid can leave its child eligible for glass.
3. Floating panels start fresh coverage with `face.FloatingSurface` or
   `face.FloatingContainer`. Resolve the launcher separately. Shared policy can
   still apply. Auto follows the component tree. For overlapping siblings or
   dense lists choose Flat explicitly when appropriate.
4. Flat removes local blur, backdrop reads, refraction and decorative shadows.
   Bypass the material path too. Alpha zero can still cost a sample. Preserve
   semantic tint, corners, focus and required outlines. On live Lens replacement
   use `liquid.PreserveInteraction(next, prev)` where applicable.
5. Under `ReduceTransparency` or `HighContrast` ensure opaque fills and clear
   outlines, including custom materials and explicit Glass choices. Avoid an
   opaque overlay above labels. Under `ReduceMotion` suppress lift and deformation
   while preserving actual selection. Test each preference separately and restore it.

## Selection handoff and geometry

- Paint the resting block beneath labels, draw text and icons once, then draw the
  transient lens above them. Hover or background scrolling alone should leave
  selection at rest. Table lifts only for row reordering.
- For strips and similar controls compute `w` via [lifted.Weight](../../../../internal/lifted/lifted.go)
  after checking geometry and motion eligibility. Pass `w` to `lifted.PaintHighlight`
  or `face.FlatSelection`. These already attenuate the base by `1-w`.
  Use `w` for the overlay. If unsupported, keep the full base. For knobs use
  `face.KnobHighlight` and `face.FlatKnob` with the component's opacity channel.
- Reuse [lifted.Lens, PaintLens and PaintThinLens](../../../../internal/lifted/lens.go)
  and [strip geometry](../../../../internal/lifted/strip.go). The raised component
  preset overrides [liquid.LiftedLens](../../../../liquid/liquid.go) optics.
  Avoid copying low-level constants or adding a second rim or shadow.
  For resting materials opting into enhanced optics call `m.Enhanced()`.
- Use `internal/face` and `internal/corner` for continuous contours, or
  `liquid.ConcentricRadii` for public nested geometry. Keep the optical extent
  independent of layout and hit testing. For tactile controls reuse `follow.Apply`
  and `glow.TrackSample` / `glow.DrawSample` where the component needs them.

## Tokens and legibility

Use [theme.Track](../../../../theme/theme.go) for a live scoped reader,
`theme.Resolve(c)` for the current context and `theme.FromUI(p.Theme())` in paint.
Use `t.Progress` for bright progress and `t.Accent` for a neutral wash. Use
`Foreground` and `MutedText` for hierarchy. Prefer `MixOklab` for color blends.

Use Panel, Card and Popover in order of increasing separation. Raised surfaces
use Rim, Inner, Edge, Shade and Contact. Wells use WellShade and WellRim.
For floating panels check PopoverEdge and PopoverUnder against both bright and
busy backgrounds. Keep focus distinct from selection. Compare the same scene in
Light and Dark with scrolling text and photos. See the
[performance guide](../../../../docs/glass-performance-guide.zh-CN.md) for device checks.
