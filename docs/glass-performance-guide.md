# GoGlass GPU Rendering & Glass Performance Guide

**English** | [简体中文](glass-performance-guide.zh-CN.md) | [日本語](glass-performance-guide.ja.md)

Real-time backdrop blur, optical refraction, and specular highlights require additional offscreen GPU captures and shader passes. To keep native desktop apps built with `goglass` and `mygo` running smoothly at 60–120 fps across all hardware, this guide adapts the layering principles of **Apple's iOS / macOS Liquid Glass Human Interface Guidelines (HIG)** to GoGlass's actual GPU rendering pipeline.

---

## 1. Core Principles: iOS Liquid Glass Layering

Apple's Liquid Glass achieves both optical depth and high frame rates through **strict layering and visual restraint**:

1. **Glass Belongs to Navigation & Floating Chrome, Not the Content Layer**
   - Reserve `Liquid` and `Lens` surfaces for floating navigation bars, tab bars, toolbars, primary floating actions, and transient overlays that sit above content.
   - Keep the content layer (list rows, table cells, long-form documents, photo grids, dense forms) lightweight (`Solid` or zero-blur primitives) so content stays fast and legible.
2. **Never Stack Glass on Glass**
   - Avoid placing `Liquid` or `Lens` controls inside another backdrop-sampling glass container.
   - In MyGo's GPU pipeline, each backdrop-sampling layer triggers an extra offscreen capture and full-resolution blur/refraction pass. Nesting them multiplies GPU fill-rate cost and degrades text contrast.
3. **Reserve Continuous Motion for Focus**
   - Continuous shader animations (such as `LightSweep`, liquid slosh waves, or pointer-tracking glows) should highlight active focus or key status indicators rather than running permanently across dozens of idle elements.

---

## 2. GPU Cost Tiers in GoGlass

Materials and configurations are ranked from lowest to highest GPU cost:

| Tier | Material / Setup | GPU Cost Characteristics | Recommended Use |
| --- | --- | --- | --- |
| **Tier 0 (Lowest)** | Plain GPU primitives / `Blur = 0, ControlBlur = 0` / `photocard.Solid(true)` | **Zero backdrop-sampling passes**; pure rounded fills and strokes, 120 fps scroll-safe | Long list rows, table cells, photo grid cards, dense badges, low-power / high-density mode |
| **Tier 1 (Low–Medium)** | **Solid** (default) | `glass.Blur` and fine edges. Blurred cards and standard overlays read the backdrop for adaptive reflections. GPU-rendered navigation trays and scroll frames do the same when blurred. Small controls use vector strokes without extra backdrop reads. Use `card.LightNone` to skip this pass on a card. | Static content cards (`card`), form fields, dashboard frames, dialog/drawer bodies |
| **Tier 2 (Medium)** | **Liquid** (`mygo/plugins/glass`) | Real-time frosted backdrop blur + adaptive luminance + subtle press scale | Floating navigation (`sidebar`, `tabs`, `segmented`), toolbars, popovers & menus |
| **Tier 3 (High)** | **Lens** (`goglass/liquid`) | 5-band chromatic edge refraction + continuous squircle bezel + specular rim + spring press physics | Top-level floating chrome, primary CTAs, focused `popup` morph transitions, hero controls |
| **Tier 4 (Very High)** | Multiple overlapping `Lens` + continuous `LightSweep` / `LightPointer` | Multiple offscreen captures + per-frame full-region repaints; risks GPU bandwidth saturation | **Avoid running concurrently in production views** |

---

## 3. Recommended Skin Matrix by UI Layer

| UI Layer | Components | Recommended Skin | Avoid |
| --- | --- | --- | --- |
| **Floating Navigation & Chrome** | `sidebar`, `tabs`, `segmented`, `toolbar`, `navigator`, `pagination` | **`Liquid`** or **`Lens`** (1–2 primary bars per window) | Giving every individual row inside a sidebar its own `Liquid`/`Lens` material (let the bar own the glass layer) |
| **Transient Overlays & Focus** | `dialog`, `drawer`, `popover`, `dropdown`, `menu`, `contextmenu`, `command`, `toast`, `popup` | **`Solid`** or **`Liquid`**; single active morphing `popup` can use **`Lens`** | Turning all child buttons and inputs inside a `dialog`/`popover` into `Lens` |
| **Scrollable Lists & Grids** | `table`, `listbox`, `photocard` grids, `card` feeds | **Tier 0 / `Solid`** for items and cards; lightweight glass only on outer chrome or sticky headers | **Never** apply `Lens` or per-row `glass.Blur` to every item inside a long scrollable list |
| **Forms & Inline Controls** | `input`, `textarea`, `checkbox`, `radio`, `toggle`, `slider`, `stepper`, `badge`, `sitecheck` | Default **`Solid`**; optionally use `Liquid`/`Lens` on a single primary CTA (`button.Primary`) | Rendering 10+ `Lens` form controls simultaneously in one view |
| **Charts & Gauges** | `barchart`, `linechart`, `piechart`, `gauge`, `capsule`, `timebar` | **`Solid`** frame; highlight 1–2 hero meters with `Liquid`/`Lens` | Running continuous `LightSweep` animations across many charts at once |

---

## 4. Six Engineering Best Practices

### 1. Enforce a Per-Screen Glass Budget
- Keep **visible `Lens` surfaces ≤ 3–4 per window** (e.g., one floating navigation bar, one primary CTA, and one active overlay).
- Keep **total visible backdrop-sampling surfaces ≤ 8–12**. Beyond that threshold, demote secondary containers to `Solid` or zero-blur themes.

