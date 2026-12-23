# GoGlass 细粒度响应式 Props 升级记录

## 1. 修改原因与背景

在 `mygo v1.0` 的细粒度响应式（Fine-Grained Reactivity）模型中，组件挂载后会在自身节点内维护弹簧滑块（`SlideSpring` / `lifted.Pane`）、悬浮光晕、按压形变、滚动位置（`ScrollState`）与键盘焦点状态。

此前部分 `goglass` 组件的公开参数只接受静态值（如 `string`、`int`、`float32`、`bool`、`[]Item`、静态 `Solid/Liquid/Lens`），导致业务方在文案、计数、禁用态、布局尺寸、数据源或材质皮肤变化时，被迫在组件外层包一层 `ui.DynamicOn` / `ui.Dynamic`，从而销毁并重建整个组件子树，打断正在播放的弹簧/过渡动画，并丢失滚动位置与焦点。

### 使用方式与兼容性

直接向组件传入信号或读取函数。若结构体同时提供静态字段和对应的 `*Func`，读取函数优先。将 `Get()` 的返回值作为参数传入只会传递当时的值，外层 `ui.Dynamic` 还可能因此订阅变化并重建组件。

```go
selected := ui.NewSignal(0)
disabled := ui.NewSignal(false)
skin := ui.NewSignal(theme.SkinSolid)
tabs.New(selected, []tabs.Item{
    {Label: "Overview"},
    {Label: "Settings", DisabledFunc: disabled.Get},
}, tabs.Skin(skin))
```

- 常规静态标量调用和带字段名的结构体字面量可继续使用。新增字段会影响按位置初始化的代码，请将 `tabs.Item{"A", "", nil, "", false}` 等写法改成 `tabs.Item{Label: "A"}`。
- 泛型函数作为独立函数值保存时，若上下文不足以推断类型，需显式指定类型实参，例如 `solid := bubble.Solid[bool]`。
- 使用 `table.New(cols, nil, table.Rows(rows))` 或 `listbox.New(selected, nil, listbox.Items(items))` 绑定数据源。修改切片后需要通知信号，或调用组件提供的更新方法。原地修改切片本身不会触发通知。
- 各组件是否自动写回选中值见对应 `New` 和回调的 GoDoc。例如 `route` 由调用方在 `OnSelect` 中更新受控选中值。

---

## 2. 修改记录（按完成项持续更新）

### [已完成] 规范文档与追踪文档建立
- 新建本记录文档 [docs/reactive-props-upgrade.zh-CN.md](reactive-props-upgrade.zh-CN.md)。
- 更新 [COMPONENT_GUIDE.md](../COMPONENT_GUIDE.md)，补充：
  - 细粒度响应式 Props 规范（标量泛型约束、结构体 `*Func` 配套字段、保持 `nil` 兼容的数据源 Option 模式）；
  - 受控组件与自动写回行为的 GoDoc 标注要求；
  - 统一 `theme.Skin` 原地切换规范与 GPU 预算约束；
  - 禁止用粗粒度 `ui.Dynamic` 包裹带弹簧动画或 `ScrollView` 子节点的规范；
  - `ui.NewTester` 节点不重建与动画中间帧（`Advance(50ms)`）回归测试要求。

