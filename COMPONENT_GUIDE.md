# goglass 组件开发统一规范

本文档基于 `goglass` 现有组件（含 `button`、`card`、`steps`、`route`、`tabs`、`capsule`、`sidebar`、`toast`、图表系等）提炼而成，作为后续新组件设计与评审的统一基准，确保整个组件库在 **API 形态、玻璃质感、交互手感、动画节奏、内存安全与无障碍体验** 上高度一致。

---

## 1. 包组织与文件结构规范

- **包路径**：所有公开 UI 组件统一放在 `components/<name>` 下，包名与目录名一致（全小写单词，不加复数后缀除非语义需要，如 `tabs`、`steps`）。
- **标准文件组成**：
  - `components/<name>/<name>.go`：组件核心实现与公开 API（包顶部必须有清晰 GoDoc 及最小可运行示例）。
  - `components/<name>/<name>_test.go`：渲染、交互、尺寸、材质、无障碍与动画测试。
  - `components/<name>/lifecycle_test.go`：动态增删数据、隐藏/重建时的状态清理与内存不泄漏测试（有内部缓存或 map/slice 状态时必备）。
- **禁止项**：
  - 非 `*_test.go` 文件严禁 `import "testing"`。
  - 公共几何、圆角、玻璃面、动效、指针跟随与边缘光线逻辑必须复用 `internal/*`（`internal/face`、`internal/corner`、`internal/motion`、`internal/follow`、`internal/glow`、`internal/light`、`internal/chart`），禁止在各组件内重复造轮子。

---

## 2. 导出 API 与统一参数规范

### 2.1 构造函数与返回值
- 统一入口函数签名：
  ```go
  func New(selected *ui.Signal[int], items []Item, opts ...Option) Tabs
  ```
- 组件直接嵌入 MyGo 的 `ui.Element`，调用方通过 `.Style(style.Width(240), style.Grow(1))` 设置布局。
  ```go
  type Route struct {
      ui.Element
  }
  ```
- 可变值用 `*ui.Signal[T]` 表达。组件挂载时注册事件，回调通过 `Set` 修改值。用 `ui.Watch` 观察指定值的变化，结构切换优先用 `ui.Show` 或 `ui.DynamicOn`。
- **受控与自动写回 GoDoc 强制标注**：任何接收 `*ui.Signal[T]`（如 `selected`、`value`、`checked`、`active`）的组件，必须在 `New`（及包注释）中明确写明交互时**是否自动写回该 signal**（例如 `tabs.New` / `sidebar.New` / `listbox.New` 点击后自动写回 `selected`，而 `segmented.New` 为严格受控组件，仅触发 `OnSelect` 不自动写回）。
- **保持 `nil` 切片向后兼容**：当 `New` 接收数据切片（如 `items []Item`、`rows []Row`）且允许业务传 `nil` 时，不要将 `New` 的切片参数直接改成泛型 `ui.ListValue[T]`（Go 中无类型 `nil` 无法推导类型参数），而是保留 `New` 签名并通过独立的响应式 Option（如 `Items[V ui.ListValue[Item]]`、`Rows[V ui.ListValue[Row]]`）接入动态数据源。

### 2.2 Functional Option 模式
```go
type Option interface{ apply(*config) }

type optionFunc func(*config)

func (f optionFunc) apply(cfg *config) { f(cfg) }
```
- **防空安全**：遍历 `opts` 时必须判空 `if o != nil { o.apply(&cfg) }`。
- **枚举型选项直接实现 `Option`**：`Size`、`Variant`、`Orientation` 等枚举类型除可配合函数式 Option（如 `Direction(o)`）外，建议直接实现 `apply(*config)` 与 `String() string`，支持 `route.SM`、`button.Primary` 这种简洁写法。

### 2.3 统一尺寸规范（`Size`）
```go
type Size int

const (
    SM Size = iota
    MD // 默认尺寸
    LG
)

var Sizes = []Size{SM, MD, LG}
```
- 有预设尺寸的组件默认使用 `MD`。`button` 保留紧凑操作使用的 `XS`，并通过 `IconSizes` 单独列出四档方形图标按钮。`avatar.XL` 提供 56 DIP 头像。`separator` 是随容器布局的发丝线，通过 `Length` 控制分割线长度。
- 内部用 `metricsFor(s Size) metrics` 集中管理该尺寸下的字号、内边距、圆角、图标尺寸、线宽与最小宽高，禁止在绘制代码中散落魔法数字。

### 2.4 统一 Option 命名词表
保持跨组件 Option 名称 100% 一致，避免同义词混用：

