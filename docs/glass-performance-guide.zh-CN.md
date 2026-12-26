# GoGlass GPU Rendering & Glass Performance Guide

[English](glass-performance-guide.md) | **简体中文** | [日本語](glass-performance-guide.ja.md)

实时背景模糊（Backdrop Blur）、光学折射（Optical Refraction）与动态高光需要额外的 GPU 离屏捕获与着色器 Pass。为了让基于 `goglass` 与 `mygo` 构建的原生桌面应用在任意硬件上都能保持稳定的 60–120 fps 流畅体验，本文参考 **Apple iOS / macOS Liquid Glass 人机界面指南（HIG）** 的分层原则，结合 GoGlass 的实际渲染管线，给出一套性能最优的组件使用规范。

---

## 一、核心原则：借鉴 iOS 液态玻璃的分层架构

iOS Liquid Glass 之所以既具备通透的光学质感，又能维持极高帧率与可读性，核心在于**严格的视觉分层与克制使用**：

1. **玻璃属于“导航与浮动控制层”，而非“内容层”**
   - 将 `Liquid` / `Lens` 材质保留给浮于内容之上的导航栏、标签栏、工具栏、浮动操作按钮和临时浮层。
   - 内容区域（列表项、表格行、长文档、图片瀑布流、密集表单）应使用轻量化表面（`Solid` 或零模糊图元），让内容本身成为视觉主角。
2. **禁止“玻璃叠玻璃”（No Glass on Glass）**
   - 切勿在已经启用背景模糊或光学折射的容器内，再次嵌套另一层 `Liquid` / `Lens` 控件。
   - 在 MyGo GPU 管线中，每增加一层 Backdrop 采样材质都会触发一次额外的离屏拷贝与全分辨率模糊/折射 Pass，层层叠加不仅导致 GPU 填充率（Fill Rate）倍增，还会让前景文字对比度下降。
3. **动效服务于焦点，而非铺满全屏**
   - 持续运行的着色器动画（如 `LightSweep` 扫光、液体波浪、悬停光晕）应只放在当前焦点或关键状态指示上，避免数十个静态元素同时持续重绘。

---

## 二、GoGlass 材质的 GPU 渲染成本分级

从低到高分为 5 档，建议按界面层级匹配对应档位：

| 成本档位 | 材质 / 配置 | GPU 渲染开销说明 | 推荐适用场景 |
| --- | --- | --- | --- |
| **Tier 0（最低）** | 纯 GPU 图元 / `Blur = 0, ControlBlur = 0` / `photocard.Solid(true)` | **零 Backdrop 采样 Pass**；仅基础圆角填充与描边，大规模滚动 120fps 安全 | 长列表行、表格单元格、照片网格卡片、密集角标、低配/省电模式 |
| **Tier 1（低–中）** | **Solid（默认）** | `glass.Blur` 和发丝线。开启模糊的卡片、常规浮层以及 GPU 绘制的导航托盘和滚动外框会额外读取背景来调节边缘反光。小控件的反光使用矢量描边，无额外背景采样。卡片可用 `card.LightNone` 跳过这一步。 | 静态内容卡片（`card`）、表单控件、仪表盘容器、抽屉/弹窗主体 |
| **Tier 2（中）** | **Liquid**（`mygo/plugins/glass`） | 实时背景毛玻璃 + 自适应明暗融合 + 交互按压微缩放 | 浮动导航栏（`sidebar`、`tabs`、`segmented`）、工具栏、常规浮层 |
| **Tier 3（高）** | **Lens**（`goglass/liquid`） | 5 通道色散边缘折射 + 连续超椭圆倒角 + 镜面高光 + 弹簧按压形变 | 顶层主浮动条、主 CTA 按钮、聚焦式 `popup` Morph 过渡、展示型控件 |
| **Tier 4（极高）** | 多 `Lens` 叠加 + 常驻 `LightSweep` / `LightPointer` 动画 | 多重离屏采样 + 每帧全区重绘，易触发 GPU 带宽瓶颈 | **避免在常规业务界面中并发使用** |

---

## 三、按 UI 层级的推荐皮肤矩阵

