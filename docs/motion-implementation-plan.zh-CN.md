# GoGlass 交互动效优化实现方案

> **状态**　分阶段实现方案。第 1–7 节的原始评审基线为 GoGlass `d77b507` 加评审时工作区的未提交动效调整，依赖 MyGo `v1.0.0-beta.14`。参考 [bilalgursen/liquid-glass 固定版本 38ed8b9](https://github.com/bilalgursen/liquid-glass/tree/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass)。
>
> **全组件补充**　[49 个组件的交付矩阵](#catalog) · [四档悬停](#policy) · [应用 API](#feedback-api) · [核心代码](#recipes) · [嵌套与打断](#ownership) · [回归与交付](#all-tests)。当前工作区有 3 个拖动跟随测试失败，候选参数已用临时覆盖复验。本轮仅交付设计文档。
>
> **桌面悬停补充**　[第 8.3 节](#hover) 区分现有反馈和新增提案。补写该节时工作区的释放矩阵已复测通过 108/108，第 3 节保留初版问题记录。新增悬停参数仍需在真实窗口验证。

[里程碑](#milestones) · [参数表](#parameters) · [第 18 帧](#settling) · [中心与落地](#travel) · [形变](#flex) · [Slider](#slider) · [Toggle](#toggle) · [按钮和光影](#lighting) · [桌面悬停](#hover) · [弹层与列表](#surfaces) · [测试与发布](#verification) · [参考源码](#sources)

## 1. 目标和实施顺序 <a id="milestones"></a>

做完后，用户应能观察到以下变化。

- 鼠标进入可交互控件时立即看到颜色或亮边反馈。移动时光源跟随，停在可抓取部位时轮廓轻微变化，快速扫过工具栏时各项保持原位。
- 轻点远端页签时选中块立即出发，已经抬起的玻璃在接近目标时才落下。快速反向时沿当前运动继续，文字不会在最后一帧跳动。
- 按住滑块边缘时数值保持稳定。加速时滑块略微拉伸，减速时收拢。松手后位置、颜色和玻璃各自稳定下来。
- 短促甩动开关能表达方向，慢拖仍能精确决定开关状态。关闭浮层后焦点立即交还，旧内容只保留短暂的视觉退场。
- 键盘导航、读屏、减少动态效果和减少透明度各自保持可用。动画完成不成为业务提交的前置条件。

### 1.1 拆分为可独立验证的变更

| 顺序 | 优先级 | 交付范围 | 进入下一步的条件 |
| --- | --- | --- | --- |
| A | P0 | 第 18 帧定位、最小修复、回归记录 | 原矩阵 108/108，扩展时间窗无新峰值，核对真实窗口 |
| B | P0 / P1 | Tabs、Segmented 先改中心轨迹，再单独接入落地判断 | 等宽、异宽、反向、取消、异步拒绝均正确，回调次数不变 |
| C | P0 | 先在 Tabs 验证加减速形变，再复用到 Segmented、Sidebar、Pagination | 同一轨迹在不同帧率下形变接近，端点无跳变 |
| D | P0 / P1 | Slider 几何和 Toggle 光学状态独立交付，随后处理两者的输入 | 视觉变更不改变数值，输入变更单独通过边界与无障碍测试 |
| E | P1 | Button、Capsule、Lens 连续按压、跟随阻力和高光扩散 | 无双重缩放、无二次闪光，密集工具栏保持稳定 |
| E1 | P1 | [桌面悬停](#hover) 先补 Slider、Toggle，再覆盖按钮、表单、卡片与密集行 | 无需按下即可识别交互区域，快速扫过不抬升，原有值、焦点和回调不变 |
| F | P1 | Dialog、Drawer、Popover、Toast、Accordion 退出与补位 | 退出即失去输入能力，动画结束后释放，焦点无回跳 |
| G | P2 | 浮动栏越界、双轴悬停、菜单错开、勾选笔画和快速节奏 | 可单独关闭，性能与可读性达到第 10 节要求 |

B 将原评审中 P1 的中心点改造提前。到达距离和加速度都依赖中心坐标，先统一坐标可以减少重复调参。D 的输入部分可能依赖 MyGo，允许视觉部分先交付。

### 1.2 工程边界

| 落点 | 负责的状态 | 保持不变的契约 |
| --- | --- | --- |
| [internal/motion](../internal/motion/jelly.go) | 弹簧预设、误差换算、速度滤波、形变目标 | 复用 `ui.Animated` 和 `FlexSpring`，不新增全局计时器 |
| [internal/lifted](../internal/lifted/pane.go) | 选中块几何、按压生命周期、标签覆盖和浮层 | 几何与光学权重分开，保留原生行节点和命中区域 |
| [internal/follow](../internal/follow/follow.go)、[internal/glow](../internal/glow/glow.go) | 触点、拉力、亮度和光照范围 | 单个控件独立持有状态，支持原位切换皮肤 |
| [liquid](../liquid/liquid.go)、[internal/face](../internal/face) | 玻璃折射、表面反光、原生材质与降级 | 保留 `PreserveInteraction`、`NoGrow`、自定义材质与软件后端 |
| `components/*` | 选择、焦点、输入、回调、组件的几何限制 | Tabs 自动写回，Segmented 严格受控，取消不提交，拖动提交一次 |

第 1–11 节的内部优化保持公开 API 不变。第 12 节增加可选的应用配置提案，按第 15.3 节分批验证后再发布。候选值集中在内部预设或组件已有常量中。共享预设变化前先查调用点，避免同时改变按钮、图表、步骤条等未参与评审的组件。所有片段均为**拟议的 Go 核心逻辑**，省略包声明和导入。涉及新类型或新方法时，本节及下文说明如何接入。代码使用 `time`、`math`、`github.com/egoist/mygo/ui` 和别名为 `sty` 的 `github.com/egoist/mygo/style`。

## 2. 参数、单位与基线 <a id="parameters"></a>

**当前值**来自上述工作区。**参考值**来自固定版本源码，Web CSS px 与 GoGlass DIP 仅用于比较比例。**候选值**是第一轮实验起点，包含针对桌面密度做出的设计取舍，尚未通过真实设备调优。下表中 `T / B` 为 MyGo 弹簧周期毫秒数和 Bounce。写明「定时」的值才是固定时长。

| 通道 | 当前值 | 参考值或行为 | 第一轮候选 |
| --- | --- | --- | --- |
| 选中块滑行 | `340 + 0.35 × min(d,320)` / 0.16 | TabBar 400 / 0.15 | 保留距离自适应，d 以 DIP 计，换成中心轨迹 |
| 选中块跟手 | 200 / 0.10 | 200 / 0.15 | 保留 200 / 0.10 |
| 尺寸跟随 | 280 / 0 | 250 / 0 | 先保留 280 / 0，异宽拖拽明显落后再试 250 / 0 |
| 整栏缩放 | 1.012，按下 260 / 0.20，回落 380 / 0.42 | 根据栏尺寸调整 | A 只调整停止精度，其他值原样保留 |
| 选中块抬起 | 延迟 40，整栏最短 140 | TabBar 最短 220，接近 8px | 保留轻点过滤，已抬起时从按下计至少 180，松手后最多再等 280 |
| 几何与光学回落 | 几何 360 / 0.42，玻璃定时 200 | TabBar 两者分别为 250 / 0 和 400 / 0 | B 保留原曲线，单独改变开始回落的条件 |
| 选中块形变 | 速度目标上限 +38%，300 / 0.34 | 加减速驱动，周期 444–500 | 拉伸 +12%，压缩 −6%，360 / 0.26 |
| Slider 按住宽高倍率 | 1.95 × 1.25 | 约 1.86 × 1.76 | 1.75 × 1.50，尺寸受控件可用高度限制 |
| Slider 额外速度拉伸 | +35% | +4% | +6%，保留轻微方向倾斜 |
| Toggle 滑行 | 340 / 0.20 | 约 419 / 0.30 | 先保留，降低速度拉伸上限至 +6% |
| Toggle 甩动 | 4 DIP 后拖动，按中点提交 | 最近约 80ms，0.11px/ms | 4 DIP，80ms，110 DIP/s，至少 16ms 有效采样 |
| 桌面悬停 | 部分组件已有着色或跟光，Slider、Toggle 缺独立悬停通道 | 鼠标触发，外形和指针光分开 | 默认进入 100、离开 150，尺寸延迟 50，跟光弹簧 140 / 0 |
| 按压高光 | 初版亮度定时 120，半径固定 | 亮度与扩散分离 | 点亮 100，扩散 180，淡出 150，均为定时 |
| 按钮跟随 | 最大平移 0.8–1.8 DIP | 40px 小按钮上限 10px | 小控件上限约 4–6 DIP，宽控件越界后才拉动 |

### 2.1 统一解释弹簧参数

[MyGo SpringOptions](../vendor/github.com/egoist/mygo/ui/motion.go) 对正 Bounce 使用 `ω = 2π / T秒`、`ζ = 1 − B`。参考源码有时直接给 `ω, ζ`，有时给 `response, damping`。前者按公式转换，后者的 response 就是周期，damping 就是阻尼比。例如 `ω=16, ζ=0.6` 对应约 393ms / 0.40。`Bounce=0.40` 不代表几何会超出目标 40%。

从静止向固定目标运动，忽略帧离散、裁切和输入调度，当前等宽 Tabs 走 80 / 160 / 240 DIP，首次达到 90% 路程约为 185 / 199 / 213ms，参考 TabBar 约 203ms。首轮保持这条速度曲线，以便单独评估收尾和形态。将**到达 90%、可以操作、光学消退和最后一次重绘**分开记时。

[组件规范第 6 节](../COMPONENT_GUIDE.md) 中的 Toggle、Pop、Slide 参数和当前 [motion.go](../internal/motion/motion.go) 有差异。当前共享值分别为 300 / 0.22、300 / 0.14、340 / 0.10，开关本体另用自己的 `slideSpring`。实施后再同步规范，避免按旧表覆盖工作区改动。

## 3. A · 第 18 帧像素跳变 <a id="settling"></a>

### 3.1 可重复的基线

在仓库根目录使用项目自带依赖，避免父目录 `go.work` 对 vendor 解析的影响。

```sh
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=vendor -count=1 -v . -run '^TestReleaseGlassSettlesOnce$'
```

[release_test.go](../release_test.go) 按住 250ms，移到目标，再等待 300ms 后释放。释放调用本身推进一帧，后续循环每帧 16ms，第 12–40 帧比较目标中心 12 × 10 **物理像素**的 RGB 平均绝对变化，阈值为 4。以下为初版评审时的复跑结果，悬停方案补写时的复测见[第 10 节](#verification)。

| 控件 | 通过 / 总数 | 失败分布 |
| --- | --- | --- |
| Tabs | 6 / 18 | 明暗主题的 2×、3×，三种皮肤均失败 |
| Segmented | 12 / 18 | 暗色 3× Lens，亮色 2× Solid 与 Liquid，亮色 3× 三种皮肤 |
| Sidebar、Pagination、Slider、Toggle | 各 18 / 18 | 无 |
| 合计 | **90 / 108** | **18 组峰值均在第 18 帧，均值 4.10–6.51** |

`Tester.Image()` 走 [CPU 光栅化](../vendor/github.com/egoist/mygo/ui/tester.go)。测试覆盖的是选区中央像素，包含文字。它没有直接测量浮层开关、GPU 呈现或实际丢帧。第 18 帧指释放调用返回后推进约 288ms，不能当作所有设备的固定帧号。

### 3.2 根因假设和对照实验

Tabs 与 Segmented 都把 `strip.Lift` 应用于整栏，见 [tabs.go](../components/tabs/tabs.go) 和 [segmented.go](../components/segmented/segmented.go)。MyGo 默认 `Precision=0.001`，当位置误差不超过 ε 且速度绝对值不超过 `ε × ω` 时，直接把数值归到目标。这里的 ε 是**缩放比**。

从 1.012 静止释放，取周期 380ms、ζ = 0.58。按解析解估算，272ms 的缩放为 0.998920，288ms 为 0.999076，后者速度约 0.01035/s，低于 0.01653/s 的停止阈值。这一时刻首次同时满足两个条件。整栏归到 1 时还可能导致 [文字光栅化路径](../vendor/github.com/egoist/mygo/internal/raster/raster.go) 切换。时间吻合是排查线索，因果关系需用下表确认。

| 对照 | 只改变一项 | 应记录的证据 | 结论与下一步 |
| --- | --- | --- | --- |
| A0 | 原参数逐帧追踪 | 从按下到释放后 1s 的时间、Lift 值和速度、Settled、Bloom、Glass、Light、标签 zoom、选中块中心和矩形 | 先确认第 17→18 帧的实际状态，并单独看文字、空白内区与边缘 |
| A1 | 测试夹具中整栏缩放固定为 1 | 原采样窗口、同一组标签 | 峰值消失则聚焦整栏变换，仍存在则检查标签缩放和底层绘制 |
| A2 | 恢复原缩放，只对整栏返回弹簧收紧精度 | 峰值是否移到新的停止时刻、幅度是否下降 | 峰值仅后移说明没有解决问题，继续 A3 |
| A3 | 对比正常文字、等尺寸无文字占位、关闭标签层缓存 | 文字与背景分区像素差、是否仍在归一帧跳变 | 仅文字异常则评估让文字层保持稳定，只缩放托盘背景 |
| A4 | 选中块保留几何，禁用折射浮层和额外光效作对照 | 同时核对 Solid 和 Lens | 若异常仍在，避免修改折射参数掩盖问题 |

每次都从 A0 恢复，只切换表中指定变量。增加一个统一 DIP 面积的辅助采样区，避免不同倍率取到不同字形区域。原有 12 × 10 测试保持原阈值与时间窗。额外追踪至少 1s 并覆盖真正的停止帧，不能依赖把异常推迟到测试窗口之外。

### 3.3 候选修复代码

在 `internal/motion` 增加针对缩放通道的精度换算。输入为从实际缩放原点到最远可见点的物理像素距离，在绑定或 Effect 中按尺寸、`c.Scale().Get() × c.Zoom()` 更新。中心原点可用半对角线，贴边原点要用到最远角的距离。存在父级额外变换时采用变换后的距离。

```go
func scalePrecision(radiusPx float64) float64 {
	// 剩余边缘位移目标为 0.02 个物理像素。
	return min(1e-3, 0.02/max(1.0, radiusPx))
}

func trayReturn(base ui.Animation, radiusPx float64) ui.Animation {
	base.Spring.Precision = scalePrecision(radiusPx)
	return base
}
```

例如 320 × 48 DIP、居中缩放、3×、Zoom=1，半对角约 485px，对应 ε ≈ 0.0000412。将 `trayReturn(motion.BarLiftBack, radiusPx)` 用于 [Feedback.Update](../internal/lifted/pane.go) 中 `f.Lift.Animate(1, …)` 的返回分支。仅在 Strip 调用路径显式传入覆盖值，其他使用 Feedback 的组件继续使用原值。先只试返回阶段，禁止改 MyGo 的全局默认精度。

MyGo 对同目标的重复 `Animate` 会复用当前轨迹。精度必须在切换到返回目标时传入，跨屏以后下一次重定向再更新。若精度收紧导致大量不可见的尾帧，或文字路径切换仍产生跳变，优先试验单独缩放背景与高光，标签仅保留 `coverage` 驱动的局部放大。同步检查折射浮层、底层与文字采用相同坐标，避免整栏变换重复施加。

## 4. B · 让选中块按中心移动，到达后再落下 <a id="travel"></a>

### 4.1 统一几何坐标

当前 `Pane.X` 和 `Pane.W` 分别趋近左边缘与宽度。由于两个弹簧的时间参数不同，中心速度是 `X′+W′/2`。以相邻的 60、120 DIP 选项为例，中心间距均为 90 DIP。静止起动 80ms 后，窄到宽约走 41.8 DIP，宽到窄约走 35.4 DIP。这里忽略最终的边界裁切和拉伸。新轨迹将中心点作为输入，可以直接消除这部分方向差。

建议在 [Pane](../internal/lifted/pane.go) 中引入明确的 `CX`、`CY` 语义，分批迁移使用者。统一提供 `JumpRect`、`MoveRect`、`Bounds`，外部仍读左上角矩形。先用独立内部类型在水平导航验证，待其余调用方迁移后再移除旧字段。不要悄悄改变 `X` 的含义。

```go
type centerPane struct {
	cx, cy, w, h *ui.Animated
}

func (p centerPane) move(r ui.Rect, travel, size ui.Animation) {
	p.cx.Animate(r.X+r.W/2, travel)
	p.cy.Animate(r.Y+r.H/2, travel)
	p.w.Animate(r.W, size)
	p.h.Animate(r.H, size)
}

func (p centerPane) bounds() ui.Rect {
	w, h := max(0, p.w.Peek()), max(0, p.h.Peek())
	return ui.Rect{X: p.cx.Peek() - w/2, Y: p.cy.Peek() - h/2, W: w, H: h}
}
```

- 首次拿到有效布局时，四通道以实际中心和尺寸初始化。重排或屏幕方向变化需要直接定位时使用 `Jump`，并清空形变历史。`Jump` 的速度可被下一段弹簧继承，布局跳转后需要零速时显式 `Stop`。
- 选项切换时只计算一次 `d = max(中心距离, |目标宽 − 当前宽|)`，沿用 `SlideSpring(d)`。拖动沿用 `Track`。同目标重复设置不会切换弹簧，只有目标改变或确实要重新发射时才更新运动。
- [Tabs.track](../components/tabs/tabs.go) 与 [Segmented.track](../components/segmented/segmented.go) 改读 `cx.Velocity()`，移除旧的 `+ W.Velocity()/2`。同步迁移标签的 `tracking`、`Pane.Mount` 停帧判断、首次按压、拖动抓取偏移、目标缓存、测试中的内部字段。Sidebar 改用 `cy`，Pagination 的页号重排仍以实际页码映射。
- 先输出基础矩形，再叠加抬升、拉伸、端点制动和贴边裁切。底层、折射浮层、标签覆盖共享同一份最终矩形。命中、键盘焦点及可访问区域保持在原生行。RTL 下对实际几何边界求 min/max，不能假设第一个逻辑元素位于最左侧。

### 4.2 两类时钟和三个退出条件

在 `Strip` 上记录一次手势。整栏 `Lift / Light` 保持原来的 140ms 短按反馈。选中块 `Bloom / Glass` 独立判断抬起与落地。指针光源 `Glow` 在实际松手时开始消退，避免悬在空中的指针亮斑。

| 事件 | 业务行为 | 视觉行为 |
| --- | --- | --- |
| 按下 | 记录触点、预览目标，不提前提交 | 整栏响应，启动 40ms 过滤 |
| 40ms 内原地松手 | 正常点击一次 | 整栏短反馈，尚未抬起的选中块不补播放大 |
| 按住满 40ms，或先跨过已有拖动阈值 | 拖动只预览 | 抬起一次，记住本次手势 |
| 松手 | 使用已有提交逻辑 | 已抬起时等待最短展示时间和接近目标两个条件同时成立 |
| 到达或超时 | 不产生事件 | 几何弹回，光学权重单向退出，本次手势不能再次开启 |
| 取消、禁用、目标消失、拒绝 | 沿用已有取消与回退规则 | 跳过等待，撤销预览，拒绝反馈单独运行 |
| 键盘或外部信号更新 | 立即更新选择和焦点 | 静止时只移动基础选中块，不制造新的按压 |
| 中途再次按下 | 新手势取代旧手势 | 清除旧截止时间，沿用当前姿态，避免先缩再放 |

建议用帧时间驱动下列纯状态机。`down`、`up` 是一次性边沿；`held` 是持续状态。`near` 由调用者基于**提交后的目标**计算。

```go
type liftGate struct {
	start, released time.Time
	raised          bool
}

type liftInput struct {
	down, held, up, dragged, near, abort bool
}

func (g *liftGate) step(now time.Time, in liftInput) (open, waiting bool) {
	if in.abort {
		*g = liftGate{}
		return false, false
	}
	if in.down {
		*g = liftGate{start: now, raised: g.raised}
	}
	if g.start.IsZero() {
		return false, false
	}
	age := now.Sub(g.start)
	if in.held {
		g.raised = g.raised || in.dragged || age >= 40*time.Millisecond
		return g.raised, !g.raised
	}
	if in.up && g.released.IsZero() {
		g.released = now
	}
	if !g.raised || g.released.IsZero() {
		*g = liftGate{}
		return false, false
	}
	expired := now.Sub(g.released) >= 280*time.Millisecond
	if expired || (age >= 180*time.Millisecond && in.near) {
		*g = liftGate{}
		return false, false
	}
	return true, true
}

func nearSlot(center, target, width float32) bool {
	tolerance := min(float32(8), max(float32(3), 0.06*width))
	return math.Abs(float64(center-target)) <= float64(tolerance)
}
```

**接入顺序**

1. 在 `Pane.Mount` 的指针回调中增加一次性 release 标志，与现有 `pressed` 一同在 `update` 后清除。新按下要清除过期的 release 和 cancel，支持按下、松开都发生在两帧之间。以帧时钟判断最短展示时间，平台事件时间仅用于手势速度。代码中的 `40ms` 复用 `motion.BloomDelay`。
2. 在组件 `track` 处理完选择后再计算距离。Tabs 取实际选中项；Segmented 优先有效 Pending，其次 selected。当前 Segmented 的 `choose(i)` 在 `track` 返回后运行，释放帧要重新读取受控目标。若回调尚未更新信号，可将 `near` 延后一帧判定，不能自己写回 selected，也不能无限等待外部确认。
3. 用返回的 `open` 代替 `held && !waiting`，传入 `Feedback.Update` 的 bloom 参数。`lift` 保持原方案。`waiting || s.Moving() || 其余运动中通道` 决定是否继续刷新。持稳后应休眠，移动或松开由指针事件唤醒。
4. 同一手势进入回落后不再根据距离重新激活。`ReduceMotion` 开启时重置状态机、形变和计时，几何直接定位，保留颜色。`ReduceTransparency` 继续走不透明选中块。超时只控制视觉层，不影响焦点或提交。
5. Sidebar 保持容器静止，只复用选中块门控。Pagination 保留自身的按压阈值与紧凑反馈，首轮不增加 180ms 的等待。

**三个验收例**　以第一帧按下为 0ms，32ms 内点放且无拖动，选中块不放大。80ms 松手、240ms 才接近目标，到 240ms 才回落。已按住 550ms 且接近目标时松手，当帧开始回落，原第 18 帧用例仍有可比性。

## 5. C · 加速拉伸、减速压缩 <a id="flex"></a>

在 [internal/motion/jelly.go](../internal/motion/jelly.go) 附近新增 `flex.go`，保留 `VelocityDeform` 给尚未迁移的控件。输入速度来自基础中心弹簧，单位 DIP/s。使用速度大小的变化率区分加速与减速，方向只控制倾斜。避免将已变形的轮廓反馈给速度估计。

| 参数 | Tabs / Segmented | Sidebar | Pagination |
| --- | ---: | ---: | ---: |
| 最大拉伸目标 | +12% | +8% | +6% |
| 最大刹车压缩 | −6% | −4% | −3% |
| 匀速保留的拉伸上限 | 2% | 1.5% | 1% |
| 主轴尺寸变化绝对上限 | 12 DIP | 6 DIP | 4 DIP |
| 形变弹簧周期 / Bounce | 360 / 0.26 | 340 / 0.22 | 300 / 0.18 |
| 最终倾斜角上限 | 4° | 首轮 0° | 2° |

### 5.1 滤波与目标

```go
type flexFilter struct {
	speed, accel float64
	ready        bool
}

func (f *flexFilter) sample(v, dt float64) (speed, accel float64) {
	if dt <= 0 {
		return f.speed, f.accel
	}
	if !f.ready || dt > 0.050 {
		*f = flexFilter{speed: math.Abs(v), ready: true}
		return f.speed, 0
	}
	prev := f.speed
	f.speed += (math.Abs(v) - prev) * -math.Expm1(-dt/0.025)
	raw := (f.speed - prev) / dt
	f.accel += (raw - f.accel) * -math.Expm1(-dt/0.040)
	return f.speed, f.accel
}

func paneStretch(speed, accel, width float64) float32 {
	drive := math.Tanh(accel / 4500)
	strain := 0.12*max(0.0, drive) + 0.06*min(0.0, drive)
	strain += 0.02 * math.Tanh(speed/700)
	limit := 12 / max(1.0, width)
	return float32(min(0.12, limit, max(-0.06, -limit, strain)))
}
```

25ms 与 40ms 是低通时间常数。`4500 DIP/s²` 和 `700 DIP/s` 控制进入饱和区的速度。`tanh` 提供连续限制，避免阈值前后突然变平。在匀速 700 DIP/s、加速度接近零时，额外拉伸目标约 1.52%。在相同速度、加速度 −4500 DIP/s² 时，目标约为 −3.05%，随后由弹簧平滑追随。

### 5.2 与现有弹簧和绘制接合

1. 首次布局在静止位置初始化滤波器。`dt≤0` 时保持所有历史和姿态，不能重算后直接改写显示值。`dt>50ms` 时丢弃陈旧加速度，形变弹簧朝零恢复。隐藏后间隔超过 250ms 可直接清空残余形变。基础位置遵循 MyGo 的真实时间。
2. 每帧只做一次 `sample`，用 `FlexSpring.Step(target, 2*math.Pi/0.36, 0.74, dt)` 驱动有符号 stretch。以 `4 × tanh(v/700)` 作为最终倾角目标，独立弹簧朝该值运动。若沿用旧绘制的 `−1.5 × lead`，写入 lead 前需换算，底层和浮层必须使用同一角度。
3. `StripBox` 已在充分抬起时将速度形变乘以 0.6。第一轮保留，因此 +12% 在满抬升时只贡献约 +7.2%。现有 `StretchSize` 可承接负值，主轴缩短时横截面变厚。用实际抬升后的主轴尺寸计算绝对上限，**在弹簧输出后再次限幅**，避免过冲突破极限。
4. 第一轮保持宽高联动，以便隔离变量。若回看仍显僵硬，再分离横截面弹簧，候选周期 400ms / Bounce 0.20，目标为 `1/(1+0.65×stretch)−1`。此时移除旧的重复纵向缩放。Sidebar 转置主轴，保留现有越界阻力，避免旧 jelly 与新 stretch 同时累加。
5. 目标到达且基础位置已经静止时，残余减速可继续一个短尾段。`speed<1 DIP/s` 且 `|accel|<20 DIP/s²` 后将滤波状态清零，弹簧目标明确设零。滤波仍有有效输出或弹簧未静止时继续帧循环。零时间重定向、ReduceMotion、布局跳转和取消分别测试，禁止位置弹簧一停就硬切轮廓。

**调参顺序**　先看中心轨迹，再看拉伸峰值，随后看压缩出现的时间，最后看倾角。若减速阶段还在变长，先缩短滤波或形变周期。若反向时形变过大，先减小加速度增益，再评估阻尼。不要同时改变基础位移弹簧。

## 6. D1 · Slider 的形状和抓取 <a id="slider"></a>

### 6.1 先改几何，保持输入不变

在 [slider.go](../components/slider/slider.go) 的 `metricsFor`、`bloomGrowW/H`、`draw` 和 `liftedKnobMaterial` 接入。参考 Slider 的运动拉伸限制为 4%，按住时整体高度增长较大。GoGlass 的默认轨道更细，先按现有命中框内的可见空间设计。

| Size | 静止宽 × 高 | 当前按住 | 候选按住 | 控件高度 |
| --- | ---: | ---: | ---: | ---: |
| SM | 17 × 14 | 33.15 × 17.5 | 29.75 × 21 | 24 |
| MD | 22 × 18 | 42.90 × 22.5 | 38.50 × 27 | 32 |
| LG | 26 × 21 | 50.70 × 26.25 | 45.50 × 31.5 | 38 |

表中为满按压静态尺寸，单位 DIP，未计速度与弹簧越界。保留原 340 / 0.34 放大、380 / 0.40 回落、190ms 光学渐变及 40ms 轻点过滤。将 `KnobDeform.StretchMax` 试设为 0.06、`StretchFactor` 为 0.00010，最终倾斜限制 ±3°。显式拖动跨过 4 DIP 时可提前结束过滤。建议先用下列函数替换绘制中的尺寸计算。

```go
func knobSize(w, h, availableH, bloom, stretch float32) (float32, float32) {
	p := min(float32(1.12), max(float32(-0.08), bloom))
	s := min(float32(0.06), max(float32(0), stretch))
	width := w * (1 + 0.75*p) * (1 + s)
	height := h * (1 + 0.50*p) / (1 + 0.45*s)
	return width, min(height, max(h, availableH-2))
}
```

保持 `pad = 静止宽度 / 2`，避免变大时数值和填充区域移动。轨道填充终点、滑块中心、提示位置均取同一视觉分数。端点允许玻璃向外延伸，优先在现有绘制层留空间。父级裁切时收窄外侧视觉范围，不能为了容纳玻璃改变用户数值。极窄轨道和高度不足时降级为静止尺寸并裁切。验证 SM、MD、LG 的端点、刻度、提示、焦点环和高对比模式。

### 6.2 单独处理抓取偏移

[SliderBase](../vendor/github.com/egoist/mygo/ui/bases.go) 在按下和移动时都将指针绝对位置写入数值。现有 `SliderOptions` 只有 Orientation、Step、LargeStep。[OnPointer](../vendor/github.com/egoist/mygo/ui/engine.go) 后绑定的处理器先执行，原处理器仍执行。追加一次相对写值会被旧逻辑覆盖，可能造成重复回调。

**推荐路径**　在 MyGo 的 SliderBase 输入层增加可选的滑块命中与相对拖动能力，由 GoGlass 提供当前可见滑块的中心、半宽和触点信息。默认关闭，保持其他使用方兼容。沿用原生拖动方向、步进、键盘和可访问值更新路径。该扩展尚不存在，不能直接调用或只修改 vendor。依赖暂时不升级时先交付 6.1，保留当前输入。

```go
type thumbGrab struct {
	startX, startFraction, travel float64
	rtl                           bool
}

func (g thumbGrab) fraction(x float64) float64 {
	if g.travel <= 0 {
		return g.startFraction
	}
	delta := (x - g.startX) / g.travel
	if g.rtl {
		delta = -delta
	}
	return min(1.0, max(0.0, g.startFraction+delta))
}
```

1. 按下时，若 `|x − 当前绘制中心| ≤ 当前绘制半宽 + 2 DIP`，抓住滑块，记录当前**业务分数**和按下坐标，不写值。若旧位置弹簧还在运动，保留视觉中心与输入目标的差异，禁止按下瞬间用指针绝对值覆盖业务值。
2. 点轨道时先按现有逻辑跳到目标，经过 clamp 和步进吸附后，以新值建立抓取起点。`travel = 元素宽度 − 左右内边距和左右边框`，如果已经得到内容宽度，直接用该宽度。传入逻辑分数，RTL 只反转一次位移。
3. 移动时使用相对分数换算 `lo + f × (hi−lo)`，走现有吸附与变更通知。方向、宽度、外部业务值在拖动中变化时，用最后触点和新状态重新建立基准。处理 `hi==lo`、取消和禁用，取消后停止写入，不追加点击。
4. 例如，0–100 的轨道有效长度为 200 DIP，当前 25，按在中心右侧 8 DIP 仍为 25，再向右移动 20 DIP 得 35，RTL 得 15。按下不触发 OnChange，步进后数值未变时不重复触发。

## 7. D2 · Toggle 的方向判断与视觉同步 <a id="toggle"></a>

改动位置为 [toggle.go 的 updateAndPaint 和 draw](../components/toggle/toggle.go)。沿用 `ui.ButtonBase().Role(ui.RoleSwitch).Checked(on)`、`commit` 和现有防重复点击逻辑，手势只负责决定提交目标。

### 7.1 收集近期样本，释放时判定

优先用 [PointerEvent.Time](../vendor/github.com/egoist/mygo/ui/input.go) 的单调毫秒时间，横坐标用同一窗口坐标系的 DIP。每次按下清空轨迹。以下片段用固定缓冲区，移动间隔小于 4ms 时合并桶内样本，避免高采样设备只留下极短的窗口。传入的 `fraction` 为逻辑方向的最终分数，0 表示关，1 表示开。

```go
type samplePoint struct{ x, ms float64 }

type flickTrail struct {
	pts [24]samplePoint
	n   int
}

func (t *flickTrail) add(x, ms float64) {
	if ms <= 0 || (t.n > 0 && ms < t.pts[t.n-1].ms) {
		t.n = 0
		return
	}
	p := samplePoint{x, ms}
	if t.n > 0 && math.Floor(ms/4) == math.Floor(t.pts[t.n-1].ms/4) {
		t.pts[t.n-1] = p
		return
	}
	if t.n == len(t.pts) {
		copy(t.pts[:], t.pts[1:])
		t.n--
	}
	t.pts[t.n] = p
	t.n++
}

func (t *flickTrail) choose(fraction float64, rtl bool) bool {
	if t.n < 2 {
		return fraction >= 0.5
	}
	end := t.pts[t.n-1]
	for _, start := range t.pts[:t.n-1] {
		dt := end.ms - start.ms
		if dt > 80 || dt < 16 {
			continue
		}
		v := (end.x - start.x) * 1000 / dt
		if rtl {
			v = -v
		}
		if math.Abs(v) >= 110 {
			return v > 0
		}
		break
	}
	return fraction >= 0.5
}
```

- `PointerPress` 保存初始位置和开关值。`PointerMove` 超过 4 DIP 才确认拖动，使用相对位移保留抓取点。`PointerRelease` 也加入轨迹并重算最终分数，避免最后一个移动事件早于松手。没有可靠时间戳时按中点判定，禁止混用平台时间与墙钟。
- 仅对已经确认的拖动调用 `choose`。短按由 `OnClick` 处理。取消、禁用、失去当前手势时清空轨迹并返回已提交状态。保留 `ui.AfterFrame` 对重复点击的抑制。指针之外的键盘和程序化更新不套用甩动判断。
- 例如，LTR 从关开始，40ms 内向右移动 6 DIP，速度 150 DIP/s，即使未越过中点也打开。同样位移耗时 120ms 且没有快速尾段时按中点返回。高速后停留超过 80ms 再释放，不能靠旧速度切换。最后方向突变的样本需单独回放，若误判偏多再试仅保留最近一个同方向区间。

### 7.2 将填充和玻璃与可见位置关联

当前颜色目标来自拖动是否越过中点，Liquid / Lens 还在 `mix >= 0.5` 时切换轨道材质。计划改成如下连续权重。

```go
func trackWeight(screenPos float32, rtl bool) float32 {
	f := min(float32(1), max(float32(0), screenPos))
	if rtl {
		return 1 - f
	}
	return f
}
```

- 现有 `pos` 已是屏幕方向，颜色权重用上式还原。Solid 延续 `MixOklab`；Liquid 和 Lens 使用从静止色到强调色的连续 Tint，避免每帧重挂节点。自定义 Face 若只接受 bool，保持原 API 和状态语义，不在每帧创建两个重叠的折射层。
- 抬升由真实指针按压或本次指针提交后的在途状态驱动。释放时若 `|pos−目标| > 0.08`，保持透明并允许快速点击开始一次膨胀。首次进入 8% 内或释放后达到 240ms 时锁定回落。之后弹簧即使越界也不能再次点亮。
- 一次指针切换只建立一次在途状态。若点击由 `OnClick` 提交，在知道最终目标后再判定距离。删除旧的独立延迟任务或复用其取消句柄，禁止两个任务控制同一个 `expanded`。在 `ui.Effect` 中读取位置驱动绘制，避免把光学状态写回 `on`。键盘和外部更新只改变位置及颜色。

## 8. E · 按钮、指针和材质 <a id="lighting"></a>

### 8.1 拉力、悬停和速度连续性

在 [follow.Apply](../internal/follow/follow.go) 保留窗口坐标、反方向锚定、横向拉长时纵向变薄和仅向外运动时增加形变。新规则先用于独立 Button、Capsule。`Options.Max`、`Deform`、`NoFollow`、`NoGrowFunc` 等显式配置优先。

| 参数 | 首轮候选 | 适用限制 |
| --- | --- | --- |
| 小按钮位移上限 | `min(6, 2 + 0.06 × 长边)` DIP | 长边 ≤60 DIP，按下点为原点 |
| 大按钮位移上限 | `min(6, 2 + 0.02 × 长边)` DIP | 长边 ≥100 DIP，只计算越过静止边界的距离 |
| 中间尺寸 | 60–100 DIP 做 smoothstep 插值 | 同时插值位移上限和有效拖动距离 |
| 跟随 | `180 + min(80, 0.5 × 长边)` ms / 0 | 每次按下确定一次，元素被拉伸后不重算 |
| 释放 | 440 / 0.42 | 先保持现有反馈 |
| 最大轴向形变 | 小按钮 8%，宽按钮 5%，额外长度 ≤8 DIP | 限制文字被拉宽，保留原有垂直收缩 |
| 轻微双轴 Hover | 横向 +1.5%，240 / 0.20；纵向 +2%，300 / 0.24 | P2，仅精细指针、独立按钮，先做玻璃外轮廓 |

示例让距离只经过一次橡皮筋映射。`lo / hi` 为按下时未受跟随变换的窗口边界。若选用下列直接位移，移除同路径上旧的 `limit × Soft(d, pull)/pull`，避免二次衰减。工具栏、列表及受约束卡片先保留原策略。

```go
func pullAxis(now, down, lo, hi, size float32) float32 {
	t := min(float32(1), max(float32(0), (size-60)/40))
	t = t * t * (3 - 2*t)
	outside := now - min(hi, max(lo, now))
	d := (1-t)*(now-down) + t*outside
	limit := min(float32(6), 2+size*(0.06-0.04*t))
	return limit * d * 0.55 / (limit + 0.55*float32(math.Abs(float64(d))))
}
```

[liquid.spring.sample](../liquid/liquid.go) 在初版评审时从当前值重新采样 `Progress`，补写悬停方案时已保存 `value、velocity、lastTime、target`。悬停与按压切换继续使用该积分路径。先按旧目标积分至当前时刻，再改变目标，同一帧多次 Paint 与 GlowBox 采样只推进一次。检查包导入关系，必要时将无 UI 依赖的积分器抽到独立内部包。保留 `PreserveInteraction`；只有明确要求松手即停止外扩的几何通道才切断正速度。

### 8.2 光源扩散和材质联动

补写悬停方案时，[glow.TrackSample / DrawSample](../internal/glow/glow.go) 已支持 `Sample{X, Y, Strength, Spread}`。旧的 `Track / Draw` 路径只传强度与坐标，接入第 8.3 节的组件应成对迁移采样和绘制。下表为按压通道的目标，光源位置取最后有效指针坐标。

| 阶段 | 强度 | 半径 | 几何与材质 |
| --- | --- | --- | --- |
| 按下 | 100ms EaseOut 到 1 | 180ms 从 0.65R 到 R | 当前帧点亮，按压放大由一个通道负责 |
| 按住 | 保持，短按最短可见 80ms | 跟随触点，保持 R | 贴合圆角裁切，避免越界拖动照亮整栏 |
| 松手 | 150ms EaseOut 到 0 | 在淡出期间至 1.08R | 固定最后触点，退出后把 Spread 复位 |
| 取消 / 降级 | 跳过最低保持 | 静态或关闭 | 不留残光，不阻断颜色反馈 |

沿用现有 `R = clamp(0.9 × 长边, 36, 180)` DIP、亮色峰值透明度 0.30、暗色 0.16。覆盖层级较多时先将整栏光照权重试降到独立按钮的 0.25，避免与选中块叠加。`ReduceMotion` 下不扩散、不追随装饰光；高对比度或 `ReduceTransparency` 下关闭多余折射与方向光。

材质使用独立、单调的 `u = clamp(Glass,0,1)` 驱动光学混合。几何用允许小范围过冲的 `Bloom`。优先复用 Slider 已有阶段，静止层权重 `1−u`，浮层权重 `u`，阴影 Y 从 1 到 5 DIP，模糊从 3 到 13 DIP。折射与边缘强度沿用各皮肤已有上下限。若某材质已在 `PaintStrength` 中乘权重，核对是否还在参数中重复相乘，避免早期几乎看不见、后段突然显现。先对照亮暗文字、彩色图片、纯色底，再推广到 Toggle 和 Button。

### 8.3 桌面鼠标悬停与移动反馈 <a id="hover"></a>

**预期手感**　鼠标刚进入 Slider，轨道就稍微亮起来。指针沿轨道移动，亮点跟到手边，数值不变。停在滑块上，滑块轻微变厚，提示可以抓取。按下后沿用第 6 节的抓取和放大。松手时若鼠标仍在滑块上，回到微微变厚的状态，移走才完全复原。横扫一排控件时只看到短促的颜色变化。

#### 8.3.1 从参考框架取哪些行为

| 参考实现 | 源码中的关键值 | GoGlass 取舍 |
| --- | --- | --- |
| [鼠标进入](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L1417-L1425)与[缩放目标](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L852-L860) | 启用 `swell`、可用且为鼠标才触发。宿主悬停 1.04、按下 1.08，均受 `1 + 12 / 宽度` 限制 | 按下和悬停选择同一通道的不同目标。桌面优先给颜色反馈，只有留白足够的独立按钮试验轮廓变化 |
| [双轴弹簧](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/engine.ts#L591-L596)与[轮廓计算](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L990-L1004) | 额外增长系数 0.08。宽、高的 `ω / ζ` 分别为 17 / 0.42、12 / 0.34，按第 2.1 节换算约 370 / 0.58、524 / 0.66 | 宿主比例和玻璃轮廓分开计算，不能把 1.04 当作最终外形倍率。保留横向先到、纵向稍晚的节奏，幅度按第 8.1 节缩小 |
| [指针光](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/engine.ts#L2862-L2871)、[卡片](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-card.tsx#L125-L133)与[分段栏](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-tabs.tsx#L95-L109) | 光线方向相对玻璃中心计算，按 0.5° 取整。卡片与分段栏底板关闭 `swell`，普通未选中标签通过变色提示 | 大面积表面只移动亮边，密集行只改变当前项颜色。复用已有光照绘制，角度量化仅在方向光路径评估 |

#### 8.3.2 每类组件的反馈

下表区分补写本节时工作区**已有的反馈**和**拟新增的反馈**。优先实现 E1，先确认静止鼠标能看出控件可交互，再评估 G 的形变。所有增量只改绘制，布局、命中框、焦点、业务值和读屏状态保持原样。

| 组件及入口 | 已有的反馈 | E1 首轮方案 |
| --- | --- | --- |
| [Slider](../components/slider/slider.go) | `glow.Track` 在按下后开始采样 | 整条轨道叠加 `t.Hover`，权重 0.35，保留已填充区分界。局部光跟随鼠标。仅靠近滑块并停留 50ms 后宽高变为 1.04 × 1.06，22 × 18 DIP 对应 22.88 × 19.08 DIP |
| [Toggle](../components/toggle/toggle.go) | 按压光及切换时的滑行 | 进入开关本体立即提亮边缘，停留 50ms 后圆钮等比 1.05。开、关两端中心固定，保留轨道颜色含义。外部关联标签只提示文字，禁止预切换 |
| [Button](../components/button/button.go) | `hover` 已驱动 Solid、Liquid 和动态皮肤，Link 有下划线 | 独立实体按钮补局部光。Ghost、Link 和密集工具栏沿用底色、文字或下划线，缺过渡的底色补 100 / 150ms。G 才试验双轴外轮廓 |
| [Card](../components/card/card.go) | 交互卡片已有 150ms 着色，默认 Solid 可跟随指针亮边 | 复用现有亮边和淡入，首次有效坐标直接定位。进入卡片中的按钮时让出局部光。尊重 `LightNone`，普通内容卡片不加反馈 |
| [Capsule](../components/capsule/capsule.go) | 已上移 2.5 DIP、放大至 1.035，弹簧 240 / 0.22，悬停光权重 0.32 | 保留特有手感和已有配置。复核按压与悬停交接，不再添加第二层抬升或光斑 |
| [Tabs、Segmented 等共享行](../internal/lifted/strip.go) | 未跟踪手势时，标签已有 `0.65 × hover` 权重 | 保留标签过渡。若亮暗背景上仍难辨识，只给未选中行补权重 0.25 的 `t.Hover` 底色。选中块、托盘及指示线保持原位 |
| [Checkbox](../components/checkbox/checkbox.go)、[Radio](../components/radio/radio.go) | 未选中时 Solid 底色直接切换 | 未选中填充用 `MixOklab` 在 `t.Field` 和 `t.Hover` 间过渡。已选中只提亮边框，不触发勾选或圆点动画 |
| [Input](../components/input/input.go) | 内置按钮已有悬停变色，输入框边框已有 150ms 颜色过渡 | 可编辑且未聚焦的 Solid 输入框新增悬停目标 `t.FieldEdge.MixOklab(t.FocusLine, 0.35)`，沿用 150ms。错误、焦点、只读和禁用优先，不移动文字、光标或图标 |
| [Table](../components/table/table.go) | 已有行悬停、可排序表头变色和列宽调整柄高亮 | 保留已有颜色动画。拖动时暂停行反馈，进入调整柄时突出分界线，避免同时增强整列或移动表头 |
| [Sidebar](../components/sidebar/sidebar.go)、[Command](../components/command/command.go)、列表及菜单行 | 部分行已有悬停高亮或活动项逻辑 | 只为缺少过渡的行补 80ms 进入、100ms 离开。连续扫过时仅当前行增强，上一行淡出。键盘切换活动项时立即同步，沿用原有选择、预览和子菜单逻辑 |

**材质分工**　[原生玻璃](../vendor/github.com/egoist/mygo/plugins/glass/glass.go) 在交互模式下已有 120ms 悬停过渡，[Lens](../liquid/liquid.go) 已有 160 / 0 的悬停弹簧。上述路径直接使用材质的边缘和着色，缺少局部光时再补一处。Solid 使用主题颜色。自定义 Face 继续接收已有的 `hovered`，不强加额外轮廓。非交互正文、分隔线、禁用和加载中的控件不新增悬停动画。

#### 8.3.3 时间线、光强和中断

| 事件 | 立即执行 | 后续动画与边界 |
| --- | --- | --- |
| 移入 0ms | 启动底色或边缘，目标权重 `H=1`，下一可绘制帧可辨 | 默认 EaseOut 100ms。首次有效坐标到达才亮局部光，禁止从左上角或中心飞入 |
| 区域内移动 | 只更新坐标和滑块邻近判断 | 坐标用 140 / 0 的临界阻尼弹簧追随。静止后停止请求帧，不随每次 Move 重播淡入或重置计时 |
| 连续停留 50ms | 在符合条件的区域启动尺寸变化 | Slider、Toggle 进入 200 / 0.12，退出 180 / 0。G 的独立按钮用第 8.1 节两轴参数，每边最多外扩 1.5 DIP。尺寸始终受可绘制空间限制 |
| 按下、拖出、再次移入 | 取消待触发的停留任务，按压接管坐标和尺寸目标 | 当前视觉尺寸连续转向按压目标，禁止相乘。拖动中经过其他项不启动新悬停。Slider 不提前触发 `Bloom`，Toggle 不写入 `pos` |
| 松手 | 在原组件内返回悬停，外部返回静止 | 由最后有效位置重新判定邻近。原先已满足停留条件且仍在区内可直接返回小幅目标，禁止先缩至 1 再放大。按压光按第 8.2 节消退 |
| 移出、快速折返 | 固定最后的光源位置，取消停留，目标 `H=0` | EaseOut 150ms 淡出，无最短保持。折返时从当前强度接续，重新判定停留。未满 50ms 就离开时，尺寸始终为 1 |
| 取消、窗口失焦、节点卸载或禁用 | 清除邻近标记、有效坐标、延迟任务与悬停权重 | 禁止迟到的任务重新点亮。重新获得焦点时等待有效命中，不能复用失焦前的位置 |

**几何示例**　120 × 36 DIP 的独立按钮在 G 档静止悬停时，玻璃目标为 121.8 × 36.72 DIP，两边各多 0.9 DIP，上下各多 0.36 DIP。文字和图标保持原尺寸。沿静止中心绘制，先限制每轴的总增量为 3 DIP，再与两侧可用留白的两倍取较小值。裁切、`NoGrow` 或相邻项间距不允许时退回只变色。

**光强示例**　E1 局部光使用第 8.2 节的 `R`，悬停半径固定为 `0.75R`，强度为 `0.24 × H`。按现有 `DrawSample` 折算，亮色峰值透明度约 0.072，暗色约 0.038。裸轨道与文字区域若对比不足，先把 0.24 降至 0.16。悬停和按压只画一次光，以下代码演示交接。

#### 8.3.4 关键代码与事件接线

**设备与邻近判断**　[MyGo Preferences](../vendor/github.com/egoist/mygo/ui/material.go) 表达设备能力，`OnHover` 只提供进出状态，无法精确识别本次设备。默认允许支持悬停的精细主指针。混合设备须有实际的无按键移动样本才开放附加指针路径。监听到 `PointerTouch` 时清空已有鼠标状态并抑制重入，直到下次无按键移动。`touchBlocked` 在此期间为真。

```go
func hoverAllowed(p ui.Preferences, moved, touchBlocked bool) bool {
	primary := p.Hover() && p.Pointer == ui.PointerFine
	other := moved && p.AnyHover() && p.AnyPointer == ui.PointerFine
	return !touchBlocked && (primary || other)
}

func nearThumb(x, y float32, rest ui.Rect, wasNear bool) bool {
	if rest.W <= 0 || rest.H <= 0 {
		return false
	}
	pad := float32(3)
	if wasNear {
		pad = 6
	}
	return x >= rest.X-pad && x <= rest.X+rest.W+pad &&
		y >= rest.Y-pad && y <= rest.Y+rest.H+pad
}
```

`rest` 用当前值、方向和未放大尺寸计算，坐标与指针同为组件本地 DIP。进入范围外扩 3 DIP，离开范围外扩 6 DIP，避免鼠标贴着边缘反复切换。先判定组件命中，再判断邻近，不能借此扩大可点击范围。停留计时从进入邻近区开始，鼠标在轨道另一端停留不计入。

**合并光源**　下例拟放在 `internal/glow`，使用现有 `Sample`。在项目内的独立测试包中导入 `github.com/kevintao/goglass/internal/glow`，在包内落地时去掉 `glow.` 前缀。`h` 是带淡出的局部光权重，只有取得有效坐标后才能升高。`press` 来自 `TrackSample`，包含短按保持与退出尾段。

```go
func mergeHoverLight(x, y, h float32, press glow.Sample) glow.Sample {
	a := 0.24 * min(float32(1), max(float32(0), h))
	b := min(float32(1), max(float32(0), press.Strength))
	peak := max(a, b)
	if peak <= 0.004 {
		return glow.Sample{}
	}
	q := b / peak
	return glow.Sample{
		X:        x + (press.X-x)*q,
		Y:        y + (press.Y-y)*q,
		Strength: peak,
		Spread:   0.75 + (press.Spread-0.75)*q,
	}
}
```

强度取较大值，按压光达到悬停光强时完全接管位置和半径。按下期间把悬停坐标锁到按下点，保持已亮的权重作为下限，拖出时允许其淡出。松手后若仍在组件内，先用释放点接续，再接收自由移动。绘制前将局部坐标加上事件宿主原点 `r.X、r.Y`，用现有圆角和实际玻璃框调用一次 `glow.DrawSample`。若玻璃框相对宿主外扩，不再加一次外扩偏移。Card 的方向亮边和 Capsule 自绘光沿用各自路径。

**接入顺序**

1. 在 [MyGo 事件入口](../vendor/github.com/egoist/mygo/ui/engine.go) 中，`OnHover` 和 `OnPointerMove` 各只有一个回调槽。复用 Button 的 `hover` 信号，在 Card、Capsule 的原回调中分发，避免再调用会安装两个回调的 [light.Track](../internal/light/light.go)。只在需要局部光或邻近判断的组件接收坐标。按压沿用原 `OnPointer` 路径，保持 [follow.Apply](../internal/follow/follow.go) 对拖动变换的控制。
2. `OnHover(true)` 可以先于定位样本，也可能来自布局重算。先点亮底色。首次 `OnPointerMove(x,y)` 对两轴 `ui.Animated` 调用 `Jump`，后续以 `Animate` 重定向。每帧只绘制最新位置，坐标变化不写回布局。短暂离开又返回时若光仍可见，从旧位置平滑转向新样本，完全熄灭后再清空旧位置。
3. [输入分派](../vendor/github.com/egoist/mygo/ui/input.go) 会让祖先同时悬停，移动事件交给命中路径中最内层的监听者。嵌套交互区由子控件进出显式通知父卡片暂停或恢复局部光。父级保留基础着色，恢复跟随前等待新的有效坐标，防止光卡在子控件边界。
4. 只在停留资格从假变真时调用 `c.After(50*time.Millisecond, …)`。保存取消函数，退出邻近区、按下、失焦、切换为禁用或卸载时取消，`ui.OnCleanup` 兜底。回调再次检查命中、可用性和按压状态。`ui.Effect` 订阅动画值并按需 `Repaint`，不新增持续运行的帧循环。
5. `ReduceMotion` 直接切换静态底色或描边，取消尺寸、位移、跟光与等待。`HighContrast`、`ReduceTransparency` 使用清晰的主题描边或实色，关闭装饰光与新增玻璃层。键盘焦点和错误提示始终可见，空格键按压不合成鼠标坐标。切换偏好或皮肤时同步清理不再适用的动画。

## 9. F / G · 弹层、列表和次级反馈 <a id="surfaces"></a>

### 9.1 退出和补位生命周期

优先使用 [MyGo Transition](../vendor/github.com/egoist/mygo/ui/transition.go) 和 [sty.Enter / sty.Exit](../vendor/github.com/egoist/mygo/style/attr.go)。它们允许被 Show、For 或浮层移除的节点完成视觉退出，退出期间不再接收输入、占布局空间或持有焦点。已使用 `motion.Enter` 操作同一属性的组件要移除旧驱动，避免透明度和位移叠加。所有固定时长以毫秒计。

| 组件 | 入场候选 | 退场候选 | 特别处理 |
| --- | --- | --- | --- |
| [Dialog](../components/dialog/dialog.go) | 保留原 Pop 弹簧，0.96 → 1 | 150，1 → 0.97 并淡出 | 让遮罩与面板协同，检查 DialogBase 自带 fadeWith，避免乘两次透明度 |
| [Drawer](../components/drawer/drawer.go) | 260，从边侧移动 48 DIP | 200，向同侧移动 24 DIP | 保留左右方向，若后续加手势先验证与内容滚动的冲突 |
| [Popover](../components/popover/popover.go) | 180，距锚点方向 5 DIP，0.95 → 1 | 125，沿原方向收回 | `Flip: true`，检查窗口边缘翻转，按实际锚点调整缩放原点 |
| [Dropdown](../components/dropdown/dropdown.go) | 180，整层打开 | 150，整层淡出 | 快速输入搜索不重播，键盘连续导航取消装饰追赶 |
| [Toast](../components/toast/toast.go) | 保留 Slide 弹簧和 18 DIP 位移 | 150，朝边缘移动 8 DIP | 启用 Position 补位，使用稳定 ID，自动过期按原时间 |
| [Accordion](../components/accordion/accordion.go) | 高度 220，内容淡入 150 | 内容先淡出 100，高度 180 | 先收拢再卸载，快速反向从当前高度接续 |
| [Command](../components/command/command.go) | 快捷键立即显示、聚焦 | 快捷键立即关闭 | 指针触发可保留轻量透明度反馈，输入不得等待 |

Toast 的样式示例，`top` 来自组件位置，`entry` 传入 `motion.Slide`。对已存在的列表项做位置过渡，按原先方向进出。

```go
func toastMotion(el ui.Element, top bool, entry ui.Animation) {
	sign := float32(1)
	if top {
		sign = -1
	}
	el.Style(
		sty.Enter(sty.Y(18*sign), sty.Scale(0.96), sty.Opacity(0)),
		sty.Exit(sty.Y(8*sign), sty.Scale(0.98), sty.Opacity(0)),
		ui.Animate(&ui.Transition{
			Animation: entry,
			Pose:      true, Opacity: true, Position: true,
			ExitDuration: 150 * time.Millisecond,
			ExitEase:     ui.CubicBezier(0.23, 1, 0.32, 1),
		}),
	)
}
```

保留 `Stack.Dismiss` 立即删除数据和 `Clear` 释放切片的语义。视图用原有 `ui.For` 的 ID 处理退出。验证离场快照不会继续触发 Action、二次 Dismiss 或读屏播报。尤其检查底部堆叠时列容器自身高度变化带来的位移，若只设置 Position 仍有跳动，改由固定窗口坐标的父容器统一计算补位，避免叠加两次位移。

Accordion 需要保留占位高度。用稳定的外壳负责高度和裁切，内部内容按自然宽度测量。展开至稳定后恢复自动高度；关闭时先把焦点移回标题，并立即禁用内容输入与读屏，再将外壳从当前高度收至 0。用完成状态和当前 open 决定是否卸载，不能让上一次关闭的定时器误删重新展开的内容。减少动态效果时直接切换高度。复用现有 ItemIDs，切换皮肤和行重排不重建正文。

### 9.2 Popup 的时间编排

保留 [LiquidMorph 的多通道](../components/popup/popup.go)、[IOSMorph](../components/popup/ios_morph.go)、[DropMorph](../components/popup/drop_morph.go) 和 [可逆时钟](../internal/morph/transition.go)。三种模式按各自用途调节。

| 模式 | 现有展开 / 收起 | 默认策略 | 快速模式首轮候选 |
| --- | --- | --- | --- |
| LiquidMorph | 550 / 350，包含位移弹簧周期和定时通道 | 保留液桥和 `contentFits`，短菜单可选错开 | 位置周期 360 / 280，尺寸单独定时 220 / 160，原比例调整黏连时长 |
| IOSMorph | 420 / 560，时间轴 | 使用当前采样轨迹，整体内容渐显 | 250 / 200，保留主轴、收颈和同轨折返 |
| DropMorph | 560 / 560，时间轴 | 保留液滴和拖尾 | 250 / 200，单独核对长按钮、圆按钮和四方向 |

快速模式的目标为常用短菜单约 250ms 内可操作、关闭后约 200ms 内视觉退场。表中为起始参数，弹簧周期无法保证这些时间，需测 `contentFits`、最后一次绘制和卸载时间再调整。用户显式的 `OpenDuration`、`CloseDuration` 和自定义曲线优先。手动进度预览保持可重复，不混入实时计时器。

**错开只用于明确知道选项顺序的短列表**。`popup.New` 的任意 content 回调可能包含表单或自定义布局，不对子树自动遍历。候选为容器展开约 85% 后开始，每项间隔 40ms，最多错开前三个间隔，单项渐显 150ms，最大额外延迟 120ms。关闭时从各项当前透明度同时淡出 100ms。容器入场和交互仍以已有裁切及 `contentFits` 为准。首个可操作时刻若仍有不可见的可点击项，立即结束错开，避免盲点。搜索、键盘、长列表、快速模式和 ReduceMotion 直接整体显示。

```go
func revealAlpha(elapsed time.Duration, index int) float32 {
	delay := time.Duration(min(3, max(0, index))) * 40 * time.Millisecond
	t := float32(elapsed-delay) / float32(150*time.Millisecond)
	return ui.EaseOut(min(float32(1), max(float32(0), t)))
}
```

`elapsed` 从触发内容揭示时起算。所有行复用同一帧时间。快速关闭又打开时从各项当前值重新定向，不重新从零延迟。列表项只改变绘制透明度，不能每帧重建内容。

### 9.3 次级反馈和全局节奏

- **浮动 Tabs 越界**。选中块先在端点制动，再把越界部分交给托盘，水平上限 5 DIP、垂直上限 3 DIP，目标形变 ≤1.5%。仅 Floating 生效，Docked 继续贴边。首轮只处理越界，栏内拖动维持稳定。
- **Checkbox 与 Radio**。勾选使用两段折线，按真实路径长度分配进度。色块沿用 150ms，勾线总时长 160ms，取消时从当前进度反向。混合状态单独显示横线。Radio 先显示填充再让圆点到位，保持中心不动。键盘连按与 ReduceMotion 使用静态符号和颜色。
- **节奏开关**。先在 Gallery 内给同一控件提供 Default / Quick 对照，按实例读取，避免改写共享全局变量。Quick 仅压缩弹层和内容时序，不改变拖拽坐标、物理单位、按键处理或甩动阈值。系统减少动态效果始终优先。经过对照评审后再决定是否公开配置。

## 10. 验证、性能和发布 <a id="verification"></a>

**第 1–11 节验证范围**　14 段 Go 示例提取到临时测试包后，使用本项目 vendor 依赖编译通过。独立样例覆盖释放等待与取消、形变方向、滑块尺寸和相对拖动、甩动方向与停顿、精度换算、错开结束时间、悬停设备条件、邻近边界和光源交接。组件集成、真实 GPU 画面、性能及下列拟新增测试仍需在实施阶段验证。

### 10.1 可执行的现有测试

补写第 8.3 节时，使用 vendor 依赖复测原释放矩阵 108/108 通过。下列悬停相关的 5 项既有测试也已通过，分别覆盖 Link 内容、卡片反光、Capsule 形变、Tabs 光源和 Sidebar 选中块。它们仅说明已有交互的基线，新增行为按第 10.2 节验收。

```sh
GOWORK=off go test -mod=vendor -count=1 ./components/button ./components/card ./components/capsule ./components/tabs ./components/sidebar \
  -run '^Test(LiquidLinkKeepsContentOnHover|InteractiveReflectionFollowsPointer|Capsule_HoverPressAndDragDeform|GlowFollowsThePointer|PaneOnlyMovesWhenSelectionChanges)$'
```

从仓库根目录执行。以下第一条检查原代表性失败用例，第二条覆盖全部 108 组，后两条分别针对重点包与全仓。未设置矩阵环境变量时，根测试默认仅跑暗色 1×，会漏掉本次问题。

```sh
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=vendor -count=1 . -run '^TestReleaseGlassSettlesOnce$/^Light$/^3x$/^tabs$/^Solid$'
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=vendor -count=1 . -run '^TestReleaseGlassSettlesOnce$'
GOWORK=off go test -mod=vendor -count=1 ./internal/motion ./internal/lifted ./internal/follow ./internal/morph ./liquid ./components/{tabs,segmented,sidebar,pagination,slider,toggle,button,checkbox,accordion,dialog,drawer,toast,popup,popover,dropdown,command}
GOWORK=off go test -mod=vendor -count=1 ./...
```

第三条依赖 zsh 或 bash 的大括号展开。使用父级多模块工作区时，可另跑 `GOGLASS_RENDER_MATRIX=1 go test -mod=readonly -count=1 . -run '^TestReleaseGlassSettlesOnce$'` 对比本地 MyGo。两套依赖的结果分开保存。若依赖升级，应记录新版本和基线变化。

### 10.2 应补充的回归用例

下列用例为拟新增覆盖。确定性轨迹用 `ui.NewRecorder` 传绝对时间，按 `i × time.Second / hz` 构造第 i 帧，避免将 16ms 当成精确 60Hz。测试中禁止依赖真实 sleep。

| 用例和建议位置 | 操作 | 验收条件 |
| --- | --- | --- |
| [release_test.go](../release_test.go) | 原矩阵外增加文字 / 空白 / 轮廓分区，覆盖至实际停止后 3 帧 | 原用例平均通道差 ≤4，108/108；几何可以回弹，Glass 退出后不能二次升高 |
| [tabs/slide_test.go](../components/tabs/slide_test.go) | 60 ↔ 120 DIP 的异宽选项，两方向在相同时间采样 | 无边界裁切时基础中心路程差 ≤0.5 DIP；零 dt 重定向时姿态不变 |
| [lifted/preview_test.go](../internal/lifted/preview_test.go) | 32ms 轻点、80ms 远点、拖动后取消、外部选择 | 无二次抬升，未提交前仅预览，程序更新不抬栏，取消不回调 |
| `internal/motion/flex_test.go` | 加速、恒速、减速、反向、零 dt、80ms 长帧、恢复窗口 | 目标可正可负，绝对上限有效，无 NaN，1s 内静止 |
| `components/segmented` | 外部延迟确认、拒绝、Pending 转移、删除选项 | 不私自写回，不重复 OnSelect，不悬挂，拒绝只反馈一次 |
| [slider/effects_test.go](../components/slider/effects_test.go) | 3 档尺寸，边缘抓取、轨道点击、Steps、RTL、拖至端点 | 首次抓取值不变，填充与滑块中心偏差 ≤0.5 DIP，1s 内形变归零 |
| [toggle/toggle_test.go](../components/toggle/toggle_test.go) | 6 DIP / 40ms、慢拖、停住、取消、RTL、时间戳为 0、空格键 | 符合第 7 节，提交变化至多一次，Checked 与业务值同步 |
| `internal/glow`、[follow_test.go](../internal/follow/follow_test.go) | 连续按压 5 次、跨控件悬停、按压期间换皮肤 | 保留方向和速度，光源不跳回中心，取消后不残留，无双重放大 |
| Slider、Toggle 悬停 | `MoveTo` 进入轨道、进入滑块后分别停留 32 / 64ms，跨越 3 / 6 DIP 边界，移出后等待 1s | 下一可绘制帧底色变化，短停不放大，长停仅尺寸变化。中心、值、焦点与回调计数不变，移出完全复原 |
| Button、Card、Capsule 与密集行 | 32ms 换一项，卡片 → 子按钮 → 卡片，移出 60ms 内折返，跟光途中按下并拖出释放 | 无双光源、重复缩放或从原点飞入。按下只提交原有操作，取消无提交。驻留后静止，不持续重绘 |
| 设备与生命周期 | `SetPreferences`、`UsePointer`、`SetFocused(false)`，停留 32ms 时禁用、移除节点或切换皮肤，再 `Advance` 1s | 触摸不残留悬停，键盘焦点可见，减少动态效果时只见静态反馈，迟到的任务不能点亮旧节点 |
| [popup_test.go](../components/popup/popup_test.go) | 各模式展开 25% / 50% / 75% 折返，窗口边缘翻转 | 首帧连续，遮罩、焦点、命中同步，保留内容可提前操作的现有测试 |
| [toast/lifecycle_test.go](../components/toast/lifecycle_test.go)、Dialog、Accordion | 连续关闭、删除中项、快速重开、焦点在正文时收起 | 旧节点不能操作，业务数据及时释放，补位无闪跳，焦点回到有效触发器 |

手势样例可直接验证第 7 节的纯函数，再用 `ui.NewTester` 覆盖完整组件。下例另需导入 `testing`。

```go
func TestFlickDirectionAndPause(t *testing.T) {
	var trail flickTrail
	trail.add(0, 1000)
	trail.add(6, 1040)
	if !trail.choose(0.33, false) || trail.choose(0.67, true) {
		t.Fatal("flick direction must respect RTL")
	}
	trail.add(6, 1140)
	if trail.choose(0.33, false) {
		t.Fatal("a stopped drag must use the midpoint")
	}
}
```

### 10.3 真实窗口与性能

```sh
GOWORK=off go run -mod=vendor ./examples/gallery -page "Tab bars"
GOWORK=off go run -mod=vendor ./examples/gallery -page "Slider"
GOWORK=off go run -mod=vendor ./examples/gallery -page "Switch"
GOWORK=off go run -mod=vendor ./examples/gallery -page "Liquid Popup"
```

桌面悬停先在 Slider 和 Switch 各做一轮无点击操作。用鼠标和触控板分别从空白移入、停留 500ms、缓慢横移、快速扫出，再做一轮按下拖出、松手、折返。记录首次变色、首次尺寸变化、最后一帧重绘，检查静止指针附近是否有边缘闪烁。再用嵌套卡片和密集按钮检查光源归属。

同法检查 Segmented、Sidebar、Buttons、Toast、Dialog、Accordion。用相同窗口尺寸、背景、皮肤和输入轨迹对比基线与候选版本，记录机器、渲染后端和刷新率。先按正常速度操作，再用慢放回看。图库自动截图仅用于定位画面，无法判断速度连续性。

| 测量项 | 方法与候选验收线 |
| --- | --- |
| 首次响应 | 记录按下至第一帧可见反馈，空闲状态下不晚于下一次可绘制帧，40ms 过滤只作用于放大 |
| 跨帧率一致性 | 60 / 90 / 120Hz 重放相同时间戳轨迹，比较相同物理时刻；基础中心偏差 ≤1 DIP，额外拉伸峰值差 ≤2 个百分点 |
| 帧时间 | 同机预热后连续拖动 10s，重复 3 次，记录 CPU 和 GPU 的 p50 / p95 / p99 与超预算帧占比；60 / 90 / 120Hz 帧预算分别约 16.67 / 11.11 / 8.33ms |
| 退出与空闲 | 释放后 1s 内回到稳定状态，连续观察 2s，不应由静止控件请求新帧。检查 Overlay、计时器和 FrameLoop 是否停止 |
| 绘制范围 | 对比单控件、多个控件及滚动列表；统计可见折射层、额外背景采样和每帧分配，不允许每个菜单项新增独立玻璃层 |
| 可访问性 | 运动中切换 ReduceMotion、ReduceTransparency、主题、窗口 Zoom 和显示器倍率，检查状态与焦点不丢失。高对比度下保留清晰边缘 |

以上为验收目标，尚无真实 GPU 性能实测。若预期响应没有改善或成本显著上升，优先撤回双轴悬停、额外扩散、行错开和容器跟随。保留已验证的收尾修复、输入一致性与无障碍路径。更细的材质使用限制见 [玻璃性能指南](glass-performance-guide.zh-CN.md)。

### 10.4 合并检查

- [ ] 每个阶段独立提交并记录修改前后的参数、复现步骤、测试输出和正常速度录屏。A 的对照实验不得随产品代码发布。
- [ ] 原矩阵、组件测试及全仓测试通过，新增用例覆盖目标行为。已知失败要单列，不通过调低阈值、跳帧或关闭皮肤处理。
- [ ] 三种皮肤、明暗模式、1× / 2× / 3×、键盘、RTL、取消、禁用、快速反向和动态更新已覆盖。
- [ ] 在未参与动画的页面复核默认视觉。自定义 Face、显式动画参数、业务信号、焦点和生命周期兼容。
- [ ] 参数落定后同步 [COMPONENT_GUIDE.md](../COMPONENT_GUIDE.md) 与相关组件注释，明确秒、毫秒、DIP、物理像素及弹簧周期的区别。

## 11. 参考源码与责任边界 <a id="sources"></a>

| 主题 | 固定版本源码 | 本方案采用的思路 |
| --- | --- | --- |
| [桌面悬停](#hover) | [悬停与按压倍率](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L230-L234) · [尺寸限制](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L750) | 依据控件密度选择颜色、方向光或轮廓变化，按下接管同一尺寸目标 |
| 按钮跟随、光源、节奏 | [engine.ts](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/engine.ts#L391-L824) · [glass-layer.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-layer.tsx#L852-L880) | 速度连续、按尺寸调整阻力、光源独立扩散 |
| 选中块 | [glass-tab-bar-motion.ts](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-tab-bar-motion.ts#L37-L315) · [glass-lens.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-lens.tsx#L368-L402) | 两套独立实现，分别参考中心形变、最短保持和相对到达距离 |
| 手势与光学 | [RangeSlider.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/controls/RangeSlider.tsx#L50-L196) · [Switch.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/controls/Switch.tsx#L40-L158) · [physics.ts](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/controls/glass/physics.ts#L112-L149) | 抓取偏移、甩动方向、在途透明化和材质联动 |
| 弹层与退出 | [glass-popup.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-popup.tsx#L354-L401) · [glass-dialog.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-dialog.tsx#L100-L108) · [glass-toast.tsx](https://github.com/bilalgursen/liquid-glass/blob/38ed8b9b2792e80cc6878230f395318a9c1d4d61/src/components/liquid-glass/glass-toast.tsx) | 容器和内容的显现顺序、非对称退场、列表补位 |

文中候选代码按 GoGlass 的现有接口设计。若后续直接移植外部实现，保留相应源文件的许可和作者声明，尤其注意 TabBar 文件头记录的上游来源。

## 12. 全组件动效强度与应用 API <a id="policy"></a>

### 12.1 读法与交付范围

第 1–11 节保留专项推导和早期实验。第 12–16 节按本次工作区的 49 个组件包逐项补全。查控件时先看[总表](#catalog)，再看对应条目的源码、悬停区域、其它状态与验收动作。第 13 节是各组件的首轮目标，优先于第 8.3 节的通用建议。第 14 节给出可复用的核心代码，第 16 节说明当前失败与交付条件。**覆盖表示已有设计决策，交付状态以实现和测试为准。**

- **先定命中区域**。一张卡片内的正文、按钮和菜单可以有三种等级。默认等级按本体或主要操作面计，容器自己的背景不继承子控件的强度。子项离开后归还局部光，见[第 15 节](#ownership)。
- **先保留语义，再缩减装饰**。关闭悬停时仍可查看图表读数、识别当前菜单项、打开提示、选中文字、拖动和使用键盘。由业务状态决定的 0 → 1 进度、焦点环、校验错误、活动项、选中对比度和读屏值始终完整。
- **单位**。下文 `S(周期毫秒, Bounce)` 表示弹簧，`100 → 150ms` 表示进入、退出两段定时 EaseOut。`H` 为 0–1 的可见悬停进度。颜色权重乘主题色现有 alpha 或作为 `MixOklab` 的混合因子，不能把权重直接当作白色遮罩透明度。位置和尺寸用 DIP。除明确注明的现值外，全部数值都是待实测的候选值。

### 12.2 四档鼠标移入与移出

| 等级 | 适用区域 | 移入、停留、移动 | 移出及上限 |
| --- | --- | --- | --- |
| **强反馈** `Strong` | 可抓取滑块、开关、独立玻璃按钮、可操作胶囊 | 底色立即启动，100ms 达目标。指针光最高 0.24，半径 0.75R，位置 S(140,0)。停留 50ms 后轻微膨胀，独立按钮宽高 +1.5% / +2%，S(240,0.20) / S(300,0.24) | 光 150ms 淡出，尺寸 S(180,0) 返回。独立按钮每边 ≤1.5 DIP。组件特殊上限见第 13 节，快速穿过不放大 |
| **中反馈** `Medium` | 可选行、输入框、可交互卡片及图表命中区 | 边缘提亮或背景渐变，权重 0.35H，局部光可选且 ≤0.12H。100ms 进入，密集行 80ms。常规外框倍率 1 | 150ms 淡出，密集行 100ms。只在局部绘制，不抬升整块表面 |
| **弱反馈** `Weak` | 链接、关闭图标、面包屑、次要操作 | 80ms 向前景色混合 0.65H，或令预留的 1 DIP 下划线渐显。无文字时只改变已有图标、刻度或描边颜色 | 100ms 淡出，不改字重、布局、光源或形状 |
| **无反馈** `None` | 纯展示、仅承载子项的外壳、禁用区域 | 移入、移动、移出均不产生装饰变化。倍率 1、光强 0、延时任务 0。没有操作语义时不加手形光标 | 不为悬停注册新追踪器。已有功能事件和与鼠标无关的数据、加载状态照常运行 |

强档独立按钮对应第 8 节 G 阶段完整效果，E1 阶段先以中档上限发布。Slider 和 Toggle 的可抓取部位可先验证强档。各档用一套目标值，禁止从弱到强叠加三次绘制。若只容得下颜色变化，自动降到中或弱。`None` 也适用于原来有悬停光的组件，需要清除旧路径的装饰输出。

### 12.3 应用如何配置 <a id="feedback-api"></a>

**拟新增 API，尚未发布。** 新包 `github.com/kevintao/goglass/feedback` 只承载策略和纯函数，组件继续按 [Functional Option 规范](../COMPONENT_GUIDE.md) 接收 `Feedback(source)`。调用方可让同一窗口的组件共用一个信号，在应用封装的构造函数中传入一次，也可按区域或实例覆盖。这里选择显式传递，未传入的组件使用组件默认值。不同窗口可各自持有信号，无进程级可变默认值。

| 字段 | 职责 | 示例 |
| --- | --- | --- |
| `Hover` | 鼠标移入的装饰等级。`Auto` 继承，`None` 关闭。实例覆盖窗口偏好，结果受实际操作面上限约束 | 全窗口 `Medium`，独立保存按钮 `Strong`，密集区 `Weak`，卡片背景 `None` |
| `Accent` | 非悬停装饰幅度。`None / Weak / Medium / Strong` 对应 0 / 0.35 / 0.65 / 1，`Auto` 默认 1 | 缩小按压形变、弹层额外位移、速度形变、装饰光与脉冲。目标位置、数据、焦点和命中不乘该系数 |

**解析顺序**　组件默认 → 应用读函数 → 局部非 Auto 字段 → 当前区域上限 → 设备与系统约束。无效等级按继承处理，未知区域上限按 None 处理。悬停与非悬停独立，允许 `Hover: None` 且保留按压。`Accent: None` 去掉额外形变、装饰脉冲和非必要循环，保留真实状态切换与必要的工作指示。调整强度不改变甩动速度阈值、最小点击范围、长按时间、关闭倒计时和业务回调。

```go
// feedback/policy.go
type Level uint8

const (
	Auto Level = iota
	None
	Weak
	Medium
	Strong
)

type Policy struct{ Hover, Accent Level }
type Source func() Policy

func chooseLevel(value, fallback Level) Level {
	if value < None || value > Strong {
		return fallback
	}
	return value
}

func With(parent Source, local Policy) Source {
	return func() Policy {
		var p Policy
		if parent != nil {
			p = parent()
		}
		return Policy{
			Hover:  chooseLevel(local.Hover, p.Hover),
			Accent: chooseLevel(local.Accent, p.Accent),
		}
	}
}

type Result struct {
	Hover  Level
	Gain   float32
	Static bool
}

func Resolve(p Policy, normal, ceiling Level, allowed bool, prefs ui.Preferences) Result {
	level := chooseLevel(p.Hover, chooseLevel(normal, None))
	level = min(level, chooseLevel(ceiling, None))
	if !allowed {
		level = None
	}
	gain := [...]float32{0, 0, 0.35, 0.65, 1}[chooseLevel(p.Accent, Strong)]
	if prefs.ReduceMotion {
		gain = 0
	}
	static := prefs.ReduceMotion || prefs.HighContrast || prefs.ReduceTransparency
	if static {
		level = min(level, Weak)
	}
	return Result{Hover: level, Gain: gain, Static: static}
}
```

`normal` 取第 13 节默认档，`ceiling` 默认与它相同。可交互变体按自身条目重新计算两者，例如关闭 Card 的交互能力时二者都降为 None。Tabs 和 Segmented 可将上限提高到 Medium。`allowed` 包含可用性、窗口活跃状态与第 8.3.4 节设备判断。普通指针进出由 `inside` 独立处理，以保留离场时间。`Static` 表示悬停只显示静态实色提示，高对比和减少透明度另禁用装饰光。减少动态效果时非必要的位移、弹跳、跟光和循环均停止。

**组件适配**　以 Button 为例，私有 `config` 增加 `feedbackSource feedback.Source`。以下 Option 在对应组件包内定义，沿用该包的 `optionFunc`。包内现有命名冲突时给导入起别名。未设置时读零值策略，多次设置同一 Option 取最后一次，字段合并由 `With` 明确完成。

```go
// components/button/feedback.go
func Feedback(read feedback.Source) Option {
	return optionFunc(func(c *config) { c.feedbackSource = read })
}

func (c config) readFeedback() feedback.Policy {
	if c.feedbackSource == nil {
		return feedback.Policy{}
	}
	return c.feedbackSource()
}

// 只演示实体按钮的底色通道。复用已有 hover 信号，不替换事件处理器。
func (c config) bindWash(ctx *ui.Context, inside, allowed func() bool,
	normal, ceiling feedback.Level, dense bool) func() float32 {
	wash := ui.NewAnimated(0, ui.Animation{})
	ui.Effect(func() {
		r := feedback.Resolve(c.readFeedback(), normal, ceiling, allowed(), ctx.Preferences())
		over := inside()
		target := float32(0)
		if over {
			target = r.Paint(1, false).Fill
		}
		if r.Static || r.Hover == feedback.None {
			wash.Jump(target)
			return
		}
		wash.Animate(target, r.Fade(over, dense))
	})
	return wash.Get
}
```

在 [button.go](../components/button/button.go) 已建立 `hover` 信号后，用 `cfg.bindWash(c, hover.Get, allowed, feedback.Strong, feedback.Strong, false)` 取得读函数。构建期只绑定一次，绘制依赖中读取结果，替代该分支的旧底色权重。弱档只走第 14.1 节的 Ink，不能因 Fill 为 0 丢掉图标提示。若元素直接在 Draw 中采样，另由 `ui.Effect` 订阅权重并调用 `Repaint`。外壳和子按钮分别解析上限，不要把已降为 None 的外壳结果传给子按钮。

**应用侧调用示例**　放在 MyGo 构建函数中。`prefs.Get` 在组件的响应式计算中读取，按下“精简动效”会更新同一窗口中已绑定的实例。保存按钮覆盖了 Hover，仍继承 Accent。若产品需要全局强制关闭，在最外层对合并后的策略再应用 `With(merged, …)`，系统降级始终优先。

```go
// example/preferences.go
func settingsDemo() {
	prefs := ui.NewSignal(feedback.Policy{Hover: feedback.Medium})
	primary := feedback.With(prefs.Get, feedback.Policy{Hover: feedback.Strong})
	button.New("保存", button.Primary, button.Feedback(primary))
	button.New("预览", button.Feedback(prefs.Get))
	button.New("帮助", button.Feedback(feedback.With(nil,
		feedback.Policy{Hover: feedback.Weak})))
	button.New("精简动效", button.Feedback(prefs.Get), button.OnClick(func() {
		prefs.Set(feedback.Policy{Hover: feedback.Weak, Accent: feedback.Weak})
	}))
}
```

**兼容与接入**　保留全部现有 `New` 签名和零值行为，先提供可选接口。带 `Option` 的组件只在有消费路径时暴露该接口。Toolbar 透传给 `ButtonOptions`，Diagnostics 的 `Refresh / Details` 直接接收 `button.Feedback`，自定义内容闭包由调用方显式传入。无互动也无装饰的静态叶子无需新增空实现。原有 `LightNone`、`HoverGlow(false)`、`NoGrow`、`DragFollow(false)`、用户指定时长和材质优先。`Animated(false)` 沿用各组件现有作用域，例如 Capsule 的液面、Progress 的确定进度插值。新策略不得重开显式关闭的通道。对仅提供 `p.Hovered()` 的原生材质，先分离 hover 与 press 的输入或提供可控着色路径，验证 None 确实无额外亮边，不能仅关闭外层光斑就宣称已支持。

## 13. 49 个组件的交付矩阵与逐项验收 <a id="catalog"></a>

按 `components/` 下的包名计，每包一项。默认操作面分布为 **强 4、中 21、弱 3、无 21**。支持多种模式的组件按下表列出的基准形态计数，实际等级由当前区域决定。无反馈的条目仍列出数据、加载、选择或内容交接的处理。点击名称可跳到具体条目，条目中的源码链接指向当前实现。

[按钮、卡片与轻量操作](#group-1) · [表单、选择与数值输入](#group-2) · [导航、步骤和结构化数据](#group-3) · [菜单、浮层与通知](#group-4) · [图表、仪表和时间刻度](#group-5) · [状态、占位与分隔](#group-6)

| 组件 | 基准悬停 | 命中区域与例外 | 实施入口 |
| --- | --- | --- | --- |
| [Button](#plan-button) | **强** | 独立按钮，密集区中，链接弱 | [实体表面与按压](../components/button/button.go) |
| [Capsule](#plan-capsule) | **强** | 可操作液位胶囊，纯读数无 | [实体表面与按压](../components/capsule/capsule.go) |
| [Card](#plan-card) | **无** | 内容卡无，交互卡中 | [实体表面与按压](../components/card/card.go) |
| [PhotoCard](#plan-photocard) | **中** | 交互相框，角标弱，纯照片无 | [实体表面与按压](../components/photocard/photocard.go) |
| [Toolbar](#plan-toolbar) | **无** | 栏体无，内部按钮中 | [实体表面与按压](../components/toolbar/toolbar.go) |
| [Breadcrumb](#plan-breadcrumb) | **弱** | 可返回层级，当前页无 | [实体表面与按压](../components/breadcrumb/breadcrumb.go) |
| [Badge](#plan-badge) | **无** | 标记无，可移除图标弱 | [实体表面与按压](../components/badge/badge.go) |
| [Avatar](#plan-avatar) | **无** | 个人头像与重叠组 | [实体表面与按压](../components/avatar/avatar.go) |
| [Slider](#plan-slider) | **强** | 滑块强，轨道中 | [输入与选择](../components/slider/slider.go) |
| [Toggle](#plan-toggle) | **强** | 开关本体，标签弱 | [输入与选择](../components/toggle/toggle.go) |
| [Checkbox](#plan-checkbox) | **中** | 复选框与可点标签 | [输入与选择](../components/checkbox/checkbox.go) |
| [Radio](#plan-radio) | **中** | 单个可选项 | [输入与选择](../components/radio/radio.go) |
| [Input](#plan-input) | **中** | 可编辑边框，内置图标弱 | [输入与选择](../components/input/input.go) |
| [TextArea](#plan-textarea) | **中** | 编辑区，滚动交给原生控件 | [输入与选择](../components/textarea/textarea.go) |
| [Stepper](#plan-stepper) | **中** | 可用加减键，数字区无 | [输入与选择](../components/stepper/stepper.go) |
| [DatePicker](#plan-datepicker) | **中** | 触发器和有效日期，翻月图标弱 | [输入与选择](../components/datepicker/datepicker.go) |
| [Form](#plan-form) | **无** | 布局无，子字段独立 | [输入与选择](../components/form/form.go) |
| [ListBox](#plan-listbox) | **中** | 可选单元，组头无 | [输入与选择](../components/listbox/listbox.go) |
| [Tabs](#plan-tabs) | **弱** | 未选中标签，底板无 | [导航与结构](../components/tabs/tabs.go) |
| [Segmented](#plan-segmented) | **弱** | 未选中分段，待定项无额外光 | [导航与结构](../components/segmented/segmented.go) |
| [Sidebar](#plan-sidebar) | **中** | 可选树行，展开箭头弱 | [导航与结构](../components/sidebar/sidebar.go) |
| [Pagination](#plan-pagination) | **中** | 可用页码和方向键 | [导航与结构](../components/pagination/pagination.go) |
| [Navigator](#plan-navigator) | **中** | 可展开模块侧栏 | [导航与结构](../components/navigator/navigator.go) |
| [Route](#plan-route) | **无** | 链路无，可操作节点和展开胶囊中 | [导航与结构](../components/route/route.go) |
| [Steps](#plan-steps) | **无** | 进度轨无，可点步骤中 | [导航与结构](../components/steps/steps.go) |
| [Table](#plan-table) | **中** | 行与排序表头，调整柄弱 | [导航与结构](../components/table/table.go) |
| [Accordion](#plan-accordion) | **中** | 可展开标题，正文无 | [导航与结构](../components/accordion/accordion.go) |
| [Menu](#plan-menu) | **中** | 触发器和可执行行 | [弹层与通知](../components/menu/menu.go) |
| [ContextMenu](#plan-contextmenu) | **中** | 可执行行，浮层背景无 | [弹层与通知](../components/contextmenu/contextmenu.go) |
| [Dropdown](#plan-dropdown) | **中** | 触发器与可选行，清空弱 | [弹层与通知](../components/dropdown/dropdown.go) |
| [Command](#plan-command) | **中** | 当前可执行结果行 | [弹层与通知](../components/command/command.go) |
| [Popover](#plan-popover) | **无** | 弹层外壳无，触发器按自身等级 | [弹层与通知](../components/popover/popover.go) |
| [Bubble](#plan-bubble) | **无** | 气泡本体无，关闭图标弱 | [弹层与通知](../components/bubble/bubble.go) |
| [Popup](#plan-popup) | **无** | 变形外壳无，内部行中 | [弹层与通知](../components/popup/popup.go) |
| [Dialog](#plan-dialog) | **无** | 遮罩和面板无，操作按钮按职责 | [弹层与通知](../components/dialog/dialog.go) |
| [Drawer](#plan-drawer) | **无** | 抽屉外壳无，内部操作独立 | [弹层与通知](../components/drawer/drawer.go) |
| [Toast](#plan-toast) | **无** | 消息体无，操作中，关闭弱 | [弹层与通知](../components/toast/toast.go) |
| [Alert](#plan-alert) | **无** | 提示正文无，操作中，关闭弱 | [弹层与通知](../components/alert/alert.go) |
| [BarChart](#plan-barchart) | **中** | 有效绘图区，图例弱 | [图形与数据](../components/barchart/barchart.go) |
| [LineChart](#plan-linechart) | **中** | 有效采样区，图例弱 | [图形与数据](../components/linechart/linechart.go) |
| [PieChart](#plan-piechart) | **中** | 有效扇区，图例弱 | [图形与数据](../components/piechart/piechart.go) |
| [Gauge](#plan-gauge) | **无** | 只读仪表无，可调表盘中 | [图形与数据](../components/gauge/gauge.go) |
| [TimeBar](#plan-timebar) | **中** | 可定位刻度，浮动底板无 | [图形与数据](../components/timebar/timebar.go) |
| [Progress](#plan-progress) | **无** | 确定和不确定进度 | [图形与数据](../components/progress/progress.go) |
| [Diagnostics](#plan-diagnostics) | **无** | 诊断字段无，刷新中，详情弱 | [展示与占位](../components/diagnostics/diagnostics.go) |
| [SiteCheck](#plan-sitecheck) | **无** | 结果块、状态点及延迟 | [展示与占位](../components/sitecheck/sitecheck.go) |
| [Empty](#plan-empty) | **无** | 空状态正文无，操作槽独立 | [展示与占位](../components/empty/empty.go) |
| [Skeleton](#plan-skeleton) | **无** | 加载占位 | [展示与占位](../components/skeleton/skeleton.go) |
| [Separator](#plan-separator) | **无** | 分隔线与居中文字 | [展示与占位](../components/separator/separator.go) |

### 13.1 按钮、卡片与轻量操作 <a id="group-1"></a>

#### Button · 强反馈 <a id="plan-button"></a>

- [现状](../components/button/button.go)　已有 Solid、Liquid、动态皮肤和 Link 路径，`follow.Apply` 也会控制按压变换。
- **移入与移出**　独立实体按钮按第 8.3 节先亮边、再跟光，停留后只放大玻璃轮廓。Ghost 和工具栏中档仅底色，Link 只显示 1 DIP 下划线。移出时文字基线不变。
- **交互与状态更新**　按压接管同一目标，S(240,0.20)，松手在控件内回到悬停，外部回静止。显式 PressScale 与玻璃增长互斥。加载时停止跟光，保留 Busy 语义。
- **验收**　连续扫过 5 项，再在最后一项按下、拖出、松手。无双重缩放，无意外提交，Link 内容始终可读。

#### Capsule · 强反馈 <a id="plan-capsule"></a>

- [现状](../components/capsule/capsule.go)　已有抬升、液面和拉动三种反馈，不能因共用新策略再套一层变换。
- **移入与移出**　交互模式保留上移 2.5 DIP、1.035 倍、S(240,0.22) 与光强 0.32，作为强档特例。中档只留边光，纯仪表显式 None，读数没有点击含义。
- **交互与状态更新**　液位更新沿用 S(520,0.16)，晃动衰减 S(420,0.20)。按下时沿用同一光源，松手恢复悬停高度。分开处理相位、拖动和悬停，保留 Animated(false) 原语义。
- **验收**　固定液面后进出、拖动并同时更新数值。波面不重启，读数与悬停无关，静态模式不留位移。

#### Card · 无反馈 <a id="plan-card"></a>

- [现状](../components/card/card.go)　交互卡已有 150ms 着色与指针亮边。普通容器的按压跟随另受 DragFollow 控制。
- **移入与移出**　静态正文无默认操作，整卡不亮。Interactive 卡在 150ms 内叠加 0.5H 主题悬停色，沿用现有亮边，子按钮接管时父级局部光淡出。
- **交互与状态更新**　卡面不随悬停缩放。PressGrow 和 DragFollow 分别控制按下放大与移动。优先按第 14.3 节恢复内部拖动，建议显式 Max 1.8 DIP，不能以禁用跟随规避回归。
- **验收**　从中心向右拖 30 DIP，中心右移超过 0.05 DIP。关闭 PressGrow 后仍能跟随。独立点击卡内操作不触发卡面回调。

#### PhotoCard · 中反馈 <a id="plan-photocard"></a>

- [现状](../components/photocard/photocard.go)　已有微光、边光、选中和收藏角标。大网格中同时驱动多层光照容易重复。
- **移入与移出**　可交互时 100ms 点亮相框，只启用一个主要跟光，强度 ≤0.12。角标只提亮图标，替代悬停 1.08 倍放大。纯展示照片不能选择，保持静止。
- **交互与状态更新**　保留 Selected、Favorite 和显式 HoverGlow。点击角标从现值压到 0.94，再 S(300,0.22) 复位。悬停淡出不能隐藏已选、收藏或键盘正在操作的按钮。
- **验收**　卡面到角标再到邻卡，光源只有一个。滚动复用后不串图，关闭装饰仍能发现并触发选择和收藏。

#### Toolbar · 无反馈 <a id="plan-toolbar"></a>

- [现状](../components/toolbar/toolbar.go)　现有 `ui.Toolbar` 管理键盘导航和溢出，Group 和 ID 决定重排身份。
- **移入与移出**　工具栏空白没有动作。仅命中按钮以 80 → 100ms 改变背景，图标走弱档，禁止整栏变形。More 入口沿用原生导航行为。
- **交互与状态更新**　通过 ButtonOptions 下发上限。按压可用 0.98 倍，回弹 S(240,0.12)。调整宽度时按稳定 ID 迁移或清空当前提示，溢出项不播放第二次入场。
- **验收**　窗口连续缩放并用方向键切换，隐藏按钮不残留高光，执行动作恰好一次。

#### Breadcrumb · 弱反馈 <a id="plan-breadcrumb"></a>

- [现状](../components/breadcrumb/breadcrumb.go)　父级已有 HoverFaint 与 0.95 倍按压。当前路径与分隔符应保持稳定。
- **移入与移出**　可点击祖先文字 80ms 向前景混合 0.65H，离开 100ms。当前页、禁用项、分隔符无返回操作时不亮。
- **交互与状态更新**　可选 1 DIP 下划线预留在原行内，按下压至 0.98，释放 S(240,0.12)。路径变化只让新增片段淡入 120ms，保留旧层级位置。
- **验收**　长路径快速回退，RTL 与窄窗下目标不漂移，当前页不会获得可点击暗示。

#### Badge · 无反馈 <a id="plan-badge"></a>

- [现状](../components/badge/badge.go)　已有可选 OnDismiss 与关闭按钮的按压缩放。
- **移入与移出**　状态点和计数仅传递信息，不亮底。可移除时只给关闭图标 80 → 100ms 前景过渡，不使整枚徽章发光。
- **交互与状态更新**　数字改变时固定容器内 100ms 交叉淡化。关闭按压建议从 0.88 收至 0.94，删除由父列表按稳定 ID 在 120ms 内完成补位。
- **验收**　9 → 10 → 99 后关闭，中途切换禁用，数字不叠影，关闭只触发一次。

#### Avatar · 无反馈 <a id="plan-avatar"></a>

- [现状](../components/avatar/avatar.go)　现有头像、首字母替代和在线状态均可出现在密集组中。
- **移入与移出**　头像本身没有默认打开资料动作，指针经过时不放大、不重排。若应用外包一个资料按钮，由该按钮独自提供中档边光。
- **交互与状态更新**　状态点颜色用 120ms，图片就绪后 150ms 从占位淡入。重复刷新同一资源不重播。重叠组按成员身份更新，不改变层级。
- **验收**　图片失败后恢复、成员在线状态变化及头像组重排，文字替代始终可用，静止头像不请求帧。

### 13.2 表单、选择与数值输入 <a id="group-2"></a>

#### Slider · 强反馈 <a id="plan-slider"></a>

- [现状](../components/slider/slider.go)　已有按压光、速度形变与分数插值，补自由移动接口。
- **移入与移出**　轨道先覆盖 0.35H 底色。进入静止滑块外 3 DIP、停留 50ms 后宽高 1.04 × 1.06，S(200,0.12)。超出 6 DIP 后退出尺寸，底色持续到离轨。
- **交互与状态更新**　沿用第 6 节相对抓取，按下目标 1.75 × 1.50，速度拉伸 ≤6%。键盘、轨道点击和步进用 S(360,0.16)，实际拖动不额外延迟。
- **验收**　左边缘按下值不跳。切 RTL、拖到端点、取消后中心与填充终点相差 ≤0.5 DIP，悬停不触发 OnChange。

#### Toggle · 强反馈 <a id="plan-toggle"></a>

- [现状](../components/toggle/toggle.go)　已有布尔提交、位置弹簧和拖动。悬停不可预演状态切换。
- **移入与移出**　边缘立即亮起，跟光限制在轨道内。50ms 后圆钮从当前中心放大至 1.05，S(200,0.12)。标签只提亮文字，移出不改变轨道颜色含义。
- **交互与状态更新**　保留 S(340,0.20) 滑行。按第 7 节用 4 DIP 拖动门槛、80ms 窗口与 110 DIP/s 甩动阈值判向。悬停和按压交接只改尺寸目标。
- **验收**　停在关闭端 1s 再用空格切换，Checked 只变化一次。反向甩动、失焦与取消后没有第二次膨胀。

#### Checkbox · 中反馈 <a id="plan-checkbox"></a>

- [现状](../components/checkbox/checkbox.go)　未选中 Solid 底色直接切换，已有填充和选择进度。
- **移入与移出**　移入可点段用 100ms 将 Field 混到 Hover，退出 150ms。已选中或混合态只改边缘 0.35H，不提前显示勾。
- **交互与状态更新**　提交立即更新语义。色块 150ms，勾线按路径长度绘制 160ms，混合态横线独立。中途反选从当前进度返回，错误边框优先。
- **验收**　连续点三次、混合态转全选、键盘连按，符号和读屏值一致，无重复提交。

#### Radio · 中反馈 <a id="plan-radio"></a>

- [现状](../components/radio/radio.go)　组内已有填充和圆点动画，需区分预览行与唯一选中值。
- **移入与移出**　仅对当前可选圈在 100ms 内提亮外缘，未选中底色按 0.35H 混合。150ms 移出，整个组和其它选项不亮。
- **交互与状态更新**　选中填充 150ms，内点 S(300,0.22)，建议半径从目标的 0.7 倍增长并同步淡入。旧项 100ms 退出，中心固定。
- **验收**　快速从第一项扫到末项不改值，箭头键切换时只有一个选中语义，禁用项被跳过。

#### Input · 中反馈 <a id="plan-input"></a>

- [现状](../components/input/input.go)　已有 150ms 边框过渡及清空、密码切换按钮。
- **移入与移出**　未聚焦可编辑 Solid 输入框按 `FieldEdge.MixOklab(FocusLine,0.35)` 双向 150ms。只读文本不暗示可编辑，右侧可用图标独立提亮。
- **交互与状态更新**　错误和焦点沿用现有优先级。清空按钮 100ms 淡入，保持尾槽宽度。遮罩切换直接改变文本显示，不缓存密码快照。
- **验收**　输入法组合、文字选择、清空、显示密码及动态校验时不抢焦点，光标与滚动位置稳定。

#### TextArea · 中反馈 <a id="plan-textarea"></a>

- [现状](../components/textarea/textarea.go)　已有 150ms 边框与长度约束，多行内容可滚动。
- **移入与移出**　只处理外轮廓，权重 0.35H，150ms 双向。无跟光。只读或禁用时不暗示可输入，仍保留允许的文本选择。
- **交互与状态更新**　聚焦和错误优先。达到 MaxLength 后若有计数提示，120ms 提醒一次。换行、选区、滚动及文字提交不加缓动，不逐字符改变容器高度。
- **验收**　多行粘贴、输入法候选、滚动和失焦，滚动条不闪，焦点框与字数提示不互相覆盖。

#### Stepper · 中反馈 <a id="plan-stepper"></a>

- [现状](../components/stepper/stepper.go)　现有按键按下 0.9，数值变化触发 1.1 倍脉冲。
- **移入与移出**　只给可用的一侧 80 → 100ms 底色。数值显示区没有步进动作，保持静止。到边界时立即取消对应方向提示。
- **交互与状态更新**　按键改为 0.95，数字脉冲上限 1.04，S(240,0.16)。连续输入间隔 <100ms 合并视觉脉冲，每次有效步进仍立即提交。
- **验收**　长按或连续点击跨零至上限，格式化宽度不抖，达到上限后无越界回调。

#### DatePicker · 中反馈 <a id="plan-datepicker"></a>

- [现状](../components/datepicker/datepicker.go)　触发器复用 Button，日历复用 Popover。日期格已有 hovered 与键盘 current。
- **移入与移出**　有效日期格用 80 → 100ms 底色。Min、Max 范围外无反馈。已选日期只提亮轮廓，翻月箭头只变色。
- **交互与状态更新**　弹层按 Popover。翻月时新网格 140ms 淡入，可加 4 DIP 方向位移。快速翻月仅保留最新目标，选择和键盘当前日期分离。
- **验收**　跨年、闰日、时区边界与连续翻月，悬停不改日期，Esc 不提交，焦点回触发器。

#### Form · 无反馈 <a id="plan-form"></a>

- [现状](../components/form/form.go)　Form 负责标签、说明、错误关联和 StackBelow 响应式布局。
- **移入与移出**　整组没有独立动作，空白不亮。可点标签仅弱档文字 80 → 100ms，点击沿用原聚焦逻辑。字段按各自上限。
- **交互与状态更新**　校验信息立即关联，视觉 120ms 淡入、100ms 淡出。多字段同时报错批量测量一次，跨断点直接重排，避免输入过程中不断追赶高度。
- **验收**　点击标签、同时报错和切换窄屏，焦点不丢，读屏关联及时更新，移除错误后无空白占位。

#### ListBox · 中反馈 <a id="plan-listbox"></a>

- [现状](../components/listbox/listbox.go)　已有 Highlight、Animated、定制渲染与按压跟随。
- **移入与移出**　当前行或网格单元 80 → 100ms 背景，不整组提亮。禁用项、非交互吸顶标题不响应。Highlight(false) 时交由自定义内容处理。
- **交互与状态更新**　选中状态 150ms 混色，按压时缩至 0.98 倍，滚动开始撤销装饰。数据重排后从有效身份还原，找不到旧项时清空。
- **验收**　高速滚动、跨组选择、刷新列表和自定义单元下，选中与悬停分离，无高光串行或 OnSelect 重入。

### 13.3 导航、步骤和结构化数据 <a id="group-3"></a>

#### Tabs · 弱反馈 <a id="plan-tabs"></a>

- [现状](../components/tabs/tabs.go)　共享 Strip 已有标签着色，当前 TabsFlex 为 +16% / −6%、S(320,0.26)，与第 5 节原候选不同。
- **移入与移出**　未选中文字向强调色混合 0.65H。移走 100ms 复原。选中项和底板不抬升；低辨识度皮肤可选中档，额外底色 ≤0.25H。
- **交互与状态更新**　中心定位及落地沿用第 4 节。先保留现有参数做基线，再独立对比 +12% / −6%、S(360,0.26)，总伸长 ≤12 DIP。跟踪或滑行时暂停标签悬停叠加。
- **验收**　跨异宽标签、反向、松手，自动写回值正确。单独悬停不启动滑行，第 3 节的释放矩阵无新峰值。

#### Segmented · 弱反馈 <a id="plan-segmented"></a>

- [现状](../components/segmented/segmented.go)　共享 TabsFlex，业务选择由外部信号确认。
- **移入与移出**　可选标签按 0.65H 提亮，移出 100ms 复原。底板不动。Pending、禁用和拖动时不覆盖现有状态，必要时可采用与 Tabs 相同的中档底色。
- **交互与状态更新**　共用中心形变和 12 DIP 上限。跟手 S(200,0.10)，40ms 过滤只用于抬升。等待确认期间维持预览，拒绝后回真实项，禁止从悬停写回值。
- **验收**　延迟确认时指针越过其它分段，Pending 不迁移。拒绝、重排及取消均无额外 OnSelect。

#### Sidebar · 中反馈 <a id="plan-sidebar"></a>

- [现状](../components/sidebar/sidebar.go)　已有纵向选中块、树展开和稳定 ItemIDs。
- **移入与移出**　当前行用 80 → 100ms、0.35H 底色。展开箭头只提亮，不触发选中块移动。分组标题无动作时不亮。
- **交互与状态更新**　选中块沿 Y 轴 S(340,0.22)，+8% / −4%，≤6 DIP，无倾斜。折叠时先处理隐藏焦点和旧目标，再按可见行重算几何。
- **验收**　展开树、滚动并删除当前行，静止鼠标不会触发选择；焦点仍在可见节点。

#### Pagination · 中反馈 <a id="plan-pagination"></a>

- [现状](../components/pagination/pagination.go)　页码窗口会重排，选中块以实际页码为目标。
- **移入与移出**　80 → 100ms 当前页码底色。已选页只提亮数字，禁用方向键和纯省略号无操作，不亮。
- **交互与状态更新**　形变 S(300,0.18)，+6% / −3%，≤4 DIP。保留紧凑按压，不附加 180ms 等待。更换页码窗口后按真实页值重新命中。
- **验收**　跨 9、10 和末页连点，旧页的光不转移到复用槽位，页码回调次数等于有效操作数。

#### Navigator · 中反馈 <a id="plan-navigator"></a>

- [现状](../components/navigator/navigator.go)　模块宽度和内容分开驱动，已有 100ms 悬停和 120ms 焦点淡入。
- **移入与移出**　仅折叠且有 Body 的脊栏用 0.6H 主题底色。离开 120ms，展开正文不再提亮整面板。
- **交互与状态更新**　保留宽度 S(340,0)，内容延迟 90ms 后淡入 180ms。切换方向时从当前宽度继续，撤销旧内容的等待，Lazy 首次构建后按既有生命周期复用。
- **验收**　A → B → C 每隔 60ms 切换，只有 C 的内容可交互；Stack 与并排布局的焦点均正确。

#### Route · 无反馈 <a id="plan-route"></a>

- [现状](../components/route/route.go)　这是多跳链路图。存在 OnSelect 且节点可用时才是可选择节点，隐藏跳数另有展开入口。
- **移入与移出**　静态节点和连接线只表达拓扑，不给点击提示。可操作节点沿用 0.55H 颜色混合，150ms 进入退出，展开胶囊单独命中。
- **交互与状态更新**　折叠展示沿用 S(340,0.06)。保持节点身份和连接端点同步。开启拖动跟随的节点按第 14.3 节试 Max 1.2 DIP，悬停不启动按压形变。
- **验收**　节点内右拖 28 DIP 中心确实右移。点击展开、自动换向及禁用后连线不断开，悬停不调用 OnExpand。

#### Steps · 无反馈 <a id="plan-steps"></a>

- [现状](../components/steps/steps.go)　已有 Clickable、ClickableCompleted、进度轨、勾选动画和提示卡指针。
- **移入与移出**　进度仅说明流程。只对 canClick 为真的圆点给 100 → 150ms 的局部底色；禁止未授权跳步的节点提亮。
- **交互与状态更新**　进度 S(300,0.22)，卡片指针 S(300,0.14)。保留完成勾线 360ms，连续跨步时中间步骤直接呈现最终符号，当前完成项才播放。
- **验收**　跨两步、回退、错误转完成及动态删除步骤时，卡片指向有效项，已完成符号不会每帧重播。

#### Table · 中反馈 <a id="plan-table"></a>

- [现状](../components/table/table.go)　已有行高亮、勾选、排序、列宽调整与行重排。
- **移入与移出**　可交互行 80 → 100ms 底色，选中行保持选中对比。指向分界线只提亮 1 DIP 线，移出清除。纯静态表可关闭行反馈。
- **交互与状态更新**　排序箭头 S(300,0.22)。拖行或调宽即时跟手，停止其他悬停。释放后给同身份可见行 150ms 补位，取消直接恢复。
- **验收**　排序中滚动、拖行穿过表头、列宽到极限，调整柄不误排序，复用行不携带旧高光。

#### Accordion · 中反馈 <a id="plan-accordion"></a>

- [现状](../components/accordion/accordion.go)　已有标题 HoverFaint 和展开状态，ItemIDs 控制重排身份。
- **移入与移出**　标题 100 → 150ms 淡入淡出，箭头仅提亮。内容区没有折叠动作，不给整块提示，子控件自行响应。
- **交互与状态更新**　展开高度 220ms，正文淡入 150ms；收起正文 100ms、高度 180ms。箭头随同一个展开进度旋转，退出前移回焦点。
- **验收**　在 25%、75% 高度折返并删除其中一项，内容没有过期卸载，标题操作只调用一次 OnToggle。

### 13.4 菜单、浮层与通知 <a id="group-4"></a>

#### Menu · 中反馈 <a id="plan-menu"></a>

- [现状](../components/menu/menu.go)　有独立触发器和弹层，包含分组、勾选、快捷键与危险操作。
- **移入与移出**　触发器 100 → 150ms 背景，菜单行 80 → 100ms。分隔和组标题没有动作。危险项保留语义色，移入不翻转勾选。
- **交互与状态更新**　保留触发器 Max 1.2 DIP、Deform 0.035。弹层沿锚点 S(300,0.14) 展开，建议退出 125ms。键盘活动项即时显示，行装饰不拖尾。
- **验收**　打开后从键盘切到鼠标，只有一个活动目标。外部关闭不执行菜单项，焦点返回触发器。

#### ContextMenu · 中反馈 <a id="plan-contextmenu"></a>

- [现状](../components/contextmenu/contextmenu.go)　右键触发或 NewAt 坐标打开，使用共享 callout 与移动高亮。
- **移入与移出**　活动行的 140ms 透明度作为唯一背景通道，快速扫过改为 80 → 100ms。标题和分隔没有命令。右键目标自己的反馈单独处理。
- **交互与状态更新**　保持默认开 S(460,0.24)、关 S(260,0)，高频模式单测 S(260,0.14) / S(180,0)。按最终翻转方向确定尖角，退出即停收输入。
- **验收**　在屏幕四角连续右键重开，旧位置无残影。不可用项不执行，键盘上下移动不等待光块。

#### Dropdown · 中反馈 <a id="plan-dropdown"></a>

- [现状](../components/dropdown/dropdown.go)　已有搜索、清空与动态选择。
- **移入与移出**　触发器 100 → 150ms 边缘，选项 80 → 100ms 行底。清空图标只变色。移入不提前写入选中值。
- **交互与状态更新**　展开 180ms，关闭 150ms。过滤结果替换时按有效键重置预览，无结果提示只淡入 100ms。输入法组合期间不重播面板。
- **验收**　搜索、清空、键盘选择和外部关闭连续操作，滚动位置与焦点合理，OnChange 无重复。

#### Command · 中反馈 <a id="plan-command"></a>

- [现状](../components/command/command.go)　已有指针驱动活动项与键盘定位，搜索应立即可用。
- **移入与移出**　可执行行底色 80 → 100ms。保留 hover 切换活动项的行为，装饰 None 时仍显示当前项。禁用和说明行无操作暗示。
- **交互与状态更新**　快捷键打开和退出均 0ms，关闭时即撤销输入。鼠标触发可用 100ms 淡入。搜索变化直接替换结果，禁止逐行错开。
- **验收**　打开同帧输入，连续下移后 Enter，执行最新活动项一次。静止指针不会抢回键盘选择。

#### Popover · 无反馈 <a id="plan-popover"></a>

- [现状](../components/popover/popover.go)　任意内容与触发器独立，位置会因窗口边缘翻转。
- **移入与移出**　外壳不接受整面动作，移入不抬起。触发器和内部控件各自反馈，跨越空隙时由原开关规则决定显隐。
- **交互与状态更新**　按实际锚点展开 180ms，5 DIP、0.95 → 1。沿原方向 125ms 退出。快速折返从当前位置继续，不重建输入框。
- **验收**　窗口边缘切换方向后光源仍在正确坐标。关闭时焦点恢复，旧面板不挡点击。

#### Bubble · 无反馈 <a id="plan-bubble"></a>

- [现状](../components/bubble/bubble.go)　带一体式尖角，支持元素锚点与显式窗口坐标。
- **移入与移出**　说明内容没有整面操作，尖角和背景不跟光。可关闭时仅图标 80 → 100ms 提亮，内部按钮独立。
- **交互与状态更新**　沿用 callout 开 S(460,0.24)、关 S(260,0)，尺寸关闭周期 195ms。先固定尖角再伸展主体，翻转时更新同一目标。
- **验收**　NewAt 靠边打开、正文变高、快速反向，尖角始终指向锚点，关闭按钮不重复触发 OnDismiss。

#### Popup · 无反馈 <a id="plan-popup"></a>

- [现状](../components/popup/popup.go)　三种形态由独立可逆进度驱动，触发器可能与面板共享轮廓。
- **移入与移出**　外壳本身不是选项。变形接管后暂停触发器的装饰光，内容达到可操作条件才允许行级 80 → 100ms 悬停。收回时恢复原按钮等级。
- **交互与状态更新**　按第 9.2 节保留 Liquid 550 / 350、IOS 420 / 560、Drop 560 / 560ms 配置。快速模式先试 250 / 200ms，尊重自定义时长和手动进度。
- **验收**　三模式在 25%、50%、75% 折返，轮廓连续。隐藏项不可误点，按钮与面板无双重放大。

#### Dialog · 无反馈 <a id="plan-dialog"></a>

- [现状](../components/dialog/dialog.go)　弹窗依赖焦点管理和遮罩，已有独立退出动画。
- **移入与移出**　大面板、正文和遮罩不跟光，避免把整个窗口暗示成按钮。关闭图标弱，主要动作按独立按钮处理，危险操作不自动强调。
- **交互与状态更新**　入场 0.96 → 1、S(300,0.14)，遮罩 180ms；退出 150ms 至 0.97 并淡出。保留唯一遮罩动画，焦点恢复不等退出尾帧。
- **验收**　Esc、点遮罩、嵌套确认框及快速重开，只有最上层可操作，旧退出动画不移除新实例。

#### Drawer · 无反馈 <a id="plan-drawer"></a>

- [现状](../components/drawer/drawer.go)　边侧打开与关闭已有独立位移，正文通常可滚动。
- **移入与移出**　整面板只承载内容，不加指针吸附。关闭图标弱，导航行中。进入滚动区不能触发面板位移。
- **交互与状态更新**　沿实际边侧 48 DIP、260ms 进入，24 DIP、200ms 退出。窄窗位移不超过面板宽度的 20%。RTL 以解析后的物理侧为准。
- **验收**　左右两侧交替打开、滚动到底、退出中重开，正文不横漂，焦点不落在离场内容。

#### Toast · 无反馈 <a id="plan-toast"></a>

- [现状](../components/toast/toast.go)　有自动过期、显式 Dismiss 和堆叠补位。
- **移入与移出**　通知文本只报告结果，不亮整卡。Action 100 → 150ms 背景，关闭图标 80 → 100ms。单纯移入不改原过期策略。
- **交互与状态更新**　从堆叠边 18 DIP、S(340,0.10) 进入。退出 150ms、8 DIP，使用稳定 ID 给剩余项补位。逻辑删除立即生效。
- **验收**　同时插入三条，鼠标停在中间项时过期、清空或主动关闭，无误触下一项、重复播报或残留定时器。

#### Alert · 无反馈 <a id="plan-alert"></a>

- [现状](../components/alert/alert.go)　内联提示已有 Action、关闭按钮和入场动效。
- **移入与移出**　提示级别由语义色表达，正文移入不改色或抬升。Action 100 → 150ms 底色，关闭只提亮图标。
- **交互与状态更新**　一次挂载沿用 Pop，频繁状态更新只将色带过渡 150ms。关闭动作先提交，再由宿主 120ms 收回占位，错误文案不延迟可见。
- **验收**　警告切为成功再关闭，标题与读屏状态同步，图标不误触 Action，重复设置相同状态不重放。

### 13.5 图表、仪表和时间刻度 <a id="group-5"></a>

#### BarChart · 中反馈 <a id="plan-barchart"></a>

- [现状](../components/barchart/barchart.go)　已有类目带、柱命中、交互回调与按序列更新。
- **移入与移出**　沿用类目带 0.75H，指示位置 S(210,0.08)。图例仅改变文字，移出 100ms。关闭 Interactive 时绘图区只展示数据，无悬停。
- **交互与状态更新**　首次入场保留 S(420,0.08)，数据变化按 SeriesIDs 和类目身份用 S(320,0.08)。提示取实际值，柱高不因鼠标进入虚增，避免改变零线读数。
- **验收**　堆叠、正负值、横向图和空类目切换时无越界。只在序列或类目变化时调用 OnHover，移出报告无命中一次。

#### LineChart · 中反馈 <a id="plan-linechart"></a>

- [现状](../components/linechart/linechart.go)　已有 HoveredIndex、坐标跟随、缺失值处理与点击脉冲。
- **移入与移出**　光标线和点在 100ms 内显现，位置 S(200,0.06)。移出 100ms 收起。图例弱档，关闭交互的静态曲线不响应。
- **交互与状态更新**　520ms 绘线仅首次展示。刷新数据只对仍存在的同一采样点做 150ms 插值，时间轴变化或无稳定键时直接换数据。断点遵循 ConnectNulls，不编造读数。
- **验收**　单点、空数据、缺失点、隐藏序列和快速横扫，提示取目标样本，索引不跟随缓动坐标反复触发。

#### PieChart · 中反馈 <a id="plan-piechart"></a>

- [现状](../components/piechart/piechart.go)　已有 SliceIDs、选中分离、角度插值和环形空心。
- **移入与移出**　命中扇区 100ms 提亮边缘，角向标记 S(220,0.08)。移出 150ms 清理。环心与缝隙没有数据项时不亮，关闭交互后无反馈。
- **交互与状态更新**　初次 620ms 展开。数据变化 S(360,0.08)，按稳定键过渡角度，跨 0° 走短路径。仅显式选中才做分离 S(240,0.16)，尊重 ExplodeOffset。
- **验收**　359° → 1° 不绕远路，删除当前项、全零和重排无孤立标签，移入不改 Selected。

#### Gauge · 无反馈 <a id="plan-gauge"></a>

- [现状](../components/gauge/gauge.go)　默认读数展示，Interactive 启用指针输入，另有显式 LightPointer。
- **移入与移出**　读数表没有可调含义，默认不亮。可调弧段用 150ms 渐亮并显示吸附后的预览，离开只消退预览，空白区不动指针。显式装饰光按第 15 节处理。
- **交互与状态更新**　数值变化 S(420,0.14)，拖动 S(140,0)。按下且角度有效才按 Step 提交。首次 620ms 进场不因刷新数值重播。
- **验收**　越过弧端空隙、按住拖出、禁用后再启用，预览不写回，表针和读数最终一致。

#### TimeBar · 中反馈 <a id="plan-timebar"></a>

- [现状](../components/timebar/timebar.go)　日期轨和 NewDiscrete 共用外观，离散数据另有 Tick ID 与 DragCancel。
- **移入与移出**　刻度波峰 S(120,0) 指向命中值，提示文字 120ms 过渡。离开后回当前值，不能直接触发 OnSeek。底板不整体放大，键盘或滚轮接管后等真实移动再预览。
- **交互与状态更新**　定位 S(240,0.04)，保留 AutoHide 的 2s 空闲规则。离散拖动沿用原 Start、Move、End 或 Cancel 时序，替换数据时取消旧目标。
- **验收**　键盘和鼠标交替、首尾刻度、单项列表、拖动时更换数据，ID 不串位，取消后不再发旧 End。

#### Progress · 无反馈 <a id="plan-progress"></a>

- [现状](../components/progress/progress.go)　进度条报告任务进展，没有拖动接口，与 Slider 的抓取语义不同。
- **移入与移出**　整条轨道及文字均不响应移入、移动或移出。不要显示滑块、指针光、拖动光标。
- **交互与状态更新**　保留 Animated 显式控制。动态确定值开启时 S(260,0)，填充裁到 0–1。未知进度保留 1400ms 循环和约 30% 活动段，减少动态效果时居中。NaN 沿用无填充语义。
- **验收**　未知切到 0、50%、100% 以及 NaN，确定后停止旧循环。悬停期间任务数值和读屏进度一致。

### 13.6 状态、占位与分隔 <a id="group-6"></a>

#### Diagnostics · 无反馈 <a id="plan-diagnostics"></a>

- [现状](../components/diagnostics/diagnostics.go)　PublicIP、Location、Field、SiteChecks 只组织调用方数据，Refresh 和 Details 直接返回 Button。
- **移入与移出**　IP、位置、检查时间是文本，不传递可操作暗示。刷新图标按钮 100 → 150ms 底色，详情箭头 80 → 100ms 提亮。
- **交互与状态更新**　应用负责请求和忙碌信号。刷新中使用既有 Loading，返回后文字立即更新，结果色可由稳定宿主过渡 120ms。没有稳定宿主时直接替换。
- **验收**　连续刷新、错误和重试，经过字段不发出请求，忙碌中不重复执行，不为每个结果常驻动画器。

#### SiteCheck · 无反馈 <a id="plan-sitecheck"></a>

- [现状](../components/sitecheck/sitecheck.go)　New、Dot、Result 等表示调用方提供的状态和延迟。
- **移入与移出**　结果本身没有查看或重试动作。整块、圆点、延迟文本均不随鼠标变化。如外包详情按钮，由宿主单独反馈。
- **交互与状态更新**　状态替换时优先呈现真实文本；稳定宿主可给状态点做 150ms 颜色过渡。不模拟延迟数字，不插值错误码，超时不无限脉冲。
- **验收**　正常、超时、恢复及 0 延迟时标签和颜色匹配。静止、移入和移出截图相同。

#### Empty · 无反馈 <a id="plan-empty"></a>

- [现状](../components/empty/empty.go)　已有图标、标题、描述和 Action 插槽，可能包裹玻璃边框。
- **移入与移出**　无数据提示不代表整卡可创建。背景、说明和图标保持静止，Action 中的按钮按自身等级移入移出。
- **交互与状态更新**　首次可保留一次 Pop。数据到达时空视图 100ms 退出、列表 150ms 进入，两者复用占位，旧操作立即失去输入。
- **验收**　空列表与有数据快速交替时无重复按钮或重复播报。光标停在旧操作处不误触新行。

#### Skeleton · 无反馈 <a id="plan-skeleton"></a>

- [现状](../components/skeleton/skeleton.go)　已有 1500ms 扫光，支持 Animated(false) 和减少动态效果。
- **移入与移出**　占位图形没有真实操作目标。鼠标进出不改变亮度、相位或速度，也不创建提示。
- **交互与状态更新**　共享时间相位，限制在可见占位内。内容准备好后 120ms 淡出，占位退出即停止循环。减少动态效果显示静态块，真实内容保持可访问。
- **验收**　同一时刻比较指针内外像素应一致。连续加载、滚出、卸载后无悬挂重绘，容器高度不跳。

#### Separator · 无反馈 <a id="plan-separator"></a>

- [现状](../components/separator/separator.go)　支持水平、垂直、标签与显式 LightPointer、Sweep，默认职责是分组。
- **移入与移出**　默认分隔线不是调整柄，悬停保持静止，不给拖拽光标。若业务确实需要可拖动分界，交给实际控制柄处理。
- **交互与状态更新**　默认不启循环。应用显式选择的光效独立管理，强度不得暗示扩宽命中；显式禁止悬停装饰时关闭指针光。横竖切换直接重算，物理细线不做缩放。
- **验收**　带标签的两段线、竖线、1× 到 3× 均保持清晰；关闭效果后无多余监听和重绘。

## 14. 核心代码与接线位置 <a id="recipes"></a>

第 12 节定义配置，第 14 节将配置转成视觉目标。片段按首行注释区分目标包，省略包声明和 import。`feedback` 用 `time`、`github.com/egoist/mygo/ui`；颜色计算再用 `sty "github.com/egoist/mygo/style"`；业务示例导入 `feedback` 和 `components/button`。内部函数分别放在 `internal/motion`、`internal/follow`，后者的片段使用本包已有 `Options`。各组件仅接入自己需要的部分。

### 14.1 悬停通道与高频移动

[第 8.3.4 节](#hover) 已给出设备过滤、邻近判定和合光算法。新增层负责将等级映射为数值，以及管理只有强档需要的停留任务。`Paint` 仅表示输出系数，强弱两档都可按区域选择文字、边框或图标。局部光必须有有效坐标，先用 `peak × H` 计算一次，沿用 `mergeHoverLight` 时将其中的常数 0.24 替换成对应上限，勿重复乘权重。

```go
// feedback/paint.go
type Paint struct {
	Ink, Fill, Peak float32
}

func (r Result) Paint(h float32, located bool) Paint {
	h = max(float32(0), min(float32(1), h))
	var out Paint
	switch r.Hover {
	case Weak:
		out.Ink = 0.65 * h
	case Medium, Strong:
		out.Fill = 0.35 * h
		if located && !r.Static {
			out.Peak = 0.12 * h
			if r.Hover == Strong {
				out.Peak = 0.24 * h
			}
		}
	}
	return out
}

func (r Result) Fade(enter, dense bool) ui.Animation {
	if r.Static || r.Hover == None {
		return ui.Animation{}
	}
	ms := 150
	if enter {
		ms = 100
	}
	if dense || r.Hover == Weak {
		ms = 100
		if enter {
			ms = 80
		}
	}
	return ui.Animation{Duration: time.Duration(ms) * time.Millisecond, Ease: ui.EaseOut}
}
```

`H` 从 `ui.NewAnimated(0, …)` 开始。常规离开保留上次有效等级和末坐标，先令 `H.Animate(0, last.Fade(false, dense))`，归零再释放。设备失效、禁用、强制 None 及系统减少动态效果使用 `Jump` 同步到允许的终态。不要把普通移出当作策略禁用，否则离场会被直接截断。提高或降低等级时，将新的目标光强、颜色和尺寸从当前可见值重新定向。图标、文字只读取 Ink，静态兜底以清晰描边为主。

```go
// internal/motion/dwell.go
type Dwell struct {
	eligible bool
	epoch    uint64
	cancel   func()
}

func (d *Dwell) Clear() {
	d.eligible = false
	d.epoch++
	if d.cancel != nil {
		d.cancel()
		d.cancel = nil
	}
}

func (d *Dwell) Update(ok bool, after func(time.Duration, func()) func(), fire func()) {
	if !ok {
		d.Clear()
		return
	}
	if d.eligible {
		return
	}
	d.eligible = true
	id := d.epoch
	d.cancel = after(50*time.Millisecond, func() {
		if d.eligible && id == d.epoch {
			d.cancel = nil
			fire()
		}
	})
}
```

每个实例一个 `Dwell`，传入 `c.After`，注册 `ui.OnCleanup(d.Clear)`。`ok` 要求强档、未按下、窗口活跃、区域命中且允许几何变化，Slider 再要求 `nearThumb`。`fire` 设置单独的 `ready` 信号。资格丢失的同一轮还要清除 `ready` 并令尺寸转向当前状态目标。移动时不重排计时，关闭后旧回调即使已经排队，也因 epoch 不同失效。已满足停留后按下时记录原区域，松手仍在原区域可恢复 ready，无需再等 50ms。

### 14.2 形变、颜色和非悬停强度

悬停与按压各给出一个**绝对目标**。下面以单轴示例说明优先级，在目标变化时重定向已有弹簧。`press` 只表示按压产生的额外形变目标，例如 1.04。若按压在禁用装饰时直接回到 1，仍须保留原生按压状态色。对 Slider 等控制，轨道分数和真实抓取位置在此函数之外单独计算。

```go
// feedback/geometry.go
func (r Result) Axis(hover, press float32, ready, down bool) float32 {
	if down {
		return 1 + (press-1)*r.Gain
	}
	if ready && r.Hover == Strong && !r.Static {
		return hover
	}
	return 1
}

func OutlineScale(size, growth, clearance float32) float32 {
	if size <= 0 || clearance <= 0 {
		return 1
	}
	extra := min(size*max(0, growth), 3, 2*clearance)
	return 1 + extra/size
}

func FieldInk(edge, focus, invalid sty.Color, bad, focused, editable bool, h float32) sty.Color {
	switch {
	case bad:
		return invalid
	case focused:
		return focus
	case !editable:
		return edge
	default:
		return edge.MixOklab(focus, 0.35*min(float32(1), max(float32(0), h)))
	}
}
```

`OutlineScale(120,0.015,2)` 得 1.015。`clearance` 取该轴两边较小的留白，按钮专用，弹簧采样后再对实际外扩量执行相同裁切。`FieldInk` 仅用于 Solid 可显示边框的路径，禁用及材质分支沿用原逻辑。传入的 h 已按等级门控，弱档可以改为仅处理内置图标。以 `Accent=Weak` 为例，关闭位移 24 DIP 降至 8.4 DIP，0.96 倍的装饰入场起点变成 0.986，面板仍完整到达目标位置。不要缩短业务可操作区域或将进度 80% 画成 28%。

### 14.3 Card 和 Route 的内部拖动回归

本次工作区中，[follow.Apply](../internal/follow/follow.go) 在 `Max == 0` 时走 `pullAxis`。长边 ≥100 DIP 后，位移输入只剩越过静止边界的距离。卡片中心右移 30 DIP 和宽链路节点内部右移 28 DIP 都可能仍在边界内。旧契约要求轻微跟随，因此需要区分按钮越界拉力与这两种内部拖动。

```go
// internal/follow/limits.go
func CardLimits(dragFollow, pressGrow bool) Options {
	return Options{Max: 1.8, NoFollow: !dragFollow, NoGrow: !pressGrow}
}

func RouteNodeLimits() Options {
	return Options{Max: 1.2}
}
```

在 [Card](../components/card/card.go) 的 `follow.Apply(c, el, el, …)` 保留两个布尔选项。在 [Route](../components/route/route.go) 只调整普通节点 `follow.Apply(c, box, box, …)`，让折叠入口独立调参。正 Max 使用已有 `motion.Soft` 按按下点计算，不能再套用 `pullAxis`。Max 限制基础跟随位移，锚定形变还会影响可见中心。**Gain 为 0 时不能传 Max=0 来关闭跟随**，零值会回退到默认行为。应禁用额外跟随，或将最终装饰平移和应变乘 Gain。不要改动控件真正的拖拽坐标。

### 14.4 图表、列表和悬停预览

绘图组件沿用现有命中逻辑。语义索引立即变化，提示位置可以平滑。以下代码给已经有可比身份的目标去重。柱图使用序列与类目组合，折线图使用有效数据索引或采样键，饼图使用 SliceID，TimeBar 使用日期或 Tick ID。若只有下标且内容已替换，先清空旧索引。`valid` 独立记录无命中，避免把第 0 项当成空值。

```go
// internal/motion/preview.go
type Preview[K comparable] struct {
	Key   K
	Valid bool
}

func (p *Preview[K]) Move(key K, valid bool) bool {
	if p.Valid == valid && (!valid || p.Key == key) {
		return false
	}
	if !valid {
		var zero K
		key = zero
	}
	p.Key, p.Valid = key, valid
	return true
}

func ShortTurn(from, to float64) float64 {
	return from + math.Remainder(to-from, 2*math.Pi)
}
```

`Move` 返回 true 时才按组件既有签名通知 OnHover，移出映射回原有的 −1 等无命中约定。不要从绘制函数发业务回调。`ShortTurn` 单位为弧度，359° → 1° 的连续目标是 361°。只用于角向标记或等价方向，不能用它将大扇区的真实占比变成补角。位置变化按第 13 节的弹簧重定向，语义状态与可见读数直接取有效数据。

## 15. 组合、打断与状态切换 <a id="ownership"></a>

### 15.1 每次交互由谁控制

| 场景 | 负责对象 | 接入与退出 |
| --- | --- | --- |
| Card → Button → Popup | 最内层可用操作面接管局部光，卡面可保留原底色 | 子项进入显式通知父项，暂停父级跟踪。Popup 变形接管按钮轮廓，关闭完成后以新命中恢复，不能依赖父级再次收到 OnHover(true) |
| PhotoCard → 收藏 / 勾选 | 外层处理相框，角标处理自身操作 | 从卡面移向角标时维持其可见性。关闭装饰仍要保留功能性入口。角标按下不触发父卡 OnClick 或收藏两次 |
| Form → Input → 清空 | Field 控制错误、焦点和外框，内部按钮控制图标 | 内部按钮不清除错误色。输入法、选区、密码图标和光标不参与几何动画 |
| Toolbar → More，Table → 调整柄 | 容器管理顺序与焦点，子目标负责反馈 | 重排时旧行失去坐标。列宽拖动锁住原目标，指针经过行时不重新分配拖动。释放后重新命中 |
| 图表 → 图例 → 浮动提示 | Plot 管数据命中，图例管切换，纯展示提示穿透输入 | 图例点击按稳定键切换，绘图区无效时清空一次。关闭装饰不屏蔽合法的索引通知；能点击的提示内部另设独立目标 |
| Dialog / Drawer → Popover | 由最上层有效弹层处理交互 | 关闭后旧内容可绘制退场帧，立即退出命中与读屏树。恢复焦点只执行一次，禁止下层透过遮罩亮起 |

### 15.2 全部组件共用的处理顺序

1. **同步语义**。保留原有键盘、鼠标、触摸、读屏、受控值和回调时机。手势采集、视觉预览、业务提交分开，hover 仅能改变预览与原本允许的活动项。静止光标不得覆盖最近一次键盘导航。
2. **决定当前目标**。禁用、忙碌和取消优先清理新增装饰。手势捕获优先于悬停。错误、焦点、选中和当前值有自己的视觉通道。无操作语义的父容器不能从子项继承点击光标或放大。
3. **从当前可见状态继续**。用 `ui.Animated.Animate` 重定向，首次坐标、策略硬关闭和减少动态效果使用 `Jump`。按压结束仍在控件内时直接回当前悬停目标。外部值变化只移动代表真实状态的部件，不合成按压或甩动。
4. **主题和材质原位更新**。复用 [theme.Track](../theme/theme.go) 和 `liquid.PreserveInteraction`。切换 Solid、Liquid、Lens 时保留节点和当前几何进度，先重算颜色，再替换唯一的高光来源。显式 LightPointer 是装饰选项，不授予选择或拖拽能力。纯展示默认关闭，应用显式选择时受 None、减少透明度及高对比限制。
5. **释放资源**。关闭浮层、节点更换身份、窗口失焦或隐藏时释放停留任务和临时帧回调。恢复时按真实数据同步。Skeleton、未知 Progress、显式开启的液面或 Sweep 可在可见且允许时循环，其他稳定组件不得空转。无反馈展示项不为检查鼠标而新建动画器。

### 15.3 建议交付顺序

| 批次 | 变更与回退单位 | 验收门槛 |
| --- | --- | --- |
| 1 | 独立修复 Card、Route 的 Max 参数，各自可撤回 | 第 16.1 节三条用例和原释放矩阵通过 |
| 2 | 接入 `feedback` 纯函数、停留管理、Button / Slider / Toggle 三个样板，先在 Gallery 对照 | 覆盖四档、动态调级、无障碍及应用多窗口隔离。未接入组件无视觉变化 |
| 3 | 按第 13.1–13.3 节分包交付操作面、表单、导航与表格 | 每包至少一个进入 / 移出用例和一个特有行为用例；静态分支给出指针内外对照 |
| 4 | 第 13.4 节弹层与通知，再按第 13.5–13.6 节接入图表、预览和展示组件 | 嵌套、连续重开、数据更新、隐藏时停帧通过。纯展示项可用回归测试完成交付 |
| 5 | 汇总实机结果，确认默认等级与兼容范围，再发布 API | 更新公开示例、组件规范与版本说明。回退时仅撤下对应装饰分支，保留输入修复和无障碍能力 |

## 16. 全组件验证与交付清单 <a id="all-tests"></a>

### 16.1 当前工作区与候选对照

本轮在仓库根目录使用 vendor 依赖，未修改组件文件。当前工作区 `./components/...` 的 **49 个包中 47 个通过**。两个失败包的三项用例单独复跑仍失败。第 10.1 节的释放矩阵只覆盖其中六个控件的收尾，与此处的按住拖动测试分别记账。

| 用例 | 当前结果 | 保留的验收条件 |
| --- | --- | --- |
| [Card · TestFollowsThePointer](../components/card/card_test.go) | 中心从 210 出发，向右拖 30 DIP 后仍为 210 | 可见中心右移 >0.05 DIP，保留原宽度变化与回落断言 |
| [Card · TestPressGrowDisabled](../components/card/card_test.go) | 关闭按压增长后，拖动也未带来可见中心位移 | 按住静止宽高误差 ≤0.25 DIP，拖动仍右移 >0.05 DIP |
| [Route · TestPressGrowAndDragFollow](../components/route/route_test.go) | 右移 28 DIP 后中心和按下时相同 | 按下宽度增大，拖动后中心严格向右移动 |

**隔离实验**　通过 Go `-overlay` 临时替换两处调用参数，仅给 Card 的 Options 增加 `Max: 1.8`，给普通 Route 节点指定 `Max: 1.2`。`./components/card`、`./components/route`、`./internal/follow` 三个包均通过。该结果支持优先试验局部参数，未验证跨屏视觉和最终手感。撤销临时覆盖后源码仍处于上表基线。

```sh
GOWORK=off go test -mod=vendor -count=1 ./components/...
GOWORK=off go test -mod=vendor -count=1 ./components/card ./components/route \
  -run '^Test(FollowsThePointer|PressGrowDisabled|PressGrowAndDragFollow)$'
GOWORK=off go test -mod=vendor -count=1 ./components/card ./components/route ./internal/follow
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=vendor -count=1 . -run '^TestReleaseGlassSettlesOnce$'
```

**示例验证范围**　按包名核对目录、总表和逐项条目，三处均为 49 项，无重复或遗漏。文中 22 段 Go 代码已按所属包提取并在临时目录编译。第 12、14 节使用工作区 Button 与 follow 的临时副本，为 Button 私有配置补入文中声明的字段。独立测试验证了策略继承、等级上限、底色进入和淡出、运行中关闭与恢复、减少动态效果、停留任务取消、指针预览去重和角度折返。应用示例只验证了构建，尚未把这些通道接入产品绘制，也没有验证 49 个组件的实际动画画面。

### 16.2 建议补充的可重复测试

| 维度 | 输入轨迹 | 判定 |
| --- | --- | --- |
| 逐包核对 | 遍历第 13 节 49 行，按默认区域和子区域各走一次，覆盖移入、停留、按下、释放、移出 | 每行均有同名测试或明确复用的夹具。状态与第 13 节验收一致，关闭视觉反馈仍保留原有功能 |
| 强 | 以虚拟时间进入后 32ms 离开，重新进入停留 64ms，再按下并拖出 | 前者尺寸恒为 1，后者只发生一次延迟增长；50ms 前不触发。当前轮廓不突破留白，光源不叠加 |
| 中 | 命中后 16、80、160ms 采样，移出 160ms 再采样 | 边缘或底色可辨，容器没有新位移。局部读数及语义预览单独验证，停止移动后不持续请求帧 |
| 弱 | 连续跨过三个目标，每项 32ms，再停留 120ms | 仅图标、文字、已有描边或下划线区域变化。尺寸和点击框不变，上一项恢复 |
| 无 | 用相同时间戳、相同数据和随机种子，比较指针在内与在外 | 纯展示区域像素差为 0，额外停留任务和持续帧均为 0。排除原有循环相位、原生光标和实际子操作面 |
| 动态策略 | 窗口 A 从 Strong 改 None，窗口 B 保持 Medium。32ms 时切策略，再等 1s | 无迟到的放大。显式局部覆盖独立继承，未绑定窗口不变，组件树身份、输入焦点和选择值不变 |
| 操作边界 | 连续 5 次快速进入退出，64ms 时按住并失焦，触摸后接鼠标，动画中切换三种皮肤 | 无残光、双回调、旧定时器、焦点漂移。祖先与子项只出现一个主光源 |
| 性能和无障碍 | 亮暗、Solid / Liquid / Lens、1× / 2× / 3×、60 / 90 / 120Hz、RTL、键盘、减少动态、减少透明度及高对比 | 仅组合实际支持的皮肤。按第 10.3 节记录首帧、p95、p99 与静止重绘。减少动态后无装饰形变，焦点和错误语义不丢 |

### 16.3 交付记录模板

每个组件按以下列记录实际结果。原有功能保持不变、删除多余装饰、增加过渡都可以成为有效交付。仅完成方案说明不视为实现通过。

| 组件与变体 | 基准档 / 实际上限 | 输入和时间点 | 原值 → 实测值 | 通过的用例与录屏 | 未解决问题 / 回退点 |
| --- | --- | --- | --- | --- | --- |
| Slider · 滑块 | 强 / 强 | 32ms 快扫、64ms 停留、边缘按下 | 待实测 | 待补 | 可独立关闭尺寸变化 |
| Separator · 默认 | 无 / 无 | 同相位指针内外 | 待实测 | 待补 | 不引入悬停监听 |

新增组件时同时补第 13 节总表、独立条目与测试。比对 `components/*` 的包名与 `plan-包名` 锚点，禁止仅以正文词频统计覆盖率。例如 `Progress` 可能指进度函数，`Steps` 也可能是 Slider 的步进配置。
