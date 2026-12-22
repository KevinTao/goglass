# 提示词：为 goglass 实现「时间进度条」组件（timebar）

> 修订（实现后）：取消玻璃底（只画刻度）；月首刻度 8 DIP；指针悬停即激活并联动滚动，无需点击。

> 这是一份可直接交给编码代理执行的任务书。整段复制即可；有仓库访问权的代理先读第二节列出的文件，再动手。

---

## 一、任务与交付

在 goglass 仓库新增组件包 `timebar`：一条贴着界面边缘的时间刻度条。它用短线条标出区间内的每一天，每月 1 日的线略长；鼠标按下、拖动时定位到某一天，并把联动的滚动容器平滑滚到那一天所在的位置；拖动时在指针旁显示详细日期；被拖到的那天刻度变长，左右相邻刻度按梯度衰减；所有状态变化都是动画过渡，任何一帧都不许跳变；拖动跟手的误差上限另见第十一节。

**为什么叫 `timebar` 而不是 `timeline`：** mygo 的 `ui.Timeline` 已被占用（补间播放器），包名与术语都不要撞。

交付物，缺一不可：

| # | 路径 | 内容 |
|---|---|---|
| 1 | `timebar/timebar.go` | 组件实现；包文档与全部注释用英文 |
| 2 | `timebar/timebar_test.go` | 几何、抽稀、拖动、滚动联动、标签、动画中间帧、a11y、DST |
| 3 | `examples/gallery/gallery.go` | 新页面 "Time bar"，展示四向 Dock 与三种面 |
| 4 | `examples/gallery/shots.go` | 至少 `timebar`、`timebar-drag`、`timebar-dark` 三个快照条目 |
| 5 | `README.md` + `doc.go` | 新章节、组件清单里的一行 |
| 6 | `docs/timebar.jpg`、`docs/timebar-dark.jpg` | 由 `go run ./examples/gallery -shot docs` 生成 |

---

## 二、动手前必须读的仓库事实

| 文件 | 要借鉴的东西 |
|---|---|
| `progress/progress.go` | 最接近的静态轨迹组件：`Option` 接口、`Size`、三面（Solid / Liquid / Lens）的写法 |
| `slider/slider.go` | 拖动、跟手、bloom、tip label、`PressedButton` / `PointerPosition` / `AnimateTo` 的用法 |
| `tabs/tabs.go` | Dock 到窗口边时四角半径的处理（`internal/corner`）、pane 的弹簧常数 |
| `gauge/gauge.go` | 键盘输入、`RoleSlider` / `Range` / `Value`、拖动时的比例换算 |
| `internal/face` `internal/corner` `internal/glow` `internal/motion` `internal/follow` | 玻璃面、连续圆角、按下高光、共享曲线与曲线常量 |
| `theme/theme.go` | 所有颜色与尺寸 token，禁止自己发明颜色 |
| `.cache/gopath/pkg/mod/github.com/egoist/mygo@v0.10.0/ui/scroll.go` | `ScrollState{X,Y,MaxX,MaxY}` 与 `ScrollTo` 的语义 |
| 同目录 `headless.go`、`date.go` | `ui.Tester`（`Press` / `Move` / `Release` / `Key` / `Advance` / `Frame` / `Image` / `AccessByRole`）、`i18n.FormatDate` |

硬约束：

- Go 1.27，mygo v0.10；**不新增依赖**，不改 `vendor/`，不改 mygo。
- 一个组件一个目录。`New(...) T` 返回内嵌 `ui.Element` 的值；选项是 `type Option interface{ apply(*config) }`。
- 颜色一律取自 `theme.Resolve(c)`；尺寸取自 theme 或本包常量。
- 代码注释、包文档、README **一律英文**（仓库风格：完整句子、克制、解释"为什么"而不是"做什么"）。
- 动画只用 `el.AnimateTo` / `el.Jump` / `el.AnimateColor` + `internal/motion`；**禁止 `time.Ticker` 驱动布局**，禁止在 `Draw` 里改状态。
- 测试用 `ui.NewTester`，动画用 `tt.Advance(d)` 推进；**禁止 `time.Sleep`**。

---

## 三、六条需求 → 可验收规格

