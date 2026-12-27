# GoGlass 组件优化方案 · 静止选中块与交互透镜

**外框表达材质，色块表达状态，透镜表达交互。** 新增或修改组件时，请遵循[组件设计规范第 3.4 节](../COMPONENT_GUIDE.md#34-静止选中块与交互透镜)，并按[第 10.2 节](../COMPONENT_GUIDE.md#102-选中态与透镜验收)验收。本文保留原型试验和分期实施记录。

> **交互透镜已统一**　Tabs、Segmented、Sidebar、Pagination、Slider、Toggle 和 Table 拖动排序行共用 [First 预设](lens-optical-gap.zh-CN.md)。光学距离为 3.0 DIP，采用 Floating 轮廓阴影。静止高亮的选项与行为保持不变。下文涉及的早期试验参数以 [组件规范](../COMPONENT_GUIDE.md#34-静止选中块与交互透镜) 为准。

> **P0 实施进度**　[Tabs](../components/tabs/tabs.go) 和 [Segmented](../components/segmented/segmented.go) 已接入统一的扁平选中块，覆盖默认磨砂、Liquid 和 Lens。可在 Gallery 的 [Tab bars](tabs-docked-dark.jpg) 和 [Segmented](segmented.jpg) 页面通过 Highlight 切换 Flat 和 Glass。两个组件支持[共享信号](../README.zh-CN.md#切换-tabs-和-segmented-的高亮样式)。下文的试验数据来自实施前的原型。GPU 采样次数和设备帧耗时尚待实测。

> **P1 实施进度**　[Sidebar](sidebar-lens.jpg)、[Pagination](pagination.jpg) 和 [Table](table.jpg) 已开放同一套 `Highlight` API。Liquid 和 Lens 默认使用 Flat，三个组件未指定皮肤时保持 Solid。设置 `theme.HighlightDefault` 可恢复皮肤默认值。Table 选中行保留 `Row.Tint`，抬升透镜仅用于拖动排序。

> **P2 实施进度**　[Slider](sliders.jpg) 和 [Toggle](switches.jpg) 已接入共享高亮信号。Liquid 和 Lens 默认使用 Flat。Slider 保留进度色和[按压透镜](sliders-pressed.jpg)，Toggle 的[白色旋钮](switches-dark.jpg) 与状态轨道分开绘制。两者均保留细轮廓和接触阴影。静止旋钮可用 `Highlight` 切换为 Glass。

> **扩展审查**　[其余 42 个组件的检查结果与实施记录](component-glass-audit.zh-CN.md)涵盖弹层、列表、连续数值、图表和照片卡片，列出各组件保留材质的条件及兼容入口。

**原型设计。** 外框保留现有玻璃材质，静止选中块只画一层均匀底色。按住、拖动或点到另一项时，底色淡出，文字和图标上方升起一枚透明透镜。落位后只留下选中底色。

本提案基于 GoGlass `b95fd29`。下图由临时副本里的真实 Tabs 组件渲染。截图提供了视觉方向，时序和渲染预算来自项目代码及试验，不能据此推断 iOS 的内部实现。

## 1. 先看效果

![深浅主题对照。左侧为改造前的 Lens 双层玻璃，右侧为保留外框并改成无描边填充](selection-rest.png)

两列都使用 `LG`、`Stacked(true)`、`Equal(true)` 和 `Lens(true)`。外框、字号、字重、图标、间距完全相同。深色选中块用 **42% 黑色**，让白字从偏亮的玻璃上凸显出来。浅色用 **72% 白色**，保留黑字。去掉内圈亮边、渐变、接触阴影和独立模糊。数值是试验起点，最终按主题和背景验收。

![模拟列表背景下，头像、文字条和标签穿过导航栏。右侧选中块抑制底图明暗变化](selection-backdrop.png)

重点看「消息」下方的横条。右侧仍能看见背景变化，但变化幅度更小。对接近纯黑或纯白的托盘，选中底色可能与外框融在一起。此时优先改用反向的低透明度中性色，并复查文字对比度。根据主题和托盘配色选定一次，避免随滚动逐帧翻转明暗。未选中的文字如果也难辨认，单独校准外框遮蔽度和非选中前景。

![从消息拖到日程，透镜升起和落位的三个阶段](selection-lift.png)

拖动时让透镜覆盖已绘制的图标和文字，保持中心清楚，折射集中在边缘。试验中把内层透镜基材从 [Regular 版本](selection-lift-regular.png) 改为 `Clear` 后，「日程」字色明显恢复。外框仍是 `Regular`。首轮仅对内置 Tabs Lens 采用这项调整，其他皮肤分别验证。

### 试验结果与边界

| 2× 软件渲染样本 | 对照 | 提案 |
| --- | ---: | ---: |
| 深色列表背景，「消息」静止 | 4.75∶1 | 10.60∶1 |
| 浅色列表背景，「消息」静止 | 10.17∶1 | 16.28∶1 |
| 深色纯色背景，拖至「日程」并按住 | 3.44∶1（Regular） | 6.53∶1（Clear） |

这是局部像素对比估计。前两行比较静止填充，第三行只比较抬起时的透镜基材。用 `ui.NewTester` 和 `SoftwareLens: true` 出图，将 sRGB 转为线性相对亮度。深色取文字区域亮度 P95，浅色取 P5，底色取左侧空白区中位数，按 `(较亮值 + 0.05) / (较暗值 + 0.05)` 计算。没有覆盖所有背景、字形或过渡帧。

<details>
<summary>复核原图的取样位置</summary>

坐标以 PNG 左上角为原点，单位为物理像素，区间不含右端。列表图左右两列中心 x 分别为 266、1050。深色取 y ∈ [174, 198)，浅色整体下移 284。两张拖动图中间一栏取 x = 1194，y ∈ [180, 210)。文字区横向取 [x−26, x+26)，底色区取 [x−46, x−34)。

</details>

## 2. 交互规则

[Tabs](../components/tabs/tabs.go) 和 [Segmented](../components/segmented/segmented.go) 已经有 [LiftGate](../internal/lifted/strip.go)、[Feedback](../internal/lifted/pane.go) 和 [透镜浮层](../internal/lifted/lifted.go)。保留这套机制，改动集中在内容下方的绘制分支。

| 输入 | 选中块与透镜 | 选择行为 |
| --- | --- | --- |
| 首帧、静止、背景滚动、鼠标悬停 | 选中块只填色。悬停只改变目标项前景或轻量底色 | 保留原选择 |
| 按下 | 当帧给出已有的整栏轻微缩放和亮度反馈 | 只预览，按下不提前提交 |
| 40 ms 内原地轻点 | 未抬起时跳过透镜，避免闪一下 | 保留原有点击语义 |
| 持续按住达到 40 ms，或更早确认拖动 | 淡出底色，抬起透镜。标签跟随覆盖范围变亮，命中区保持原位 | 拖动中不重复提交 |
| 快点远端，释放时仍未靠近目标 | 让同一枚透镜随选中块滑行。途中反向从当前位置和速度继续 | 提交不等动画结束 |
| 松开并靠近目标 | 已抬起时从按下起满 180 ms 且靠近目标才开始消退，松开后最多等 280 ms。随后光学权重约 200 ms 单向归零 | 同一次手势只提交一次 |
| 取消、禁用、受控请求被拒绝 | 关闭抬升，回到有效目标。拒绝提示独立绘制 | 取消不提交，拒绝不改外部值 |
| 键盘、辅助技术、程序更新 | 只移动扁平底色，保留可见焦点，不触发模拟按压 | 保持原生角色、键盘路径和回调 |

上述时间沿用 [motion 参数](../internal/motion/jelly.go) 和横向控件的门控逻辑。180/280 ms 决定何时开始消退。位置弹簧可以继续收尾，回弹不得重启折射。Sidebar 和 Pagination 先保留各自的按压节奏。

## 3. 组件改造顺序

| 顺序 | 现有路径 | 计划与边界 |
| --- | --- | --- |
| P0 · [Tabs](../components/tabs/tabs.go) | 默认 Frost、Liquid、Lens 均通过 `lifted.PaintBase` 绘制静止材质 | 先替换 `Tabs.draw` 的内置玻璃分支。保留 `paneBox`、`paneRadii`、贴边裁切、焦点和自动写回。验证浮动、上下贴边、异宽及角标 |
| P0 · [Segmented](../components/segmented/segmented.go) | 在静止材质上另画 Tint 色层和彩边 | 把 Tint 混入一次填充，移除常驻彩边。保留 `Pending` 预览和 `Rejected` 提示。只调用 `OnSelect`，不写入受控值 |
| P1 · [Sidebar](../components/sidebar/sidebar.go) | `paintPane` 在玻璃上额外画白色覆盖、渐变和描边 | 一并去掉内置玻璃静止装饰。保留树缩进、纵向跟手、滚动裁切和抬起时两端越界绘制 |
| P1 · [Pagination](../components/pagination/pagination.go) | 页码下方画底材，`DrawOver` 再画透镜和白边 | 底层改填色，上层统一使用有效权重。移除多余白边。页数重排、首尾页、跳页省略号单独验证 |
| P1 · [Table](../components/table/table.go) | 非 Solid 的选中行绘制整行 `AsNested()`，拖动另有 `paintDraggedLens` | 优先测宽表滚动。常规选中行使用行 Tint 平铺，仅拖动排序时允许原有浮层。普通点选不升起整行透镜 |
| P2 · [Slider](../components/slider/slider.go)、[Toggle](../components/toggle/toggle.go) | 旋钮静止时仍可绘制独立材质 | 单独试验取消旋钮背景采样，保留定位轮廓、开关状态色和必要阴影。检验抓取偏移、甩动及端点可见性 |
| 暂缓 · [Listbox](../components/listbox/listbox.go)、普通按钮和内容卡片 | Listbox 的 `drawCellSurface` 已用填色与线条 | 不新增逐行透镜。只有视觉评审确认边线过重时再减弱，保留勾选和焦点提示 |

**皮肤边界。** 首轮包含未传选项的 Frost，也覆盖显式 Liquid 和 Lens。Solid 已有独立的矢量选中样式，先保留作对照，后续单独评估去边。自定义 `LiquidWith` 继续走原有材质协议。不要全局改写 `PaintBase` 或 `face.LiftedControl`，以免影响自定义材质和旋钮。

## 4. 绘制与降级

建议在 `internal/face` 增加仅供内置选中块使用的颜色函数，返回主题底色与可选语义色的混合结果。绘制用 `corner.Fill` 保留四角半径。公开的 `Highlight` 选项控制静止样式。组件仍负责目标、几何和禁用判断。

| 从下到上的顺序 | 静止 | 交接中 | 完全抬起 |
| --- | --- | --- | --- |
| 外框 | 原材质 | 原材质与现有按压反馈 | 原材质 |
| 选中底色 | 完整填充 | 原始透明度 × (1 − w) | 跳过 |
| 图标、标签、角标 | 原生节点 | 按覆盖比例更新 | 在透镜下方绘制一次 |
| 透镜 | 跳过 | 强度 w | 一枚局部透镜 |

1. 内置玻璃保留非空的透镜材质参数。直接把 `pane` 设成 `nil` 会让现有 `active` 判定失效。静止时跳过它的 `PaintMaterial` 和 `PaintStrength`。
2. 用同一个有效权重 `w` 驱动上下层。先处理偏好、有效几何和可用材质，再用 `lifted.Weight(p, pane, s.glass)`。不能绘制透镜时取零，底色保持完整。Pagination 要同时检查 `Draw` 与 `DrawOver`，避免只关掉上层。
3. `Bloom` 只控制尺寸，`Glass` 控制透镜交接，`Light` 控制整栏亮度。复用 `Pane.Mount` 已挂载的穿透浮层，权重为零即返回。避免为每次触摸增删节点，保留响应式换肤与 `liquid.PreserveInteraction`。
4. `ReduceTransparency` 使用 [face.OpaqueSelection](../internal/face/face.go) 并跳过折射。`HighContrast` 优先可识别轮廓，可使用该函数的实色边线。键盘焦点线始终独立保留。`ReduceMotion` 或反馈关闭时跳过抬升、拉伸和惯性，仅保留位置及颜色反馈。

## 5. 验收与发布

**原型阶段。** 在临时副本中替换 Tabs 内置玻璃的静止分支，并把 Lens 选中块基材改为 Clear。当时的 Tabs 包 56 个顶层测试通过，`TestReleaseGlassSettlesOnce` 的 Tabs 子集通过 18 组组合（明暗 × 1×/2×/3× × Solid/Liquid/Lens）。

**P0 回归。** 现在两个组件都覆盖默认 Frost，合计 48 组回落组合。组件测试分别统计底层材质调用，[选中态图像测试](../internal/lifted/selection_test.go) 检查无描边填充、语义色、抬升、降级及取消后的停帧。[Gallery 滚动测试](../examples/gallery/nav_test.go) 检查上下排列的图标滚入视口后仍完整显示。

**P1 回归。** [高亮切换测试](../internal/lifted/navigation_highlight_test.go) 检查明暗主题、就地切换、无障碍降级、拖动提交、跳页和页数收缩。[宽表基准](../components/table/viewport_test.go) 在 1440 × 440、1×、5,000 行、6 列、固定行高 40 的 Lens 表格里往返滚动，选中行始终可见。在本机 Apple M4 Pro 上，每种模式各做 3 轮、每轮 40 次，单次滚动及软件出图的平均耗时取三轮中位数，Flat 为 8.85 ms，Glass 为 9.83 ms。数据包含测试器的光栅化和图像分配，仅用于比较两种高亮模式。

**P2 回归。** [旋钮高亮测试](../internal/lifted/knob_highlight_test.go) 覆盖明暗主题、端点、轨道着色、材质调用、拖动中切换、双向布局、取消与无障碍降级。松手回落测试覆盖 Slider 和 Toggle 的默认及显式 Glass 模式，共 72 组组合（2 个组件 × 2 种模式 × 3 种皮肤 × 2 种主题 × 3 种缩放）。Flat 节省的采样仅限静止旋钮，轨道与进度填充保持原有材质。

**合入前补齐以下检查。**

- **材质调用。** 增加测试计数，明确区分外框与内层。内置选中块在首帧、静止、仅滚动和回落完成后，背景材质绘制调用均为 0。交接时每个控件每帧最多绘制 1 枚内层透镜。保留自定义材质调用测试。`TestDefaultFaceIsGlass` 目前只检查返回的材质类型，需增加对实际绘制路径的断言。
- **图像与输入。** 在 Gallery 增加同背景对照，覆盖浅灰、纯黑白、文字列表、照片、长标题和角标。建议普通选中小字的局部对比目标至少 4.5∶1。逐帧检查 0 → 1 → 0 的交接、快速反拖、取消、焦点、异步拒绝和动画中换肤。背景停止且反馈结束后，选中块不再请求动画帧。
- **性能。** 同一设备、窗口尺寸、缩放和刷新率下，对照当前版本与提案。每组预热后重复 3 次，每次分别录制 10 秒静止、仅背景滚动、连续跨项拖动，再观察松手后 1 秒。记录 GPU 捕获中的背景拷贝、模糊与折射次数、处理面积、P95 帧耗时和掉帧率。用相同外框且跳过内层的版本校准基线。仅滚动时内层新增背景拷贝与折射应为 0，交互 P95 不应劣于原版。
- **发布。** 先合入 Tabs，再迁移 Segmented。两者通过后再分批推广，单项回归时可独立恢复原绘制分支。同步更新组件包注释、[组件指南](../COMPONENT_GUIDE.md)、[性能指南](glass-performance-guide.zh-CN.md) 和 Gallery 样图。

以下命令供实现后回归使用。

```sh
go test ./internal/face ./internal/lifted ./components/tabs ./components/segmented
go test ./components/sidebar ./components/pagination ./components/table
go test ./components/slider ./components/toggle
go test ./components/table -run '^$' -bench BenchmarkWideTableHighlight -benchtime=40x -count=3
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run TestReleaseGlassSettlesOnce .
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run TestGalleryRenderMatrix ./examples/gallery
go test ./...
go vet ./...
```

**性能承诺限定在选中层。** 扁平填充仍有绘制和混合成本。外框的实际采样次数取决于皮肤、后端和缓存。120 Hz 对应约 8.33 ms 的整帧预算，本次软件试验没有测量设备帧率或 GPU Pass。