### [已完成] Batch 1：基础设施 + 虚拟列表与导航核心
- **`internal/values`**：新增 `IntValue`/`values.Int`、`Float32Value`/`values.Float32`、`values.List`、`values.Skin`、`values.BoolSkin` 及单元测试（[values_test.go](../internal/values/values_test.go)）。
- **`theme`**：新增统一 `theme.Skin`（`SkinDefault`/`SkinSolid`/`SkinLiquid`/`SkinLens`）与 `theme.SkinValue`（[skin.go](../theme/skin.go)）。
- **`components/sidebar`**：`Item` 补充 `LabelFunc`/`BadgeFunc`/`DisabledFunc`，`Section` 补充 `TitleFunc`；`Collapsed` 支持 `ui.BoolValue`；新增 `Skin` 并将 `Solid`/`Liquid`/`Lens` 升级为 `ui.BoolValue` 原地切换；补齐自动写回 GoDoc 与 `reactive_test.go`（验证 Badge/Label/Skin 原地更新且 `Advance(50ms)` 滑块弹簧不中断）。
- **`components/tabs`**：`Item` 补充 `LabelFunc`/`BadgeFunc`/`DisabledFunc`；新增 `Skin` 并将 `Solid`/`Liquid`/`Lens` 升级为 `ui.BoolValue` 原地切换；补齐自动写回 GoDoc 与 `reactive_test.go`。
- **`components/segmented`**：`Item` 补充 `LabelFunc`/`BadgeFunc`/`DisabledFunc`；`Disabled` 支持 `ui.BoolValue`；新增 `Skin` 并将 `Solid`/`Liquid`/`Lens` 升级为 `ui.BoolValue` 原地切换；补齐 `reactive_test.go`。
- **`components/pagination`**：`New` 的 `totalPages` 升级为 `[V values.IntValue]`（兼容字面量 `int`）；新增 `Skin` 并将 `Solid`/`Liquid`/`Lens` 升级为 `ui.BoolValue` 原地切换；补齐自动写回 GoDoc 与 `reactive_test.go`。
- **`components/listbox`**：`Columns` 改 `IntValue`；`MinColumnWidth`/`RowHeight`/`MaxHeight`/`SectionHeaderHeight`/`SectionHeaderOffset` 改 `Float32Value`；`EmptyText` 改 `StringValue`；新增 `Items[V ui.ListValue[Item]]` 与 `Item.RenderReactive`；将 `ScrollView` 常驻挂载在 `ui.Dynamic` 外部，避免缩放/筛选/更新数据源重建 `ScrollView`；支持 `Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/table`**：`MaxHeight`/`FixedRowHeight` 改 `Float32Value`、`EmptyText` 改 `StringValue`；新增 `Rows[V ui.ListValue[Row]]`；在 `MaxHeight` 保持正值时原地调整 `ScrollView`；支持 `Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。

### [已完成] Batch 2：高频标量控件 + 核心皮肤原地切换
- **`internal/chart`**：新增 `SkinFromTheme` 与 `ApplyFrameReactive`，供所有图表/仪表盘组件实现原地皮肤切换。
- **`components/button`**：`Strong`/`LoadingLabel`/`Tooltip` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 通过 `paintDynamic` 原地切换；补齐 `reactive_test.go`。
- **`components/photocard`**：`Title`/`Subtitle`/`Badge`/`Meta`/`Selectable`/`Disabled` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/card`**：`Title` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/badge`**：`Dot` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/progress`**：`Label`/`Reverse` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/capsule`**：`Caption`/`Label`/`ValueText` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/checkbox` / `toggle` / `slider` / `stepper` / `radio`**：`Label`/`Description`/`Indeterminate`/`Disabled`/`Invalid` 以及 `radio.Item.{LabelFunc,DisabledFunc}` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐自动写回 GoDoc 与 `reactive_test.go`。
- **`components/input` / `textarea`**：`Disabled`/`ReadOnly` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **`components/dropdown` / `menu` / `popover` / `datepicker` / `gauge` / `timebar`**：`Placeholder`/`Disabled`/`Invalid`/`MaxHeight`/`Title`/`Description`/`Width`/`Caption`/`Unit`/`Label` 等标量属性及 `menu.New[V ui.StringValue]` 支持响应式；`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；全部单元测试通过。

### [已完成] Batch 3：其余组件 + 内部 `ui.Dynamic` 清理 + 受控 GoDoc 补全
- **内部 `ui.Dynamic` 清理**：
  - **`components/steps`**：移除步骤标题/描述外层的 `ui.DynamicOn(status.Get, ...)`，改为常驻节点 + `sty.TextColor` / `sty.Dynamic(FontWeight)` 原地更新；新增 `Item.{TitleFunc,DescriptionFunc,DisabledFunc}`、`Label`/`Disabled` 响应式、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐自动写回 GoDoc 与 `reactive_test.go`。
  - **`components/route`**：移除节点胶囊外层的 `ui.DynamicOn(selected, ...)`（避免切换选中重建整个节点并打断 hover/follow 动画），改为常驻 `box` + `AccessSelected(isSelected)` + `Effect` 重绘；新增 `Node.{TitleFunc,SubtitleFunc,BadgeFunc,DisabledFunc}`、`MaxVisible[V values.IntValue]`、`Name` 响应式、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐受控不自动写回 GoDoc 与 `reactive_test.go`。
  - **`components/piechart`**：将图例百分比的 `ui.Dynamic` 替换为 `ui.Show` + `ui.Text(func() string)` 原地更新；`Title`/`Description`/`Height`/`CenterTitle`/`CenterValue`/`EmptyText`/`Name` 响应式；`chart.ApplyFrameReactive` + `Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。