| 原始需求 | 规格落点 | 验收断言 |
|---|---|---|
| 1. 支持上下左右四个界面位置；左右纵向、宽固定；上下横向、宽大于高 | §6 布局 | 四种 Dock 各渲染一次：Left/Right 的 `W==Thickness && H>W`，Top/Bottom 的 `H==Thickness && W>H` |
| 2. 内部短线条标识日期，每月 1 日略长 | §7 刻度 | 同日密度下，`day==1` 的刻度长度 ≥ 普通刻度的 1.5 倍 |
| 3. 鼠标拖动，联动滚动到指定位置 | §8 §9 | 从条的一端拖到另一端，`ScrollState.Y`（或 `X`）从 0 变到 `MaxY`（`MaxX`），且单调 |
| 4. 拖动时显示详细日期 label | §10 | 按下并移动后，label 可见且文本为本地化完整日期；松手 120ms 后不可见 |
| 5. 拖动时对应日期线条变长，相邻梯度降低 | §7.4 | 以激活日为中心，距离 0/1/2/3 的长度严格单调递减 |
| 6. 全部交互动画过渡，不可跳变 | §11 | 逐帧采样：任意相邻两帧的刻度长度、标签透明度、滚动位置变化都有上限；没有任何一帧从 A 直接到 B |

---

## 四、公开 API（草案，可按仓库惯例微调，但要在 PR 说明里写清理由）

```go
// Package timebar draws a date scrubber along an edge of the page: a rail of
// short ticks, one a day, the first of a month longer than the rest, that the
// pointer drags to a day and that scrolls a page to it.
package timebar

type Dock uint8

const (
	Top Dock = iota
	Right
	Bottom
	Left
)

// Range is the days the bar shows, from Start to End inclusive, in the
// window's local time.
type Range struct {
	Start, End time.Time
}

type TimeBar struct {
	ui.Element
	// ...
}

func New(value *ui.Signal[time.Time], r Range, opts ...Option) TimeBar

// 布局
func Dock(d Dock) Option            // 默认 Right
func Size(s Size) Option            // SM 36 / MD 48（默认）/ LG 60，短轴 DIP
func Thickness(dip float32) Option  // 覆盖 Size 的短轴
func Floating(bool) Option          // 四角都圆；默认贴边、贴边两角为 0

// 数据与联动
func Scroll(s *ui.ScrollState) Option     // 联动的滚动容器
func Axis(a Axis) Option                  // AxisAuto（默认）/ AxisX / AxisY
func OnSeek(f func(day time.Time)) Option // 用户定位时回调（拖动中每次跨日都调）

// 文字
func Label(name string) Option            // a11y 名称，默认 "Timeline"
func Format(f func(t time.Time) string) Option
func HoverLabel(delay time.Duration) Option // 悬停多久出标签；0 = 悬停即出，默认 180ms

// 面与色
type Face struct{ Rail, Tick ui.Material } // 调用方自备的材质

func Solid(bool) Option
func Liquid(bool) Option
func Lens(bool) Option
func LiquidWith(f Face) Option  // 与 progress / slider 的 LiquidWith 同构
func Tint(tint ui.Color) Option // 激活刻度与滚过的区段，默认 t.Foreground

func Disabled(bool) Option
func ShowToday(bool) Option // 今天一个小圆点，默认 true
```

约定：

- `value` 必须非 nil（与 `slider.New` 一致）。取用时归一化到**本地零点**，并把归一化后的值通过 `value.Set(day)` 写回。
- `Range.Start/End` 也归一化到本地零点；`End` 早于 `Start` 时交换，并写一条 `// the range is read as written` 注释。
- `AxisAuto`：`Left/Right → AxisY`，`Top/Bottom → AxisX`。README 必须给出"顶部横条 + 纵向长页面"的写法：显式 `timebar.Axis(timebar.AxisY)`。
- `TimeBar` 通过 `Element.Style` 设置尺寸。短轴方向必须 `style.Shrink(0)`，不允许被父布局压缩。

接入示例（README 与 gallery 都要有这一形态）：

```go
// 一年之期，一条尺子贴在右侧，拖动它，正文滚到那一天。
ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
	ui.ScrollView().Style(style.Grow(1)).TrackScroll(app.timeline).Children(app.days)
	timebar.New(app.day,
		timebar.Range{Start: time.Date(2026, 1, 1, 0, 0, 0, 0, time.Local),
			End: time.Date(2026, 12, 31, 0, 0, 0, 0, time.Local)},
		timebar.Right,
		timebar.Scroll(app.timeline),
		timebar.Label("Timeline"),
	)
})
```

---

## 五、数据与坐标模型

记 `N = days(Start, End) + 1`（含首尾），`i ∈ [0, N-1]`。

**日期推进必须按日历日，不能 `Add(24*time.Hour)`：**

