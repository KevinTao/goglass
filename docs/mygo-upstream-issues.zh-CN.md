# MyGo 上游问题与修复建议

GoGlass 当前依赖 [MyGo v1.0.0-beta.16](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.16)。四项上游改动中，两项已发布并接入，两项由维护者标记为 `post-1.0`。主题提案见 [#4276](https://github.com/egoist/mygo/issues/4276)。

## 版本状态与难度

| 编号 | 上游 PR | 优先级 | 难度 | GoGlass 当前处理 |
|---|---|---|---|---|
| MG-01 | [#4277 Element.Theme](https://github.com/egoist/mygo/pull/4277) | P1 | 高 | 等待上游。保留 `Track` / `TrackUI` 主树及浮层探针，首帧布局仍可能滞后 |
| MG-02 | [#4278 ThemeKey](https://github.com/egoist/mygo/pull/4278) | P1 | 中 | 已接入。自定义令牌保存在主题内，移除指针注册表和失活猜测 |
| MG-03 | [#4279 Glass](https://github.com/egoist/mygo/pull/4279) | P2 | 中 | 已接入。兼容的 Glass 参数原地更新，保留独立的 Lens 动画状态 |
| MG-04 | [#4281 InvalidateContent](https://github.com/egoist/mygo/pull/4281) | P2 | 中低 | 等待上游。Button 保留私有内容行失效处理，保护外部 Draw 和 Material |

以下原因分析及旧实现链接以 [beta.14][version] 为基线。当前 GoGlass 验收记录见[响应式主题清单](mygo-theme-review.zh-CN.md#4-验收与复现)。所有上游版本验证均使用 `GOWORK=off`，避免同级 MyGo 开发分支覆盖发布依赖。

## MG-01　绑定缺少元素级的响应式主题读取

### 触发场景与实测

在 `ui.Themed(local)` 内只挂载一个方块。背景绑定读取 `c.Theme().Dark`，自定义绘制读取 `p.Theme().Dark`。依次切换窗口与局部主题。下表来自 [TestScope](mygo-theme-api-issue.zh-CN.md#复现步骤)，整个过程只挂载一次。

| 窗口 | 局部主题 | 背景绑定 | 绘制 | 绑定累计执行次数 |
|---|---|---|---|---:|
| 浅色 | 浅色 | 浅色 | 浅色 | 1 |
| 深色 | 浅色 | 深色 | 浅色 | 2 |
| 浅色 | 浅色 | 浅色 | 浅色 | 3 |
| 浅色 | 深色 | 浅色 | 深色 | 3 |

这会影响按主题计算的圆角、间距、模糊半径和动画目标值。只使用内置颜色的样式可优先使用 `sty.Palette`。

### 原因

[Context.Theme][ctx] 订阅窗口的 `themeSig`，在构建子树时还能从当前父节点查找局部主题。稍后运行的绑定没有保存所属元素的身份。[Themed][themed] 在局部信号变化时更新子树和相关浮层的样式、布局及绘制标记，未给任意读取 `c.Theme()` 的闭包建立局部依赖。[绘制阶段][paint] 则沿当前子树切换主题，因此两者可能分离。

GoGlass 的 [Track 和 TrackUI](../theme/theme.go#L319) 用探针的 Draw 回调同步信号。早期只在主树挂载探针时有两种风险。

- **首帧滞后。** 局部切换时布局已经完成，实测首帧宽度仍为 40，下一帧才达到 120。
- **持续漏更新。** 零尺寸探针可能被[可见性裁剪][cull]跳过。滚动容器内的可见内容已经使用深色，两个读取器在稳定帧仍可能返回浅色。当前 GoGlass 另挂载一个浮层探针，已通过裁剪及深滚动回归。首帧布局仍需等待上游接口。

### 推荐修复与难度

新增 `func (el Element) Theme() *Theme`，保留 `Context.Theme()` 现有窗口语义。绑定、Memo 和 Effect 调用时，以元素身份订阅生效主题，绘制前即可更新布局。

1. 复用 [themeOf 和 scopedTheme][scope] 的祖先与浮层锚点查找规则。只调用一次 `themeOf(id)` 不能建立响应式依赖。
2. 让读取者订阅最近的主题作用域及其继承变化。局部值从 `nil` 变成具体主题或恢复为 `nil` 时重新解析来源。失活外观应与同一元素的 `p.Theme()` 一致。
3. 按需创建订阅，节点卸载时释放。覆盖浮层锚点变化、节点复用和相邻作用域隔离，避免每次局部切换都让整个窗口重新计算。

**难度高。** 现有查找逻辑可复用，主要风险是依赖切换、布局调度顺序和浮层生命周期。GoGlass 短期可让调用方显式传递同一主题信号，或调整具体布局，减少探针被裁剪的机会。

**验收**

- [ ] 将 TestScope 的绑定改为 `el.Theme()`，四步依次得到浅、浅、浅、深，绘制一致且只挂载一次。
- [ ] 切换后首帧宽度即为 120。固定内层主题、嵌套继承、浮层及滚出再滚回均正确，焦点和滚动位置保持。
- [ ] 只改变同一明暗模式下的令牌也触发更新。卸载后不再回调，兄弟作用域不发生无关更新。

## MG-02　派生主题缺少可继承的扩展令牌

### 触发场景与实测

给浅色主题设置 `InactiveAccent`，将模糊半径 26 保存在以原始 `*ui.Theme` 为键的映射中。在 Draw 内用 `p.Theme()` 查找。执行 [TestDerivedTheme](mygo-theme-api-issue.zh-CN.md#复现步骤) 得到以下结果。

| 窗口状态 | 与原主题指针相同 | 查找命中 | 读到的半径 |
|---|---|---|---:|
| 激活 | 是 | 是 | 26 |
| 失活 | 否 | 否 | 0 |
| 再次激活 | 是 | 是 | 26 |

0 是外部映射未命中的零值。旧版 GoGlass 还存在以下问题。失活期间从自定义主题 A 切到 B，二者的 MyGo 基础字段相同，扩展圆角分别为 3 和 6。探针沿用 A 的 3，重新激活后才读到 6。

### 原因

[drawnTheme、drawnScoped 和 dimmed][dim] 在失活且设置了 `InactiveAccent` 时复制主题并调整强调色与选区颜色。[WithAccent 和 WithPreferences][derive] 也会生成副本。指针变化使外部注册表失去关联，按基础字段比较又无法区分具有不同扩展数据的主题。即使实现 MG-01，得到正确的派生主题指针仍不能恢复这些数据。

### 已发布方案与难度

提供类型安全、身份独立的键，让派生主题携带扩展数据。`ui` 包已提供以下接口。

```go
func NewThemeKey[T any]() *ThemeKey[T]
func (k *ThemeKey[T]) With(base *Theme, value T) *Theme
func (k *ThemeKey[T]) Lookup(t *Theme) (T, bool)
```

- 让 Theme 持有不可变扩展表的指针，普通派生副本共享已有表，写入时复制。避免直接在 Theme 上增加 map 字段破坏可比较性。
- 键按独立身份区分，同类型的两个键也能共存。未命中返回零值和 false。明确引用类型值的不可变约定，避免隐式深拷贝用户数据。
- 审查偏好反复应用、撤销及失活副本缓存路径，确保派生后覆写键只影响新主题。

**难度中。** 复制主题时保留一个指针相对直接，主要成本在公共 API 设计、键身份、派生链和内存生命周期。[GoGlass 实现](../theme/theme.go)对自定义主题调用 `tokensKey.With`，`FromUI` 通过同一个键读取。普通明暗主题无须分配扩展表。

**验收**　beta.16 的 `TestThemeKeyCopies` 和 `TestThemeKeyWindowAndScope` 均已通过。

- [x] 使用同一键读取时，激活、失活、再激活均为 26，失活强调色仍正常变化。
- [x] 失活期间切换 A → B 立即得到 6。两个相同基础色的局部主题互不污染。
- [x] 覆盖 `WithAccent`、多次 `WithPreferences`、同类型多键、缺失键和派生主题覆写，原主题保持不变。

## MG-03　交互式 Glass 更新 Tint 时动画跳到目标值

### 触发场景与原因

用 `MaterialFunc` 返回 `glass.Glass{Interactive: true, Tint: ...}`。按下 16 ms 后只改变 Tint，另一组从一开始就使用目标 Tint。两组保持相同的按压时序和尺寸。附录 TestGlassTint 实测中途图像不同，稳定后完全一致。此前 GoGlass 的 Button、Checkbox、Radio 也观察到相同现象。

[Material 和 MaterialFunc][material] 设置新值时会执行 `attach`。[Glass.AttachMaterial][attach] 给交互材质分配新的私有 `interactive` 对象，原有的 `grow`、`hover` 动画状态随之丢失。[tween.at][tween] 首次采样直接采用目标值，所以按压中途换色会跳到完全按下的位置。即使控件保留了焦点和按压事件，视觉运动仍会中断。

### 已发布方案与难度

已挂载材质可以实现可选方法 `UpdateMaterial(el ui.Element, next ui.Material) bool`。返回 true 时保留当前实例并重新绘制。切换材质类型、关闭交互或切换 Native 时重新挂载。系统玻璃的同一节点更新原有位置记录。

**难度中。** 仅在插件内更新 Tint 的改动较集中。若改通用材质协议，还需处理第三方材质兼容性和系统原生玻璃配置同步。[内置 Liquid](../internal/face/liquid.go) 将更新转交给 MyGo 的交互实例，保留内缘绘制。Button、Checkbox、Radio 已移除 Glass 参数缓存。GoGlass 自有 Lens 仍由 `liquid.PreserveInteraction` 保持状态。

**验收**　beta.16 的 `TestInteractiveGlassTint` 和 `TestInteractiveGlassUpdateBoundaries` 均已通过。

- [x] 对照同一时刻、同一目标色，按下、悬停和释放中途改变 Tint，动画进度连续，稳定帧颜色正确。附录原用例可直接验证此次修复。
- [x] 两个元素使用相同配置时互不影响。开启 ReduceMotion 后仍直接到达目标，材质类型或渲染方式改变时重新挂载。

## MG-04　半透明合成组复用旧内容，根元素 Repaint 不重跑 Draw

### 触发场景与实测

给一个方块设置自定义 Draw，再加入与之重叠的子节点。只改变闭包读取的颜色并调用根元素 `el.Repaint()`。附录 TestGroupRepaint 未显式调用 `Cache()`。

| 根元素不透明度 | 下一帧 Draw 调用次数 | 采样像素变化 |
|---|---:|---|
| 1 | 1 | 是 |
| 0.5 | 0 | 否 |

在 GoGlass 中，禁用或加载态按钮具有半透明效果。当 `ControlBlur` 从 14 变为 0 时，移除背景模糊后可能进入合成层缓存路径。随后只更新绘制闭包读取的颜色，旧像素可能残留。

### 原因

1. [checkGroup][group] 检测半透明内容是否重叠，必要时自动改用离屏合成层。
2. [Element.Repaint][repaint] 标记 `dirtyRedraw`。[标记传播][mark] 让祖先获知子树内容变化，但当前元素自身的 `dirtyRedraw` 不等价于 `dirtyPaint`。
3. [paintLayer][layer] 在主题、尺寸、样式等条件不变时，依据当前节点或子树的 `dirtyPaint` 决定是否重录内容。单独重绘层根时可能直接复用旧位图。[Cache 文档][cache] 已说明此语义。这里容易误用的原因是半透明组可由框架自动创建。

### 推荐修复与难度

建议新增明确的内容刷新接口，例如 `func (el Element) InvalidateContent()`。对有效元素标记内容需要重绘，复用现有 `dirtyPaint` 传播路径，保留已安装的 Draw 和 Material。补充 Repaint 文档，说明自动合成层也可能缓存根元素绘制。保持仅改变位移、透明度或效果参数时的缓存复用。

**难度中低。** 增加显式入口可以复用现有机制。若直接修改所有 `dirtyRedraw` 的行为，可能引发合成动画每帧重录整层，需额外评估性能和现有 Cache 契约。

GoGlass 当前保留 [Button 私有内容行失效逻辑](../components/button/button.go#L917)。不要用根元素 `el.Material(nil)` 或重设根 Draw 代替，它们可能覆盖调用方配置。仅当默认模糊半径改变时才更新 Solid 材质。

**验收**

- [ ] 附录用例改用新入口后，两种透明度均在下一帧重新执行 Draw 并显示新颜色，原有外部回调与材质保留。
- [ ] 验证自动合成组、显式 Cache、嵌套层与冻结层的预期行为。仅变换位置或透明度时继续复用内容。
- [ ] 保留 [GoGlass 禁用态按钮回归](../components/button/theme_reactive_test.go#L91)，增加加载态及模糊双向切换。

## 附录　独立复现

MG-01、MG-02 的完整 `theme_test.go` 见[中文 API 提案](mygo-theme-api-issue.zh-CN.md#复现步骤)。将下方代码保存为 `paint_test.go`，可单独运行，也可与前两项放在同一空目录。在该目录初始化一次临时模块即可。

```sh
GOWORK=off go mod init example.com/themeprobe
GOWORK=off go mod edit -require=github.com/egoist/mygo@v1.0.0-beta.14
GOWORK=off go test -mod=mod -count=1 -v .
```

切换到 beta.16 复测时，将上方依赖版本改为 `v1.0.0-beta.16`。请查看日志中的观测值，测试进程返回 PASS 仅表示复现代码运行完成。修复后建议将各节验收条件改成断言。

```go
package themeprobe

import (
	"bytes"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/glass"
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestGlassTint(t *testing.T) {
	run := func(change bool) ([]byte, []byte) {
		target := s.RGB(30, 80, 230)
		tint := ui.NewSignal(target)
		if change {
			tint.Set(s.RGB(220, 30, 40))
		}
		tt := ui.NewTester(func() {
			ui.ButtonBase().Style(s.Width(80), s.Height(36), s.Radius(10)).
				OnClick(func() {}).MaterialFunc(func() ui.Material {
				return glass.Glass{Interactive: true, Tint: tint.Get()}
			})
		}, 120, 64)
		defer tt.Close()
		tt.SetScale(2)
		tt.Advance(time.Second)
		tt.Press(ui.Point{X: 30, Y: 18}, 0)
		tt.Advance(16 * time.Millisecond)
		tint.Set(target)
		tt.Frame()
		mid := bytes.Clone(tt.Image().Pix)
		tt.Advance(time.Second)
		return mid, bytes.Clone(tt.Image().Pix)
	}
	a, b := run(false)
	c, d := run(true)
	t.Logf("midEqual=%t settledEqual=%t", bytes.Equal(a, c), bytes.Equal(b, d))
}

func TestGroupRepaint(t *testing.T) {
	for _, alpha := range []float32{1, .5} {
		var el ui.Element
		ink := s.RGB(220, 30, 40)
		calls := 0
		tt := ui.NewTester(func() {
			el = ui.Box().Style(s.Width(60), s.Height(40), s.Opacity(alpha))
			el.Draw(func(p *ui.Painter, r ui.Rect) { calls++; p.Fill(r, ink, 0) })
			el.Children(func() { ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(0, 0, 0))) })
		}, 80, 60)
		tt.Advance(time.Second)
		before := tt.Image().RGBAAt(24, 20)
		calls = 0
		ink = s.RGB(30, 80, 230)
		el.Repaint()
		tt.Frame()
		after := tt.Image().RGBAAt(24, 20)
		t.Logf("alpha=%g calls=%d changed=%t", alpha, calls, before != after)
		tt.Close()
	}
}
```

以下为 beta.14 的复核输出。

```text
TestGlassTint     midEqual=false settledEqual=true
TestGroupRepaint  alpha=1 calls=1 changed=true
TestGroupRepaint  alpha=0.5 calls=0 changed=false
```

使用 beta.16 发布模块复测，Glass 的中间帧和稳定帧均已一致。半透明合成组的根元素仍未重画，因此继续保留 MG-04 的私有行处理。

```text
TestGlassTint     midEqual=true settledEqual=true
TestGroupRepaint  alpha=1 calls=1 changed=true
TestGroupRepaint  alpha=0.5 calls=0 changed=false
```

[version]: https://github.com/egoist/mygo/commit/de401c21db371f73ddabc8e84c596c78105f31ac
[ctx]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/engine.go#L1506-L1521
[themed]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L37-L90
[paint]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/paint.go#L618-L647
[scope]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/themed.go#L131-L162
[cull]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/paint_ink.go#L234-L246
[dim]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/windowstate.go#L80-L122
[derive]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/theme.go#L261-L314
[material]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/material.go#L211-L253
[attach]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/plugins/glass/glass.go#L59-L74
[tween]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/plugins/glass/glass.go#L99-L165
[group]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/group.go#L124-L143
[repaint]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/engine.go#L2031-L2037
[mark]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/node.go#L825-L838
[layer]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/effect.go#L602-L619
[cache]: https://github.com/egoist/mygo/blob/de401c21db371f73ddabc8e84c596c78105f31ac/ui/effect.go#L380-L417