### 2. Always Pair Large Lists & Photo Grids with Virtualization + Zero-Blur Cards
For large collections in `listbox`, combine `MaxHeight` virtualization, `listbox.Highlight(false)`, and `photocard.Solid(true)` (`Solid` PhotoCards draw both body and corner badges with zero `glass.Blur` passes, and `listbox` automatically tightens overscan for tall rows via `overscanForRow`):

```go
// ✅ Recommended: 60–120 fps scrollable photo grid
listbox.New(selected, items,
    listbox.Columns(3),
    listbox.MaxHeight(480),     // Virtual scrolling: mounts only visible rows + small overscan
    listbox.Highlight(false),   // Skip default cell selection layer & animations for custom cards
    listbox.StickyHeaders(true),
)

// Inside each cell, use zero-blur Solid PhotoCard
photocard.New(img,
    photocard.Solid(true),      // Zero glass.Blur; pure GPU rounded primitives
    photocard.Title(item.Title),
)

// ❌ Avoid: per-item Lens refraction and continuous sweep lighting inside a scrolling grid
// photocard.New(img, photocard.Lens(true), photocard.Lighting(photocard.LightingSweep))
```

### 3. Avoid Glass-on-Glass by Using Lightweight Inner Variants

The default frosted, Liquid and Lens skins of `tabs` and `segmented` keep glass on the tray. At rest the indicator uses a single flat fill, including any segment tint. A temporary lens can rise above the labels on hold, drag or a tap to another item. Solid and custom `LiquidWith` materials keep their own rendering paths.

For a glass selection at rest, use `tabs.Highlight(tabs.Glass)` or `segmented.Highlight(segmented.Glass)`. This can add a backdrop read. Prefer Flat on scrolling content. High contrast and reduced transparency override either explicit mode with an opaque fill.

For `table`, use `MaxHeight` with `FixedRowHeight` for simple uniform rows. Choose `table.Highlight(table.Flat)` to draw the selected row with one tint fill. Glass can sample the full row width. On Liquid and Lens, Sidebar and Pagination also default to Flat. Opt into a glass selection with `sidebar.Highlight(sidebar.Glass)` or `pagination.Highlight(pagination.Glass)`.

Use `slider.Highlight(slider.Flat)` and `toggle.Highlight(toggle.Flat)` to skip the resting knob material. A thin outline and contact shadow keep both endpoints visible. The track and progress fill still use their own materials. Glass enables the resting knob material.

Inside an already-glassy container (`card`, `dialog`, `popover`, `sidebar`), prefer child controls that do not add extra backdrop passes:
- Use `button.Ghost`, `button.Link`, `button.Destructive` (none allocate `glass.Blur`), or default `Solid`;
- Use `separator` (0.5 DIP hairline) instead of nested bordered cards;
- Use lightweight `badge` or `sitecheck.Dot` for inline status indicators.

### 4. Offer a Zero-Blur High-Throughput Mode for Dense Workbenches
For data-heavy workbenches (monitoring dashboards, IDEs, large tables) or integrated-GPU / battery-saver modes, zero out blur radii in a custom `theme.Theme`. Components retain Solid Glass's crisp top rim, hairline border, and depth hierarchy with **zero backdrop blur passes**:

```go
fastLight := theme.Light()
fastLight.Blur = 0
fastLight.ControlBlur = 0

fastDark := theme.Dark()
fastDark.Blur = 0
fastDark.ControlBlur = 0

// Follow system light/dark automatically with zero backdrop passes
c.SetThemes(fastLight.UI(), fastDark.UI())
```

### 5. Switch Themes In Place Without Remounting Glass Subtrees
All 49 components support in-place theme changes. MyGo updates interactive Glass on the same element through `UpdateMaterial`. GoGlass retains Lens animations with `liquid.PreserveInteraction`.
- **Do**: drive theme changes with `c.SetTheme(...)`, `c.SetThemes(...)`, or reactive `ui.Themed(themeSignal)` rather than rebuilding entire views inside `ui.Dynamic`.
- **Custom `LiquidWith` factories**: keep callbacks pure and return fresh material parameters for `t theme.Theme`; components automatically preserve per-control interaction animation state. Never share a single `WithInteraction()` material instance across multiple controls.

### 6. Respect System Accessibility Preferences
GoGlass and MyGo automatically adapt when system preferences are enabled:
- **`ReduceTransparency`**: bypasses backdrop blur and optical refraction shaders in favor of opaque, high-contrast surfaces—cutting GPU load automatically.
- **`ReduceMotion`**: disables spring deformations, liquid slosh, and continuous sweep animations.
- Stick to standard skin options and check `p.Preferences()` in any custom `Draw` or `PaintMaterial` code.

---

## 5. Pre-Release Performance Checklist

- [ ] **Clear layering**: Are `Lens` and `Liquid` limited to navigation, floating chrome, primary CTAs, and transient overlays?
- [ ] **No glass-on-glass**: Are there any `Liquid`/`Lens` controls nested inside another `Liquid`/`Lens` container?
- [ ] **Per-screen budget**: Are there ≤ 3–4 visible `Lens` surfaces in the viewport at once?
- [ ] **Virtualized lists**: Do `listbox` / `table` views with >20 items enable `MaxHeight` virtualization and avoid per-row `Lens`?
- [ ] **Restrained continuous animations**: Are idle regions free of multiple always-on `LightSweep` / `OnFrame` loops?
- [ ] **In-place theme switches**: Do light/dark switches update via `ui.Themed` / `SetTheme` instead of remounting subtrees?
- [ ] **Fallback verification**: Has the UI been checked under `ReduceTransparency` and `Blur = 0` for contrast and visual hierarchy?
