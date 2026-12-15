# GoGlass 液态玻璃实现原理、组件设计与开发路线

2026-12-14 · Go 原生桌面组件库 · [项目说明](../../README.zh-CN.md) · [开发规范](../../COMPONENT_GUIDE.md) · [实验程序](probe.go)

**先修复导航按住时的文字遮挡和弹层脱离时的边缘亮度变化，再用数据浏览器验证第一批组件改进。** 首批建议只新建 `toolbar`。搜索、行菜单、详情和确认已有可复用的组件。长表格的主要成本来自构建不可见行，应该优先减少这部分工作。

本文合并两轮技术评审和组件补全计划。排期查第 1 节，开发查第 5–7 节，复测查第 8–9 节。截至最新核对，**C0–C2 与首批并行技术改进已完成**，C3 与 C4 仍处于规划阶段。

[路线与任务](#plan) · [实现原理](#rendering) · [框架对照](#references) · [实验结论](#evidence) · [架构设计](#design) · [用户场景](#scenarios) · [组件清单](#components) · [验收](#acceptance) · [复测与来源](#reproduce)

<a id="plan"></a>

## 1. 统一开发路线

制定路线时 `components/` 下有 **45 个包**；截至当前已新增 `toolbar`、`form`、`datepicker` 至 **48 个包**。按桌面用户能完成的任务划分阶段，**5 个候选新包**中已有 3 个在 C1–C2 落地，C3 的 2 个包待开发，C4 保留验证空间。实现状态与验证记录见[分步开发计划与验证记录](development-plan.zh-CN.md)。

| 阶段 | 状态 | 交付目标 | 候选新包 | 渲染与交互工作 | 阶段验收 |
| --- | --- | --- | --- | --- | --- |
| [C0 可读性](#c0) | ✅ 已完成 | 按住导航仍能读字，弹层脱离时亮度连续 | 无 | 固定像素用例，修正前景层级，统一基础高光 | 1×、2× 均能区分标签。纯色非连接区直边各通道差值 ≤ 2/255，中心不变 |
| [C1 数据浏览器](#c1) | ✅ 已完成 | 搜索、排序、查看详情、确认或取消行操作 | `toolbar`（✅） | 固定行高表格按视口构建，试验滚动边缘和分组工具栏 | 规定场景内 5,000 行每帧最多构建 16 行。缩窗与排序后仍操作正确记录 |
| [C2 表单与日期](#c2) | ✅ 已完成 | 编辑、校验、提交日期区间，联动趋势图 | `form`（✅）、`datepicker`（✅） | 统一焦点与错误呈现，回放选择和回弹 | 日期取消不写回，错误可定位，应用区间只通知一次 |
| [C3 高级输入](#c3) | ⬜ 待开始 | 搜索同名负责人，增删标签，编辑选区 | `combobox`、`tokenfield` | 统一候选层的定位、键盘、输入法和取消语义 | 同名项、乱序响应、外部拒绝、切换记录均不串状态 |
| [C4 按需扩展](#c4) | ⬜ 待评估 | 验证分栏、大纲、范围调节、停靠面板等需求 | 暂不立包 | 评估多体融合、背景共享与自适应质量 | 有复用场景和窗口实测证据后逐项决定，保留可靠回退 |

**可以并行的工作。** C0 的两个修复独立提交。C1 的业务原型可先用现有组件搭建。依赖抬升透镜或 Morph 的展示须通过对应回归。C2 的表单可独立开发，日期区间联动依赖筛选状态。C3 的标签输入复用单选候选逻辑。自动降档与多体融合不阻塞常规控件交付。

### 1.1 建议按顺序合并的九项改动

| 顺序 | 状态 | 范围 | 合并时应能证明 |
| --- | --- | --- | --- |
| 01 · C0 | ✅ 已完成 | [导航文字层级](#labels) | 按住、移出、取消、松开后，文字保持可见，底板与覆盖层使用同一判定 |
| 02 · C0 | ✅ 已完成 | [弹层高光](#morph) | 两条绘制路径通过固定几何测试，真实开合可反转 |
| 03 · C1 | ✅ 已完成 | [数据浏览器原型](#c1) | 重名、重排、删除、空结果和焦点归还均可用本地数据演示 |
| 04 · C1 | ✅ 已完成 | 工具栏与搜索 | 主按钮与溢出菜单共享动作，窄窗保留查询和焦点 |
| 05 · C1 | ✅ 已完成 | [表格固定行高模式](#rows) | 记录行回调次数，保留索引语义和复杂行回退 |
| 06 · C2 | ✅ 已完成 | 表单分区 | 设置页和对话框都能关联标签、错误与首个无效字段 |
| 07 · C2 | ✅ 已完成 | [日期选择](#c2) | 先完成单日选择，再验证两实例区间、时区与取消 |
| 08 · C3 | ⬜ 待开始 | [可编辑单选](#c3) | 选择按 ID 提交，输入法和迟到候选不覆盖选择 |
| 09 · C3 | ⬜ 待开始 | 多标签输入 | 去重、删除、换行、外部拒绝变更和焦点恢复均有测试 |

### 1.2 与组件并行的技术改进

| 时机 | 状态 | 独立改动 | 继续推进的条件 |
| --- | --- | --- | --- |
| C0 建立基线 | ✅ 已完成 | 记录最终光学参数，覆盖色散零值、负值和派生材质（`liquid.ResolveOptics` / `Morph.ResolveOptics` 与 Lighting 对照） | 视觉差异能定位到几何、采样或光照，兼容现有选项 |
| C0 后逐步迁移 | ✅ 已完成 | [共用材质计算与透镜运动](#design)：Material/Morph 共用参数解析、`internal/optics` 供 Callout 复用、`internal/lifted` 供 Tabs/Segmented/Sidebar 复用 | 每次只替换一段共享逻辑，组件的提交、拒绝和取消行为保持一致 |
| C1 表格基线完成后 | ✅ 已完成 | [Listbox 集合复用](#listbox)、[Lens 参数绑定](#uniforms)（含 Morph 类型化 `NewValues()`）分开提交 | 分配减少，生命周期、动态参数和画面无回归 |
| C1 原型建立后 | ✅ 已完成 | 数据浏览器滚动边缘对照（`No edge` / `Backdrop` / `Edge fade` 透传层） | 滚轮、排序、首行点击与减少透明度均通过 |
| 按实际用法排期 | ⬜ 待排期 | [Clear 凹面读取范围](#concave) | 先识别受影响材质，验证输出轮廓、裁剪和屏幕边界 |
| C1 收集数据，C4 决策 | ⬜ 待实测 | [真实窗口成本](#gpu)、手动质量对照、背景共享与融合 | 能说明收益和代价，超限时可退回独立绘制 |

**旧编号对照。** 渲染路线的 P0–P2 归入 C0 和后续独立改动，P3 对应 C1，P4 对应 C4。原实验报告里的 P0–P2 仅表示问题紧迫程度。后续排期统一使用 C0–C4。

<a id="rendering"></a>

## 2. 从组件到像素

GoGlass 以 Go 和 mygo 绘制桌面 UI。组件决定内容、状态与交互，材质处理轮廓内的背景与光照。界面使用设备无关像素（DIP）布局，1× 或 2× 表示设备像素与 DIP 的比例。下面先说明已有实现，第 5 节再列出拟议改动。

### 2.1 表面与光学

`Solid`、`Liquid`、`Lens` 表示组件期望的外观。Solid 常用 [face](../../internal/face/face.go) 组合底色、可选模糊、内侧高光和描边。Liquid 通常使用 mygo 的 `glass.Glass`。Lens 使用 [liquid.Material](../../liquid/liquid.go) 自绘光学效果。组件可以按状态切换画法，例如 [Slider](../../components/slider/slider.go) 的 Liquid 旋钮抬起时也用自研透镜。[Popup](../../components/popup/popup.go) 的三套外观共享融合几何。因此同一种皮肤的开销也会随控件状态变化。

以 Lens 为例，mygo 在绘制时可以读取此前已经合成的背景，采样结果取决于绘制顺序。

1. **确定轮廓。** [连续圆角距离场](../../internal/corner/kage.go)返回有符号距离 `d` 与外法线 `n`。距离判定像素在轮廓内外，法线决定折射和高光方向。布局与光学边缘使用 DIP，细边和抗锯齿通过 `pixelScale()` 换算到设备像素。
2. **确定采样点。** 普通 Regular 传入 7.33 DIP 的背景模糊，Clear 跳过这层模糊。设 `p` 相对镜片中心，`B` 为倒角带宽，`R` 为最大位移，`M` 为放大倍率，圆弧剖面的采样位置为下式。

   ```text
   u = clamp(max(-d, 0) / B, 0, 1)
   w = 1 - sqrt((2 - u) * u)
   q = p / M - n * R * w
   ```

   轮廓处位移最大，到倒角内缘衰减为零。`M > 1` 时中心区域仍有整体放大。将 [Liquidum 的 sag][sag] 中的归一化变量写成 `1 - u`，得到同一条曲线。比较两边观感时，应先核对尺寸上限、法线、采样层与色调。
3. **着色与轮廓光。** 当前 Lens 在开启色散时仅对折射带做五点采样，再做逐通道色调、饱和度、随亮度变化的染色和边缘光。自适应边缘会另外沿切线取样。这样的次序可以单独检验文字区、折射带和高光。
4. **处理回退。** `ReduceTransparency` 优先绘制不透明表面。未加速时默认走软件近似，`SoftwareLens: true` 可让离屏测试执行完整着色器。`ReduceMotion` 约束运动，`HighContrast` 增强轮廓，这些偏好应分别测试。

### 2.2 默认参数与最终值

| 位置 | 当前行为 | 设计影响 |
| --- | --- | --- |
| [Material.paintLens](../../liquid/liquid.go) | 普通面板在未指定时取 16 / 36 DIP，分别受短边 22% / 28% 上限约束，另有最小值。抬起镜片走独立分支 | 部分注释仍写 20 / 60。以 40 DIP 高的普通面板为例，默认实际为 8.8 / 11.2 DIP。参数面板应同时显示输入值与最终值 |
| [Slider.liftedKnobMaterial](../../components/slider/slider.go) → `LiftedLens` → `paintLens` | 满抬升时 Lens 旋钮设置 24% 高度的带宽和 26% 的位移，后面还有短边 18% / 22% 限制。放大倍率会相乘 | 若高度等于短边且未触及最小值，最终按 18% / 22% 画，倍率为 `1.08 × 1.06 ≈ 1.145`。单改组件端上限可能毫无效果 |
| [Material](../../liquid/liquid.go)、[Morph](../../liquid/morph.go)、[Callout](../../internal/callout/shader.go) | 普通 Material 的色散零值选择默认强度，负值关闭。Morph 的独立参数为零时关闭，且随融合程度衰减。Callout 单独限制参数并维护色调表 | 明确区分“使用默认值”“明确关闭”“融合额外色散”。先保留各入口兼容语义，再把基础参数解析集中到一处 |

值得特别检查 `LiftedLens` 对色散的最低强度约束。它会把传入的负值提升到随抬升量变化的正值。如果以后增加低成本档，应在解析出最终参数之后关闭额外采样，并覆盖派生材质的测试。

<a id="references"></a>

## 3. 两个参考框架的启发与取舍

参考版本为 [liquid_glass_widgets 1.29.0（LGW）][widgets] 和 [Liquidum 1.1.0][liquidum]。以下判断来自固定提交的源码、项目文档和维护者公开的测量记录。此次未在本地运行 Flutter 或 UIKit。

### 3.1 LGW 的组件组合与性能管理

- **按能力选择渲染方式。** [架构说明][arch]把高质量路径拆成几何场与光学合成，标准路径使用轻量着色器。[AdaptiveGlass][adaptive]还提供最小路径。[质量控制器][quality]预热后按时间窗口统计 P95，降档和恢复采用不同条件并限制切换频率。[霜面预算][frost]允许先减少昂贵的霜面效果。GoGlass 可以先测禁用色散、保留轮廓与中央清晰度的效果。两套渲染器成本不同，具体先关哪一项由实测决定。
- **共享背景有严格的绘制顺序条件。** [GlassBackdropGroup][group]使并排表面共享部分背景读取。后绘制的成员可能看不到先绘制的玻璃或夹在中间的内容。桌面工具栏可以试验共享，浮在标签文字之上的抬升透镜必须看到那些文字，不能并入底板。
- **分别处理背景和内容。** [IndicatorLensOptics][indicator]把标签内容与背景的位移分开。GoGlass 现有覆盖层会一起采到文字与背景。先用细字、图标和高对比网格检查边缘重影，只有读数确实受损时才考虑分层。表格数值可优先尝试最后绘制前景，避免额外离屏纹理。
- **复用可中断的浮层动画。** [Morph 控制器][morph]分开处理触发器、面板和收回阶段。[交互抑制][silence]防止按子控件时父容器也跟随。GoGlass 已有 [Card 子控件优先测试](../../components/card/card_test.go)，适合扩展到抽屉内拖动 Slider、菜单内点击 Toggle 等组合。

### 3.2 Liquidum 的光学复用与误差定位

- **从同一组样本分离问题。** [玻璃组测量][groupsample]区分内部、边缘、连接处和外侧阴影。[控件测量][controls]把静态像素与按压、拖拽逐帧读数分开。[菜单测量][menus]分别比较尺寸、行程与回弹。一个大面积相同的背景会稀释整图误差，尤其容易漏掉一像素的闪边。
- **统一镜片，保留控件语义。** [LensSeam][seam]负责静止胶囊与抬升透镜的绘制衔接，[LensLift][lift]区分抬升进度和尺寸增长，位置与拖拽形变仍交给控件。GoGlass 可以统一视觉计算，同时保留滑块点击轨道、键盘选项、分段异步确认等桌面行为。
- **将融合与采样分开决策。** [GlassGroup 渲染][render]按材质组织形状。[轮廓实验][groupsample]通过相邻法线的夹角调节融合强度，面对面的边更容易连接。对工具栏有价值。直接枚举全部形状对会增加像素计算量，已有两体液桥应继续使用约束明确的局部几何。
- **静止时无额外工作。** [FrameSampler][sampler]在已发生的绘制后限频采样，并保留最后一次变化。它服务于背景感知。GoGlass 当前边缘明暗可在着色器内取样，只有新增整栏前景自动明暗切换时才需要讨论区域采样和防抖。不要为了诊断持续唤醒静态窗口。

### 3.3 多个形状如何融合

[liquid_glass_widgets 的 sceneSDF][wsdf]扫一遍形状，只保留距离最近的两个，再按外法线方向加权。形状数为 N 时选择候选的成本为 O(N)。它在深度重叠区还会逐渐恢复各向同性融合。[Liquidum 的 groupAt][usdf]先求各自距离与法线，再检查同批内每一对可融合成员。8 个成员最多有 28 对。其 [RenderGlassGroup][ubatch]会分开处理 Regular 与 Clear，同类每 8 个一批。

**一个能区分算法的例子。** 在三个形状之外取一个点，距 A、B、C 边界分别为 1、1.5、2 DIP。A、B 的边平行且法线同向，C 面向它们。令融合宽度为 8 DIP。

- 仅保留 A、B 时，法线点积为 1，有效融合宽度为零，距离仍为 +1，采样点在玻璃外。
- 枚举形状对时，A、C 的法线点积为 −1，宽度取满。平滑最小距离为 `1 − (8 − |2 − 1|)² / (4 × 8) = −0.53125`，点进入玻璃内部。

这是根据两份源码得到的几何反例，未运行 Flutter 截图。它说明近邻策略在三体交会处可能漏掉本应连接的第三个形状。逐对策略则需要关注批次边界，例如第 8 与第 9 个面板在屏幕上相邻，却不在同一次融合计算中。

**对两边的改进建议。** 前者可只在第三近形状进入融合范围时追加候选，后者可在布局变化时按相邻关系划分组，减少无关形状对。两者都应测试交换输入顺序、三个等距圆、相邻胶囊与第 8/9 个成员交界。若相邻关系随拖动变化，要避免分组改变带来的轮廓跳变。

**GoGlass 的选择。** [Popup](../../components/popup/popup.go) 保留专用双体液桥。工具栏若需要多体融合，先做最多 8 项的逐对参考结果，再以该结果校验快路径。mygo 的 `plugins/glass/group.go` 只向着色器写入前 8 个矩形，不能指望它自动分批。分组要覆盖所有成员，且不改变焦点、命中和绘制顺序。

### 3.4 缓存、裁剪与画质

| 环节 | liquid_glass_widgets | Liquidum | 可验证的优化 |
| --- | --- | --- | --- |
| 几何 | [缓存几何贴图，连续变化时限制像素总量，停止后补画全分辨率][wcache] | [通过屏幕锚点跟踪本帧变换及裁剪][uanchor] | 缓存局部形状，另算窗口位置。仅背景改变时更新采样，不能缓存上一帧最终玻璃颜色 |
| 远离视口 | [跳过昂贵的几何和背景滤镜，但保留内容与跟踪][wcull] | [按移动区域、裁剪和模糊需求放置共享层][uanchor] | 区分少画像素、少构建节点和少做布局。[表格实验](#rows)说明三者成本不同 |
| 静止镜片 | [单个对称形状的深部可跳过四次距离场求值][wflat] | [完全不透明且未抬升的指示器直接画胶囊][urest] | 在明确完全不透明时跳过背景。半透明静止面板仍需响应背景滚动 |
| 动态文字 | [按区域投票、考虑半透明合成并用双阈值稳定结果][wcontrast] | [按系统明暗模式分别设进入与退出阈值][ucontrast] | 优先用已知背景与局部遮罩保字。照片上分别比较整栏、分区和固定前景三种方案 |

对于 LGW，最值得跟踪的是动画结束时是否恢复细边精度、复杂形状的分支是否影响普通按钮，以及嵌套浮层的实际开销。[公开问题 #650][wissue] 报告了菜单嵌套在抽屉顶部时的卡顿，成因尚未证实。对于 Liquidum，建议把动态标签、跨批次连接和拖拽中的内容稳定性单独列为测试项。[公开建议 #11][uissue] 描述了拖动面板时希望只拉伸玻璃、保持文字稳定的场景。

这种分层对 GoGlass 尤其重要。已有 [Card](../../components/card/card_test.go) 明确测试按压增长携带标题，不能全局禁止内容变换。可将“只变玻璃”的行为优先用于 Drawer 和 Popup，拖动手柄时允许外壳形变，滚动正文时只滚动内容。

[liquid_glass_widgets 性能页][wperf]的主表比较 1.24.0 与 1.25.0，统计列使用 16 ms 门槛，不能据此断言当前 1.29.0 在 120 Hz 的 8.33 ms 预算内没有慢帧。[Liquidum 的 Android 数据][uperf]按设备列出超预算比例，场景和硬件也不同。两者都适合借鉴实验场景。比较时必须统一目标刷新率、窗口像素数、可见面积、热身时长与布局复杂度。

### 3.5 从框架组件到桌面任务

按用户操作对照 [LGW 组件目录][w] 和 [Liquidum 组件目录][u]。同一个交互可能由多个控件组成。主题作用域、页面容器和控件变体不单独计数。“未单列”仅指所查版本的公开目录。

| 能力 | LGW | Liquidum | GoGlass 取舍 |
| --- | --- | --- | --- |
| 工具栏与页面 | [GlassToolbar][wt]、GlassAppBar、GlassPage | [GlassPage.toolbar][up]、GlassBarItem | C1 新建 `toolbar` 负责动作分组、键盘和溢出。页面由现有导航与布局组合 |
| 搜索 | [GlassSearchBar][ws] 有输入、提交和取消 | 搜索标签与页面搜索入口 | C1 增强 `input`。过滤数据与 `command` 执行命令保持独立 |
| 表单与分区 | [GlassFormField][wf]、[GlassGroupedSection][wg] | showGlassAlert 可承载输入 | C2 新建 `form` 管理字段标签、说明、错误关联和布局，校验规则留给调用方 |
| 日期 | [GlassDatePicker][wd] 有紧凑、日历、滚轮和多日期变体 | [GlassDatePicker][ud] 从紧凑入口展开 | C2 先做单日选择，两个字段组成日期区间。`timebar` 保持浏览职责 |
| 选择与录入 | GlassPicker、GlassTextField | 目录未单列可编辑组合框 | 有限枚举沿用 `dropdown`。C3 的可编辑单选、标签输入来自桌面需求 |
| 常用操作 | [GlassButtonGroup][wb]、GlassPullDownButton、GlassToggle.button | GlassButton 可带菜单 | 先组合 `button` 和 `menu`。互斥选择用 `segmented`，单次命令不保留选中态 |
| 编辑菜单 | [GlassEditMenu][we]、GlassContextMenu | [GlassEditMenu][ue] 使用选区锚点，另有上下文菜单 | C1 验证行菜单。C3 给 `input`、`textarea` 增加选区动作，共用 `contextmenu` |
| 列表编辑 | [GlassReorderableList][wl]、GlassSwipeActions、GlassEditScope | 长按目标可打开上下文菜单 | 桌面以显式行按钮、右键、键盘和批选为入口，沿用 `table` 与 `listbox` |
| 标签与滚动边缘 | GlassTabBar、[GlassScrollEdgeEffect][wr] | GlassTabScaffold、GlassPage 的滚动边缘 | `tabs` 与 `sidebar` 配滚动内容，先在 Gallery 验证贴边层不拦截输入 |
| 对话与面板 | GlassModalSheet、GlassDialog、GlassPopover、GlassMorphTrigger | [showGlassSheet][us] 有分档停靠，另有 Alert、ActionSheet、Popover | 轻操作用菜单，确认用 `dialog`，详情用 `drawer`，提示用 `bubble`。分档停靠进入 C4 |
| 反馈与状态 | GlassProgressIndicator、GlassToast、GlassDisclosureGroup | 警告与动作选择 | 复用 `progress`、`toast`、`alert`、`accordion`。加载、空、错误统一出示例 |
| 材质和环境 | GlassBackdropGroup、AdaptiveGlass、GlassAccessibilityScope | GlassGroup、GlassBackdrop、GlassBrightness | 交给 `theme`、`liquid` 和系统偏好处理。共享采样与轮廓融合分别测试，不计入组件数 |

<a id="evidence"></a>

## 4. 可复现实验与判断依据

**测量边界。** 图像来自软件渲染。`ui.NewRecorder` 记录场景构建、布局和绘制命令，不包含 GPU 呈现。表格和参数绑定的计时取原实验三轮 `ns/op` 的中位数。临时变体用 Go `-overlay` 验证，未合入产品代码。第 9 节列出环境、复测命令和最新复核记录。

<a id="labels"></a>

### 4.1 减少透明度时，导航文字为何消失

在系统开启 `ReduceTransparency`，保留动效时，对 Lens 标签按住 300 ms。下图均由基线版本的 `ui.NewTesterWith` 在 2× 下绘制，选中项是 Overview。

| 基线 | 仅在实验中将不透明面板保留在文字下方 |
| --- | --- |
| ![按住时第一项的文字完全被白色覆盖层遮挡](pressed.png) | ![临时变体中第一项 Overview 保持可见](underlay.png) |

为了避免依赖字体颜色阈值，另做同布局两次绘制，只替换选中项文字 `0000` 与 `8888`，统计两张图中 RGB 不同的像素数。若为 0，两种标签在该帧完全无法从画面区分。

| 组件 · 1× | 静止 | 按住 | 松开 1 秒后 | 临时变体按住 |
| --- | ---: | ---: | ---: | ---: |
| [Tabs](../../components/tabs/tabs.go) | 280 | **0** | 280 | 316 |
| [Segmented](../../components/segmented/segmented.go) | 280 | **0** | 280 | 316 |
| [Sidebar](../../components/sidebar/sidebar.go) | 304 | **0** | 304 | 304 |

2× 下三个组件按住时同样为 0，临时变体分别为 828、828、813。同时启用 `ReduceMotion` 时，原实现按住仍能区分文字。这里的计数用于检测遮挡，数值变大不代表可读性更好。

**原因与修法。** 三个组件在抬升阶段跳过底板，然后用 `ui.Overlay` 覆盖已绘制的标签。[Material.paintOpaque](../../liquid/liquid.go) 依照减少透明度偏好填满整个镜片。`PassThrough` 允许鼠标穿透，不能让文字穿透。临时变体同时在创建覆盖层与判定 `lifted` 的两个条件中排除减少透明度模式。三包已有测试通过。正式实现应让两处共享判定，保持原底板，并为减少透明度单独设计清晰选中色。还需检查键盘焦点、深色、高对比、图标和异步 Pending。

**为什么这应先于动态文字调色。** 即便前景为纯黑，最终绘制的不透明层依然会遮住它。先保证文字确实被绘制到可见层，再讨论明暗阈值。对动态照片，建议固定同一条工具栏滑过白底、暗底与明暗各半的背景，分别统计标签区域对比度、每秒切换次数和停滚后多余帧数。避免把自身标签和阴影采回背景，造成反复切换。

<a id="morph"></a>

### 4.2 弹层脱离时的高光差异

[`Morph.Paint`](../../liquid/morph.go)在无需再绘制锚点时转交给 `Material.PaintMaterial`。设锚点与面板不重叠，`ExcludeAnchor=true`，将 `Merge` 从 0.26 改到 0.24 DIP，正好跨过 0.25 的判断。固定其他输入，采样远离上方锚点的下边正中和面板中心。使用 [Popup 的 Lens 参数](../../components/popup/popup.go)、纯色背景及 `ui.NewTester` 完整软件着色器。下表为 8 位红通道值，箭头方向为融合路径到独立路径。

| 主题 | 高光 | 1× 底边 | 2× 底边 | 两种倍率的中心 |
| --- | --- | ---: | ---: | ---: |
| 浅色 | 开 | 171 → 170 | 163 → 170 | 88 → 88 |
| 深色 | 开 | **161 → 110** | **149 → 110** | 41 → 41 |
| 浅色 | 关 | 88 → 88 | 88 → 88 | 88 → 88 |
| 深色 | 关 | 41 → 41 | 41 → 41 | 41 → 41 |

**高光造成了这组输入下的边缘亮度差。** 深色时 Morph 使用的高光和侧影系数为 0.62 / 0.36，独立面板为 0.36 / 0.24。两边的边缘衰减函数也不同。关闭高光后差异消失，说明应先对齐这两处，再排查位移、色散和模糊。实验没有模拟真实弹层运动，也没有测量 GPU 上的可见闪烁频率。

**改动范围。** 建议在 [morph_test.go](../../liquid/morph_test.go) 增加固定几何的路径切换测试，先复现再修复。让两条路径共享基础高光系数和边缘衰减，液桥额外光照局限到连接区域并随分离淡出。保留完全分离时委托单面板的优化。初始验收目标为纯色背景下非连接区直边每个 RGB 通道差值 ≤ 2/255，中心不变。之后单独测网格背景、四角和连接区，避免用全图平均值掩盖局部错误。

<a id="rows"></a>

### 4.3 长表格的构建成本

固定单列、稳定 ID、每行一个文本、960 × 680 窗口、最大高度 360 DIP，预热 5 帧。`ui.NewRecorder` 每次请求一个新场景。两个控件功能不同，Listbox 用于展示按视口构建的成本曲线，不能当作 Table 优化后的预期耗时。

| 行数 | Table 构建回调 | Table 每次耗时 | Listbox 构建回调 | Listbox 每次耗时 |
| ---: | ---: | ---: | ---: | ---: |
| 100 | 100 | 0.117 ms | 13 | 0.033 ms |
| 1,000 | 1,000 | 1.230 ms | 13 | 0.070 ms |
| 5,000 | 5,000 | **15.602 ms** | 13 | 0.259 ms |

[Table](../../components/table/table.go) 中 `visible` 表示通过筛选的行。`MaxHeight` 只限制滚动区域，`buildBody` 仍遍历全部结果。这里三种规模最后都只记录了 33 条场景绘制操作，但构建回调数随数据量上升。5,000 行已经接近 60 Hz 的 16.67 ms 整帧预算。即使关闭全部色散，这部分工作仍会存在。

**建议分两次交付，C1 先做第一步。**

1. 固定行高、无展开、无重排时，参考 [Listbox.visibleRowWindow](../../components/listbox/listbox.go) 计算起止行，用上下占位保留滚动高度。以稳定 ID 管理焦点和选择，跨视口键盘移动先滚入再聚焦。全选、过滤、回调继续使用完整数据语义。`MinHeight` 允许自定义内容撑高，不能据此假定所有行等高。
2. 可变高度再按 ID 缓存实测高度，使用累积高度查找首行。拖拽时保留源行与目标占位，核对跨视口排序、滚动锚点及辅助功能读取。未完成验证时保留原路径。

<a id="listbox"></a>

### 4.4 Listbox 的临时集合与状态清理

`pruneSeenIDs` 每帧创建完整的临时 ID 集合，删除旧项后再判断是否缩容。此时旧集合已经是当前集合的子集，`len(current) < len(st.seenIDs)/2` 不会成立。另有一次全量过滤扫描，即使过滤条件为空也构建索引切片。

5,000 项的临时变体保留集合语义，先记录旧长度，清空原 map 后按索引遍历并重新填入，清空数据时置空，骤减时按旧长度判断并收缩。每次场景构建由 **0.259 ms 降到 0.102 ms**，分配量由 **268,224 B 降到 49,744 B**，Listbox 测试通过。仍有 O(N) 工作。直接跳过维护的对照版本未通过[生命周期测试](../../components/listbox/lifecycle_test.go)，不采用。若再引入数据版本号，需覆盖同长度原地重排与删除，不能只比较长度或切片地址。

<a id="concave"></a>

### 4.5 Clear 凹面折射的背景读取范围

[Liquidum 的 warpSourceBy][uwarp] 和 [liquid_glass_widgets 的双层透镜][windicator] 都区分向内与向外采样。向外看得多远，取决于渲染器实际提供的背景区域。

[当前 Lens](../../liquid/liquid.go) 的 `BezelConcave` 把圆弧位移反向并乘 0.72。mygo v0.10.0 的 `internal/scene/effect.go` 在模糊为零时只在矩形之外多取 **1 个设备像素**，`internal/shader/bridge.go` 对越界双线性采样钳制到纹理边缘。画面中存在的内容，着色器未必读得到。

**实验。** Clear 面板左边界为 x=40 DIP，带宽 12，位移 16，关闭色散与高光。1× 第一个像素中心位于 x=40.5，按公式应向外约 8.23 DIP，读到 x≈32.27。只改变红条位置，读面板左边中央最靠外一个像素的红通道。

| 背景 | 当前凹面 1× / 2× | 临时外扩 12 DIP 后 1× / 2× | 凸面控制组 1× / 2× |
| --- | ---: | ---: | ---: |
| 纯灰 | 57 / 57 | 57 / 57 | 57 / 57 |
| 远端红条 x ∈ [20, 36) | 57 / 57 | **251 / 251** | 57 / 57 |
| 紧邻红条 x ∈ [39, 40) | **251 / 251** | 57 / 57 | 57 / 57 |

临时实验只对这组圆角样本扩大绘制矩形、校正局部坐标与采样原点。生产方案要分开描述**输出轮廓**与**背景读取范围**。优先为需要外侧信息的路径增加按需留边，覆盖位移、色散最外采样点和插值余量，同时考虑缩放、窗口边界与裁剪。单纯修改 `shader.Options.MaxSampleOffset` 无法改变普通 `Shader.Draw` 的读取范围，该字段供内容 Effect 使用。若由组件自行扩框，应明确将轮廓外的像素清零，特别测试零圆角矩形。固定加 12 DIP 只用于诊断。

反例也有限定。这里验证的是零模糊 Clear 凹面，不能推断所有 Regular 轨道都受影响。应先审查实际使用该组合的组件和自定义材质，再决定是否向 mygo 提出独立采样边界 API。

<a id="uniforms"></a>

### 4.6 Lens 的着色器参数分配

[Liquidum 的 UniformLayout][uuniform] 把按名称查询着色器参数的位置移到首次使用。[goglass 的 paintLens](../../liquid/liquid.go) 当前每次构造 30 个字段的 `map[string]any`。mygo 的 `ui/shader/values.go` 已提供 `Shader.Uniform`、`NewValues` 与类型化写入。实验预查 30 个句柄，每次绘制单独创建 Values，用 Float、Vec2、Vec4 与 Color 写入。这样没有跨窗口共享可变值的问题。

固定 1920 × 1200 设备像素、2×、每块 108 × 60 DIP，用 `SoftwareLens: true` 让 Recorder 记录完整 Lens 指令。每帧改变光线角度。以下为整个样本场景单次构建值，未扣空场景。

| 面板数 | 当前 → 变体耗时 | 每帧分配字节 | 每帧分配次数 |
| ---: | ---: | ---: | ---: |
| 0 | 0.617 → 0.623 µs | 24 → 24 | 1 → 1 |
| 1 | 2.343 → 1.046 µs | 2,656 → 520 | 28 → 4 |
| 16 | 27.500 → 7.249 µs | 42,136 → 7,960 | 433 → 49 |
| 64 | 108.496 → 26.935 µs | 168,473 → 31,768 | 1,729 → 193 |

四种规模首帧的参数字序列哈希一致，临时变体通过 `liquid` 包测试。16 块每次减少约 81% 的分配字节，但绝对时间仅节省 **0.020 ms**。适合独立提交，不能把它换算成 GPU 帧率增长。推广到 Morph、Callout 前还要比较动态角度、宽色域、不同透明度及多个窗口同时绘制。

<a id="design"></a>

## 5. 材质、交互与质量控制设计

以下均为提案。保持 [组件规范](../../COMPONENT_GUIDE.md) 中现有的 Functional Options 和各组件的 `LiquidWith` 入口。新增能力先在内部或 Gallery 验证，避免把调试参数扩散到每一个组件。

### 5.1 共用光学计算，保留独立几何

```text
组件外观 + 表面用途 + 尺寸 + 系统偏好 + 质量档
                     ↓
         解析最终带宽、位移、模糊、色调和光照
                     ↓
   ┌─────────────────┼─────────────────┐
普通面板距离场     锚点与面板液桥       带箭头的气泡
   └─────────────────┼─────────────────┘
                     ↓
          采样、染色、边缘光、抗锯齿
```

- 第一步在 `liquid` 包内让 Material 与 Morph 共用参数计算和 Kage 高光片段。以 [corner.KageShapeField](../../internal/corner/kage.go) 的源码拼接方式为参考。Morph 的桥颈、根部、锚点遮罩和颜色插值保持独立。
- 第二步提取不依赖 `liquid` 的内部数学和着色器片段，供 `internal/callout` 调用，避免循环导入。Callout 可以保留专用的箭头法线、较强模糊与尺寸上限。只共享相同语义的部分。
- 扩展 [Gallery 的 Lighting 页](../../examples/gallery/lighting.go)，左右对照普通面板与即将分离的面板，显示请求值、最终值和限制原因。加入固定光源、斜向条纹、黑白分界与明暗背景切换。沿用 [shots.go](../../examples/gallery/shots.go) 的场景定义，数值比较直接读 RGBA 或无损 PNG，展示用 JPEG 不参与像素断言。

### 5.2 业务值与镜片运动分开管理

优先从 [Tabs](../../components/tabs/tabs.go) 和 [Segmented](../../components/segmented/segmented.go) 两份相近的 `paintLiftedLens` 开始，抽出窗口坐标换算、透传覆盖层、镜片绘制和阴影。保留已有 [motion](../../internal/motion/motion.go) 与 [follow](../../internal/follow/follow.go) 的弹簧和拖动能力。使用 `ui.Local` 按元素保存状态。

| 场景 | 共用的视觉响应 | 组件继续负责 |
| --- | --- | --- |
| Tabs、Sidebar、Segmented | 静止 → 抬起 → 跟随 → 回落，反向时从当前可见位置继续 | 贴边圆角、禁用项、键盘焦点、选中项。Segmented 的 Pending 仅作预览，Rejected 回到真实选择 |
| Slider、Toggle | 分离透明度、抬升、伸缩、位置，短按也有反馈 | [Slider](../../components/slider/slider.go) 保留步进与轨道点击，[Toggle](../../components/toggle/toggle.go) 保留拖动阈值、取消和松手提交 |
| Popup、菜单、气泡 | 共享时间进度、触发器回弹与内容显隐的测试方法 | 保留各自的定位、防越界、焦点归还与关闭条件。内容未就绪时保持输入与辅助技术状态一致 |

验证时同时回放 30 ms 短按、300 ms 长按、拖动反转、快速重复点击与取消。键盘切换只移动选择和焦点，禁用项不触发回调。打开减少动态效果后跳过形变，保留明确的选中反馈。减少透明度下，文字上方的透镜覆盖层应隐藏或移到文字下方，防止不透明回退遮住标签。

### 5.3 先手动比较三个质量档

| 候选策略 | 对自带 Lens 的处理 | 适用场景 |
| --- | --- | --- |
| 完整 | 保留现有折射、色散、边缘光和调用者选择 | 单个焦点控件、视觉对照 |
| 精简 | 先关闭多点色散，保留单次位移和可读轮廓。若模糊占主要成本，再试缩小范围 | 密集工具栏、滚动列表 |
| 基础 | 复用轻量绘制路径，保留焦点与状态。按实测决定是否仍使用模糊 | 软件渲染或持续超预算的窗口 |

先只做手动 A/B。自定义材质保持调用方意图，系统偏好始终有效。运行时自动切换需有可信的窗口帧耗时来源，当前日志可用于离线诊断。避免用两次 `Now()` 的间隔估算 GPU 耗时，避免反向解析日志来控制生产渲染。若未来能获得可靠统计，按窗口独立预热、连续超预算才降档、恢复更慢、切换后冷却。拖动与弹层开合期间锁定档位，空闲时停止采样。

<a id="scenarios"></a>

## 6. 分阶段场景与交互规则

<a id="c0"></a>

### C0 可读性回归（✅ 已完成）

- [按住文字消失](#labels)。开启减少透明度，保留动效，在 Lens 的 `tabs`、`segmented`、`sidebar` 分别按住 300 ms。比较等宽文字 `0000` 和 `8888` 的前景区域，1×、2× 下均应保留字形差异。再测释放和取消后的残影。仅检查无障碍树无法发现像素遮挡。
- [弹层脱离闪边](#morph)。沿用固定几何和深色背景，回放 Merge 从 0.26 到 0.24 及反向。纯色背景上非桥颈直边各 RGB 通道差值先以 ≤ 2/255 为目标，中心保持不变，实际窗口再测中途反转和连续开关。

<a id="c1"></a>

### C1 数据浏览器（✅ 已完成）

**第一条验收路径**　输入服务名筛选 → 排序 → 选择一行 → 打开详情 → 从行菜单请求移除 → 取消后再确认 → 焦点回到下一条可见记录。数据只用 Gallery 本地样例。让同一记录同时有行按钮、右键和键盘入口，三者共用一个按业务 ID 定位的处理函数。

| 工作项 | 做法 | 必测边界 |
| --- | --- | --- |
| C1.1 搜索 | 在 [input](../../components/input/input.go) 组合图标、清空、`OnChange` 和 `OnSubmit`。验证需要统一 Esc 行为后再加 `input.NewSearch` | 输入法选字期间不提交。Esc 先交给输入法或顶层浮层，再清空查询，空查询才退出搜索。清空一次只通知一次 |
| C1.2 工具栏 | 验证 `ui.Toolbar` 对 GoGlass 按钮的焦点、名称与溢出行为。动作给稳定 ID、可访问名称和禁用状态。搜索框留在同一行的独立焦点区域 | Tab 一次进入动作组，方向键及 Home/End 导航。缩窄后动作在主栏和“更多”中只出现一次，纯图标项有名称，禁用项不可执行 |
| C1.3 长表格 | [table](../../components/table/table.go) 增加显式固定行高模式，先过滤得到原始行索引，再按滚动位置截取可见段。保留前后占位高度，确保滚动条总长度正确 | 单列 5,000 行、360 DIP 数据视口、40 DIP 行高、上下各预留 3 行，无额外焦点或拖拽行时每帧最多构建 16 行。空集、尾部、半行偏移、过滤后缩短均覆盖 |
| C1.4 行操作 | [menu](../../components/menu/menu.go) 作显式入口，[contextmenu](../../components/contextmenu/contextmenu.go) 接右键和子菜单，详情用 `drawer`，移除用 `dialog`，结果用 `toast` | Esc 每次只关闭最上层。菜单目标滚出视口时关闭。确认前按 ID 重新解析目标，目标已删除时禁止作用于同位置的新行 |
| C1.5 滚动边缘 | 为同一页面提供无效果、单底板、贴边渐隐三种配置。文字在效果层上方，装饰层透传指针 | 鼠标滚轮、表头排序、列宽拖动、首行点击均有效。开启减少透明度后保留清晰边界 |

**兼容边界。** 现有 `table.MaxHeight` 限制高度，仍会构建全部行。`Selected`、`Checked` 和行回调继续使用传入数据的原始索引。跨排序和数据替换时，示例用 `Row.ID` 恢复选择并重新映射索引。展开详情、可变高度、自定义内容无法保证行高或跨视口拖动时先沿用完整路径。不要把视口索引传给业务回调。

**验收口径。** [单列表格实验](#rows)的 16 行目标来自 `ceil(360/40) + 1 + 2×3`，只约束行构建。过滤、排序、布局和 GPU 呈现各自计量。若 `ui.Toolbar` 的溢出对自定义按钮丢失名称或动作，先保留明确的“更多”菜单，避免交付不可操作的图标。

**Gallery 对照。** 先在长表格上方用 `glass.ScrollEdge` 比较软渐隐与硬模糊。动作组比较独立表面、单底板和相邻轮廓融合。超过 8 项、材质不相容或前后遮挡时回退独立绘制。另以 `popup` 演示行操作，回放滚动、Esc、快速反转和重复打开，保留普通菜单入口。

<a id="c2"></a>

### C2 日期与表单（✅ 已完成）

**第二条验收路径**　在数据浏览器打开筛选面板 → 选择跨月区间 → 故意让结束日早于开始日 → 回到出错字段修正 → 应用后图表与 [timebar](../../components/timebar/timebar.go) 一起更新 → 再次打开修改并取消。

1. **字段容器。** 先用 `ui.Form`、`ui.Field` 验证标签与真实输入控件的关联，再用 `form` 统一字段间距、说明、必填提示和错误。宽窗口左右排布，窄窗口上下排布。错误出现时保留输入焦点，提交失败聚焦首个错误字段。已有 `input.Invalid` 等选项继续控制输入框自身的错误外观。
2. **紧凑日期选择器。** `ui.Calendar` 已用于验证翻月和键盘行为。[`datepicker`](../../components/datepicker/datepicker.go) 使用可禁用超界日期的日历网格，复用 [popover](../../components/popover/popover.go)。方向键换日，翻月保留可用日期，Enter 确认，Esc 取消并归还焦点。日期输入解析、时间滚轮、多选日历分别评估。
3. **两层草稿。** 打开日历时复制字段值，确认只写回筛选面板的草稿。点击“应用”才更新业务区间。内层 Esc 撤销本次选日，外层 Esc 丢弃整份筛选草稿。重绘、翻月和图表悬停都不得触发提交。
4. **时间语义。** 用调用方指定时区的年月日比较，首尾日期均包含。若数据查询需要半开区间，使用本地结束日的下一日零点。跨日计算用 `AddDate(0, 0, 1)`，测试闰年、月末和夏令时切换。时间轴只移动当前游标，游标越界时按区间边界收敛，不回写日期选择器。

<a id="c3"></a>

### C3 高级输入（⬜ 待开始）

**第三条验收路径**　在设置页搜索两个同名负责人，选择其中一个，给记录加两个标签，再用键盘删除一个。切换记录后返回，已提交的 ID 保持正确，前一次的临时查询和候选列表已清空。

| 用户意图 | 首选入口 | 状态与事件 |
| --- | --- | --- |
| 从已知枚举选一项 | 已有 `dropdown.Searchable` | 搜索只过滤菜单，关闭后保留原选择 |
| 查找当前页记录 | C1 搜索输入 | 查询变化用于过滤，Enter 提交与实时变化分开 |
| 从候选项确定唯一负责人 | 新建 `combobox` | 查询文本、键盘高亮项、已选 ID 分开。编辑期间保留上次已提交值，取消恢复显示名。只允许明确选择候选后提交 |
| 为一条记录添加多个标签 | 新建 `tokenfield` | 已选 ID 有序且去重，草稿单独保存。空输入第一次退格选中最后一项，再按一次删除。输入法合成期间不截获退格或回车 |
| 执行操作 | 已有 `command` | 选择命令后执行一次，退出后恢复上一个焦点 |

候选查询由调用方管理。用请求序号丢弃迟到结果，分别展示加载、空集和错误。`combobox` 先试 `ui.ComboboxBase`，在构建候选后读取 `Chosen()`，用稳定 ID 找显示名。`tokenfield` 先验证 `ui.TokenField` 的字符串模型能否区分同名项。无法区分时复用候选逻辑与可关闭的 `badge`，保留 ID 和显示文本两列。

编辑选区时，参考 [LGW][we] 和 [Liquidum][ue] 的锚点。先验证 mygo 能否读取选区矩形、调用已有编辑指令并维护撤销栈。只读字段允许复制，密码字段禁用复制和剪切。若位置或命令接口不足，保留原生编辑行为，避免同时弹出两层菜单。

<a id="c4"></a>

### C4 满足条件再扩展（⬜ 待评估）

| 需求信号 | 先验证的组合 | 升级条件 |
| --- | --- | --- |
| 两个页面都需要主操作与备选动作 | `button` + `menu`，比较 `ui.SplitButton` | 两个点击区和键盘分工稳定后，考虑 `button.NewSplit` |
| 需要同时调节数值上下限 | `ui.RangeSlider` 配合两个 `stepper` | 两个滑块可独立聚焦，重合、交叉和步长有确定规则后，考虑 `slider.NewRange` |
| 设置页需要选择强调色 | `ui.ColorPicker` 放入 `popover` | 预览、确认、取消和透明度在多处复用后，评估 `colorpicker` |
| 需要多级资源树与可拖动分栏 | `ui.TreeBase` 或 `ui.Outline` 配 `ui.Split` | 大量节点折叠和键盘调整通过测试，且导航侧栏不足以表达数据层级时，分别评估 `tree`、`splitview` |
| 需要半高预览或多个停靠高度 | 先用 `drawer` 与 `dialog` 对照 [Liquidum 面板][us] | 有真实窗口需要保留背景操作、分档拖动和滚动交接时再设计 `sheet` |
| 多组相邻动作需要液态融合 | 同一工具栏做独立绘制、单底板、轮廓融合对照 | 验证遮挡、命中、减少透明度和实际窗口帧耗。超出当前分组能力时回退独立绘制 |

暂缓移动端滚轮、滑动删除、长按放大镜和全屏封面。若增加触屏目标，先收集鼠标和键盘无法覆盖的操作，再单独排期。

<a id="components"></a>

## 7. 组件接口与覆盖清单

<a id="api"></a>

### 7.1 五个候选新包的最小接口

以下为评审草案，省略返回类型与包内类型定义。每个包遵循 [组件开发规范](../../COMPONENT_GUIDE.md)。先用 Gallery 检验业务调用，再确定导出名称。mygo 的现成控件用于验证行为，逐项检查能否换肤、能否正确暴露无障碍信息。

| 包与建议入口 | 状态 | 调用方持有 | 组件临时持有 | 首版明确排除 |
| --- | --- | --- | --- | --- |
| `toolbar.New(c, actions, opts...)` | ✅ 已实现 | 动作 ID、名称、图标、可用状态、执行回调 | 焦点和溢出菜单 | 页面路由、可编辑输入、任意控件自动转菜单 |
| `form.New(c, build, opts...)`、`Form.Section` 与 `Form.Field` | ✅ 已实现 | 值、错误、字段 ID、校验和提交 | 布局、字段关联、聚焦目标 | 数据绑定框架、网络请求、给每行叠加玻璃 |
| `datepicker.New(c, &day, opts...)` | ✅ 已实现 | `time.Time`、时区、日期上下界、变更回调 | 可见月份、当前焦点日、未确认日期 | 内置区间状态机、时间和多日选择 |
| `combobox.New(c, &query, selectedID, items, opts...)` | ⬜ 规划中 | 输入文本、已选 ID、候选与选择回调 | 高亮 ID、展开和滚动位置 | 请求调度、自动把任意文本存成业务 ID |
| `tokenfield.New(c, &draft, selected, suggestions, opts...)` | ⬜ 规划中 | 草稿、选中项、候选项、变更回调 | 标签焦点、预删除状态、候选层 | 任意富文本、拖动排序、服务端同步 |

`toolbar` 的动作回调要在按钮和溢出菜单间共用。`datepicker` 只在确认且日期改变时写回并通知一次。`combobox`、`tokenfield` 对选择结果采用受控回调，调用方未接受时界面保持旧选择。数组型变更回调返回新切片，不原地改写传入的选择。动态列表用稳定 ID，重排后按 ID 恢复状态。

<a id="inventory"></a>

### 7.2 现有 45 个包的补全清单

每包只归入一个主要验收场景。下表列出要补的行为或回归测试。已经具备的能力优先补测试，避免重复实现。C4 行只做需求储备。

| 批次 | 现有包 | 建议增量或验收用例 |
| --- | --- | --- |
| C0（✅） | `tabs`、`segmented`、`sidebar` | 文字遮挡回归。按住后移出、取消、异步拒绝、等长重排时选中项与文字一致 |
| C0（✅） | `popup` | 同一锚点反复开合及半途反转，检查高光、轮廓、焦点和关闭次数 |
| C1 | `button`、`menu`、`command` | 让同一命令从主按钮、溢出菜单、命令面板进入，禁用和加载状态一致。快捷键提示与实际绑定分别校验 |
| C1 | `input`、`table`、`listbox` | 统一清空与无结果行为。表格按视口构建，列表继续验证过滤后状态回收，分别记录回调数和内存分配 |
| C1 | `contextmenu`、`popover`、`bubble` | 四边避让、嵌套 Esc、窗口缩放、锚点移除。可操作气泡与纯说明分别测试焦点 |
| C1 | `dialog`、`drawer`、`toast` | 详情抽屉内打开确认框，关闭顺序正确。成功消息只出现一次，旧消息不能误操作新记录 |
| C1 | `empty`、`skeleton`、`alert`、`progress` | 加载、无数据、过滤无结果、失败重试四态可区分，切页后停止不可见动画 |
| C1 | `pagination`、`breadcrumb` | 过滤后页号不越界，键盘可到达省略的路径，返回列表恢复查询和滚动位置 |
| C1 | `diagnostics`、`sitecheck` | 用模拟数据展示刷新、超时、恢复与详情，过期结果不能覆盖新状态 |
| C2 | `card`、`separator`、`accordion` | 表单分区共用底板，长标题和多行错误不裁切。提交失败先展开含错误的分区 |
| C2 | `checkbox`、`radio`、`toggle` | 验证部分选中、互斥选择、即时开关三种语义。键盘与指针都只触发一次变更 |
| C2 | `slider`、`stepper` | 两种输入共享数值边界、步长和显示精度。交替拖动和步进无累积偏移 |
| C2 | `timebar`、`linechart`、`barchart`、`piechart` | 日期区间同步趋势和分布。缺失日期留空，图表重排按业务键定位，不把悬停提交为选中 |
| C2 | `gauge`、`capsule` | 补充数值、单位与越界文本。关闭动效后最终读数可见，警戒状态有颜色以外的说明 |
| C3 | `dropdown` | 验证可搜索枚举只在选择时写回。清空搜索、关闭菜单和清除已选值三种操作可区分 |
| C3 | `textarea`、`badge`、`avatar` | 文本选区菜单、标签删除后焦点接续、同名用户的可区分名称与缺图回退 |
| C4 | `navigator`、`route`、`steps` | 分栏与向导示例中验证返回、当前步骤、路径展开及窄窗收缩，各组件维持自己的导航语义 |

<a id="acceptance"></a>

## 8. 验收与性能验证

### 8.1 每次交付的检查项

- **组件与样式。** 新建 `components/<name>/<name>.go` 和同名测试文件。复用 `theme.Resolve`、已有表面和动效工具。玻璃表面覆盖 Solid、Liquid、Lens、`LiquidWith`，检查明暗主题和 1×、2×。纯布局容器避免额外采样。
- **交互与无障碍。** 用 `ui.NewTester` 检查角色、名称、值、焦点和回调次数。分别开启减少动效、减少透明度、高对比，再测组合状态。中文输入法、读屏和系统菜单在真实窗口补验。
- **生命周期。** 有动态状态的包添加 `lifecycle_test.go`，覆盖等长重排、清空、删除再加入、隐藏再显示。关闭后清理临时记录与动画。
- **Gallery。** 同步 [页面注册](../../examples/gallery/gallery.go)、[侧边导航](../../examples/gallery/navigation.go)和 [TestNewComponentsPages](../../examples/gallery/gallery_test.go)。在 960 × 680 和 780 × 600 两档窗口走完对应路径，检查长中文标签和三种皮肤。
- **发布检查。** 同步三语 README，核对 `go list ./components/...` 与组件目录一一对应。执行 `go test ./...`、`go vet ./...`。涉及绘制性能时附同场景前后数据，注明软件测量或真实窗口、设备与倍率。

<a id="gpu"></a>

### 8.2 真实窗口的测量方法

单面板与 16 面板各测两组，第一组保持总面积相同以分离面板数量成本，第二组保持单块尺寸相同以观察覆盖面积成本。分别测试静止、背景滚动、指针移动、开合弹层。动态场景建议热身 2 秒，每轮采样 10 秒，重复 3 轮，统计 P50、P95、超预算帧占比及当前质量档。60 Hz 与 120 Hz 的整帧预算约为 16.67 ms 与 8.33 ms。静止场景关闭演示中的持续动画，统计稳定后新增帧数。没有帧时无需计算百分位。

mygo v0.10.0 的 `MYGO_FRAME_STATS=all` 可输出各帧构建、布局、绘制、呈现等阶段耗时。日志会产生额外开销，呈现时间也可能含等待。请同时记录系统、后端、窗口尺寸、缩放、刷新率和是否开启诊断。

### 8.3 局部重绘会扩大到多大

mygo v0.10.0 的 `internal/scene/damage.go` 中，`Differ.AddBackdrops` 会把与变化区域相交的玻璃及其背景并入重绘区，迭代到稳定。`internal/gpu/damage.go` 的 `Part.Set` 在结果面积达到窗口一半时放弃局部重绘。Metal 的 `readBackdrop` 还会为实际执行的背景读取中断当前绘制，进行降采样，有模糊时再做横纵两遍处理。

以 1×、Regular 的 7.33 DIP 模糊为例，`BackdropOf` 算出的降采样倍数为 2，核半径为 11 个降采样纹素，单边读取范围向外扩 24 个设备像素。间隔 12 DIP 的卡片即使外形不相交，背景区域也可能连成片。不能从面板数直接判断性能。

建议在 4 × 4 同面积卡片网格中只移动一个高光，比较独立玻璃、单底板加分隔线、局部活动透镜三种方案。记录初始变化面积、扩大后的面积、实际背景读取次数、GPU 时间和超预算比例。若面板间有前后遮挡，必须验证层级，不能只比较耗时。

### 8.4 滚动时镜片能否跟上内容

[Liquidum 的 ScreenAnchorLayer][uanchor] 在合成时更新位置，[liquid_glass_widgets 的变换跟踪][wtransform]允许以共同祖先为参考系。Tabs 等覆盖层原先在构建时读取 mygo 的 `LayoutBounds` 与 `LocalToWindow`，而 `ui/transform.go` 在构建期仍给出上一帧坐标；只用左上和右下两点还原轴向缩放，也不足以恢复旋转与剪切。现在 `internal/lifted.PlacementOf` 在绘制阶段用 (0,0)、(1,0)、(0,1) 三点还原完整仿射（平移、缩放、旋转、剪切），并与 `PaintOverlay` 的实际绘制共用该结果。`TestPlacementUsesPaintTimeCoordinates`、`TestPlacementStaysAlignedWhileTransformAnimates`、`TestPlacementFollowsScrollAndPartialClip`、`TestPaintOverlayPlacesLensUnderRotatedShearedHost` 及三包的 `TestLiftedLensCenterTracksLabelUnderAnimatedParentTransform` 逐帧验证镜片中心与文字中心。遮挡与屏幕边界仍按 `PaintOverlay` 的全窗层处理，未纳入这组对齐断言。

用固定时间步按住一项，同时平移父容器、滚动、缩放，再分别加入剪切和部分裁剪。每帧比较镜片中心与文字中心的相对位移，扣除设计中的拖动偏移。先在同一父绘制层验证，必须跨层时再讨论当前帧坐标和裁剪传递。不能直接裁掉刻意越过标签栏边缘的镜片。

### 8.5 色散采样能否减少

[liquid_glass_widgets 会探测硬件双线性支持][wfilter]。mygo 的 `imageNSample` 源码由四次 texel 读取和插值组成，当前 Lens 的五点色散在源码层面对应最多 20 次此类读取，尚未计入自适应边缘。实际指令、缓存命中与 GPU 成本需后端工具验证。先比较单点、三点与五点色散在滚动条纹、细字和透明边界上的差异，尤其关注运动时的闪烁。若瓶颈是背景读取或布局，减少色散采样的收益可能很小。

<a id="reproduce"></a>

## 9. 复测、来源与适用范围

### 9.1 基线与复核

合并文档时的仓库版本为 `890b7b7`。前两轮实验使用 `79f782b` 及当时工作区中的 Slider、色散、Callout 和 Gallery 调整。依赖见 [go.mod](../../go.mod)。LGW 和 Liquidum 分别固定在 [`1e51b94`][widgets]、[`0d0ff01`][liquidum]。

原实验使用 Apple M4 Pro、darwin/arm64、Go 1.27.4 和 mygo v0.10.0。运行[已有基准](../../liquid/liquid_test.go)三轮，每轮预热 5 帧、采样 200 帧，P50 为 **3.608–3.655 ms**，P95 为 **3.743–3.824 ms**。该场景仅有一个 200 × 100 DIP、2× 的 Regular 面板，背景红通道逐帧变化，使用默认软件回退。此数字不能预测完整 Lens、真实窗口、多个面板或滚动时的 GPU 帧率。

**合并时复核。** 在 `890b7b7` 重新运行五个基线用例。导航按住时的字形差异仍为 0，深色弹层 1× 底边红通道仍为 161 → 110，凹面红条读数与第 4 节一致。单次复测中，5,000 行 Table 构建 5,000 次，约 15.22 ms，Listbox 只构建 13 项，约 0.26 ms。16 块 Lens 分配 433 次。此处为单轮核对，保留第 4 节三轮中位数作比较基准。

### 9.2 从仓库根目录复测

先执行项目测试和单面板基准。若本地已有 `vendor/`，可在 `go test`、`go vet` 或 `go run` 后加 `-mod=vendor`。

```sh
go test ./... -count=1
go vet ./...
go test ./liquid -run '^$' -bench '^BenchmarkSoftwareRegularFrame$' -benchtime=200x -count=3
```

[实验程序](probe.go)使用独立文件入口。`labels`、`morph`、`concave` 输出图像探针值，`rows`、`uniforms` 输出当前版本基准，`preview` 向标准输出写入 PNG。程序不会安装临时变体。运行步骤只复现基线，实验变体的改法和结果见第 4 节。

```sh
go run ./docs/glass-lab/probe.go labels
go run ./docs/glass-lab/probe.go morph
go run ./docs/glass-lab/probe.go concave
go run ./docs/glass-lab/probe.go rows
go run ./docs/glass-lab/probe.go uniforms
go run ./docs/glass-lab/probe.go preview > /tmp/goglass-tabs-preview.png
```

以下命令会打开 Gallery 窗口，适合验证动态效果。记录耗时时应遵循[窗口测量方法](#gpu)。

```sh
MYGO_FRAME_STATS=all go run ./examples/gallery -skin lens -backdrop grid -page "Liquid Popup"
MYGO_FRAME_STATS=all go run ./examples/gallery -skin lens -backdrop photo -page "Slider"
go run ./examples/gallery -skin lens -page "Lighting"
```

### 9.3 资料与复用范围

[早期可行性报告](../liquid-glass-feasibility.md)用于追溯光学公式和渲染方案。其原型阶段的参数、工期和里程碑不作为本次排期依据。新增组件遵循[组件开发规范](../../COMPONENT_GUIDE.md)。

两项目根目录均标注 MIT，详见 [liquid_glass_widgets 许可证][wlicense] 与 [Liquidum 许可证][ulicense]。前者还单独记录了[渲染引擎来源][attribution]。本方案只参考设计与测量方法，未引入 Flutter 依赖、上游实现代码或图像资产。后续如移植具体文件，应逐项核对该文件的来源与许可声明。

[widgets]: https://github.com/sdegenaar/liquid_glass_widgets/tree/1e51b94d49aabebccf950243fc4480d67d066f07
[arch]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/docs/ARCHITECTURE.md
[adaptive]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/shared/adaptive_glass.dart
[quality]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/utils/glass_quality_adapter.dart#L682-L722
[frost]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/renderer/glass_frost_budget.dart
[group]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/renderer/glass_backdrop_group.dart
[indicator]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/utils/indicator_lens.dart
[morph]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/docs/LIQUID_MORPH_ENGINE.md
[silence]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/shared/glass_interaction_silence.dart
[wlicense]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/LICENSE
[attribution]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/engine/ATTRIBUTION.md
[liquidum]: https://github.com/mohamedalsamrai/liquidum/tree/0d0ff0147600158c8beaa1d30e0552671e1ccd45
[sag]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/shaders/glass_material.glsl#L93-L98
[groupsample]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/doc/comparison/glass-widgets/stage2/metrics.txt
[controls]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/doc/comparison/glass-widgets/stage4/metrics.txt
[menus]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/doc/comparison/glass-widgets/stage6/metrics.txt
[seam]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/controls/lens_seam.dart
[lift]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/lens/lens_physics.dart
[render]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/glass_render.dart#L2095-L2222
[sampler]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/frame_sampler.dart
[ulicense]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/LICENSE
[wsdf]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/shaders/sdf.glsl#L480-L539
[wcache]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/engine/rendering/liquid_glass_render_object.dart#L1141-L1166
[wcull]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/engine/rendering/liquid_glass_render_object.dart#L1114-L1139
[wflat]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/shaders/liquid_glass_geometry_blended.frag#L81-L92
[wcontrast]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/shared/glass_content_aware_scope.dart#L237-L286
[wperf]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/docs/PERFORMANCE.md
[windicator]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/utils/indicator_lens.dart
[wtransform]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/engine/internal/transform_tracking_repaint_boundary_mixin.dart#L77-L113
[wfilter]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/src/engine/shader_image_filter.dart
[wissue]: https://github.com/sdegenaar/liquid_glass_widgets/issues/650
[usdf]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/shaders/glass.frag#L188-L294
[ubatch]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/glass_render.dart#L2218-L2263
[uanchor]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/screen_anchor.dart
[urest]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/lens/lens.dart#L595-L612
[ucontrast]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/tab_bar/appearance.dart#L203-L221
[uperf]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/README.md#performance-on-android
[uwarp]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/shaders/lens_material.glsl#L135-L164
[uuniform]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/uniforms.dart
[uissue]: https://github.com/mohamedalsamrai/liquidum/issues/11
[w]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/README.md#L263-L275
[u]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/README.md#L107-L134
[wt]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/surfaces/glass_toolbar.dart
[ws]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/input/glass_search_bar.dart
[wf]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/input/glass_form_field.dart
[wg]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/containers/glass_grouped_section.dart
[wb]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/interactive/glass_button_group.dart
[wd]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/input/glass_date_picker.dart
[we]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/overlays/glass_edit_menu.dart
[wl]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/containers/glass_reorderable_list.dart
[wr]: https://github.com/sdegenaar/liquid_glass_widgets/blob/1e51b94d49aabebccf950243fc4480d67d066f07/lib/widgets/shared/glass_scroll_edge_effect.dart
[up]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/bars/page.dart
[ud]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/glass_date_picker.dart
[ue]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/glass_edit_menu.dart
[us]: https://github.com/mohamedalsamrai/liquidum/blob/0d0ff0147600158c8beaa1d30e0552671e1ccd45/lib/src/glass_sheet.dart