```go
func addDays(t time.Time, n int) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d+n, 0, 0, 0, 0, t.Location())
}
```

DST 切换日（3 月/11 月）必须写测试：在 `America/New_York` 下跨过切换日，`days(Start,End)` 仍等于日历天数，刻度不重叠、不缺口。

**主轴坐标：**

```
span   = L - 2*P                        // L 为主轴可用长度，P = 16 DIP 两端留白
pos(f) = P + f/(N-1) * span             // f 是连续天序号，范围 [0, N-1]
f(pos) = clamp((pos-P)/span, 0, 1) * (N-1)
i      = round(f)                       // 用 round，不用 floor：两端才对称
```

- **`frac` 是连续天序号**（浮点，∈ [0, N-1]），不是像素；像素位置一律用 `pos(frac)` 换算。它是视觉位置的主来源：标签位置、激活刻度、滚动目标都由它派生。唯一例外是悬停：未拖动时另有一个 `hoverFrac`（同构、连续、跟随指针），只驱动悬停预亮与悬停标签，不碰值和滚动，见 §7.4。
- 逻辑值 `value.Get()` 立即更新；视觉位置 `frac` 允许被弹簧追赶（见 §11）。
- 指针坐标 → `f`（上面的反函数，clamp 后即为目标 `frac`）；拖动中 `frac` 直接取它。
- 滚动比例：`fnorm = frac / (N-1)`（`N == 1` 时为 0）。

---

## 六、布局：四向 Dock

```
Right（默认）            Left                    Top                    Bottom
┌────────────┬───┐     ┌───┬────────────┐     ┌────────────────────┐  ┌────────────────────┐
│            │ ▏ │     │ ▕ │            │     │ ▁  ▁  ▂  ▁  ▁  ▂  │  │ ▁  ▁  ▂  ▁  ▁  ▂  │
│  content   │ ▏ │     │ ▕ │  content   │     ├────────────────────┤  ├────────────────────┤
│            │ ▏ │     │ ▕ │            │     │      content       │  │      content       │
└────────────┴───┘     └───┴────────────┘     └────────────────────┘  └────────────────────┘
```

| Dock | 主轴 | 短轴（固定） | 主轴行为 | 贴边侧圆角 |
|---|---|---|---|---|
| `Left` | 纵向 | `W = Thickness` | `H` 填满 = `Grow(1)` | 左侧两角 0 |
| `Right` | 纵向 | `W = Thickness` | 同上 | 右侧两角 0 |
| `Top` | 横向 | `H = Thickness` | `W` 填满 = `Grow(1)` | 上侧两角 0 |
| `Bottom` | 横向 | `H = Thickness` | 同上 | 下侧两角 0 |

- 默认短轴 48 DIP（SM 36 / LG 60），主轴两端各留 16 DIP，保证首末日刻度不被圆角吃掉。
- 圆角：默认非贴边侧 `t.Radius`（14），贴边侧 0；`Floating(true)` 四角都 14。用 `internal/corner` 的半径数组，不要手写四条弧。
- 刻度以短轴**中线**为轴、向两侧对称生长（像一把尺子），不贴边；这样 48 的厚度里 18 DIP 的激活刻度上下各有 15 DIP 余量。
- 组件不设内边距给文字；标签是浮层，不参与布局。
- `Disabled` 时整条不接收输入，透明度降到 0.5，光标保持默认。

---

## 七、刻度系统

### 7.1 一根刻度的形状

| 属性 | 普通日 | 每月 1 日 | 激活日（w=1） |
|---|---|---|---|
| 长度（DIP） | 6 | 10 | 18 |
| 宽度（DIP） | 1.6 | 1.6 | 2.6 |
| 颜色（Solid） | `t.MutedText.Alpha(0.36)` | `t.MutedText.Alpha(0.60)` | `t.Foreground`（或 `Tint`） |
| 端帽 | 圆头 | 圆头 | 圆头 |

- 长度、宽度、颜色都随权重 `w` 连续插值：`len = base + (18-base)*w`，`width = 1.6 + 1.0*w`，颜色用 `AnimateColor` 不必要——按 `w` 做 `MixOklab` 即可，因为 `w` 本身连续。
- 刻度是画出来的，不是元素：一个 `el.Draw(func(p *ui.Painter, r ui.Rect){...})` 里循环画完，365 天也不建 365 个节点。
- 今天的标记（`ShowToday`）是刻度一侧 2 DIP 的小圆点，颜色 `t.Progress`，常驻、随入场淡入，激活时略微放大。