| UI 层级 | 代表组件 | 推荐皮肤 | 避免做法 |
| --- | --- | --- | --- |
| **浮动导航与控制条** | `sidebar`、`tabs`、`segmented`、`toolbar`、`navigator`、`pagination` | **`Liquid`** 或 **`Lens`**（单屏控制 1–2 个主导航条） | 不要把侧边栏内的每一条列表项单独设为 `Liquid`/`Lens`（由容器统一承载玻璃层即可） |
| **临时浮层与聚焦弹窗** | `dialog`、`drawer`、`popover`、`dropdown`、`menu`、`contextmenu`、`command`、`toast`、`popup` | **`Solid`** 或 **`Liquid`**；单焦点过渡（如 `popup`）可用 **`Lens`** | 不要在 `dialog`/`popover` 内部再给子按钮、子输入框全部开启 `Lens` |
| **大数据列表与网格** | `table`、`listbox`、`photocard` 网格、`card` 瀑布流 | 列表项/卡片使用 **Tier 0 / `Solid`**；仅外层容器或悬浮吸顶头用轻量玻璃 | **严禁**给滚动列表内的每一行或每一张 `PhotoCard` 开启 `Lens` 或独立 `glass.Blur` |
| **表单与高频微控件** | `input`、`textarea`、`checkbox`、`radio`、`toggle`、`slider`、`stepper`、`badge`、`sitecheck` | 默认 **`Solid`**；表单提交主按钮（`button.Primary`）可酌情用 `Liquid`/`Lens` | 同一表单内避免出现 10+ 个 `Lens` 控件同时渲染 |
| **图表与仪表盘** | `barchart`、`linechart`、`piechart`、`gauge`、`capsule`、`timebar` | 外框用 **`Solid`**，单屏内高亮 1–2 个核心指标用 `Liquid`/`Lens` | 避免同屏大量图表同时开启常驻 `LightSweep` 扫光动画 |

---

## 四、六条性能最优工程实践

### 1. 控制单屏并发玻璃数量预算
- **同屏可见 `Lens` 控件建议 ≤ 3–4 个**（例如：1 个浮动导航栏 + 1 个主操作按钮 + 1 个活跃浮层）。
- **同屏可见 Backdrop 采样表面总数建议 ≤ 8–12 个**。超过该规模时，应将次级面板收敛为 `Solid` 或无模糊主题。

### 2. 长列表与照片网格必须走“虚拟化 + 零模糊卡片”
在 `listbox` 中展示大量条目时，结合 `MaxHeight` 虚拟滚动、`listbox.Highlight(false)` 与 `photocard.Solid(true)`（`Solid` 皮肤的 `PhotoCard` 卡片体与角标均采用零模糊纯 GPU 圆角绘制，且 `listbox` 会按行高自动缩减预渲染缓冲区 `overscanForRow`）：

```go
// ✅ 推荐：大规模照片网格保持 60–120fps 流畅滚动
listbox.New(selected, items,
    listbox.Columns(3),
    listbox.MaxHeight(480),     // 启用虚拟滚动，仅挂载可见区域与少量缓冲行
    listbox.Highlight(false),   // 自定义卡片渲染时关闭多余的默认高亮层与动画
    listbox.StickyHeaders(true),
)

// 每个单元格内部使用零模糊 Solid PhotoCard
photocard.New(img,
    photocard.Solid(true),      // 零 glass.Blur，纯 GPU 圆角图元绘制
    photocard.Title(item.Title),
)

// ❌ 避免：在长列表中给每个条目启用 Lens 与常驻动态边光
// photocard.New(img, photocard.Lens(true), photocard.Lighting(photocard.LightingSweep))
```

### 3. 杜绝“玻璃叠玻璃”，使用轻量内部变体

内置的 `tabs` 和 `segmented` 在默认磨砂、Liquid 和 Lens 皮肤下只给外框使用常驻玻璃。静止选中块用一次圆角填充，Segmented 的语义色合入底色。按住、拖动或跨项轻点时才在标签上方临时绘制透镜。Solid 和自定义 `LiquidWith` 保留各自的绘制路径。

需要常驻玻璃选中块时，可用 `tabs.Highlight(tabs.Glass)` 或 `segmented.Highlight(segmented.Glass)`。这可能增加背景采样，滚动场景建议使用 Flat。开启高对比度或降低透明度后，两种显式模式都使用不透明填充。

