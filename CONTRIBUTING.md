# Contributing to goglass

Thank you for your interest in contributing to `goglass`! This document explains how the codebase is structured and the conventions we follow for components, animations, and tests.

## Development Setup

1. Ensure you have **Go 1.24+** installed.
2. Clone the repository and run the full test suite:

```bash
git clone https://github.com/kevintao/goglass.git
cd goglass
go test ./...
go vet ./...
```

3. Launch the interactive gallery to visually inspect components:

```bash
go run ./examples/gallery
```

## Component Conventions

All UI components live in `components/<name>` and should follow these shared patterns so the library feels cohesive (for the full specification covering tokens, materials, layering, animations, memory lifecycle, and testing, see [COMPONENT_GUIDE.md](COMPONENT_GUIDE.md)):

1. **Functional Options & Sizes**
   - Expose `type Option interface{ apply(*config) }` and option constructors (`Label`, `Tint`, `Animated`, etc.).
   - If the component has preset sizes, define `type Size int` (`SM`, `MD`, `LG`, etc.) implementing `Option` and `String() string`, along with `var Sizes = []Size{...}`.
2. **Three Glass Faces**
   - Support `Solid(bool)` (default), `Liquid(bool)`, `Lens(bool)`, and `LiquidWith(...)`.
   - Always handle `p.Preferences().ReduceTransparency` by falling back to a readable opaque/solid finish.
3. **Element Embedding**
   - Return a struct embedding `ui.Element` (e.g. `type Capsule struct{ ui.Element }`) so callers can chain mygo layout modifiers like `.Width(...)`, `.Grow(1)`, `.Margin(...)`.
4. **Motion & Accessibility**
   - Reuse shared helpers in `internal/motion`, `internal/face`, `internal/corner`, `internal/follow`, and `internal/glow` rather than duplicating curves or glass rim math.
   - Respect `c.Preferences().ReduceMotion` / `p.Preferences().ReduceMotion` for all continuous or spring-driven motion.
   - Set appropriate `ui.Role*`, `Label(...)`, and `Range(...)` metadata for assistive technology.
   - Never import `"testing"` in non-test production files.
5. **Gallery & Tests**
   - Add unit tests using `ui.NewTester` covering Light/Dark themes, all three faces, edge values, interactions, and accessibility roles.
   - Add a showcase section to `examples/gallery` (both in `overview` and as a dedicated page) and cover it in `examples/gallery/gallery_test.go`.

## Pull Request Checklist

- [ ] `go test ./...` passes cleanly.
- [ ] `go vet ./...` reports no issues.
- [ ] New or modified components follow the `Solid` / `Liquid` / `Lens` + `ReduceMotion` / `ReduceTransparency` conventions.
- [ ] Gallery example and `README.md` are updated if you added a component or changed public APIs.