- **其余图表与展示/弹层组件**：
  - **`components/barchart` / `linechart`**：`Title`/`Description`/`Height`/`EmptyText`/`Name` 响应式，`chart.ApplyFrameReactive` + `Skin`/`Solid`/`Liquid`/`Lens` 原地切换。
  - **`components/accordion`**：`Item.{TitleFunc,SubtitleFunc,BadgeFunc,DisabledFunc}`、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换、自动写回 GoDoc 与 `reactive_test.go`。
  - **`components/alert` / `empty` / `toast` / `avatar`**：`New[V ui.StringValue]`、`Description`/`Action`/`Width` 响应式、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换。
  - **`components/dialog` / `drawer` / `command`**：`Title`/`Description`/`Placeholder`/`EmptyText`/`Width`/`MaxHeight` 响应式、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `dialog/reactive_test.go`。
  - **`components/navigator`**：`Height`/`Name` 响应式、`Skin`/`Solid`/`Liquid`/`Lens` 原地切换、自动写回 GoDoc。
  - **`components/form`**：`Name`/`Description`/`Required` 响应式。
  - `breadcrumb` 支持响应式 `Name`。`breadcrumb`、`skeleton` 都可通过 `Skin`、`Solid`、`Liquid`、`Lens` 切换皮肤。
- `bubble` 支持响应式 `Title`、`Description`、`Width`、`Name`。`Skin`、`Solid`、`Liquid`、`Lens` 在气泡已打开时也会更新表面，保留开合动画。默认皮肤为 Lens，`Solid(false)` 恢复默认，`Liquid(false)` 和 `Lens(false)` 切回 Solid。
- `separator` 支持响应式 `Label`、`Length` 和上述四个皮肤选项。默认皮肤为 Solid。横线和竖线均通过两条描边调整边缘和反光颜色，无需逐条捕获背景。

### Solid 托盘和按压反馈

浅色和深色主题中的 `sidebar`、`tabs`、`segmented` 使用与 `card` 一致的磨砂玻璃托盘、边缘光和投影。停靠态 `tabs.Top`、`tabs.Bottom` 仍保持贴合。动态皮肤按钮在 Solid 模式下保留 `PressScale` 和按压位移，按压时按当前材质决定是否放大。

### Gallery 接入范围

常规模式下，顶栏 `modeTabs`、侧栏 `sidebarRail` 和大多数页面通过 `app.themeSkin` 切换皮肤。部署日期对话框的两个日期选择器、带自定义颜色的 Tinted 滑块、照片卡片、气泡和分隔线已接入。切换后可以保留搜索框的焦点和查询文本。

[pageRebuildsOnSkin](../examples/gallery/gallery.go) 仍为 `pagePopup`、`pageContextMenu`、`pageShowcase`、`pageSiteChecks`、`pageIridescent` 和 `pageLighting` 重建页面。`softwareLens` 截图模式也允许重建，以便应用离线渲染材质。

### 审查后的修复

| 场景 | 更新后的行为 |
| --- | --- |
| 禁用与恢复 | `tabs`、`sidebar`、`segmented` 拖拽时按当前禁用状态命中。`route` 和 `photocard` 保留可恢复的操作按钮。`input`、`textarea`、`menu`、`dropdown` 从禁用恢复后仍有按压反馈。 |
| 弹层已打开时禁用 | `datepicker`、`dropdown`、`menu` 关闭弹层并阻止退出期间提交选择或执行菜单回调。绑定的 `menu.Open` 同步变为 `false`。 |
| 皮肤选项顺序 | 同一组件同时指定 `LiquidWith` 和内置皮肤选项时，后传入的选项生效。切回内置皮肤后仍可响应信号。 |
| 切换皮肤 | `tabs`、`segmented`、`menu`、`dropdown` 初始化不再让外层 `ui.Dynamic` 订阅皮肤。菜单及下拉框的弹层和高亮、分页静止底片、滑块按压与焦点效果均读取当前材质。 |
| 绘制刷新 | 无外框的 `gauge` 和 `piechart` 会重绘内部图形。单独更改 `gauge.Caption`、`Unit` 或 `Label` 也触发重绘。禁用和加载中的动态皮肤按钮切换到零模糊主题时会刷新缓存的图层。 |
| 玻璃光学 | `LiftedLens` 按抬升进度插值，趋近静止时回到基础光学参数。普通 `Material` 仅设置放大倍率时，会保留范围内显式设置的 `Bezel` 和 `Refraction`，上限分别为短边的 18% 和 22%，上限最低为 1 DIP。 |