| 类别 | 统一命名 | 说明 |
| --- | --- | --- |
| 材质皮肤 | `Solid[V ui.BoolValue]`、`Liquid[V ui.BoolValue]`、`Lens[V ui.BoolValue]`、`Skin[V theme.SkinValue]`、`LiquidWith(...)` | 所有有玻璃表面的组件必备，支持原地切换不重建子树 |
| 胶囊形态 | `Pill(bool)` | 控制控件及其同心容器/高亮是否采用全胶囊圆角（`button`、`input`、`dropdown`、`menu`、`stepper`、`segmented`、`tabs`、`sidebar`、`pagination`、`badge`、`breadcrumb`、`toast`） |
| 颜色强调 | `Tint(ui.Color)` / `Accent(ui.Color)` | 零值回退相应的主题语义色。进度高亮用 `t.Progress`，`timebar.Tint` 控制日期刻度的墨色，默认用 `t.Foreground` |
| 动效开关 | `Animated(bool)` | 默认 `true`；受 `ReduceMotion` 约束 |
| 交互回调 | `OnClick(func())`、`OnChange(func(T))`、`OnSelect(func(int))` | 统一 `On<Action>` 前缀 |
| 选中与禁用 | `Selected(...)`、`Disabled[V ui.BoolValue]`、`Invalid[V ui.BoolValue]` | 无选中时约定为 `-1`；状态开关必须支持响应式绑定 |
| 方向与布局 | `Direction(Orientation)`、`Columns[V values.IntValue]`、`MaxHeight[V values.Float32Value]`、`RowHeight[V values.Float32Value]` | 容器与虚拟列表高频变动尺寸参数必须支持响应式绑定 |
| 无障碍名称 | `Name(string)` / `Label[V ui.StringValue]` | 提供合理默认值（如 `"Route"`、`"Steps"`） |

---

## 3. 视觉风格与 Design Token 规范

所有颜色、圆角、发丝线宽、模糊半径必须从 `t := theme.Resolve(c)` 获取，天然同时支持 **Light / Dark** 及 `ui.Themed(...)` 子树：

### 3.1 表面厚度与用途

面板表面按 `Panel`、`Card`、`Popover` 逐渐提高不透明度。`Control` 是单独调校的控件表面，搭配 `ControlBlur` 使用。

- `t.Control`：按钮、胶囊和起点节点的控件表面。
- `t.Panel`：面板层。
- `t.Card`：卡片与标准节点胶囊。
- `t.Popover`：最厚实的浮层（弹窗、菜单、气泡），避免透底影响可读性。

### 3.2 关键语义色（注意避坑）
> [!IMPORTANT]
> **`t.Accent` 不是亮强调色！** 在 `theme.Theme` 中，`t.Accent` 源自 shadcn 语义，是 8–9% 透明度的中性悬停底色。亮强调色（如进度条、激活连线、高亮边框、流光）应统一使用 **`t.Progress`**（日间 `Oklch(0.63, 0.16, 245)`，夜间 `Oklch(0.73, 0.15, 245)`）。

- **正常文本 / 次级文本**：`t.Foreground` / `t.MutedText`
- **成功（Success）**：Light `ui.Oklch(0.55, 0.16, 150)` / Dark `ui.Oklch(0.72, 0.16, 150)`
- **警告（Warning）**：Light `ui.Oklch(0.62, 0.16, 75)` / Dark `ui.Oklch(0.78, 0.15, 78)`
- **错误（Error / Destructive）**：`t.Destructive`
- **颜色混合**：状态过渡、悬停提亮、白光混合统一使用 `MixOklab(...)`，避免 RGB 线性混合发灰。

### 3.3 玻璃边缘光效

三种皮肤默认从上下两侧受光。直边亮度保持均匀，圆角逐渐变暗，垂直侧壁保留接触阴影。最亮的一条线约占一个设备像素，较弱的反光向内衰减，在 4 DIP 内消失。窄滑轨只保留细线，避免遮住进度。焦点环、状态色、显式材质和自定义光效独立控制。

`internal/optics` 提供着色器函数 `rimProfile`、`rimOrientation` 和矢量绘制方法 `PaintRim`。新增组件应复用以下入口。使用玻璃材质后，避免再叠一层单独的上沿高光。

| 表面 | 绘制方法 | 光效 |
| --- | --- | --- |
| 卡片、图表容器、常规浮层 | `card.Edge`、`face.PanelEdge`、`face.PopoverEdge` | 根据背景亮度调节反光和接触阴影 |
| 导航托盘、列表和表格外框 | `face.TrayEdge`、`face.FrameEdge` | GPU 上随背景调节，软件绘制时使用矢量描边。滚动框的描边收在裁剪区域内 |
| 按钮、输入框、状态标记、滑轨、选中项 | `face.Control`、`face.ControlRadii`、`face.LiftedControl` | 首条内线决定反光色，输入框使用 `face.FieldRim`。凹槽使用上暗下亮的顺序，按下或拖动时光泽留在描边内 |
| 渐变表盘、动画填充、步骤节点 | `face.ControlEdge` | 先画内容，再沿轮廓绘制一次反光。保留水波、进度光晕等内容自身的光效 |
| 快捷键、图标底座、下拉搜索框 | `face.ApplyMutedControl` | Solid 保留边框占位，由控件统一绘制细边和反光 |
| 箭头气泡、相连的弹层、饼图扇区 | `face.PathEdge` 或着色器内的 `rimProfile` | 沿完整轮廓绘制，连接处不单独描边 |
| 照片网格、分隔线、刻度 | `face.FlatEdge`、`face.Glint` | 仅绘制细线，无额外背景采样 |

