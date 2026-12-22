# GoGlass 细粒度响应式 Props 升级记录

## 1. 修改原因与背景

在 `mygo v1.0` 的细粒度响应式（Fine-Grained Reactivity）模型中，组件挂载后会在自身节点内维护弹簧滑块（`SlideSpring` / `lifted.Pane`）、悬浮光晕、按压形变、滚动位置（`ScrollState`）与键盘焦点状态。

此前部分 `goglass` 组件的公开参数只接受静态值（如 `string`、`int`、`float32`、`bool`、`[]Item`、静态 `Solid/Liquid/Lens`），导致业务方在文案、计数、禁用态、布局尺寸、数据源或材质皮肤变化时，被迫在组件外层包一层 `ui.DynamicOn` / `ui.Dynamic`，从而销毁并重建整个组件子树，打断正在播放的弹簧/过渡动画，并丢失滚动位置与焦点。

### 核心改造目标
1. **标量内容与状态属性**：复用 `internal/values` 补齐 `StringValue` / `BoolValue` / `FloatValue` / `IntValue` / `Float32Value`，结构体字段补充 `*Func` 响应式字段，实现 100% 向后兼容的原地更新。
2. **容器与虚拟列表布局属性**：`listbox`、`table`、`sidebar`、`tabs`、`segmented`、`pagination` 等支持响应式尺寸/列数/数据源与单条目动态更新，保持 `ScrollView` 与滑块弹簧不被重建或打断。
3. **材质皮肤原地切换**：引入统一的 `theme.Skin` / `theme.SkinValue` 与各组件 `Skin(...)`（以及 `Solid`/`Liquid`/`Lens` 支持 `ui.BoolValue`），配合 `liquid.PreserveInteraction` 与 `face.GlassValue` 实现 `Solid / Liquid / Lens` 原地切换不重建子树。
4. **内部 `ui.Dynamic` 自检与受控行为文档对齐**：消除组件内部包裹 `ScrollView` 或动画子节点的粗粒度 `ui.Dynamic`，并在 godoc 中明确标注是否自动写回 `selected`/`value` signal。
5. **规范固化**：将上述要求写入 [COMPONENT_GUIDE.md](../COMPONENT_GUIDE.md)，作为后续新增组件的统一规范。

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
- **`components/table`**：`MaxHeight`/`FixedRowHeight` 改 `Float32Value`、`EmptyText` 改 `StringValue`；新增 `Rows[V ui.ListValue[Row]]`；优化 `MaxHeight` 变化不触发外层 `ui.Dynamic` 重建 `ScrollView`；支持 `Skin`/`Solid`/`Liquid`/`Lens` 原地切换；补齐 `reactive_test.go`。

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
  - **`components/breadcrumb` / `bubble` / `separator` / `skeleton`**：`Name`/`Title`/`Description`/`Width`/`Label`/`Length` 响应式及 `Skin`/`Solid`/`Liquid`/`Lens` 原地切换。

### [已完成] `examples/gallery` 接入原地皮肤切换
- **`examples/gallery/gallery.go` & `navigation.go`**：
  - 移除外层 `ui.DynamicOn` 对 `app.skin.Get()` 的依赖（非 `softwareLens` 截图模式下），使顶栏右上角 `modeTabs`、左侧 `sidebarRail` 及绝大多数展示页在切换 `Solid / Liquid / Lens` 时**常驻不重建**，不再打断 `modeTabs` 滑块弹簧动画或重置滚动位置。
  - 新增 `app.themeSkin()` 并将全部组件展示的 `*Options()` / `*Face()` 统一接入响应式 `*.Skin(app.themeSkin)`。
- **`components/button/button.go`**：修复 `paintDynamic` 路径漏接 `PressScale` 缩放与按压位移的问题，确保动态皮肤按钮在 Solid 态下同样完整保留 `PressScale` 行为。

### [已完成] Solid / Liquid / Lens 视觉与过渡打磨
- **`components/sidebar` / `tabs` / `segmented`**：
  - Light 与 Dark 模式下 `Solid` 托盘统一改用与 `card` 一致的磨砂玻璃材质（`face.Pane(t.Blur, t.Panel/t.Card)`）、`t.Rim`/`t.Inner`/`t.Edge` 边缘光效与 `t.Contact`/`t.Shade` 投影，消除内凹槽观感（停靠态 `tabs.Top`/`tabs.Bottom` 保持无缝贴合）。
- **`liquid/liquid.go` & `liquid/optics.go`**：
  - `LiftedLens(base, lift)` 保留 `base`（兼容 `liquid.Material` 与 `glass.Glass`）的 `Style`/`Nested`/`Tint`/`Bezel`/`Refraction`，按 `lift`（`1 → 0`）连续插值收敛回静止态 `pane`，并在 `DrawOver` 阶段保持 `Blur = 0`，消除 `Liquid`/`Lens` 下滑块动画结束时的单帧闪烁。

---

## 3. 最终修改结果

- **静态检查**：`go vet ./...` 全部通过（0 warnings / 0 errors）。
- **单元测试与回归测试**：`go test ./...` 全仓库全部通过（涵盖全部 49 个 `components/*` 包、`internal/values`、`internal/chart`、`theme`、`liquid`、`examples/gallery` 及全部新增的 `reactive_test.go`）。
- **向后兼容性**：所有既有静态字面量调用（`string` / `int` / `float32` / `bool` / untyped `nil` 切片）及 `examples/gallery` 零改动通过编译与测试。
- **规范沉淀**：已将细粒度响应式 Props、统一 `theme.Skin` 原地切换、禁止粗粒度 `ui.Dynamic` 包裹状态/动画节点、受控组件 GoDoc 标注及 `ui.NewTester` 回归测试要求写入 [COMPONENT_GUIDE.md](../COMPONENT_GUIDE.md)。