### 表格和列表的节点保留范围

- `table` 将视口和选中动画放在行更新范围之外。在滚动模式不变时，修改正的 `MaxHeight`、调整正的 `FixedRowHeight` 或追加数据，仍可保留位置与内容不变的可见普通行及其中的焦点。`SetRows` 支持通知同一切片上的单元格编辑。编辑选中行时，即使表格总高度没变，高亮也会跟随新行的布局。筛选、排序和键盘导航使用更新后的行映射。数据变化会取消进行中的行拖拽。
- `MaxHeight` 在正值和非正值间切换会改变表格滚动容器。切换虚拟化模式、行位置变化、带 `Expand` 回调的数据替换或移出虚拟窗口，都可能重新挂载行。`Row.ID` 用于标识展开状态，不能单独保证排序后保留控件实例。自定义列若显示 `Cells` 之外的可变值，请在 `Column.Render` 内绑定相应信号。
- `listbox` 将分组、窗口和单元格分开更新。`RenderReactive` 在选择变化时保留挂载。为条目提供非空、稳定且唯一的 `ID`，在位置、列数和其余条目内容不变时，改变行高或追加邻项可复用已有可见单元格。渲染函数内部应绑定变化的数据。若需替换渲染函数本身，请更换 `ID`。旧式 `Render`、`Leading` 和 `Trailing` 回调可能在替换数据时重新执行。
- 数据缩短后滚动位置受新内容高度限制。离开虚拟窗口仍需保留的编辑内容应放在业务状态中。

---

## 3. 回归测试与验证

在仓库根目录运行以下命令。第三条启用默认跳过的两组 Gallery 测试，分别检查全页面渲染与滚动、实时主题切换与直接挂载的画面差异。

```sh
go test -count=1 ./...
go vet ./...
GOGLASS_RENDER_MATRIX=1 go test -count=1 -timeout=10m -run '^TestGallery(Render|ThemeSwitch)Matrix$' ./examples/gallery
```

本次验证中，65 个含测试的包通过，包括 49 个 `components/*` 包。静态检查、Gallery 渲染矩阵及主题切换矩阵均通过。常规测试已包含审查中发现的问题，无需外部 overlay。

| 验证目标 | 测试入口 |
| --- | --- |
| 父级挂载次数、切肤后与直接挂载的画面对比、弹层打开前后、按压中的滑块 | [reactive_skin_test.go](../reactive_skin_test.go) |
| 禁用、恢复和选项优先级 | 各组件包内的交互测试及 [button/reactive_test.go](../components/button/reactive_test.go) |
| 行挂载次数、文本、焦点、滚动位置、选中动画中间帧 | [table/reactive_test.go](../components/table/reactive_test.go)、[table/table_test.go](../components/table/table_test.go)、[listbox/reactive_test.go](../components/listbox/reactive_test.go) |
| 显式光学参数与上限 | [liquid/optics_test.go](../liquid/optics_test.go) |
| 日期弹窗和 Tinted 滑块切肤、搜索焦点、全页面主题对比 | [gallery/appearance_test.go](../examples/gallery/appearance_test.go)、[gallery/gallery_test.go](../examples/gallery/gallery_test.go) |

画面对比使用 `ui.NewTester` 软件渲染。真实 GPU 的折射效果、动画收尾是否闪烁及帧耗时仍需在目标设备上验证。新增组件的规范见 [COMPONENT_GUIDE.md](../COMPONENT_GUIDE.md)。