`Blur = 0` 时关闭面板的背景自适应反光。提高对比度或减少透明度时，关闭额外的方向反光。交互卡片在指针附近局部提亮，减少动态效果时保持静态。指定 `card.LightNone` 可只保留原有细边，其他显式光效会替换默认反光。显式设置 `button.EdgeEnds` 可改用线性衰减，设为 `1` 得到等亮细线。

---

## 4. 三大玻璃材质体系规范

有玻璃表面的组件提供三种内置皮肤及 `LiquidWith` 自定义入口，通常默认 `skinSolid`。`separator` 用主题色绘制发丝线，交付检查以线条和布局为准。

```go
type skin uint8
const (
    skinSolid skin = iota
    skinLiquid
    skinLens
    skinCustom
)
```

| 皮肤 | 底层实现 | 适用场景与细节 |
| --- | --- | --- |
| `Solid(true)` | `glass.Blur{Radius: t.ControlBlur}` + `face.Control(...)` | 烟熏玻璃面、上下反光和发丝边框 |
| `Liquid(true)` | `face.Liquid{Style: glass.Clear, Tint: tint}` | 用 MyGo 玻璃插件绘制主高光，矢量描边补足内侧衰减。普通大面板降低折射，交互控件保留插件手势反馈 |
| `Lens(true)` | `liquid.Material{Style: liquid.Clear, Refraction: ..., Bezel: ..., Specular: true}` | 完整着色器和软件简化路径遵循同一光向。用 `Nested: true` 减弱内嵌表面的反光 |
| `LiquidWith(...)` | 接收 `ui.Material` 或按绘制部位与状态提供材质 | 供调用方自定义折射和色调 |

- `button.LiquidWith` 使用 `LiquidFace` 工厂，按主题、变体和悬停状态选择材质。`slider.LiquidWith` 分别定制轨道、填充和旋钮。`timebar.LiquidWith` 定制日期标签及刻度，刻度工厂接收当前墨色，便于保留选中日和今日的语义强调。`timebar` 的轨道区域保持通透。
- `popup.LiquidMorph()` 在触发器和浮层之间绘制液桥，默认使用 Lens。`popup.LiquidWith` 接收 `liquid.Material`，供 `liquid.Morph` 读取折射和倒角参数。`popup.Liquid` 是同一套液桥绘制中的明亮背景配方。
- `popup.Groups(true)` 切换为 Liquidum GlassGroup 的宽融合对照：平滑并集宽度只按两侧外法线夹角和 `Merge` 取，不经过局部跨度/深度窗口、根部弯月面或 `NeckBias`。Gallery 的 Liquid Popup 页同时提供 `Groups fusion` 按钮和 tuning lab 开关；默认仍是原局部液桥。
- `popup.IOSMorph()` 让触发器本身收缩并展开成菜单。传入 `popup.New` 或 `popup.NewAnchor` 即可使用。默认展开 420 ms、收起 560 ms，动画中途切换会沿当前轨迹折返。
- 开启 `ReduceTransparency` 时，玻璃表面应呈现不透明填充和清晰边框，同时停止折射和背景模糊。`glass.Blur`、`glass.Glass` 和 `liquid.Material` 在绘制时处理降级。Solid 面板使用 `face.ApplyPane` 统一处理 `Blur` 或 `ControlBlur` 为 `0` 的路径，自绘的零模糊填充使用 `face.FlatFill`。两者都将主题填充合成到不透明的主题背景上。使用自定义材质时，应验证材质自身的降级，或切换到组件的 Solid 绘制。
- **材质原地切换规范（`theme.Skin`）**：
  - 组件不得在构建期通过一次性 `if cfg.skin == ...` 写死不可切换的渲染分支；应支持 `Skin[V theme.SkinValue]`（以及响应式的 `Solid` / `Liquid` / `Lens`）在 `ui.Effect` 中原地更新 `el.Material(...)` 与 `Draw` 路径。
  - 更新 Liquid 时对同一元素调用 `Material`，让 MyGo 的 `UpdateMaterial` 复用交互状态。Lens 仍使用 `liquid.PreserveInteraction(next, prev)`。只在需要读取颜色或交互属性时使用 `face.GlassValue`。
  - 严禁在列表项/卡片内引入额外 backdrop blur，遵循 [docs/glass-performance-guide.md](docs/glass-performance-guide.md) 的 GPU 预算约束。

---

### 通用 Popup

`popup.New` 接收按钮、打开状态和弹层内容构建函数。用 `button.Content` 自定义按钮内部的文字、图标或头像。每帧都调用 `popup.New`，以便收起时继续绘制动画。用以下选项切换动画，省略时沿用 Liquid Morph。传入多个动画选项时，最后一个生效。

