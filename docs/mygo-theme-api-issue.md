# [Proposal] Reactive element themes and typed design tokens that survive theme copies

Could MyGo expose an element’s effective theme to reactive bindings and let component libraries attach typed tokens that survive derived themes?

In GoGlass, a card uses theme values for both layout (corner radius) and custom painting (rim, blur). A style binding and a painter on the **same mounted element** can currently disagree about which theme applies. A separate difficulty is keeping custom tokens available when MyGo derives an inactive theme. We want to update both paths in place while preserving focus, scroll position and local state.

This is an API request for `github.com/egoist/mygo v1.0.0-beta.14`. The current behavior is consistent with the documented construction and paint scopes. If an existing public API already covers either use case, a small example would help.

## 1. Reading the effective theme from a binding

`TestScope` below mounts one box inside `ui.Themed(local)`. Its background binding reads `c.Theme().Dark` and its draw callback reads `p.Theme().Dark`. Only the window changes in the middle two steps. Only the local signal changes in the last step.

```text
initial: binding=false paint=false runs=1 mounts=1
window dark, local light: binding=true paint=false runs=2 mounts=1
window light, local light: binding=false paint=false runs=3 mounts=1
window light, local dark: binding=false paint=true runs=3 mounts=1
```

- **Window changes while the subtree stays light.** The binding switches to dark even though the painter still sees light.
- **The subtree changes while the window stays light.** The painter switches to dark. The binding stays light and its run count remains at three.