### 7.2 抽稀（必须做，否则一年就是一团墨）

```
spacing = span / max(N-1, 1)
step    = 1
if spacing < 4 { step = ceil(4 / spacing) }   // 最小可见间距 4 DIP
```

- 每天都画的条件：`i%step == 0`；**每月 1 日无论如何都画**（但与前一根已画刻度距离 < 2 DIP 时，让月首顶替它，而不是两根叠在一起）。
- 首日与末日必须画。
- 例：`N=365`、`span=600` → `spacing≈1.65` → `step=3`；`N=31`、`span=600` → 每天画。
- 抽稀结果只依赖 `N` 与 `span`，交互过程中不变；窗口 resize 允许一次性变化（这是布局结果，不是交互跳变），但要写测试证明 resize 后 `frac` 不变。

### 7.3 绘制顺序

先普通刻度，再月首，再激活邻域，最后今天的点与焦点环，保证激活线压在上面。

### 7.4 激活的梯度（关键：用连续函数，不建每刻度状态）

设 `d = |i - frac|`（`frac` 是连续天数坐标），权重：

```
w(d) = exp(-(d/1.5)^2) + 0.18 * max(0, 1-2d)     // 第二项把"正好落在某天"钉住
w    = clamp(w, 0, 1)
if d > 4 { w = 0 }
```

权重表（σ=1.5，含钉住项；按公式算，不要手调）：

| d | 0 | 0.5 | 1 | 1.5 | 2 | 2.5 | 3 | ≥4 |
|---|---|---|---|---|---|---|---|---|
| w | 1.00 | 0.90 | 0.64 | 0.37 | 0.17 | 0.06 | 0.02 | 0 |

优点（写进注释，让后来的人不要改成 per-tick 动画）：

- `w` 是 `frac` 的连续函数，`frac` 连续移动 → 长度连续变化，**天然没有跳变**，不需要为 365 根刻度各存一个动画键。
- 悬停复用同一函数：`w_hover(d) * 0.35`，`d = |i - hoverFrac|`，叠在 `w` 上取 max；这样悬停预亮和拖动激活是同一种视觉语言，且同样连续。
- 相邻梯度严格递减，且拖动时像一道"波"跟着指针走。
- 极快拖动、点击远处、键盘跳月，都自动平滑。

### 7.5 性能

- 每帧 O(可见刻度数)，只做 float 运算与 `p.Fill`。
- 避免给每根刻度单独分配状态。
- 不要在 `Draw` 里分配切片；刻度矩形在循环里复用。

---

## 八、状态机与输入

| 状态 | 进入 | 视觉 | 退出 |
|---|---|---|---|
| Idle | 初始 / 松手后稳定 | 静息长度，无标签 | 悬停 / 按下 / 聚焦 |
| Hover | 指针在条内 | 最近刻度 `w=0.35` 的预亮 + 轨道 120ms 微光；180ms 后出标签 | 移出 / 按下 |
| Pressed | `PressedButton()` 报告左键按下 | 轨道缩放到 1.012（`motion.Press`），刻度立即进入拖动权重 | 移动 → Scrub / 松开 → Idle |
| Scrub | 按下且位移 > 2 DIP | 标签常显；`frac` 每帧跟随；滚动同步 | 松开 |
| Release | 松开 | `frac` 用 240ms 弹簧落位；标签 120ms 淡出 | 稳定 → Idle |
| Focus | Tab 聚焦 | 2 DIP 焦点环，内缩 2，`t.Ring` | 失焦 |
| Disabled | `Disabled(true)` | 0.5 透明度，不响应 | — |

输入细节：

- **按下即定位**，不要求先移动；点击条外不响应。
- 拖动中指针离开条：继续拖，位置 clamp 到 `[0, N-1]`，标签保持可见。
- **位移 < 2 DIP 且 < 160ms 视为 click**：click 到远处用动画（见 §11），不要瞬移。
- 悬停：条内任意位置都吸附到最近的一天，不只是刻度上。
- 滚轮在条上：每次 `±1` 天（`Shift` 时 `±7`），120ms 平滑；滚轮事件必须 `return true` 消费掉，避免同时滚动页面。
- 双击 / 长按不做特殊处理。

**键盘**（在 `HandleInput` 里处理 `ui.InputKeyDown`，`Mods` 只允许 `Shift`）：