| 动画 | 默认展开 / 收起 | 默认间距 | 效果 |
| --- | --- | --- | --- |
| `popup.LiquidMorph()` | 550 / 350 ms | 20 DIP | 弹簧驱动液桥分离，支持 `Merge`、`Groups` 和收颈参数 |
| `popup.DropMorph()` | 560 / 560 ms | 20 DIP | 水滴从按钮伸出，连接处变细后断开。按钮内容淡出并显示收起箭头 |
| `popup.IOSMorph()` | 420 / 560 ms | 0 DIP | 按钮从共用边缘展开成菜单，收起时还原 |

弹层根据实际内容计算高度，靠近窗口边缘时可自动翻转。`TopCenter`、`BottomCenter`、`LeftCenter`、`RightCenter` 分别向上、下、左、右居中展开。用 `Width`、`Gap`、`Radius` 设置宽度、间距和圆角。按 Esc、点击外部或点击内置关闭按钮会触发 `OnDismiss`。

```go
open := ui.NewSignal(false)
btn := button.New("更多", button.Glass, button.Pill(true))
btn.OnClick(func() { open.Set(!open.Peek()) })
popup.New(btn, open, func() {
    button.New("完成").OnClick(func() { open.Set(false) })
}, popup.DropMorph(), popup.BottomCenter, popup.Width(220), popup.Title("操作"))
```

在 iOS Morph 中，`popup.New` 自动读取按钮当前底色，收缩时保留原色，展开时过渡到弹层材质。自定义工具栏可用 `popup.NewAnchor(popup.Anchor{Element: bar, CornerRadius: 19, SurfaceTint: fill}, ...)`，其中 `fill` 与工具栏实际填充色一致。Drop Morph 下自定义锚点保留自己的尺寸和内容。用 `popup.Solid(true)`、`popup.Liquid(true)` 或 `popup.Lens(true)` 选择弹层材质，默认使用 Lens。

iOS Morph 用 `MorphContraction` 调节收缩比例（0–0.8），`MorphTail` 调节液滴拖尾（0–1，设为 0 关闭拖尾），`MorphBlur` 调节背景模糊（DIP）。三种模式都支持 `OpenDuration` 和 `CloseDuration`。Liquid 和 iOS 可用 `Bounce` 调节回弹。`ManualProgress` 按展开时间比例定位，用于逐帧预览。

运行 `go run ./examples/gallery -page "Liquid Popup"`，用页首选项切换三种动画。Drop Morph 可切换长按钮、短按钮、圆形按钮及四个位置。每种模式下的 **Button morphs** 都提供同一组八个示例。打开 **Layout** 可实时增减选项，打开 **Scrub opening** 可选择按钮并拖动进度。初始进度为 11.5%，方便对比各方向的液滴和拖尾。

## 5. 绘制、圆角与层级规范（含 `mygo/ui` 避坑指南）

### 5.1 连续圆角（Squircle）
- 使用 `internal/face`（内部自动调用 `internal/corner`）绘制玻璃面与外环，获得 Apple 风格的连续曲率圆角（`Squircle = 0.8125`）。
- 嵌套圆角需遵循同心圆角（`corner.ConcentricRadii`）原则，避免内外圆角曲率打架。

### 5.2 `ui.Painter` 绘制避坑
> [!WARNING]
> **`p.Line(x0, y0, x1, y1, w, c)` 只能画水平或垂直矩形，不能画斜线！**
> 任何斜线、箭头、叉号（`×`）、勾选（`✓`）、折线都必须使用 `ui.Path`（`MoveTo` / `LineTo` / `Close`）配合 `p.FillPath` 或 `p.StrokePath` 绘制。

### 5.3 绘制层级（`ZIndex`）规范
在复合组件（如节点 + 连线、卡片 + 气泡、按钮组）中，必须显式规划 `ZIndex`，不能依赖默认树顺序（否则后绘制的连线会遮挡前一个按压放大或拖拽中的节点）：
- **`ZIndex(0)`**：背景轨、连线、分割线、底槽（永远处于最底层）。
- **`ZIndex(1)`**：常规交互节点、胶囊、卡片本体。
- **`ZIndex(2)`**：当前正在按压（`pressed`）、拖拽或浮起高亮的元素（确保拖拽变形时掠过相邻节点之上）。

### 5.4 文本截断规范
单行可能超长的文本统一使用：
```go
ui.Text(title).Style(style.SingleLine(true), style.Ellipsis("…"), style.Shrink(1), style.MinWidth(0))
```
其父级列/行容器也必须设置 `.Shrink(1).MinWidth(0)`，否则 flex 子项不会触发截断。

---

## 6. 交互手感与动画规范

