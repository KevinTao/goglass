# GoGlass 分步开发计划

按[统一路线](liquid-glass-roadmap.zh-CN.md#plan)逐项交付。每步先固定一个可重复的场景并记录基线，再改最小范围。通过该步验收后继续，真实窗口与离屏结果分别记录。候选包的接口在对应 Gallery 场景跑通后确定。

| 顺序 | 实现范围 | 验收门槛 | 依赖 |
| --- | --- | --- | --- |
| 01 · C0 导航文字 | 为 Tabs、Segmented、Sidebar 统一底板和抬升覆盖层的判定。减少透明度时保留文字下方的选中底板 | 1×、2× 下比较 `0000` 和 `8888`，覆盖按住、移出、取消和释放。检查暗色、高对比和选中语义 | 无 |
| 02 · C0 弹层高光 | 将 Material 的基础高光用于 Morph，单独保留液桥几何和脱离后的单面板绘制 | Merge 0.26 ↔ 0.24 时，1×、2× 的非连接区直边各 RGB 通道差值 ≤ 2，中心不变。Gallery 检查中途反转和连续开关 | 与 01 独立 |
| 03 · C1 数据浏览器原型 | 用已有组件串起查询、排序、详情、行菜单、删除确认和结果提示。状态按行 ID 维护 | 重名、重排、过滤为空、取消和确认删除后保持正确目标，焦点归还下一条可见记录 | 现有组件即可起步 |
| 04 · C1 工具栏与搜索 | 在原型中验证动作分组、显式溢出、独立搜索焦点和 Esc 顺序，再确定 `toolbar` 接口 | 960×680 和 780×600 下查询与焦点保留。可见动作与溢出动作共用回调，禁用项不可触发 | 03 |
| 05 · C1 固定行高表格 | 增加显式固定行高模式，保留原始索引、上下占位及复杂行路径 | 5,000 行、360 DIP 视口、40 DIP 行高时每帧最多构建 16 行。验证半行偏移、尾部、过滤缩短及跨视口键盘移动 | 03 提供集成场景 |
| 06 · C2 表单分区 | 验证标签关联和错误聚焦，形成 `form` 字段与分区接口 | 设置页与对话框均可定位首个无效字段，窄窗可读，多行错误不裁切 | 与 05 独立 |
| 07 · C2 日期选择 | 先实现单日 `datepicker`，再组合两个实例和筛选草稿，联动图表及时间轴 | 校验跨月、闰年和夏令时。内层取消恢复字段，外层取消丢弃筛选草稿，应用只提交一次 | 03、06 |
| 08 · C3 可编辑单选 | 实现 `combobox` 的查询、高亮与稳定 ID 选择，调用方管理候选请求 | 同名、迟到候选、输入法确认、外部拒绝和切换记录均通过 | 先验证候选层与焦点 |
| 09 · C3 多标签输入 | `tokenfield` 复用候选逻辑，按 ID 去重，支持键盘删除和换行 | 同名项可区分，删除后焦点接续，外部拒绝恢复原选择 | 08 |
| C4 · 按需评估 | 在实际窗口试验分栏、大纲、范围调节、停靠和玻璃分组 | 有复用场景和窗口实测数据后决定是否新增接口 | 单项立题 |

## 并行技术改进

[主路线第 1.2 节](liquid-glass-roadmap.zh-CN.md#plan)的技术改进按下表逐项实现和验证。C1 表格基线已记录，可以分别复测 Listbox 和 Lens 的分配。C1 同步收集窗口数据，C4 根据实测决定是否交付质量控制、背景共享和多体融合。

| 任务 | 启动时机 | 实现范围 | 验收门槛 |
| --- | --- | --- | --- |
| 光学参数基线 | C0 后补齐 | 用 Gallery Lighting 对照 Material 与即将分离的 Morph，记录请求值、最终带宽、位移、模糊、色散、光照及限制原因 | 覆盖零值、负值、派生与抬升材质，锁定各入口的现有语义。用固定光源、明暗背景和无损像素复测定位差异。见[光学设计](liquid-glass-roadmap.zh-CN.md#design) |
| Material 与 Morph 共用计算 | 完成光学参数基线后 | 02 已共用基础高光。继续逐项提取语义相同的参数解析，保留 Morph 的桥颈、根部、锚点遮罩与颜色插值 | 每次替换一段逻辑。参数基线与 C0 双向切换像素回归均通过，现有材质选项兼容。见[光学设计](liquid-glass-roadmap.zh-CN.md#design) |
| Callout 光学复用 | Material 与 Morph 的共享计算稳定后评估 | 将可共用的数学和着色器片段移入独立内部包，保留箭头法线、模糊及尺寸上限 | 固定几何下验证箭头、染色与边缘，保持现有参数语义，避免循环导入。见[光学设计](liquid-glass-roadmap.zh-CN.md#design) |
| 抬升透镜绘制与运动 | C0 导航回归通过后 | 从 Tabs 和 Segmented 复用坐标换算、透传覆盖层、绘制与阴影，验证后再评估 Sidebar 等控件 | 回放 30 ms 短按、300 ms 长按、拖动反转、连续点击和取消。验证 Pending、拒绝、键盘与减少动效及透明度。逐帧比较滚动、平移、缩放、剪切及部分裁剪时镜片和文字的相对位置。见[运动设计](liquid-glass-roadmap.zh-CN.md#design)与[窗口验收](liquid-glass-roadmap.zh-CN.md#gpu) |
| Listbox 集合复用 | C1 表格基线完成后 | 复用 ID 集合，按旧长度判断骤减和缩容，避免为空查询构建过滤索引 | 用 `probe.go rows` 比较 5,000 项的构建次数和分配。等长重排、过滤、清空、删除再加入的状态一致。见[Listbox 实验](liquid-glass-roadmap.zh-CN.md#listbox) |
| Lens 参数绑定 | C1 表格基线完成后独立交付 | 预查 uniform 句柄，每次绘制创建各自的类型化 Values | 用 `probe.go uniforms` 比较 0、1、16、64 块面板的首帧参数和分配。检查动态角度、宽色域、透明度及多窗口绘制。见[参数分配实验](liquid-glass-roadmap.zh-CN.md#uniforms) |
| Clear 凹面背景读取 | 找到实际使用 Clear 凹面的材质后排期 | 按位移、色散和插值需求计算背景读取留边，保持输出轮廓 | 1×、2× 验证远端和紧邻红条、凸面对照、零圆角、部分裁剪及屏幕边界。见[凹面实验](liquid-glass-roadmap.zh-CN.md#concave) |
| 数据浏览器滚动边缘 | C1 原型建立后 | 在同一 Gallery 页面比较无效果、单底板和贴边渐隐，文字绘制在效果层上方 | 验证滚轮、排序、拖列宽、首行点击和减少透明度。见[C1 场景](liquid-glass-roadmap.zh-CN.md#c1) |
| 真实窗口成本与局部重绘 | C1 收集数据 | 单面板与 16 面板分别比较相同总面积、相同单块面积。用 4×4 网格对照独立玻璃、单底板和局部活动透镜 | 动态场景记录 P50、P95、超预算比例和刷新率，静止场景记录额外帧数。记录重绘扩大面积、背景读取次数及 GPU 时间，并检查合成层级。见[窗口测量](liquid-glass-roadmap.zh-CN.md#gpu) |
| 手动质量档与色散对照 | C1 建立窗口基线，C4 根据结果决策 | 在同一场景比较完整、精简和基础档，对照单点、三点、五点色散 | 记录细字、滚动条纹和透明边界的视觉差异、运动闪烁与 GPU 成本。自动切换以可靠的窗口帧耗时和收益数据为前提。见[质量设计](liquid-glass-roadmap.zh-CN.md#design)与[窗口测量](liquid-glass-roadmap.zh-CN.md#gpu) |
| 共享背景与多体融合 | C1 做工具栏对照，C4 根据实测决定是否交付 | 比较独立玻璃、单底板与相邻轮廓融合，以最多 8 项的逐对结果校验融合方案 | 比较遮挡、绘制顺序、命中、焦点及帧耗。超过分组能力、材质不相容或存在前后遮挡时验证独立绘制回退。见[C1 场景](liquid-glass-roadmap.zh-CN.md#c1)与[C4 决策](liquid-glass-roadmap.zh-CN.md#c4) |

## 验证记录

| 步骤 | 基线 | 结果 |
| --- | --- | --- |
| 01 · C0 | `probe.go labels` 在 1×、2× 下测得三个组件按住时字形差异均为 0 | `TestNavigationLabelsWithReduceTransparency` 覆盖按住、移出、取消和释放，共 12 组。按住时探针测得 1× 字形差异 304–314 像素，2× 为 811–828 像素 |
| 02 · C0 | `probe.go morph` 在深色高光下测得底边红通道 1× 为 161 → 110，2× 为 149 → 110 | 复用基础高光并对齐着色器坐标后，两种倍率均为 110 → 110。`TestMorphRimContinuityAtSeparation` 验证双向切换、两侧、底边及中心。`TestPopupReversesBeforeSettling` 验证焦点和关闭次数。macOS Gallery 在 960×680 的深色网格上验证了打开、回收途中重开、再次关闭 |
| 03 · C1 | Gallery 原有 Table 页可排序和过滤 | 新增 Data Browser。离屏测试覆盖同名 ID、缩窗、排序、空集、行菜单、右键、键盘、取消、确认、焦点归还及目标已删除。macOS Gallery 实窗确认删除美东记录后，另外两条同名记录和查询仍保留 |
| 04 · C1 | 验证 `ui.Toolbar` 可将 GoGlass 按钮的名称、禁用状态和动作送入原生“更多”菜单 | 新增 `toolbar` 并接入原型。测试 Tab、方向键、Home/End、动作分组、动态替换、960×680 / 780×600 溢出切换、搜索焦点、Esc 顺序与模拟输入法合成 |
| 05 · C1 | `probe.go rows` 的 5,000 行 Table 每帧构建 5,000 行 | `table.FixedRowHeight(40)` 接入数据浏览器。360 DIP 视口的基准构建 13 行，测试验证半行偏移和末尾不超过 16 行，并覆盖过滤缩短、原始索引、键盘跨视口聚焦以及展开和重排回退。单次离屏场景构建约 16.10 → 0.04 ms |
| 06 · C2 | `ui.Form` / `ui.Field` 可将标签与说明关联到带清除按钮的实际输入控件。原生 `Error` 将错误放入描述 | `form.New`、`Form.Section` 与 `Form.Field` 已接入 Gallery 的 Form Settings。测试覆盖必填标签、帮助和错误关联、窄窗换行、缩窗保留焦点、提交失败聚焦首个无效字段及对话框取消 |
| 07.1 · C2 单日日期选择器 | `ui.Calendar.Browse()` 可回放翻月和闰日选择，接口缺少日期上下限 | 新增有界日历网格，复用 `popover`，并修正弹层锚点。测试覆盖上下限禁用与键盘截断、指定时区、闰日、相同日期确认、Esc 焦点归还和隐藏后重建 |
| 07.2 · C2 区间联动 | Data Browser 的表格以服务名过滤 | 日期选择器写入筛选草稿，应用后同步刷新表格、按日折线图和时间轴。离屏测试覆盖结束日校验、两层 Esc、重复应用、春秋两次夏令时切换及仅移动时间轴游标。macOS Gallery 实窗在 Lens 皮肤应用 2024-02-29 至 2024-03-02 后，表格保留 5 条记录，图表与时间轴显示该区间 |
| Listbox 集合复用 | `probe.go rows` 的 5,000 项 Listbox 平均每帧 268,224 B、66 次分配 | 复测为 8,784 B、47 次，构建仍为 13 项。生命周期、过滤与键盘测试通过 |
| Lens 参数绑定 | `probe.go uniforms` 的 16 块 Lens 平均每帧 42,136 B、433 次分配 | 复测为 7,960 B、49 次。0、1、16、64 块首帧参数哈希一致。双 Recorder 交替绘制的动态角度、不同透明度回退和高对比宽色域参数序列一致 |
| 光学参数基线与共用计算 | Material 与 Morph 各自解析带宽、位移、模糊与色调，Morph 仍用 `map[string]any` 传参 | 新增 `liquid.ResolveOptics` 与 `Morph.ResolveOptics` 统一参数解析并记录限制原因；`Morph.paintShader` 切换至类型化 `morphShader.NewValues()`；Gallery Lighting 展示 Material 与即将分离 Morph(0.26) 的最终参数对照；`TestResolveOpticsBaseline` 与 `TestMorphRimContinuityAtSeparation` 通过 |
| Callout 光学复用 | `internal/callout` 重复维护色调表、光源向量与 Kage `regularTone`/`clearTone` | 提取独立无环内部包 `internal/optics`，由 `liquid` 与 `internal/callout` 共用色调曲线、基础高光、色散与 Kage 色调片段；保留 Callout 箭头法线、模糊与 Solid 填充，`internal/optics` 与 `internal/callout` 测试全部通过 |
| 抬升透镜绘制与运动 | `Tabs`、`Segmented` 与 `Sidebar` 各自维护几乎相同的坐标换算与 `ui.Overlay` 绘制逻辑 | 提取 `internal/lifted`（`PlacementOf`、`PaintOverlay`）供 `Tabs`、`Segmented` 与 `Sidebar` 共用。`PlacementOf` 在绘制阶段用三点采样还原平移、滚动、缩放、旋转与剪切的完整仿射，避免构建期读取上一帧坐标；`TestPlacementTracksTranslationScaleRotationAndShear`、`TestPlacementUsesPaintTimeCoordinates`、`TestPlacementFollowsScrollAndPartialClip`、`TestPlacementStaysAlignedWhileTransformAnimates` 与 `TestPaintOverlayPlacesLensUnderRotatedShearedHost` 验证映射、实际绘制位置与中心对齐，三包的 `TestLiftedLensCenterTracksLabelUnderAnimatedParentTransform` 逐帧比较镜片中心与文字中心。`TestLiftedInteractionMotionMatrix` 覆盖三者的 30 ms 短按、300 ms 长按、拖拽反转、取消、快速重复点击、键盘选择与 ReduceMotion 下的指针选择，以及 Segmented 的 Pending/Rejected；ReduceTransparency 的标签可见性由 `TestNavigationLabelsWithReduceTransparency` 覆盖 |
| 数据浏览器滚动边缘 | Data Browser 仅有单一表格样式，缺少滚动边缘与底板对照 | 在 Data Browser 增加 `No edge` / `Backdrop` / `Edge fade`（`glass.ScrollEdge` 透传层）三档切换；`TestDataBrowserScrollEdgeModes` 覆盖三档及减少透明度下的表头排序、首行点击与宽窄窗工具栏 |

各步都运行受影响的测试包。阶段收尾运行 `go test -mod=vendor ./... -count=1` 和 `go vet -mod=vendor ./...`。窗口场景和性能测量按[路线验收](liquid-glass-roadmap.zh-CN.md#acceptance)执行。
