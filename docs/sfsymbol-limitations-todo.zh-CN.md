# SF Symbols 未实现能力与演进 TODO

本文档记录 `components/sfsymbol` 在 `goglass`（基于 `mygo` 自绘渲染管线）中**当前受限于 Apple 公开 API 而无法 1:1 复刻的原生 SF Symbols 动效与能力**，作为后续技术探索和版本迭代的 TODO 备忘。

---

## 一、当前已实现范围（基线）

- **原生加载与光栅化**：iOS (`UIImage`) 与 macOS (`NSImage`) 按 `systemName` 加载，支持 `PointSize`、9 级 `Weight`、3 档 `Scale` 及 HiDPI 缓存。
- **4 种渲染模式**：`Monochrome`（纯白模板 + GPU `Tint` 零开销动态变色）、`Hierarchical`、`Palette`、`Multicolor`。
- **原生分层变量进度**：`VariableValue(0..1)`（iOS 16+ / macOS 13+）及持续扫描动效 `EffectVariableColor`（Cumulative 累积点亮）。
- **整体变换类 Symbol Effects**：`EffectBounce`、`EffectWiggle`、`EffectRotate`、`EffectPulse`、`EffectBreathe`（支持 `Active` 持续态与 `Trigger` 离散触发），以及整体缩放/淡入淡出过渡 `Replace(true)`，全部遵循 `ReduceMotion`。
- **跨平台自动降级**：非 Apple 平台或 `CGO_ENABLED=0` 下自动通过内置常见 SF Symbols 开源 SVG 映射表（含 `.fill`/`.circle`/`.badge.*` 变体归一化）无缝渲染，开发者无需手动传 `Fallback`；同时支持 `RegisterFallback` 全局扩展与单实例 `Fallback(*ui.SVG)` 覆盖。

---

## 二、暂无法实现的功能 TODO

### 1. `.byLayer` 逐子图层独立动效
- [ ] 支持 `.bounce.byLayer` / `.wiggle.byLayer` / `.pulse.byLayer` / `.breathe.byLayer` / `.rotate.byLayer`
- [ ] 支持 `.appear.byLayer` / `.disappear.byLayer` 逐层错峰出现/消失

**差异说明**：
原生 SF Symbols 内部将单个符号拆分为带语义的多个矢量图层（如 `gearshape.2.fill` 双齿轮反向旋转、`bell.badge.fill` 徽章单独弹跳、`wifi.exclamationmark` 感叹号单独闪烁）。当前 `goglass` 仅支持 **`.wholeSymbol` 整体动效**。

**受限原因**：
Apple 未公开读取 SF Symbol 内部子图层（sublayer）几何或单独光栅化某个子图层的公开 API，`UIImage`/`NSImage` 离屏绘制输出的是完整合图。

**未来可探索方向**：
- 关注 Apple 后续 SDK 是否开放按图层渲染或矢量路径访问 API；
- 对高频核心图标（如带徽章、双齿轮）在自定义场景下通过组合多个独立符号层近似模拟。

---

### 2. `MagicReplace` 魔法路径形变替换（iOS 18+ / macOS 15+）
- [ ] 支持 `wifi` ↔ `wifi.slash`、`bell` ↔ `bell.slash`、`play.fill` ↔ `pause.fill` 等跨符号共同路径保持与实时形变/斜线擦除

**差异说明**：
当前 `Replace(true)` 实现的是整体缩小淡出 + 弹簧放大淡入（类似 SwiftUI 的 `.replace.downUp` / `.replace.offUp`），无法保留相同主体静止不动并仅对差异笔画做形变或遮罩擦除。

**受限原因**：
`MagicReplace` 依赖 Apple 私有符号资产库中的路径对应关系与私有矢量插值引擎，未提供离屏帧采样接口。

**未来可探索方向**：
- 针对少量高频切换对（如 `play` ↔ `pause`、开关斜线），评估是否在 `goglass` 内部提供基于 `mygo/ui.Path` 的可选定制矢量形变组件；
- 关注系统 `CoreAnimation` / `Metal` 离屏捕获方案的可行性。

---

### 3. `VariableColor` 高级变体（`Iterative` / `HideInactiveLayers` / `Reversing`）
- [ ] 支持 `Iterative`（单层轮流点亮，其余层变暗，类似波浪跑马灯）
- [ ] 支持 `HideInactiveLayers`（未激活层完全隐藏而非半透明）
- [ ] 支持 `Reversing`（`0 → 1 → 0` 往返扫描；注：Cumulative 模式下的往返可在 Go 层直接实现，但 Iterative 往返仍受限）

**受限原因**：
Apple 公开的 `[UIImage systemImageNamed:variableValue:withConfiguration:]` 和 `[NSImage imageWithSystemSymbolName:variableValue:accessibilityDescription:]` 内部固定使用 **Cumulative + DimInactiveLayers** 策略，未暴露切换 `Iterative` 或 `HideInactiveLayers` 的配置参数。

**未来可探索方向**：
- 在 Go 动画层先补齐 Cumulative 模式下的 `Reversing`（往返扫描）选项；
- 若 Apple 后续在 `SymbolConfiguration` 中开放 variable color mode 参数，立即接入 `render_ios.go` / `render_darwin.go`。

---

### 4. `DrawOn` / `DrawOff` 笔画描边绘制动画
- [ ] 支持按矢量笔画顺序逐笔“画出来”或“擦掉”的入场/退场动效

**受限原因**：
需要符号内部每条笔画的矢量路径与起止方向元数据，Apple 仅在系统动画引擎内部使用，未对外公开。

---

### 5. 原生 `UIImageView` / `NSImageView` 混合宿主方案（备选调研）
- [ ] 调研 `mygo` 未来若支持原生平台视图嵌入（Native View Overlay / Platform View）时，是否提供可选的原生 `SFSymbolView` 宿主模式

**已知权衡**：
原生视图叠加虽可直接解锁全部 `NSSymbolEffect` / `UISymbolEffect`，但会脱离 `goglass` 的 `Liquid` / `Lens` 玻璃折射采样、自定义裁剪与跨平台统一渲染管线，仅适合作为特定场景的可选扩展，不应替代当前自绘方案。

---

## 三、组件生态融合相关 TODO

- [x] **统一图标抽象层**：已通过顶层 `github.com/kevintao/goglass/icon`（`icon.SF` / `icon.Pulso` / `icon.SVG`）落地，并在 `button`、`tabs`、`sidebar`、`dropdown`、`menu`、`input`、`badge` 等 25 个组件中接入通用图标槽位。
- [ ] **Gallery 视觉回归截图**：将 `pageSFSymbol` 纳入 `examples/gallery/shots.go` 自动化截图矩阵。