### 6.1 统一动效曲线（`internal/motion`）
禁止随意手写时长和缓动，优先复用 `internal/motion` 预设：
- `motion.Color`（150ms EaseOut，`NonMotion: true`）：悬停底色、边框、文字色、焦点环淡入淡出（在 `ReduceMotion` 下仍保持平滑颜色反馈）。
- `motion.FastFade`（180ms EaseOut，`NonMotion: true`）：遮罩层与快速显隐。
- `motion.Press` / `motion.PressBack`（240ms Spring, Bounce 0.20 / 360ms Spring, Bounce 0.42）：按压反馈与松手弹性回位。
- `motion.Toggle`（300ms Spring, Bounce 0.22）：开关指示器、选中点、折叠箭头切换（`toggle.New` 本体滑块另用独立 `slideSpring` 340ms / 0.20）。
- `motion.Pop`（300ms Spring, Bounce 0.14）：弹层、菜单、卡片入场。
- `motion.Slide`（340ms Spring, Bounce 0.10）：抽屉、Toast、滑移过渡。
- `motion.SlideSpring(d)` / `motion.SlideSize` / `motion.FlexTracker`：滑块按中心轨迹（`CX`/`CY`）移动（340–452ms / Bounce 0.16），宽高采用临界阻尼（280ms / 0），并由加减速滤波驱动弹性拉伸与刹车压缩。

### 6.2 招牌触感：按压放大 + 拖拽跟随 + 指针高光
可交互玻璃面默认使用微幅按压放大、拖拽跟随和指针高光。`button.PressScale` 为 Solid 按钮提供显式的缩小反馈，开启 `ReduceMotion` 时保留颜色反馈。

Tabs 和 Segmented 的默认磨砂、Liquid 和 Lens 皮肤使用 `face.FlatSelection` 绘制静止选中块。把语义色合入底色，不再叠加材质、亮边或阴影。交接时用 `lifted.Weight` 的有效权重淡出底色，无法绘制透镜时保留完整填充。高对比度或降低透明度时使用不透明底色。焦点和异步状态提示独立绘制。Solid 和自定义 `LiquidWith` 沿用各自的绘制方式。

`tabs.Highlight`、`segmented.Highlight`、`sidebar.Highlight`、`pagination.Highlight` 和 `table.Highlight` 共用 `theme.HighlightMode`，可绑定同一个信号。`theme.HighlightFlat` 强制使用无描边填充，`theme.HighlightGlass` 复用选中块材质，缺少材质时使用 Regular 玻璃。空值、未知字符串和 `theme.HighlightDefault` 均跟随皮肤。单独切换高亮只重绘选中块所在的控件，保留外框材质、焦点、选择和拖动状态。两种显式模式均遵循高对比度和降低透明度设置。

Sidebar 和 Pagination 使用 `lifted.Weight` 同步底色和抬升透镜。软件渲染无法绘制透镜时，保留完整底色和 Sidebar 两端的越界绘制。Table 的 Flat 选中行使用一次 `Row.Tint` 填充，缺省时取 `Theme.Progress`。只有 Glass 或自定义皮肤的默认选中行绘制嵌套材质，拖动排序的浮层独立处理。

`slider.Highlight` 和 `toggle.Highlight` 也接受 `theme.HighlightMode`。Liquid 和 Lens 默认使用 `face.FlatKnob`，保留细轮廓和接触阴影。Slider 旋钮使用进度色，Toggle 旋钮使用白色，状态色留在轨道上。旋钮用独立的透明度动画控制材质交接，避免尺寸弹簧回弹时重新触发折射。高对比度或降低透明度时，两种显式模式都回到不透明旋钮。

滑动选中块使用 `internal/lifted.Feedback`。用 `Bloom` 和 `Lift` 控制形变与缩放，用 `Glass` 和 `Light` 控制材质和高光。松手后光效单向衰减，弹簧越过零点时不能重新开启浮层。拖动提交选中项时，沿用本次按压的反馈，避免再次触发选中动画。运行 `GOGLASS_RENDER_MATRIX=1 go test . -run TestReleaseGlassSettlesOnce` 可逐帧检查三种皮肤在明暗主题和 1×、2×、3× 下的收尾。Tabs 和 Segmented 另测默认磨砂皮肤。

1. **按压指针高光（`internal/glow`）**：
   ```go
   sample := glow.Track(el)
   el.Draw(func(p *ui.Painter, r ui.Rect) {
       gs, gx, gy := sample()
       if gs > 0.004 {
           glow.Draw(p, r, rad, r.X+gx, r.Y+gy, gs, t.Dark)
       }
   })
   ```
2. **按压放大 + 拖拽软体变形（`internal/follow`）**：
   ```go
   // 在 el.Children(...) 之后调用：
   if !disabled {
       follow.Apply(c, el, el, follow.Options{})
   }
   ```
   - `follow.Apply` 已内置 `ReduceMotion` 降级和按压平滑放大；
   - 仅当外部使用自带按压放大的原生交互材质时，才传 `NoGrow: true` 避免双重放大。

### 6.3 连续循环动效（流光 / 呼吸 / 扫光）
- **必须在 `Draw` 回调内驱动**，使用 `p.RepaintNext()` + `p.Now().UnixMilli()` 计算连续相位，**不要**在视图构建阶段做高频重绘。
- 多跳波浪动画建议按序号错开相位（如 `route` 每跳错开 `0.18`）。
- 必须在 `cfg.animated && !p.Preferences().ReduceMotion` 条件下才调用 `p.RepaintNext()`，避免静止组件空转消耗 GPU/CPU。
- `progress.Animated` 控制确定进度的数值插值。不确定进度的滑动条表示正在工作，开启 `ReduceMotion` 时静止在轨道中央。
- 按钮加载和分段控件 Pending 状态统一使用 `motion.BusyIndicator`。开启 `ReduceMotion` 时绘制静态圆环，控件继续通过 `Busy(true)` 暴露忙碌状态。

