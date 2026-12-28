# GoGlass 组件玻璃层与边缘光审查

依据[组件规范第 3.3、3.4 节](../COMPONENT_GUIDE.md#34-静止选中块与交互透镜)和[原型试验](selection-material-plan.zh-CN.md)，从 49 个组件包中排除首轮已改造的 Tabs、Segmented、Sidebar、Pagination、Table、Slider、Toggle。本轮检查其余 **42 个组件**，其中 9 个直接修改，另有 LineChart 和 PieChart 通过共享提示框受益。

审查沿着组件的材质挂载、自绘、浮层和组合调用检查同一区域的绘制。先处理静止或每帧重复的背景读取，再处理同一轮廓上重复的反光。键盘焦点、错误、选中标记、波峰和独立浮层各有用途，分别验证。下面的优先级仅用于本轮，表中改动均已实施。

## 第一优先级 · 减少内层材质绘制

| 组件与路径 | 原行为与影响 | 处理和保留项 |
| --- | --- | --- |
| [Dropdown](../components/dropdown/dropdown.go) 的 `paintPane` | 弹层已绘制玻璃，当前选项又调用 `PaintMaterial`，键盘定位后仍持续使用 | 默认使用 Flat。保留选项滑动、同心圆角、视口裁切与已选勾号。仅显式 Glass 或自定义选项材质需要内层玻璃 |
| [Listbox](../components/listbox/listbox.go) 的 `applyHeaderSurface`、`drawCellSurface` | 玻璃列表里的分组标题各自采样，选中格又有亮边和强调色描边 | 有框玻璃列表共享外框。固定标题用实色遮挡滚动内容，普通标题只填色。选中格保留强调色、勾号和独立焦点环。无框标题和自定义渲染保持独立 |
| [Progress](../components/progress/progress.go) 的 `paintFill` | 进度段在轨道之上再次采样，不定进度移动时也会重复 | 默认仅画进度色。保留短进度圆角、反向与从右到左布局、裁切、未知进度和减少动态效果时的居中停留 |
| [Capsule](../components/capsule/capsule.go) 的 `drawCapsule` | 波形裁剪区内再绘制与外壳匹配的玻璃，水位和波相变化会重复执行 | 默认仅画半透明色。保留波峰细线、水位弹簧、抓取形变和指针反馈。首次读取响应式皮肤时也遵循依赖跟踪规范 |
| [BarChart](../components/barchart/barchart.go) 的 `paintBar` | 有框图表在玻璃卡片上再逐柱绘制材质，工作量随可见柱数增长 | 有框默认用序列色填充，各角半径和悬停明暗保留。无框默认保留玻璃柱。`GlassBars(true)` 可显式启用，`GlassBars(false)` 适合放进外部玻璃容器 |
| [Gauge](../components/gauge/gauge.go) 的 `drawGauge`、`drawArcDisc` | 卡片、刻度带、分区、表盖、指针和读数可能分别采样。部分裁切使用整个表盘的包围盒 | 玻璃卡片与表盘共享背景。无框时表盖或圆盘承担玻璃效果。保留刻度分隔、指针轮廓和拖动反馈。`GlassDetails(true)` 可恢复独立材质，高对比度和降低透明度优先 |

## 第二优先级 · 消除重复亮边

| 组件与路径 | 原行为与影响 | 处理和保留项 |
| --- | --- | --- |
| [Command](../components/command/command.go) 的 `list.Draw` | 滑动行叠加描边，侧条和活动图标使用低透明度悬停色，难以定位 | 玻璃面默认用单层填充。侧条和活动图标使用 `t.Progress`。保留分组过滤、滚动定位与键盘提交 |
| [Steps](../components/steps/steps.go) 的 `paintStepNode`、`buildCalloutCard` | 玻璃节点下另画静态环，带尖角的说明卡片重复描边。无障碍回退还可能遮住状态色 | 内置玻璃只保留材质边缘。保留动态波纹、独立勾号和尖角填充。无障碍模式由父层绘制实色节点，跳过子层材质 |
| [PhotoCard](../components/photocard/photocard.go) 的 `paintPerimeterLight` | Liquid 选中时再执行镜面光效。Lens 指定额外灯光时还会混入自动选中光 | 默认 Liquid 在原轮廓上画选中色细线。Lens 自动模式在原材质内着色。保留显式光效、照片上的独立角标和键盘焦点 |
| [BarChart](../components/barchart/barchart.go)、[LineChart](../components/linechart/linechart.go)、[PieChart](../components/piechart/piechart.go) 的[共享提示框](../internal/chart/chart.go) | `DrawTooltipAlpha` 在材质已提供边缘光后又调用 `FlatEdge` | 提示框浮在数据上方，保留自身材质与可读性底色，去掉额外反光。降低透明度或提高对比度时使用实色加单条边线 |

## 保留现有绘制的 31 个组件

| 组件 | 检查依据与保留理由 |
| --- | --- |
| Accordion、Card、Empty | 展开区、卡片和空状态以外框为主。面板矢量反光与玻璃分支分开，图标底座和分隔线无需新材质 |
| Alert、Badge、Breadcrumb、Toast | 外框在皮肤间切换。状态色、分隔符和语义强调各自表达内容 |
| Avatar、Skeleton、SiteCheck | 头像图片边界、占位扫光、检测状态色各有用途。Solid 的填充和最终轮廓分步完成 |
| Button、Input、Textarea | 玻璃与 Solid 外观分支互斥。保留输入焦点和错误线 |
| Stepper | 两侧圆钮和中间读数共用一次玻璃绘制，粘连处无分隔线。Flat 和无障碍回退逐区绘制 |
| Checkbox、Radio、DatePicker | 勾选、圆点、选中日期均直接表达状态。日期触发器与日历浮层分属不同表面 |
| Menu、ContextMenu | 普通菜单行和上下文菜单的滑动高亮均使用 `corner.Fill`。保留危险操作语义色和独立子菜单 |
| Dialog、Drawer、Popover、Bubble、Popup | 检查独立面板、[气泡路径](../internal/callout/callout.go)及[形变绘制](../internal/morph/paint.go)。保留弹层背景和转场，避免额外处理触发器 |
| Navigator、Route | 每个窗格或路径节点可独立交互。保留焦点、终点、错误和警告轮廓，连线光效与节点材质分开 |
| Separator、Timebar | 分隔线和刻度表达位置。Timebar 轨道通透，日期浮层单次采样背景，默认使用面板模糊半径。独立刻度按皮肤绘制 |
| Form、Toolbar、Diagnostics | 检查输入域、工具按钮与站点状态组合。布局层没有给子控件再加同一块选中玻璃 |

## 接入与验收

`dropdown.Highlight(mode)`、`command.Highlight(mode)`、`progress.Highlight(mode)`、`capsule.Highlight(mode)` 和 `listbox.SelectionHighlight(mode)` 可绑定同一个 `ui.NewSignal(theme.HighlightFlat)`。切换到 `theme.HighlightGlass` 可对照检查。省略模式时，内置 Liquid、Lens 使用 Flat，Solid 和自定义材质沿用原路径。`listbox.Highlight(false)` 仍可关闭内置高亮，适用于单元格内已自行表达选择的照片卡片。

- [模式切换测试](../internal/lifted/surface_highlight_test.go)比较明暗主题、三种皮肤下的往返图像、节点创建计数和选中值，验证弹层滑动中切换后键盘只提交一次。Dropdown 和 Progress 另用计数材质检查 Flat 跳过内层绘制、Glass 和自定义默认值恢复绘制。
- [图表测试](../internal/chart/surface_test.go)对照有框和无框的默认值、显式开关和系统偏好。[步骤测试](../components/steps/steps_test.go)取样检查无障碍回退后的状态色。
- [Gallery](../examples/gallery/gallery.go) 的五个新增页面入口共享 Highlight 选择器。检查打开弹层、滚动、拖动、回落、换肤与收藏操作。可在项目根目录运行下列命令复核。

```bash
go test -count=1 ./internal/lifted ./internal/chart ./components/steps
GOGLASS_RENDER_MATRIX=1 go test -count=1 ./...
```

**性能边界。** 软件渲染和测试材质能验证绘制分支、像素和回调。GPU 抓帧仍需按[规范第 10.2 节](../COMPONENT_GUIDE.md#102-选中态与透镜验收)在同一设备、相同场景下对照。优先记录多分区仪表、密集柱图、长列表滚动和连续波形的采样面积、折射次数与 P95 帧耗时。没有据此推算实际帧率。
