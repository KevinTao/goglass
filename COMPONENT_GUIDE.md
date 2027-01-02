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
- 组件直接嵌入 MyGo 的 `ui.Element`，调用方通过 `.Style(style.Width(240), style.Grow(1))` 设置布局。带运行期控制器或动画状态查询方法（如 `Progress()`、`Open()`）的浮层与复合弹层组件（如 `*Dialog`、`*Drawer`、`*Popover`、`*Popup`、`*Bubble`、`*ContextMenu`、`*Command`、`*TagBar`）统一返回指针 `*T`，其余常规控件返回值类型 `T`。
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
| 表面策略 | `Surface[V theme.SurfaceValue](mode V)` | 控制组件自身是否采样背景。有独立表面的组件均提供此选项，继承规则见[第 3.5 节](#35-表面形态与容器继承) |
| 静止高亮 | `Highlight[V theme.HighlightValue](mode V)` | 独立设置选中块或旋钮的外观。适用组件和默认值见[第 3.4 节](#34-静止选中块与交互透镜) |
| 胶囊形态 | `Pill(bool)` | 控制控件及其同心容器/高亮是否采用全胶囊圆角（`button`、`input`、`dropdown`、`menu`、`stepper`、`segmented`、`tabs`、`sidebar`、`pagination`、`badge`、`breadcrumb`、`toast`） |
| 颜色强调 | `Tint(ui.Color)` / `Accent(ui.Color)` | 零值回退相应的主题语义色。进度高亮用 `t.Progress`，`timebar.Tint` 控制日期刻度的墨色，默认用 `t.Foreground` |
| 动效开关 | `Animated(bool)` | 默认 `true`；受 `ReduceMotion` 约束 |
| 交互回调 | `OnClick(func())`、`OnChange(func(T))`、`OnSelect(func(int))` | 统一 `On<Action>` 前缀 |
| 选中与禁用 | `Selected(...)`、`Disabled[V ui.BoolValue]`、`Invalid[V ui.BoolValue]` | 无选中时约定为 `-1`；状态开关必须支持响应式绑定 |
| 方向与布局 | `Direction(Orientation)`、`Columns[V values.IntValue]`、`MaxHeight[V values.Float32Value]`、`RowHeight[V values.Float32Value]` | 容器与虚拟列表高频变动尺寸参数必须支持响应式绑定 |
| 无障碍名称 | `Name(string)` / `Label[V ui.StringValue]` | 提供合理默认值（如 `"Route"`、`"Steps"`） |

### 2.5 短题签、内容插槽与受控反馈

- `verticaltext` 是无独立表面的文字组件。用 `MaxGlyphs` 限制字素簇数。封面已提供完整名称时传 `Decorative(true)`。仅在行数变化时重建文字行。
- `empty.Illustration` 接收装饰内容，按可用宽度缩小。按钮放在 `Action`。局部 `TextStyle`、`TitleStyle` 和 `DescriptionStyle` 都在默认排版后应用。
- `timebar.TickAppearance` 在离散轨道上按 ID 计算覆盖值。静态刻度和交互态分开缓存，抽稀只改变绘制。回调只读取数据，避免在回调里解析日期、查询文件或写信号。
- `photocard` 提供两层组合入口：`New` 保留 `Title`/`Subtitle`/`Trailing`/`Footer` 作为默认底部信息区快捷入口，传入 `Bottom(func(*State))` 则由调用方完全接管底部布局，传入 `Media(func(*State))` 可替换默认图片视口；需要完全自定义卡片内部结构时直接拼装 `Frame`、`Viewport`、`Info`。照片叠放统一通过可重复的 `Layer`（或 `Viewport` 内的 `OverlaySlot`）结合 `Anchor`、`Visibility`、`*State`（`Use(ui.Current())`）以及同款皮肤原语 `Scrim`、`Pill`、`IconButton` 实现，详见 [PhotoCard 组件化与自定义叠层使用说明](docs/photocard-composable.zh-CN.md)。

[相册组件接口、示例和验收记录](docs/photo-components.zh-CN.md)列出了选项优先级、默认值、无障碍行为和回归测试。

### 2.6 文字角色、虚拟化角标和同窗过渡

- 复用排版时将 `typography.Title.Style(...)` 等属性传给现有文字插槽。需要跟随局部主题时，在视图构建中创建一次 `style := typography.Track(c)`，再调用 `style(typography.Title, ...)`。优先级从高到低为局部属性、`WithRoles` 主题覆盖、内置角色、组件默认值。角色不改变截断规则。
- `filmstrip.ChapterStart` 在照片内侧绘制分界，保持原有索引、间距和命中区域。`ItemOverlay` 只绘制可见缩略图的装饰，在照片坐标系内使用平面绘制。回调读取快照，等长重排时更新 `ItemsVersion`。指针操作和读屏名称由宿主或现有控件提供。
- `transition.New` 跟随宿主持有的开关。进度驱动各层的样式和裁切。离场层取消按压，退出键盘及读屏导航，到达端点时卸载。需要恢复焦点时传入 `FocusTarget`。共享照片以稳定 ID 和容器内矩形匹配。跨窗口生命周期及弹出层动效仍由各自宿主管理。

[文字角色表、章节示例和过渡验收记录](docs/album-tools.zh-CN.md)包含六种效果、共享图片的降级条件和可运行的 Gallery 入口。

### 2.7 照片长卷、分组色板与日期附加信息

- 等高、可变宽的照片用 `gallery.New`，等宽缩略图用 `filmstrip.New`。两者共享一个从零开始的索引信号。以唯一 ID 保持重排锚点，避免在两个 `OnChange` 之间转发事件。用 `OnVisibleRange` 调度预取，在插槽的绑定中读取最新数据，在 `ui.OnCleanup` 取消任务。不要在绘制时读盘或解码。
- 仅在 `picker.ColorTag` 需要二维布局时传 `Columns`。颜色项共享托盘，方向键移动焦点，确认时才写回。按稳定业务 ID 重新映射筛选后的索引，区分第 0 项与清除值 -1。选中状态同时提供形状和名称。
- 用 `datepicker.DayDecoration` 一次返回当天的可见提示和读屏描述，按 `DayState.Date` 所在时区查询已准备好的数据。保留日期格原有的命中和键盘导航。窄格可以隐藏副标题，但应保留其含义。

[照片长卷、分组色板与日期附加信息](docs/photo-library.zh-CN.md)包含接口对照、示例及一万条记录的挂载与内存测量。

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
| 按钮、输入框、状态标记、滑轨、沿用 Solid 样式的选中项 | `face.Control`、`face.ControlRadii`、`face.LiftedControl` | 首条内线决定反光色，输入框使用 `face.FieldRim`。凹槽使用上暗下亮的顺序，按下或拖动时光泽留在描边内 |
| 渐变表盘、动画填充、步骤节点 | `face.ControlEdge` | 先画内容，再沿轮廓绘制一次反光。保留水波、进度光晕等内容自身的光效 |
| 快捷键、图标底座、下拉搜索框 | `face.ApplyMutedControl` | Solid 保留边框占位，由控件统一绘制细边和反光 |
| 箭头气泡、相连的弹层、饼图扇区 | `face.PathEdge` 或着色器内的 `rimProfile` | 沿完整轮廓绘制，连接处不单独描边 |
| 照片网格、分隔线、刻度 | `face.FlatEdge`、`face.Glint` | 仅绘制细线，无额外背景采样 |

`Blur = 0` 时关闭面板的背景自适应反光。提高对比度或减少透明度时，关闭额外的方向反光。交互卡片在指针附近局部提亮，减少动态效果时保持静态。指定 `card.LightNone` 可只保留原有细边，其他显式光效会替换默认反光。显式设置 `button.EdgeEnds` 可改用线性衰减，设为 `1` 得到等亮细线。

### 3.4 静止选中块与交互透镜

**外框表达材质，色块表达状态，透镜表达交互。** 玻璃托盘内的选中项默认使用 Flat。让外框承担折射和镜面高光，避免内外两圈亮边争夺注意力。即使文字、头像或照片从背景滚过，用户也应能一眼辨认当前项。

| 层级 | 设计与绘制要求 |
| --- | --- |
| 外框或轨道 | 保持所选皮肤的圆角、模糊和边缘反光。切换高亮模式时保持外框材质与布局稳定。 |
| 静止选中块 | 在文字和图标下方画一次均匀填充。Flat 不采样背景，不叠加内圈高光、渐变、独立阴影或折射。焦点环、角标和异步提示独立绘制。 |
| 交互透镜 | 按住、拖动或跨项切换时，允许一枚局部透镜随目标移动。保持中心文字清晰，折射集中在边缘。落位后恢复调用方指定的静止样式。 |

**组件适用范围**

| 组件 | Flat 静止态 | 需要保留的行为 |
| --- | --- | --- |
| P0 · [Tabs](components/tabs/tabs.go)、[Segmented](components/segmented/segmented.go) | 用 [`face.FlatSelection`](internal/face/face.go) 绘制胶囊。当前浅色使用 72% 白，深色使用 42% 黑，分段语义色先合入底色。 | Tabs 保留贴边裁切、异宽项、角标和自动写回。Segmented 只通过 `OnSelect` 请求变更，`Pending` 仅预览，`Rejected` 回到受控值。 |
| P1 · [Sidebar](components/sidebar/sidebar.go)、[Pagination](components/pagination/pagination.go) | 复用扁平填充，去掉额外的白色覆盖、渐变和亮边。 | Sidebar 保留树缩进、纵向跟手、滚动裁切和抬升后的两端越界。Pagination 保留首尾页、跳页省略号和页数变化后的定位。 |
| P1 · [Table](components/table/table.go) | 选中行用 `Row.Tint` 平铺，缺省取 `t.Progress`。 | 普通点选只移动选中底色。仅拖动排序时抬起整行透镜。 |
| P2 · [Slider](components/slider/slider.go)、[Toggle](components/toggle/toggle.go) | 用 [`face.FlatKnob`](internal/face/knob.go) 绘制旋钮。为方便抓取，保留定位细线和接触阴影。滑块沿用进度色，开关用白色旋钮，轨道表达开关状态。 | 保留端点可见性、步进、抓取偏移、甩动和取消行为。旋钮的透明度与尺寸弹簧分开控制。 |
| [Dropdown](components/dropdown/dropdown.go)、[Command](components/command/command.go) | 焦点行或当前命令复用扁平选中块。 | 保留滑动定位、键盘导航和裁切。勾选标记与命令侧条独立表达状态。 |
| [Listbox](components/listbox/listbox.go) | 选中单元格合入强调色，框内内置分组标题共享外框材质。 | 固定标题默认在框内用实色遮住滚动内容，无框模式保留独立标题材质；`SectionHeader` 默认保留内置表面，可用 `SectionHeaderSkin` / `SectionHeaderSolid` / `SectionHeaderLiquid` / `SectionHeaderLens` / `SectionHeaderLiquidWith` 独立指定皮肤，或用 `SectionHeaderFramed(false)` 隐藏内置皮肤并去内边距贴边自绘（见 [Listbox 分组标题栏说明](docs/listbox-section-header.zh-CN.md)）。 |
| [Progress](components/progress/progress.go)、[Capsule](components/capsule/capsule.go) | 轨道或外壳承担折射，内部用进度色或半透明波形填充。 | 保留不定进度的裁切、反向布局、波峰细线和跟手形变。 |

**高亮与皮肤独立设置。** 例如，`tabs.Lens(true)` 选择外框皮肤，`tabs.Highlight(tabs.Glass)` 选择静止高亮。

- 省略高亮选项时，上表组件的 Liquid、Lens 皮肤以及 Tabs、Segmented 的默认磨砂皮肤采用 Flat。Solid 和自定义 `LiquidWith` 保留原有绘制路径。`theme.HighlightDefault`、空字符串和未知字符串均恢复皮肤默认值。
- 各包的 `Flat`、`Glass` 共用 [`theme.HighlightMode`](theme/highlight.go)。`Highlight` 也接受 `"flat"`、`"glass"` 或[共享信号](README.zh-CN.md#切换-tabs-和-segmented-的高亮样式)。显式选择 Glass 时，[选中块绘制函数](internal/lifted/highlight.go)优先复用已有材质，缺少材质时使用 Regular 玻璃。评审时需计入这层材质的采样成本。
- 切换时只重绘受影响的控件，保持选择、焦点、滚动位置、指针捕获和当前动画，不触发业务回调。Listbox 使用 `listbox.SelectionHighlight(mode)`。原有 `listbox.Highlight(false)` 关闭内置高亮，优先于模式设置。

**抬升高亮统一使用非球面透镜。** 内置悬浮高亮共用[抬升透镜](internal/lifted/lens.go)和[双界面折射计算](liquid/aspheric.go)。以下参数描述完全抬起、静止按住时的局部几何和光学效果。抬升进度由手势驱动，释放后恢复静止样式。

| 参数 | 正式值与适配规则 |
| --- | --- |
| Lift、Profile | 满抬升使用 Clear，中央倍率 0.96×，色散 0.32，倒角宽度取短边的 20%。默认截面为 `BezelAspheric`，边缘厚度取短边的 55%。Tabs、Segmented、Pagination 和 Toggle 使用薄截面，边缘厚度取短边的 14%。两种截面的厚度上限均为 17.6 DIP。 |
| 折射 | 正面为三次曲面，背面为平面，基准折射率为 1.50。由光线穿过两个界面后的背景交点确定采样位置。组件选择截面并提供轮廓和抬升进度，不单独设置位移或按内容补偿。 |
| Optical gap | 满抬升为 3.0 DIP。有效距离随光学交接权重从零增加到 3.0 DIP。调整距离不改变布局和命中区域。 |
| Shadow | Floating。使用当帧高亮的宽高及四角半径，向内外渐淡，中心透明。满抬升下移 1.56 DIP，模糊参数 7.95 DIP。贴边 Tabs 保留贴边裁切并关闭浮影。 |
| Tabs、Segmented | `OverlaySpec.Strip` 选择 [`BezelAsphericThin`](docs/lens-strip-comparison.png)，让托盘上下边线在玻璃中保持连续，靠近两端时平滑转弯。[`StripBox`](internal/lifted/strip.go) 采用 **Width Auto**。以当前动画槽位为基准，四边各扩槽高的 32%，每侧扩展量限制在 9–14 DIP。高亮宽度随槽宽变化，拖动时继续叠加拉伸。以 84 × 40 DIP 为例，满抬升时为 109.6 × 65.6 DIP。完全覆盖的标签预放大 5%，额外宽度上限 6 DIP。 |
| [Switch / Toggle](docs/lens-toggle.png) | 通过 `lifted.PaintThinLens` 复用薄截面和轮廓投影。默认反馈下完全抬升时，旋钮左右各扩展轨道高度的 46%，上下各扩展 32%，两端保持半圆。旋钮中心、命中区域和拖动行程保持不变。 |
| [Pagination](docs/lens-pagination.png) | 使用 `lifted.PaintThinLens`，按住和拖动时保留分页条上下边线。高亮以页码按钮为中心，完全抬升时四边各扩展 8.5 DIP，沿用原有圆角和拖动形变。 |
| Sidebar、Slider、Table 排序行 | 复用光学参数和轮廓投影，保留各自的行宽、旋钮大小、圆角及跟手形变。Table 仅在拖动排序时抬升玻璃行，Solid 排序行保留底色和描边。软件简化路径共用单光线折射。 |
| [Slider 轨道折射](docs/slider-refraction.png) | 轨道沿圆弧展开，中间保持平直。采样计算与轨道粗细、进度值无关。 |

[浅色渲染](docs/lens-components-light.png) · [深色渲染](docs/lens-components-dark.png) · [参数、测量与复现步骤](docs/lens-optical-gap.zh-CN.md)。新增组件应复用共享预设，避免重复叠加投影和高光。

**组合组件的边缘光。** 同一轮廓由一处绘制镜面高光。玻璃提示框和步骤节点直接使用材质的边缘，照片卡片保留选中色和焦点提示。图表有玻璃外框时，柱体、仪表分区与指针默认用颜色表达数值。独立表盘可保留一层玻璃。显式光效和自定义材质按调用方设置处理。详见[其余 42 个组件的审查记录](docs/component-glass-audit.zh-CN.md)。

**视觉参考**　[深浅主题对照](docs/selection-rest.png) · [复杂滚动背景](docs/selection-backdrop.png) · [按住、拖动与落位](docs/selection-lift.png)。前两张图左侧为原型改造前的双层玻璃，右侧为 Flat。颜色数值由共享绘制函数维护，新增组件应复用函数，避免复制常量。

---

### 3.5 表面形态与容器继承

**同一视觉容器内，同一区域默认只保留一层常驻玻璃。** 已有玻璃背景时，让内层控件用填充表达层级和状态。并排且互不覆盖的表面可各自使用玻璃，仍需遵守[整屏预算](docs/glass-performance-guide.zh-CN.md)。根据容器关系决定是否共享，不逐帧检测坐标重叠。跨分支的视觉重叠由调用方显式处理。

- **Glass** 使用所选皮肤的绘制路径。Solid 的模糊半径大于零时也会采样背景。零模糊 Solid 和原本没有面板的变体不因选择 Glass 而强行增加采样。
- **Flat** 仅用主题填充、必要的轮廓和语义色绘制表面，可保留透明度。移除该面的背景读取、模糊、折射、镜面高光和独立装饰阴影。保留圆角、焦点、错误、禁用、悬停和按压反馈。仅减弱反光或将玻璃透明度设为零仍可能采样背景。

**两种形态，三种策略。** [`theme.SurfaceMode`](theme/surface.go) 控制外表面，`Skin` 记录材质风格，[第 3.4 节](#34-静止选中块与交互透镜)的 `Highlight` 控制内部选中块或旋钮。切换其中一项时保留另外两项的配置。独立高亮和临时透镜的采样开销另计。

| 表面策略 | 祖先未采样背景 | 祖先已采样背景 |
| --- | --- | --- |
| `theme.SurfaceAuto`（默认值） | 沿用当前皮肤 | Flat |
| `theme.SurfaceFlat` | Flat | Flat |
| `theme.SurfaceGlass` | 沿用当前皮肤 | 显式保留玻璃，需单独核算成本 |

1. 开启 `ReduceTransparency` 或 `HighContrast` 时，表面优先使用不透明填充和清晰轮廓，停止材质绘制。偏好恢复后重新计算。显式 Flat 可关闭自定义材质，Auto 尊重 `LiquidWith`，对未知的容器材质按有采样处理。
2. 容器传给后代的状态为「祖先已采样 **或** 本层采样」。即使中间有多层 Flat，后代仍能共享外层玻璃。纯布局组件只传递状态，分隔线等无表面的组件无需增加选项。
3. 独立弹层应重新建立作用域，内部再按自身表面决定是否共享。按住或拖动时允许一枚临时透镜，交互结束后回到静止策略。列表和密集表单应主动选择 Flat，Auto 不负责整屏预算。
4. 通过 `values.Surface` 接收常量、getter、Signal、Memo 或 Async。策略、祖先材质或系统偏好变化时原地更新材质和绘制，禁止重建子树、改动布局或触发业务回调。

**作用域与优先级。** 有独立表面的 45 个组件包提供 `Surface(...)`。Form、Toolbar、Diagnostics 组合已有控件，沿用所在作用域。Separator 只画分隔线。无障碍偏好优先，其次为组件显式设置、`theme.WithSurface` 的默认策略，最后为 Auto。显式 Auto 也能覆盖作用域的 Flat 或 Glass。容器自身的 `Surface` 只决定本层如何绘制，后代继承的是玻璃覆盖状态。要统一切换整棵子树，请在创建主题时传入共享 getter。

```go
mode := ui.NewSignal(theme.SurfaceAuto)
ui.Themed(theme.WithSurface(theme.Light().UI(), mode.Get)).Children(func() {
    card.New(card.Lens(true), card.Content(func() {
        button.New("保存", button.Secondary, button.Lens(true))
        button.New("取消", button.Surface(theme.SurfaceFlat))
    }))
})
```

在 Auto 下，Card 采样背景，两个按钮都使用 Flat。切到 Glass 后，“保存”恢复 Lens，“取消”仍为 Flat。切到 Flat 后，卡片和按钮均停止采样。通过 `mode.Set(theme.SurfaceGlass)` 更新策略，无需重新创建主题。

**接入方式。** 使用 [`face.SurfacePolicy`](internal/face/surface.go) 绑定主题和策略，Flat 时将本地模糊半径归零，并绕开玻璃材质与折射绘制。普通控件使用 `InlineSurface`。开放内容的容器使用 `ContainerSurface` 和 `Column`，按实际采样情况向后代传递覆盖状态。弹层使用 `FloatingSurface` 或 `FloatingContainer`，保留共享策略并从本层重新判断覆盖。Dropdown、Menu、DatePicker 的触发器和浮层分别判断。Auto 依据组件树作用域工作，无法识别任意绝对定位的兄弟节点重叠。手动叠放时显式选 Flat。嵌套 `ui.Themed` 若使用全新主题，会开启新的作用域，需要的共享策略应随主题一起配置。

运行 `go run ./examples/gallery -page Cards -skin Lens`，在 [Gallery 右上角](docs/surface-gallery.png)的 **Surface** 切换 Auto、Flat、Glass。切换页面或明暗主题时保留选择。Skin 和 Highlight 分别控制皮肤和内部高亮。

运行 `go run ./examples/surface` 查看[双卡片示例](examples/surface/main.go)和[静态预览](docs/surface-pilot.png)。默认 Auto 下，左侧 Glass 卡片内的按钮使用 Flat，右侧 Flat 卡片内的按钮使用 Glass。改为强制策略后两侧按钮应一致。切换皮肤时检查计数是否保留。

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
  - 列表项和卡片默认共享已有玻璃，按[第 3.5 节](#35-表面形态与容器继承)避免重复采样。显式叠加也须遵循 [GPU 预算](docs/glass-performance-guide.md)。

---

### 通用 Popup

`popup.New` 接收按钮、打开状态和弹层内容构建函数。用 `button.Content` 自定义按钮内部的文字、图标或头像。每帧都调用 `popup.New`，以便收起时继续绘制动画。用以下选项切换动画，省略时沿用 Liquid Morph。传入多个动画选项时，最后一个生效。

| 动画 | 默认展开 / 收起 | 默认间距 | 效果 |
| --- | --- | --- | --- |
| `popup.LiquidMorph()` | 550 / 350 ms | 20 DIP | 按钮与浮层之间的液桥随拉伸逐渐收窄、断开，收起时重新融合。支持 `Merge`、`Groups` 和收颈参数 |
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
- `motion.Toggle`（300ms Spring, Bounce 0.22）：开关指示器、选中点、折叠箭头切换（`toggle.New` 本体滑块另用独立 `slideSpring` 415ms / 0.30）。
- `motion.Pop`（300ms Spring, Bounce 0.14）：弹层、菜单、卡片入场。
- `motion.Slide`（340ms Spring, Bounce 0.10）：抽屉、Toast、滑移过渡。
- `motion.SlideSpring(d)` / `motion.SlideSize` / `motion.FlexTracker`：滑块按中心轨迹（`CX`/`CY`）移动（380–460ms / Bounce 0.24），宽高采用临界阻尼（280ms / 0），并由加减速滤波驱动弹性拉伸与刹车压缩。

### 6.2 招牌触感：按压放大 + 拖拽跟随 + 指针高光
可交互玻璃面默认使用微幅按压放大、拖拽跟随和指针高光。`button.PressScale` 为 Solid 按钮提供显式的缩小反馈，开启 `ReduceMotion` 时保留颜色反馈。

#### 选中块的交互时序

按[第 3.4 节](#34-静止选中块与交互透镜)区分静止样式和临时透镜。下表采用 Tabs 和 Segmented 的 [`LiftGate`](internal/lifted/strip.go) 时序。Sidebar、Pagination 和旋钮沿用各自的手势节奏，Table 只在拖动排序时启用浮层。

| 输入 | 视觉反馈 | 状态与事件 |
| --- | --- | --- |
| 首帧、静止、背景滚动、悬停 | 保持静止样式。悬停可轻微提亮目标，禁止仅因滚动或悬停启动透镜。 | 当前选择与命中区域保持稳定。 |
| 按下、原地轻点 | 立即给出轻微缩放或亮度反馈。原地轻点短于 `motion.BloomDelay`（40 ms）时跳过透镜，防止闪烁。 | 按下只预览，不提前提交。 |
| 长按、拖动、跨项轻点 | 达到延时或更早确认拖动时抬升。快速跨项轻点若释放时离目标仍远，让同一枚透镜滑向目标。反向拖动沿用当前位置与速度。 | 手势识别和焦点留在原生节点。透镜穿透指针，拖过中间项不逐项提交。 |
| 松手落位 | 已抬起的透镜从按下起满 180 ms 且靠近目标时开始消退，松手后最多等 280 ms。光学强度随后约 200 ms 单向归零。 | 一次选择只提交一次，提交不等待动画结束。位置弹簧回弹不得重启折射。 |
| 取消、禁用、受控请求被拒绝 | 关闭抬升，回到有效目标。拒绝提示独立绘制。 | 取消不提交，拒绝不覆盖外部值。 |
| 键盘、辅助技术、程序更新 | 移动选中块或焦点，保留可见焦点环，避免模拟指针按压。 | 保留组件原有角色和回调语义。 |

**绘制交接。** 复用 [`internal/lifted`](internal/lifted/lifted.go) 的位置、跟手和折射逻辑。`Bloom`、`Lift` 控制形变和缩放，`Glass`、`Light` 分别控制光学交接和亮度。选中块在文字与图标下方绘制，抬升透镜在它们上方绘制，标签只绘制一次。

Tabs、Segmented、Sidebar 和 Pagination 的选中块与透镜共用有效权重 `w`。先检查几何、系统偏好和材质，再由 `lifted.Weight` 判断后端能否绘制浮层。Flat 底色的不透明度为原始值乘以 `1 − w`，透镜强度为 `w`。当 `w = 0` 时保留完整底色并跳过浮层，当 `w = 1` 时跳过底色。Flat 静止时保留抬升所需的材质参数，跳过内层材质绘制。旋钮用 `face.KnobHighlight` 结合自身透明度动画完成交接。

#### 通用按压反馈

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
- **系统偏好适配**
  - `ReduceMotion` 下停用流光、呼吸、透镜抬升、弹簧缩放与拖拽变形，保留选中位置更新和 `NonMotion: true` 的平滑颜色反馈。
  - `ReduceTransparency` 下关闭模糊与液态折射，以不透明底色保持状态可见。
  - `HighContrast` 下强化选中轮廓并保留独立焦点环。内置玻璃皮肤和显式 Flat、Glass 高亮均应优先采用不透明回退，避免在标签上方绘制不透明浮层。自定义材质单独验证。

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

### 10.2 选中态与透镜验收

- **可读性。** 在明暗主题下对照纯色、照片和滚动文字背景，检查长标签、图标、角标和禁用项。选中小字的局部对比度建议以 4.5∶1 为目标。拖动时检查文字中心，回落后检查内外圈是否出现重复亮边。
- **交互。** 覆盖短按、长按、快速反拖、取消、键盘和受控拒绝。在静止和拖动中往返切换 Flat 与 Glass，确认没有重建节点、丢失指针捕获或额外提交。独立测试 `ReduceMotion`、`ReduceTransparency`、`HighContrast`。
- **渲染。** Flat 在首帧、静止、仅背景滚动和回落完成时，选中层的玻璃材质绘制次数应为 0。填充和混合仍有成本。每次交互每帧最多绘制一枚抬升透镜。反馈结束后，选中层停止请求动画帧。轨道、进度填充、外框和显式 Glass 的成本单独记录。
- **设备性能。** 固定设备、窗口、缩放和刷新率，对照相同外框并跳过内层的基线。记录静止、滚动、连续拖动和松手后的背景拷贝、折射次数、处理面积、P95 帧耗时与掉帧率。120 Hz 的整帧预算约为 8.33 ms。只有设备实测才能支持 GPU 采样次数和帧率结论。

<details>
<summary>设计依据与原型数据</summary>

[原型试验](docs/selection-material-plan.zh-CN.md#试验结果与边界)基于 GoGlass `b95fd29` 的 Tabs，使用 2× 软件渲染和局部像素取样。前两组比较静止选中块，第三组只改变抬升时的透镜基材。

| 场景 | 对照 | 试验结果 |
| --- | --- | --- |
| 深色列表背景 | 双层玻璃 4.75∶1 | Flat 10.60∶1 |
| 浅色列表背景 | 双层玻璃 10.17∶1 | Flat 16.28∶1 |
| 深色背景拖动 | Regular 3.44∶1 | Clear 6.53∶1 |

原型阶段通过了 56 个 Tabs 顶层测试和 18 组回落组合。以上数字用于解释设计选择。当前组件需按实际背景、皮肤和后端复测。

</details>

用以下命令检查选中层绘制和 [Gallery 模式切换](examples/gallery/nav_test.go)，再逐帧检查明暗主题与 1×、2×、3× 缩放下的[回落过程](release_test.go)。

```bash
go test -count=1 ./internal/face ./internal/lifted ./components/{tabs,segmented,sidebar,pagination,table,slider,toggle}
go test -count=1 ./components/{dropdown,command,listbox,progress,capsule,barchart,gauge,steps,photocard,linechart,piechart} ./internal/chart
go test -count=1 -run '^(TestGalleryHighlightPicker|TestStackedSelectionAfterScroll)$' ./examples/gallery
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestReleaseGlassSettlesOnce$' .
```

---

### 10.3 表面继承验收

- 检查独立表面、玻璃祖先、Flat 中间层、零模糊 Solid 和显式覆盖。分别验证三种皮肤、明暗主题及无障碍偏好。Flat 首帧与切换后均不得绘制该面的玻璃材质。
- 验证按下期间切换策略后仍能正确释放，焦点、几何、状态和节点保持稳定，点击只提交一次。运行 `go test -count=1 -run TestSurface ./components/button ./examples/surface`。
- 运行 `go test -count=1 -run TestGallerySurface ./examples/gallery` 检查最小窗口、交互状态和全页面切换。用 `GOGLASS_RENDER_MATRIX=1 go test -count=1 -run TestGallerySurfaceMatrix ./examples/gallery` 对比三种皮肤下直接打开与切换后的 Flat、Glass 画面。
- 软件渲染可验证分支、绘制次数和交互。评估性能时在同一设备上对照 Auto 与显式 Glass，分别记录采样面积、离屏绘制次数和 P95 帧耗时。不得按表面数量推算帧率。

---

## 11. 新组件交付 Checklist

提交新组件前逐项核对：

- [ ] 包位于 `components/<name>`，结构体嵌入 `ui.Element`，用 `Option` 配置，有预设尺寸时提供 `Size`。
- [ ] 高频变动 Props（文案、Badge、状态开关、布局尺寸、数据源）支持细粒度响应式绑定（`internal/values` / `*Func` 配套字段），100% 兼容静态字面量调用；内部无包裹 `ScrollView` 或动画节点的粗粒度 `ui.Dynamic`。
- [ ] 接收 `*ui.Signal[T]` 的组件已在 `New` GoDoc 中明确标注是否自动写回 signal。
- [ ] 已按第 7.4 和 10.1 节验证挂载与状态切换，`tt.Untracked()`、`tt.OwnedWrites()`、`tt.StaticEffects()` 均为空，动态参数变化后界面按预期更新。
- [ ] 玻璃表面支持 `Solid` / `Liquid` / `Lens` / `Skin` / `LiquidWith` 原地切换（Liquid 由 MyGo 更新，Lens 复用 `liquid.PreserveInteraction`），遵循 `ReduceTransparency` 与 GPU 性能预算，并记录组件特有的默认材质和自定义接口。
- [ ] 有选中块或旋钮时，按[第 3.4 节](#34-静止选中块与交互透镜)区分材质、状态与交互，并按[第 10.2 节](#102-选中态与透镜验收)验证静止开销、可读性和回落。
- [ ] 按[第 3.5 节](#35-表面形态与容器继承)说明哪些表面采样背景、哪些共享祖先玻璃。接入 Surface 的组件通过[第 10.3 节](#103-表面继承验收)验收。
- [ ] 使用 `theme.Resolve(c)` 与 `t.Progress`（而非 `t.Accent`）作为默认亮强调色。
- [ ] 可交互玻璃面接入 `follow.Apply`（按压放大 + 拖拽变形）与 `glow.Apply`（指针高光）。
- [ ] 连续动画在 `Draw` 内用 `p.RepaintNext()` 驱动，且严格遵循 `ReduceMotion`。
- [ ] 复合元素显式划分 `ZIndex`（连线/底槽 `0` < 节点 `1` < 按压拖拽 `2`），斜线/箭头使用 `ui.Path`。
- [ ] 无全局常驻缓存，动态状态切片/map 具备裁剪与释放逻辑，并附带 `lifecycle_test.go`。
- [ ] 在 `examples/gallery/gallery.go` 新增展示页（同步更新 `page*` 枚举、`pageNames`、`pageNotes`、`pageIcons`、侧边栏与 `face` 辅助方法）及 `gallery_test.go` 用例。
- [ ] 同步更新 `README.md`、`README.zh-CN.md`、`README.ja.md` 的组件一览表。
- [ ] `go test ./...` 与 `go vet ./...` 全部通过。