### 6.4 折叠 / 展开与布局过渡动画
- 折叠状态、选中位置等布局变化用 `ui.AnimateTo` 跟随信号。需要显式控制动画时用 `ui.NewAnimated` 创建实例，通过 `Jump`、`Set` 或 `Animate` 更新。
- **消除抖动**：横向展开/收起（如 `route` 的 `+K` 展开）时：
  - 通过 `ui.Row().Style(style.Width(slotW), style.Align(style.Center), style.Justify(style.Center), style.Overflow(style.Clip))` 居中展示。
  - 过渡叠加层使用 `Absolute().Top(0).Bottom(0).Left(0).Right(0)` 锁定中心，**禁止改变垂直缩放（`ScaleY == 1`）**，防止整行高度抖动。
- 自绘控件在 `ui.Effect` 中读取动画值并调用 `el.Repaint()`，在绘制回调中使用 `Peek()`。

---

## 7. 细粒度响应式 Props 与元素 Key 规范

所有自带动画（弹簧滑块、悬浮光晕、按压形变）或内部状态（滚动位置、焦点、展开态）的组件，**必须支持常驻挂载与原地响应式更新**，避免业务层被迫使用外层 `ui.DynamicOn` 重建组件。

### 7.1 高频变动 Props 响应式约定（复用 `internal/values`）
- **字符串类**（标题、副标题、Badge、Meta、Placeholder、EmptyText、Tooltip 等）：使用 `[V ui.StringValue]` + `values.String(v)`，零改动兼容字面量 `string`、`*ui.Signal[string]`、`*ui.Memo[string]`、`func() string`。
- **布尔状态类**（`Disabled`、`Loading`、`Selected`、`Strong`、`Invalid`、`ReadOnly`、`Collapsed`、`Dot`、`Indeterminate` 等）：使用 `[V ui.BoolValue]` + `values.Bool(v)`。
- **数值与布局尺寸类**：
  - 浮点进度/比例：使用 `[V ui.FloatValue]` + `values.Float(v)`；
  - 整数计数/列数/总页数：使用 `[V values.IntValue]` + `values.Int(v)`；
  - DIP 尺寸（`MaxHeight`、`RowHeight`、`FixedRowHeight`、`SectionHeaderOffset`、`MinColumnWidth`、`Width`、`Height`）：使用 `[V values.Float32Value]` + `values.Float32(v)`。
- **结构体条目字段（`Item` / `Row` / `Node` / `Section`）**：Go 结构体字段不能直接泛型化，高频变动字段（如 `Badge`、`Label`、`Title`、`Disabled`）统一保留原静态字段并补充 `BadgeFunc func() string`、`LabelFunc func() string`、`DisabledFunc func() bool` 配套字段（非 nil 时优先生效），使单条目更新无需重建整组列表或打断滑块弹簧。
- **容器与虚拟列表数据源**：通过 `Items[V ui.ListValue[Item]]` / `Rows[V ui.ListValue[Row]]` 接收动态数据源，在筛选、排序或局部更新时复用外层 `ScrollView` 与滚动/焦点状态。

### 7.2 禁止误用粗粒度 `ui.Dynamic`
- **严禁**在组件内部用粗粒度 `ui.Dynamic` 包裹 `ScrollView` 或带有 `SlideSpring` / 过渡动画的子节点。
- 仅颜色、字体、圆角、尺寸、文案或显隐变化时，必须拆分为 `sty.Dynamic`、`ui.Effect`、`ui.Show`、`ui.Text(func() string)` 原地更新。
- 仅在结构拓扑确实变化（如折叠展开子项、切换月份网格）时使用 `ui.DynamicOn` / `ui.For`。

### 7.3 稳定 Key 与尺寸追踪
- **稳定 `Key`**：动态列表中的节点或动画承载元素优先使用业务 ID，使用 `ui.For` 按业务 ID 保留节点。`sidebar.ItemIDs` 使用深度优先顺序，`accordion.ItemIDs`、`piechart.SliceIDs` 和折线图、柱状图的 `SeriesIDs` 使用对应切片顺序。组件状态随 ID 移动，选择和回调继续使用当前索引。缺省的位置键适合顺序稳定的数据。
- 在样式绑定或 Memo 中通过 `root.Size().Get()` 追踪布局尺寸，窗口大小使用 `ui.Current().Size().Get()`。用 `ui.DynamicOn` 观察断点是否变化，避免拖动窗口时重复创建控件。

### 7.4 MyGo 响应式读写规则

**1. 在只读作用域中禁止写入 Signal**

组件构建函数、属性绑定、Memo、`ui.Effect` 和 `ui.Watch` 的计算函数都不得调用 Signal 的 `Set`、`Update` 或 `Notify`。事件处理函数负责写入交互状态。确需根据其他状态写回时，使用 `ui.Watch` 的第二个回调（apply），并确保写回能收敛。不要用 `OwnedWrite()` 绕过检查。