| 键 | 行为 |
|---|---|
| `Left` / `Up` | −1 天 |
| `Right` / `Down` | +1 天 |
| `Shift` + 上 | ±7 天 |
| `PageUp` / `PageDown` | ±1 个日历月（保留日号，月末 clamp，例如 1/31 → 2/28） |
| `Home` / `End` | Range 首 / 末 |
| `Enter` / `Space` | 不改变值，仅确保聚焦 |

每次键盘定位后：`value` 更新、`frac` 240ms 弹簧、滚动 `ScrollTo` 240ms、触发 `OnSeek`。

---

## 九、与滚动联动（本组件的重点）

### 9.1 映射

> 这里的"窗口滚动"指 mygo 的滚动容器（`ui.Scroll` / `ScrollHorizontal` / `ScrollBoth` + `TrackScroll`），不是操作系统的窗口句柄。`Scroll` 选项只接 `*ui.ScrollState`；列表（`ui.List`）或虚拟滚动由调用方用 `OnSeek` 自行映射，组件不猜。

- `AxisY`：`target = fnorm * s.MaxY`；`AxisX`：`target = fnorm * s.MaxX`。
- `fnorm = frac / (N-1)`，clamp 到 `[0,1]`；用**视觉位置** `frac` 而不是逻辑值，保证条和内容不错位。
- 滚动目标必须 clamp 到 `[0, Max]`，并且当 `Max == 0` 时不做任何写入。

### 9.2 写入时机

| 操作 | 写入方式 |
|---|---|
| 拖动中 | 每帧直接写 `s.Y = target`（不缓动；`frac` 已经平滑，内容跟条走） |
| 点击 / 键盘 / 滚轮 | `s.ScrollTo(0, target, ui.Animation{Duration: 240 * time.Millisecond, Ease: ui.EaseOut})` |
| 外部改 `value.Get()` | 同上，240ms |

> 拖动时不要用 `ScrollTo`：它会引入第二层缓动，条和内容会互相追。`frac` 的弹簧已经提供了"不跳变"，滚动本身必须 1:1 跟 `frac`。

### 9.3 反向同步（滚动 → 条）

- 每帧读 `s.Y`（或 `X`），换算成日期；与当前值不同且**未在拖动**时，更新逻辑值与 `frac` 目标（240ms 弹簧）。
- 拖动中忽略反向输入，避免回环抖动。

### 9.4 防回环（必须实现）

自己写 `s.Y` 之后，下一帧读回会被容器 clamp，可能被误判为"用户滚动"。用三件事一起防：

1. 记录 `wroteAt frame` 与 `wroteValue`；
2. 同一帧内、或 `|read - wroteValue| < 1.5` DIP 时不反向更新；
3. 只接受连续 2 帧都不同、且差值 > 1.5 DIP 的变化。

写一个 `TestNoFeedbackLoop`：程序写 `s.Y` 后连续 `tt.Frame()` 10 次，断言 `value.Get()` 不变、没有 `OnSeek` 回调。

### 9.5 边界

- `MaxY == 0`（内容不足一屏）：条仍然绘制，降到 0.5 透明度（与 `Disabled` 同一种读法），悬停可出标签，但拖动只改值不滚动；并在包文档里说明"没有可滚动内容时它只是一把尺子"。
- `MaxY` 变化（内容加载、窗口 resize）：保持日期不变，下一帧重算目标；不允许出现"条停在旧位置、内容已经跳走"的画面（用 `ScrollTo` 240ms 补上）。
- 滚动容器不在视野 / `MaxY` 未布局（第一帧为 0）：延迟到 `MaxY > 0` 的第一帧再建立映射，不报错。
- 双向都不允许出现 `NaN`：`span<=0`、`N==1`、`Max==0` 时提前返回。

---

## 十、日期标签

- **内容**：`i18n.FormatDate(c.Locale(), day, i18n.DateOptions{Skeleton: "yMMMEd"})`，中文环境即 "2026年11月30日 周一"。`Format` 选项可覆盖（例如媒体时间轴写 `15:04`）。
- **何时显示**：悬停 180ms 后；拖动时立即显示并保持到松手后 120ms；`ReduceMotion` 下仍然显示，只去掉位移。
- **位置**：在条的**内容侧**、距条 12 DIP；沿主轴跟随指针并 clamp 在窗口内（左右各留 8 DIP）。靠近窗口边界时不翻转方向，而是把标签沿短轴推入窗口内，避免压住条。
- **不裁剪**：mygo 默认不裁剪子元素，但仍要把标签放在条元素内部、用 `Absolute()` 定位，并写测试（`tt.Image()` 检查标签区域非透明）。不要用会裁剪的父容器。
- **不抢事件**：`IgnoreInput(true)`、`AccessHidden(true)`。
- **不抖宽**：文本 `FontFeatures("tnum")`，标签 `MinWidth(120)`，字号 11、600、`t.Foreground`；**不要动画宽度**（会引起布局抖动），长度变化靠左右留白吸收。
- **样式**：`t.Popover` 底、`t.PopoverEdge` 发丝线、`t.Shade` 阴影（0,4,12,-4）、圆角 8、内边距 4×8。
- **动画**：出现 opacity 0→1、沿短轴 4→0 DIP，100ms `EaseOut`；消失 120ms `EaseOut` 后再卸载（保留一个 `shown` 状态，别在 opacity 归零前 `if` 掉）。
- **边界文本**：1 月 1 日与 12 月 31 日必须显示年份；跨年拖动时标签宽度不变（`MinWidth` 兜底）。

