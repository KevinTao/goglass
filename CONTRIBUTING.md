# Contributing to goglass

Thank you for your interest in contributing to `goglass`! This document explains how the codebase is structured and the conventions we follow for components, animations, and tests.

## Development Setup

1. Ensure you have **Go 1.27.4+** installed.
2. Clone the repository and run the full test suite:

```bash
git clone https://github.com/kevintao/goglass.git
cd goglass
go test ./...
go vet ./...
```

3. To check every gallery page in light and dark mode with all three skins, run

```bash
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run TestGalleryRenderMatrix ./examples/gallery
```

4. Launch the interactive gallery to visually inspect components:

```bash
go run ./examples/gallery
```

## Component Conventions

Use `github.com/egoist/mygo/ui` and `github.com/egoist/mygo/style` directly. Components mount once. Use signals for shared state, event callbacks for actions, and `ui.DynamicOn` for structural changes. For custom paint, read dependencies in an effect that calls `Repaint`.

All UI components live in `components/<name>` and should follow these shared patterns so the library feels cohesive (for the full specification covering tokens, materials, layering, animations, memory lifecycle, and testing, see [COMPONENT_GUIDE.md](COMPONENT_GUIDE.md)):

1. **Functional Options & Sizes**
   - Expose `type Option interface{ apply(*config) }` and option constructors (`Label`, `Tint`, `Animated`, etc.).
   - If the component has preset sizes, define `type Size int` (`SM`, `MD`, `LG`, etc.) implementing `Option` and `String() string`, along with `var Sizes = []Size{...}`.
2. **Three Glass Faces**
   - Support `Solid(bool)` (default), `Liquid(bool)`, `Lens(bool)`, and `LiquidWith(...)`.
   - Always handle `p.Preferences().ReduceTransparency` by falling back to a readable opaque/solid finish.
3. **Element Embedding**
   - Return a struct embedding `ui.Element` (e.g. `type Capsule struct{ ui.Element }`) so callers can chain mygo layout modifiers like `.Style(style.Width(200), style.Grow(1))`.
4. **Motion & Accessibility**
   - Reuse shared helpers in `internal/motion`, `internal/face`, `internal/corner`, `internal/follow`, and `internal/glow` rather than duplicating curves or glass rim math.
   - Respect `c.Preferences().ReduceMotion` / `p.Preferences().ReduceMotion` for all continuous or spring-driven motion.
   - Set appropriate `ui.Role*`, `Label(...)`, and `Range(...)` metadata for assistive technology.
   - Never import `"testing"` in non-test production files.
5. **Gallery & Tests**
   - Add unit tests using `ui.NewTester` covering Light/Dark themes, all three faces, edge values, interactions, and accessibility roles.
   - Add a showcase section to `examples/gallery` (both in `overview` and as a dedicated page) and cover it in `examples/gallery/gallery_test.go`.
6. **Reactivity**
   - Derive values with `ui.NewMemo`. Write signals only in event handlers or the apply callback of `ui.Watch`.
   - Read live values in bindings or tracked computations. Reserve `Peek()` and `ui.Untrack` for intentional snapshots.
   - Check that each Watch or Effect reads a relevant signal on its first run, including when options are omitted or constant. Skip animations with fixed targets. See [the component guide, section 7.4](COMPONENT_GUIDE.md#74-mygo-响应式读写规则).

## Pull Request Checklist

- [ ] `go test ./...` passes cleanly.
- [ ] `go vet ./...` reports no issues.
- [ ] Reactivity tests verify live updates and report no entries in `tt.Untracked()`, `tt.OwnedWrites()` or `tt.StaticEffects()` after mounting and interaction. See [section 10.1 for examples and a focused test command](COMPONENT_GUIDE.md#101-响应式回归检查).
- [ ] New or modified components follow the `Solid` / `Liquid` / `Lens` + `ReduceMotion` / `ReduceTransparency` conventions.
- [ ] Gallery example and `README.md` are updated if you added a component or changed public APIs.

## Commit Message Convention

Follow Conventional Commits (`<type>(<scope>): <subject>`) aligned with `goglass` package scopes and SemVer releases. See [docs/commit-convention.zh-CN.md](docs/commit-convention.zh-CN.md) for the full type table, scope conventions, body template, and examples.