能从已有状态计算出的值用 `ui.NewMemo`。例如按钮的悬浮效果由指针位置和反馈策略共同决定，无需在 Effect 中维护第二个 Signal。

```go
rawHover := ui.NewSignal(false)
el.OnHover(rawHover.Set)
hover := ui.NewMemo(func() bool {
    return rawHover.Get() && resolvedFeedback.Get().Hover != feedback.None
})
```

**2. 区分持续订阅与一次性快照**

- 需要随状态更新的值，在属性绑定、Memo、Effect 或 Watch 的计算函数中读取。组件挂载时直接调用 `Get()` 只会取值一次。检查间接读取信号的函数，包括 `cfg.loading()`、反馈策略回调和 `c.Preferences()`。
- 只需要初始值或绘制快照时，使用 `Peek()` 或 `ui.Untrack(fn)`。例如按钮和滑块用 `resolvedFeedback.Peek()` 初始化淡出状态，在驱动动画的 Effect 中用 `resolvedFeedback.Get()` 跟踪后续变化。不要为消除警告把共享 getter 中的 `Get()` 改成 `Peek()`，这会让调用方失去订阅。

**3. 检查 Watch 和 Effect 的首次执行路径**

MyGo 只跟踪实际执行的读取。检查默认参数、静态字面量、`&&`、`||` 和提前返回。Watch 只跟踪计算函数，apply 中的读取不会建立订阅。

```go
// cfg.isDisabled() 若固定为 false，放在左侧就会跳过 opened.Get()。
if cfg.disabled != nil {
    ui.Watch(func() bool {
        return opened.Get() && cfg.isDisabled()
    }, func(shouldClose, _ bool) {
        if shouldClose {
            opened.Set(false)
        }
    })
}
```

固定值直接应用，避免为常量创建监听或动画。`ui.AnimateTo` 内部也会创建 Watch。侧边栏图标固定禁用时跳过缩放动画，动态禁用时仍需订阅禁用状态。分页条在已有的主题重绘 Effect 中读取皮肤，仅在首次挂载或皮肤变化时设置材质。不要读取无关信号来消除警告。

---

## 8. 内存管理与状态生命周期规范

> [!CAUTION]
> 桌面端 UI 组件会长期运行且数据会频繁刷新，**严禁使用无界增长的包级全局缓存**！

1. **禁止全局常驻缓存**：如 SVG 解析结果、临时纹理、节点状态，由组件实例或构建函数闭包持有，随组件卸载释放。
2. **每帧清理失效缓存（Mark-and-Sweep）**：
   - 如 `routeState.icons`：本帧用到的标记 `used = true`，帧末 `pruneIcons()` 删除未使用的 key；空集合直接置 `nil`。
3. **动态集合裁剪与缩容**：
   - 切片缩小时（如 `toast.Stack`）：
     - 使用 `clear(slice[newLen:])` 清零尾部元素，防止底层数组长期持有大对象指针导致内存泄漏；
     - 当有效长度远小于容量（如 `count < cap(s)/2`）时 `slices.Clone` 缩容；长度归 0 时直接置 `nil`。
   - Map 缩小时（如 `sidebar` 的 `open` 状态）：
     - 清理已不在当前树中的路径；当节点数锐减（`total < len(m)/2`）时重建 map 释放旧桶内存。
4. **空数据边界**：`nodes == nil` / `len(items) == 0` 时必须安全返回且主动清空内部缓存，绝不 panic。

---

## 9. 无障碍与系统偏好规范

- **语义角色（Role）**：
  - 导航容器：`ui.RoleNavigation` + `Label(cfg.name)`
  - 可点击项：使用 `ui.ButtonBase()`（自动具备 `RoleButton`、键盘聚焦、点击事件）+ `Style(style.Cursor(style.CursorPointer))`
  - 纯展示分组：`ui.RoleGroup` + `Label(...)`
  - 禁用项：`Disabled(true)` 或降级为非按钮角色 + 降低不透明度（`0.5`）
- 键盘焦点需要有可见反馈。父容器裁剪外沿时，可用 `face.FocusInset` 在控件内侧绘制焦点环。表格应暴露表格、行、列标题和单元格角色，并通过 `Sort(...)` 和 `AccessSelected(...)` 传达排序和选择状态。
- **Tooltip**：重要省略信息或状态详情通过 `.Tooltip(...)` 暴露。
- **双偏好强制适配**：
  - `ReduceMotion`：停用流光、呼吸、弹簧缩放与拖拽变形，保留 `NonMotion: true` 的平滑颜色反馈。
  - `ReduceTransparency`：关闭模糊与液态折射，切换为高对比度不透明填充与清晰边框。

---

## 10. 测试规范

所有新组件必须使用 `ui.NewTester` 编写无头自动化测试：