---

## 十一、动画规范（需求 6 的落地）

### 11.1 原则

- **视觉量之间不允许不连续。** 唯一允许的"跳"是用户自己的指针移动。
- 逻辑值（`value.Get()`、回调、a11y）即时；视觉位置（`frac`）可以落后，但必须沿曲线追。
- 拖动中 `frac` 的跟随用 **120ms 临界阻尼弹簧（`Bounce: 0`）**，每帧重定向；视觉误差目标 < 6 DIP。**不要**为了"跟手"改成每帧硬赋值——那会在按下的一瞬间从旧位置跳到按压点，违反需求 6。
- 所有弹簧都用 `internal/motion` 的常量或本包顶部命名的常量；不要在调用处散落数字。

### 11.2 属性表

| 视觉量 | 触发 | 曲线 / 时长 | `ReduceMotion` |
|---|---|---|---|
| `frac` | 点击 / 键盘 / 外部改值 / 滚轮 | spring 240ms，`Bounce: 0.06` | 直接到目标（`Jump`） |
| `frac` | 拖动 | spring 120ms，`Bounce: 0`，每帧重定向 | 直接到指针 |
| 刻度长度 | `frac` 移动 | 无独立动画：连续函数（§7.4） | 同 |
| 轨道按压缩放 | 按下 / 松开 | `motion.Press`（180ms，Bounce 0.12） | 1.0 |
| 轨道悬停微光 | 悬停 | 120ms `EaseOut`，`NonMotion: true` | 保留（颜色） |
| 轨道按下高光（glow） | 按下 | `internal/glow.Apply` | 不画 |
| 标签出现 | 悬停 / 拖动 | 100ms `EaseOut` + 4 DIP 位移 | 只淡入 |
| 标签消失 | 移出 / 松手 | 120ms `EaseOut` | 同 |
| 滚动 | 点击 / 键盘 / 外部 | `ScrollTo` 240ms `EaseOut` | mygo 自动立即 |
| 入场 | 首次构建 | 160ms `EaseOut` 透明度 0→1，**无位移** | 无动画 |
| 今天标记 | 首次 | 随入场淡入 | 同 |

### 11.3 明确禁止

- 禁止 `el.Jump` 用于交互状态（只允许首帧初始化与 `ReduceMotion`）。
- 禁止对宽度/高度做动画（布局跳动）；只动画绘制参数。
- 禁止"松手后重新吸附到最近刻度"式的二次跳变：松手就是停在那里。
- 禁止在同一帧既写滚动又反向同步（见 §9.4）。

### 11.4 首帧

第一帧用 `Jump` 到真实值（不播放入场滑动），只淡入；否则窗口一打开，条会从 0 滑到当前日期，像故障。

---

## 十二、视觉与三面玻璃

- **Solid（默认）**：`face.Draw` 画轨道面板（`t.Card` 底、`t.Edge` 发丝线、`t.Rim` 顶光），内部用 `t.WellShade` / `t.WellRim` 做凹槽感；刻度直接画在面上。
- **Liquid**：`glass` 材质铺轨道，刻度画在材质之上，保证暗色背景里也读得清。
- **Lens**：`liquid.Material`，与 progress / slider 的 Lens 面一致；激活刻度在 Lens 面下提亮到 `Tint`（默认 `t.Foreground`）的 0.9，避免在深色玻璃上发灰。
- 三种面的刻度颜色都必须过一遍 `t.Dark` 分支与暗色截图；不许出现"浅色下勉强、深色下消失"。
- 焦点环：2 DIP、内缩 2、圆角跟随，`t.Ring`；焦点态和激活态可以同时存在。
- 刻度与轨道之间留 1 DIP 的呼吸，不要贴死发丝线。