简单等高表格可配合使用 `MaxHeight` 和 `FixedRowHeight`。`table.Highlight(table.Flat)` 仅用一次填充绘制选中行，Glass 可能采样整行宽度。Sidebar 和 Pagination 在 Liquid 和 Lens 下也默认使用 Flat。需要玻璃选中块时传入 `sidebar.Highlight(sidebar.Glass)` 或 `pagination.Highlight(pagination.Glass)`。

使用 `slider.Highlight(slider.Flat)` 和 `toggle.Highlight(toggle.Flat)` 可跳过静止旋钮的材质绘制。细轮廓和接触阴影帮助辨认两端位置。轨道与进度填充仍使用各自的材质。Glass 会启用静止旋钮材质。

当外层容器（如 `card`、`dialog`、`popover`、`sidebar`）已经是玻璃面板时，内部的子控件应优先选用无独立 Backdrop 采样的变体：
- 按钮优先使用 `button.Ghost`、`button.Link`、`button.Destructive`（均不触发 `glass.Blur`）或默认 `Solid`；
- 表单分割使用 `separator`（纯 0.5 DIP 发丝线）；
- 状态标签使用轻量 `badge` 或 `sitecheck.Dot`。

### 4. 为密集工作台或低配设备提供“零模糊极速模式”
如果应用属于高频数据工作台（如监控面板、IDE、大型表格），或者需要支持集成显卡 / 省电模式，可以通过自定义 `theme.Theme` 一键将模糊半径归零。组件会自动保留 Solid Glass 的顶部高光线、发丝边框与景深层次，同时将 Backdrop Pass 降为 **0**：

```go
fastLight := theme.Light()
fastLight.Blur = 0
fastLight.ControlBlur = 0

fastDark := theme.Dark()
fastDark.Blur = 0
fastDark.ControlBlur = 0

// 应用于整个窗口（系统切换亮/暗色时自动跟随）
c.SetThemes(fastLight.UI(), fastDark.UI())
```

### 5. 原地响应式换肤，避免整树重建玻璃组件
GoGlass 的 49 个组件均支持原地换肤。MyGo 通过 `UpdateMaterial` 保留同一元素的 Glass 交互动画。Lens 继续使用 `liquid.PreserveInteraction`。
- **推荐**：直接通过 `c.SetTheme(...)`、`c.SetThemes(...)` 或响应式 `ui.Themed(themeSignal)` 切换主题，避免在顶层用 `ui.Dynamic` 销毁并重建整棵组件树。
- **自定义材质（`LiquidWith`）**：材质工厂应保持轻量、无副作用；只需按 `t theme.Theme` 返回新的 `liquid.Material` / `glass.Glass` 参数，组件会自动复用交互动画状态，切勿在不同控件实例间共享同一个已调用 `WithInteraction()` 的材质指针。

### 6. 尊重系统无障碍偏好，不绕过内置降级
MyGo 与 GoGlass 已在所有组件中内置对系统偏好的自动响应：
- **`ReduceTransparency`（降低透明度）**：自动跳过 Backdrop Blur 与光学折射着色器，合成为高对比度不透明表面，同时显著降低 GPU 负载。
- **`ReduceMotion`（减弱动态效果）**：自动跳过弹簧物理形变、液体晃动与连续扫光动画。
- 请保持使用标准皮肤选项，避免在自定义绘制中忽略 `p.Preferences()`。

---

## 五、上线前性能自检清单

- [ ] **分层清晰**：`Lens` / `Liquid` 是否仅用于导航栏、浮动控制条、主 CTA 与临时浮层，内容区保持轻量？
- [ ] **无玻璃嵌套**：是否存在 `Liquid`/`Lens` 容器内继续嵌套 `Liquid`/`Lens` 子控件的情况？
- [ ] **单屏预算**：同一视口内可见的 `Lens` 表面是否控制在 3–4 个以内？
- [ ] **列表虚拟化**：超过 20 项的 `listbox` / `table` 是否已设置 `MaxHeight` 启用虚拟滚动，且单元格未使用 `Lens`？
- [ ] **克制动效**：非焦点区域是否避免了多个常驻 `LightSweep` / `OnFrame` 连续动画？
- [ ] **原地换肤**：亮暗主题切换是否直接驱动 `ui.Themed` / `SetTheme`，而非 `ui.Dynamic` 重建子树？
- [ ] **低配兜底**：是否验证了 `ReduceTransparency` 与 `Blur = 0` 模式下的视觉层次与可读性？