1. **基础功能测试（`<name>_test.go`）**：
   - 正常渲染（`tt.Image() != nil`）与关键文案检查（`tt.HasText(...)`）；
   - Light / Dark 主题下覆盖组件支持的内置皮肤、自定义材质和预设尺寸；
   - 交互回调、禁用拦截、边界空数据；
   - 无障碍树校验（`tt.AccessByRole(...)`）；
   - 动效验证：使用 `tt.Press` / `tt.Move` / `tt.Advance(...)` / `tt.Frame()` 校验动画中段状态、无垂直抖动、按压放大与拖拽偏移；
   - 细粒度响应式回归：使用 `ui.NewTester` 验证动态修改响应式 prop（文案、Badge、禁用态、布局尺寸、数据源、皮肤切换）时**组件节点未发生重建**，正在进行的弹簧/过渡动画（`tt.Advance(50 * time.Millisecond)` 中间帧）**不被打断**，滚动位置与焦点保持不变；
   - 用 `tt.SetPreferences(...)` 独立验证 `ReduceMotion` 和 `ReduceTransparency`。对实心表面可分别使用深浅背景测量面板像素，确认零模糊分支也能遮盖背景。
2. **生命周期与内存测试（`lifecycle_test.go`）**：
   - 验证数据缩减、切换或清空后缓存释放。支持业务 ID 时，覆盖等长重排、删除后重新加入，并检查回调索引和状态归属。
3. **Gallery 集成回归（`examples/gallery/gallery_test.go`）**：
   - 在 `TestNewComponentsPages` 中覆盖新页面在 `Solid` / `Liquid` / `Lens` 三种皮肤下的渲染与核心交互。

### 10.1 响应式回归检查

新增或修改响应式逻辑时，分别覆盖默认值、静态参数和动态参数。挂载后改变信号并推进一帧，涉及动画时用 `tt.Advance(...)`。既要断言界面行为正确，也要检查以下三项诊断。诊断会累积记录从 Tester 创建以来的问题。

```go
if reads := tt.Untracked(); len(reads) > 0 {
    t.Errorf("untracked signal reads: %v", reads)
}
if writes := tt.OwnedWrites(); len(writes) > 0 {
    t.Errorf("writes in read-only scopes: %v", writes)
}
if effects := tt.StaticEffects(); len(effects) > 0 {
    t.Errorf("effects without dependencies: %v", effects)
}
```

以下用例覆盖 Gallery 首页挂载与换肤、指针停留时切换反馈策略，以及下拉菜单打开后禁用控件。

```bash
go test -count=1 -run '^(TestOverviewReactivity|TestFeedbackChangesWhileHovered|TestDisableOpenDropdownBlocksSelection)$' ./examples/gallery ./components/button ./components/dropdown
```

---

## 11. 新组件交付 Checklist

提交新组件前逐项核对：

- [ ] 包位于 `components/<name>`，结构体嵌入 `ui.Element`，用 `Option` 配置，有预设尺寸时提供 `Size`。
- [ ] 高频变动 Props（文案、Badge、状态开关、布局尺寸、数据源）支持细粒度响应式绑定（`internal/values` / `*Func` 配套字段），100% 兼容静态字面量调用；内部无包裹 `ScrollView` 或动画节点的粗粒度 `ui.Dynamic`。
- [ ] 接收 `*ui.Signal[T]` 的组件已在 `New` GoDoc 中明确标注是否自动写回 signal。
- [ ] 已按第 7.4 和 10.1 节验证挂载与状态切换，`tt.Untracked()`、`tt.OwnedWrites()`、`tt.StaticEffects()` 均为空，动态参数变化后界面按预期更新。
- [ ] 玻璃表面支持 `Solid` / `Liquid` / `Lens` / `Skin` / `LiquidWith` 原地切换（Liquid 由 MyGo 更新，Lens 复用 `liquid.PreserveInteraction`），遵循 `ReduceTransparency` 与 GPU 性能预算，并记录组件特有的默认材质和自定义接口。
- [ ] 使用 `theme.Resolve(c)` 与 `t.Progress`（而非 `t.Accent`）作为默认亮强调色。
- [ ] 可交互玻璃面接入 `follow.Apply`（按压放大 + 拖拽变形）与 `glow.Apply`（指针高光）。
- [ ] 连续动画在 `Draw` 内用 `p.RepaintNext()` 驱动，且严格遵循 `ReduceMotion`。
- [ ] 复合元素显式划分 `ZIndex`（连线/底槽 `0` < 节点 `1` < 按压拖拽 `2`），斜线/箭头使用 `ui.Path`。
- [ ] 无全局常驻缓存，动态状态切片/map 具备裁剪与释放逻辑，并附带 `lifecycle_test.go`。
- [ ] 在 `examples/gallery/gallery.go` 新增展示页（同步更新 `page*` 枚举、`pageNames`、`pageNotes`、`pageIcons`、侧边栏与 `face` 辅助方法）及 `gallery_test.go` 用例。
- [ ] 同步更新 `README.md`、`README.zh-CN.md`、`README.ja.md` 的组件一览表。
- [ ] `go test ./...` 与 `go vet ./...` 全部通过。