---

## 十三、可访问性

- 条本身是 `RoleSlider`：`Label(name)`、`Range(0, N-1, index)`、`Value(localizedDate)`。
- `Focusable()` + `FocusRing(false)`（自绘焦点环），`Disabled(true)` 时读作 disabled。
- 键盘行为与 §8 完全一致；焦点变化不改变值。
- 拖动过程中不要每跨一天就朗读一次（太吵）：只更新 `Value`，不触发 live region；键盘操作时正常朗读。
- 光标：可交互时 `ui.CursorPointer`；拖动中保持。

---

## 十四、边界与异常（每条都要有测试或明确注释）

1. `N == 1`（Start == End）：只有一根线，居中，拖动不改变值，滚动 `fnorm=0`。
2. `span <= 0`（条被压到 32 DIP 以下）：不画刻度，不 panic，仍可聚焦。
3. `End < Start`：交换并继续。
4. 跨 DST：日历日推进，天数正确。
5. 跨年 1/1 与 12/31：标签带年份，激活梯度不越过 `i=0`。
6. `MaxY == 0`：只当尺子用。
7. `MaxY` 在第一帧为 0、第二帧才有值：不建立错误的 `fnorm`，不写负值。
8. 指针拖出条外：clamp，标签继续跟随并推入窗口。
9. 拖动中窗口 resize：`frac` 以"天"为单位保持，像素位置重算，不跳日。
10. `value` 被外部改到 Range 外：clamp 回并通过 `value.Set(day)` 写回，`frac` 弹簧过去。
11. `ReduceMotion`：所有位移/缩放瞬时，颜色与透明度保留。
12. 右到左布局（`c.Direction()`）：镜像主轴，首日在右；与 slider 的处理方式保持一致。

---

## 十五、测试清单（`timebar/*_test.go`）

| 测试 | 断言 |
|---|---|
| `TestLayoutDocks` | 四种 Dock 的宽高比与固定短轴；贴边侧圆角为 0（可用 `tt.Image()` 角像素近似） |
| `TestDayPositions` | `pos(0)==P`、`pos(N-1)==L-P`、中点；`round(f(pos(i)))==i` 往返一致 |
| `TestMonthTicksLonger` | 构造 3 个月，量取 `day==1` 与相邻普通刻度的像素长度，比值 ≥ 1.5 |
| `TestDecimation` | `N=365, span=600` 时每 3 天一根、每月 1 日必在、无两根重叠（像素列唯一） |
| `TestDragScrolls` | 从 25% 拖到 75%，`s.Y/MaxY` 在 ±2 DIP 内等于 0.75 |
| `TestClickFarAnimates` | 点击远端后逐帧采样 `s.Y`，至少 5 帧不同且单调，不出现单帧跳变 > 40% |
| `TestScrollDrivesBar` | 直接设 `s.Y = MaxY/2`，两帧后 a11y `Now` 为中间日 |
| `TestNoFeedbackLoop` | 程序写 `s.Y` 后 10 帧内 `value.Get()` 不变 |
| `TestLabel` | 按下并移动后标签文本等于格式化日期；松手 120ms 后 `AccessHidden`；`ReduceMotion` 下仍出现 |
| `TestGradientMonotonic` | 激活周围 `d=0..3` 的像素长度严格递减 |
| `TestNoJump` | 点击 / 键盘 / 外部改值：每帧 `frac` 位移 < 30% 总距离，且中间帧存在 |
| `TestKeyboard` | 方向键 ±1、Shift ±7、PageUp/Down 月、Home/End |
| `TestDST` | `America/New_York` 跨 3 月与 11 月，天数与位置正确 |
| `TestAccess` | `AccessByRole(ui.RoleSlider, "Timeline")` 的 Min/Max/Now/Value |
| `TestDisabled` | 按下不改值、无回调 |
| `TestResize` | 改变 tester 尺寸后 `value.Get()` 不变、`frac` 对应的像素位置按新 `L` 重算 |

动画测试一律用 `tt.Advance(16*time.Millisecond)` 逐帧采样，用 `tt.Image()` 量像素；不要 sleep。

---

## 十六、文档、示例与截图

- `README.md` 新增 `## The time bar, scrubbing`，放在 slider 一节之后；结构照 `## The slider, in three faces`：
  - 一段散文讲清"为什么它是尺子而不是滑块"；
  - 一张 API 表（Dock / Size / Scroll / Axis / Format / 三面）；
  - 四向 Dock 的示意（可以用一张图 + 一句说明）；
  - `docs/timebar.jpg` 与 `docs/timebar-dark.jpg` 并排；
  - 一段"顶部横条 + 纵向页面"的代码示例，强调 `Axis(AxisY)`。