[`Context.Theme`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/engine.go#L1506-L1521) tracks the window’s `themeSig` and consults the current parent during construction. [`Themed`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L14-L90) updates the affected subtree and its layers. The binding has no explicit element reference in its theme read. [`engine.themeOf`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L131-L162) already resolves the theme for an element internally.

`style.Palette` works for built-in colors. A derived radius, a custom rim color used by `ui.AnimateColorTo`, or a blur distance needs access to the effective theme in a binding. Passing the local signal through every component also requires callers to know which ancestor owns it.

## 2. Keeping library tokens available on derived themes

`TestDerivedTheme` models a library storing a blur distance in a side table keyed by `*ui.Theme`. It sets an explicit `InactiveAccent` and switches the window from active to inactive and back.

```text
active=true same=true found=true blur=26
active=false same=false found=false blur=0
active=true same=true found=true blur=26
```

The zero is the Go map’s missing value. MyGo never set a blur distance to zero. [`drawnTheme`, `drawnScoped` and `dimmed`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/windowstate.go#L80-L122) can produce a copy to adjust the accent. The original pointer therefore cannot reliably identify the library’s tokens. [`WithAccent` and `WithPreferences`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/theme.go#L261-L314) also return copies.

We would like MyGo to keep deriving themes normally, including inactive accent changes, while preserving unrelated library data. Two libraries should be able to attach independent values without a global registry or pointer-lifetime management.

## Reproduction

Verified with Go 1.27.4 on macOS arm64 using `ui.NewTester`. Only MyGo and the Go standard library are required. In an empty directory, save the following as `theme_test.go` and run these commands. These are diagnostic probes. The observations are in the verbose output, so both tests should print `PASS`.

```sh
go mod init example.com/themeprobe
go mod edit -require=github.com/egoist/mygo@v1.0.0-beta.14
go test -mod=mod -count=1 -v .
```

<details>
<summary>Complete theme_test.go for both cases</summary>

```go
package themeprobe

import (
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestScope(t *testing.T) {
	local := ui.NewSignal(ui.LightTheme())
	var bound, painted bool
	var mounts, runs int
	tt := ui.NewTester(func() {
		ui.Themed(local).Children(func() {
			mounts++
			c := ui.Current()
			el := ui.Box().Style(s.Width(32), s.Height(32))
			el.Style(s.Background(func() s.Color {
				runs++
				th := c.Theme()
				bound = th.Dark
				return th.Background
			}))
			el.Draw(func(p *ui.Painter, _ ui.Rect) {
				painted = p.Theme().Dark
			})
		})
	}, 80, 80)
	defer tt.Close()
	log := func(step string) {
		tt.Frame()
		tt.Image()
		t.Logf("%s: binding=%t paint=%t runs=%d mounts=%d",
			step, bound, painted, runs, mounts)
	}
	log("initial")
	tt.SetDark(true)
	log("window dark, local light")
	tt.SetDark(false)
	log("window light, local light")
	local.Set(ui.DarkTheme())
	log("window light, local dark")
}

func TestDerivedTheme(t *testing.T) {
	base := ui.LightTheme()
	base.InactiveAccent = s.RGB(80, 80, 80)
	blur := map[*ui.Theme]int{base: 26}
	var drawn *ui.Theme
	tt := ui.NewTester(func() {
		ui.Current().SetTheme(base)
		ui.Box().Style(s.Width(32), s.Height(32)).Draw(func(p *ui.Painter, _ ui.Rect) {
			drawn = p.Theme()
		})
	}, 80, 80)
	defer tt.Close()
	for _, active := range []bool{true, false, true} {
		tt.SetWindowActive(active)
		tt.Image()
		v, ok := blur[drawn]
		t.Logf("active=%t same=%t found=%t blur=%d", active, drawn == base, ok, v)
	}
}
```

</details>

## Suggested API

The two additions could ship independently. The names and code below are illustrative.

```go
// package ui
func (el Element) Theme() *Theme

func NewThemeKey[T any]() *ThemeKey[T]
func (k *ThemeKey[T]) With(base *Theme, value T) *Theme
func (k *ThemeKey[T]) Lookup(t *Theme) (T, bool)
```

**Element theme.** A binding, memo or effect reading `el.Theme()` would track the nearest applicable theme, including themes inherited by popovers. Its value should agree with `p.Theme()` for the same element and frame, including inactive appearance. When a local theme changes to `nil`, the element should resume following its parent. A fixed inner theme should remain independent of window light/dark changes. Existing `Context.Theme()` semantics can stay unchanged.

**Typed keys.** Each key has its own identity, even for the same Go type. `With` returns a new theme, keeping the original and unrelated keys intact. `Lookup` returns the zero value and `false` for an absent key. An immutable, copy-on-write store could be shared by derived themes. Values containing references can be treated as immutable by convention. No deep copy of user data is required.

<details>
<summary>Example component using both proposed APIs</summary>

```go
type GlassTokens struct {
	Radius float32
	Rim    s.Color
}

var glassKey = ui.NewThemeKey[GlassTokens]()

func glassTokens(t *ui.Theme) GlassTokens {
	if v, ok := glassKey.Lookup(t); ok {
		return v
	}
	return GlassTokens{Radius: 8, Rim: t.Border}
}

func preview() {
	light := glassKey.With(ui.LightTheme(), GlassTokens{12, s.RGB(180, 180, 180)})
	dark := glassKey.With(ui.DarkTheme(), GlassTokens{16, s.RGB(90, 90, 90)})
	local := ui.NewSignal(light)
	ui.Themed(local).Children(func() {
		el := ui.Box().Style(s.Width(80), s.Height(40))
		el.Style(s.Radius(func() float32 { return glassTokens(el.Theme()).Radius }))
		el.Draw(func(p *ui.Painter, r ui.Rect) {
			v := glassTokens(p.Theme())
			p.Border(r, v.Rim, 1, v.Radius)
		})
		ui.Button("Dark").OnClick(func() { local.Set(dark) })
	})
}
```

</details>

## Suggested regression checks

- [ ] Repeat `TestScope` with `el.Theme()`. Both paths report light, light, light, dark. The subtree mounts once.
- [ ] Switch a nested scope to `nil`, then change its parent. An open popover follows its anchor’s theme and a sibling scope stays independent.
- [ ] A focused control keeps focus across local and window theme changes. A change to a custom radius within the same light/dark mode updates its style.
- [ ] Repeat `TestDerivedTheme` with a typed key. The value stays 26 throughout while the inactive accent still applies. Check `WithAccent` and `WithPreferences` as well.
- [ ] Two keys of the same type coexist. Replacing one on a derived theme leaves the other key and the original theme unchanged.

Would an element-scoped theme reader fit MyGo’s reactive model? For extensions, would you prefer a typed key API or a smaller hook for carrying library data through theme copies?
