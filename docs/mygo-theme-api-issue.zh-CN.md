# [提案] 支持响应式读取元素的实际主题，并在派生主题时保留类型安全的自定义令牌

能否让响应式绑定直接读取元素当前生效的主题，并允许第三方组件库给主题附加类型安全的设计令牌，在 MyGo 派生主题时保留这些令牌？

在 GoGlass 中，卡片的布局需要主题圆角，自定义绘制需要边缘高光和模糊半径。现在，**同一个已挂载元素**的样式绑定和绘制回调可能读到不同的主题。另一个困难是，MyGo 派生非活动窗口主题时，组件库可能无法再找到原来的扩展令牌。我们希望两条路径都能原地更新，保留焦点、滚动位置和组件内部状态。

这是一份针对 `github.com/egoist/mygo v1.0.0-beta.14` 的 API 增强提案。当前行为符合文档对构建和绘制作用域的描述。如果已有公开 API 可以覆盖其中任一场景，希望能提供一个简短示例。

## 1. 在响应式绑定中读取元素实际生效的主题

下方的 `TestScope` 只在 `ui.Themed(local)` 中挂载一个方块。背景绑定读取 `c.Theme().Dark`，绘制回调读取 `p.Theme().Dark`。中间两步只切换窗口明暗，最后一步只修改局部主题信号。

```text
initial: binding=false paint=false runs=1 mounts=1
window dark, local light: binding=true paint=false runs=2 mounts=1
window light, local light: binding=false paint=false runs=3 mounts=1
window light, local dark: binding=false paint=true runs=3 mounts=1
```

- **窗口切换到深色，局部区域保持浅色。** 背景绑定读到了深色，绘制仍读到浅色。
- **窗口保持浅色，局部区域切换到深色。** 绘制读到了深色，背景绑定仍为浅色，累计执行次数停在 3 次。

[`Context.Theme`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/engine.go#L1506-L1521) 追踪窗口级 `themeSig`，构建期间还会通过当前父节点查找局部主题。[`Themed`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L14-L90) 会更新受影响的子树和关联浮层。绑定调用 `c.Theme()` 时没有显式指定它所属的元素。MyGo 内部已有 [`engine.themeOf`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L131-L162) 按元素查找生效主题的逻辑。

对于内置颜色，可以直接使用 `style.Palette`。但组件还可能需要计算圆角、在 `ui.AnimateColorTo` 中读取自定义高光色，或按主题选择模糊半径。逐层传递局部信号需要调用方知道主题来自哪一层祖先。

## 2. 派生主题时保留组件库的扩展令牌

`TestDerivedTheme` 用一个以 `*ui.Theme` 为键的外部映射表模拟组件库保存模糊半径的方式。示例显式设置了 `InactiveAccent`，随后让窗口从激活变为失活，再恢复激活。

```text
active=true same=true found=true blur=26
active=false same=false found=false blur=0
active=true same=true found=true blur=26
```

其中的 0 来自 Go 映射表查找失败时的零值。MyGo 本身没有把模糊半径改成 0。[`drawnTheme`、`drawnScoped` 和 `dimmed`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/windowstate.go#L80-L122) 可以通过复制主题调整强调色，导致绘制时拿到的指针无法命中原来的令牌。[`WithAccent` 和 `WithPreferences`](https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/theme.go#L261-L314) 同样会返回副本。

希望 MyGo 能继续正常派生主题、调整非活动窗口的强调色，同时保留不受这些变化影响的扩展数据。多个组件库应能独立附加令牌，无需维护全局注册表或管理主题指针的生命周期。

## 复现步骤

已在 macOS arm64、Go 1.27.4 上用 `ui.NewTester` 验证。代码只依赖 MyGo 和 Go 标准库。在空目录内将下方代码保存为 `theme_test.go`，再执行以下命令。两个测试用于记录当前行为，都会输出 `PASS`，请查看 `-v` 打印的观测值。

```sh
go mod init example.com/themeprobe
go mod edit -require=github.com/egoist/mygo@v1.0.0-beta.14
go test -mod=mod -count=1 -v .
```

<details>
<summary>展开两个场景共用的完整 theme_test.go</summary>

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

## 建议的 API

这两项能力可以独立实现。以下签名与用法均为提案示例。

```go
// package ui
func (el Element) Theme() *Theme

func NewThemeKey[T any]() *ThemeKey[T]
func (k *ThemeKey[T]) With(base *Theme, value T) *Theme
func (k *ThemeKey[T]) Lookup(t *Theme) (T, bool)
```

**元素主题。** 绑定、Memo 或 Effect 读取 `el.Theme()` 时，应追踪最近生效的主题，包括浮层从锚点继承的主题。对于同一元素的同一帧，结果应与 `p.Theme()` 一致，包括窗口失活时的外观。局部主题切换为 `nil` 时应恢复继承父主题。固定内层主题应保持独立，不受窗口明暗切换影响。现有 `Context.Theme()` 的语义可以保留。

**类型安全的键。** 即便 Go 类型相同，不同键也拥有独立身份。`With` 返回新的主题，保留原主题及其他键的值。键不存在时，`Lookup` 返回零值和 `false`。实现上可以让主题副本共享不可变存储，写入时再复制。扩展值中包含的引用可由调用方按不可变数据管理，无需框架深拷贝用户对象。

<details>
<summary>展开同时使用这两个提议接口的组件示例</summary>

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

## 建议的回归验收项

- [ ] 把 `TestScope` 中的绑定改为读取 `el.Theme()`，绑定与绘制均依次读到浅、浅、浅、深，子树仅挂载一次。
- [ ] 嵌套主题切换为 `nil` 后再修改父主题，已打开的浮层随锚点更新，相邻独立作用域保持原主题。
- [ ] 窗口或局部主题变化后控件保留焦点。即使明暗模式不变，只修改自定义圆角也会更新样式。
- [ ] 把 `TestDerivedTheme` 改为使用类型安全的键，三次读数均为 26，非活动窗口的强调色仍正常生效。另验证 `WithAccent` 和 `WithPreferences`。
- [ ] 同一类型的两个键可以共存，派生主题覆写一个键时，另一个键及原主题保持不变。

元素级主题读取是否适合 MyGo 现有的响应式模型？对于扩展数据，维护者更倾向于类型安全的键，还是提供一个让主题副本携带组件库数据的更小接口？