- README 开头的 "So far: …" 组件清单补上 timebar；"## Tests" 的散文里补一句它的断言（拖到某日、反向跟随、梯度递减、逐帧不跳变）。
- `doc.go` 的包清单加一行：
  ```
  //   - timebar: a date scrubber along any edge, a tick a day, the first of a
  //     month longer, dragged to scroll a page to its day.
  ```
- `examples/gallery/gallery.go`：页面常量块加 `pageTimeBar`，`pageNames` 的**同一索引**补 `"Time bar"`，侧栏 `item(pageTimeBar)` 也要加；页面里放四向 Dock 的四个实例（同一 `Range`、同一 `value.Get()`），下面一行三种面；再放一个"拖动中"的静态状态，供截图。
- `examples/gallery/shots.go`：新增
  - `{name: "timebar", page: pageTimeBar}`；
  - `{name: "timebar-dark", dark: true, page: pageTimeBar}`；
  - `{name: "timebar-drag", page: pageTimeBar, do: func(tt *ui.Tester){ /* AccessByRole 取条，Press 在 40% 处，Move 到 55% */ }}`。
- 生成图片：`go run ./examples/gallery -shot docs`，确认新增的 jpg 被 README 引用。
- 跑完三件事：`gofmt -l .`、`go vet ./...`、`go test ./...`。

---

## 十七、验收清单（逐条打勾）

- [ ] 四种 Dock 方向正确；左右 `W==Thickness`，上下 `H==Thickness`，主轴 `Grow(1)` 且不被压扁。
- [ ] 每一天一根线；每月 1 日 ≥ 1.5 倍长；抽稀后仍保留每月 1 日与首末日。
- [ ] 按下即定位；拖动跟手且连续；拖出边界 clamp；松手不回弹重定位。
- [ ] 拖动联动滚动，映射线性、单调、无 NaN；点击远处是滑行不是瞬移。
- [ ] 外部滚动时条反向跟随；无回环抖动（10 帧内不自激）。
- [ ] 拖动时标签显示完整本地化日期，位置跟随且不越出窗口，不抢事件，宽度不抖。
- [ ] 激活刻度最长，`d=1,2,3` 严格递减，且随 `frac` 连续变化。
- [ ] 所有交互状态都有过渡；逐帧采样看不到突变；`ReduceMotion` 下无位移无缩放。
- [ ] 三种面在明暗两种外观下都可读；颜色全部来自 theme。
- [ ] a11y：RoleSlider、Range、Value、键盘全表；禁用态正确。
- [ ] DST、跨年、单日区间、`Max==0`、resize 均有测试。
- [ ] `gofmt`、`go vet`、`go test ./...` 全绿；README / doc.go / gallery / 截图齐全。

---

## 十八、禁止事项

- 不要引入任何新依赖；不要改 `vendor/` 或 mygo。
- 不要用 `time.Ticker`、`time.AfterFunc` 驱动动画或布局。
- 不要在 `Draw` 回调里改状态、读指针位置或做布局。
- 不要为每根刻度创建独立信号或动画；梯度用 §7.4 的连续函数。
- 不要硬编码颜色、圆角、字号；从 theme 与 `motion` 取。
- 不要把滚动写成 `ScrollTo` + 拖动双缓动（条与内容会互相追）。
- 不要在拖动结束时吸附到"最近刻度"造成二次跳变。
- 不要把标签做成会裁剪父容器的子元素；不要让它接收指针事件。
- 不要在 `ReduceMotion` 下仍然做位移/缩放动画。
- 不要提交中英混排的注释；注释、包文档、README 用英文。

---

## 十九、建议实现顺序

1. 包骨架、`Option`、`Range`/`Dock`/`Size`，四向布局与空壳 Draw。
2. 日期数学（`addDays`、`days`、`monthAdd`）+ DST 测试。
3. 刻度绘制与抽稀 + 像素级测试。
4. `frac` 与连续梯度（§7.4）；先静态画，再接弹簧。
5. 拖动、点击、键盘、滚轮与状态机。
6. `ScrollState` 双向联动与防回环。
7. 标签（位置、翻转、动画、a11y 隐藏）。
8. 三面玻璃、暗色、焦点环。
9. gallery、shots、README、doc.go，跑全量测试与截图。
