# mygo Liquid Glass 可行性评估

> 评估对象：<https://github.com/Glass-HQ/liquid-glass>，锁定 commit `36c64e5`（2026-11-16）。
> 对照环境：mygo `v0.10.0`（`vendor/`），goglass 当前工作树。
> 目标：判断在 mygo 的原生 UI 上实现一套同等定位的 Liquid Glass 是否可行，以及应该移植什么、放弃什么。
> 原型状态：`liquid` 包与 demo 的 `-skin lens` 已实现；它是单次模糊、圆弧 SDF 的近似，M0 的参考截图、彩色验收与整帧基准尚未完成。
> 结论先行：**用 `ui/shader` 做原型的结论成立**；但“Native 默认优先”“保真度 90–95%”“完整交付 3–4 人周”都应改为待验证项。本文把可验证的结论与待验证的假设分开写。

---

## 0. 结论摘要

| 问题 | 结论 |
| --- | --- |
| 技术上能不能做？ | 能。mygo 已有读取 backdrop 的 shader effect、GPU/CPU 双实现、连续圆角、弹簧动画、指针位置，以及可选的 macOS 原生玻璃接口。仓库内 `plugins/glass` 与 `glass.Group` 已经是同一类实现。 |
| 有没有现成轮子？ | 有。`github.com/egoist/mygo/plugins/glass` 已提供 `Glass`、`Group`、`ScrollEdge`、`Blur`，goglass 目前的 `Liquid(true)` 就是它的薄封装。 |
| 和参考项目的差距在哪？ | 主要在**参数**（参考的镜片带 20 px、位移 60 px、普通材质黑位约 29%，mygo 控件黑位约 54%）、**双模糊霜面**、**跟随指针的高光**、**连续圆角在非 macOS 上的一致性**，以及**按材质/尺寸分档的调参**。 |
| 要不要移植 WebGPU 位移贴图和 SVG filter？ | 不要。那是 Web 平台拿不到 backdrop 时的补偿链路；mygo 自己拥有渲染器，逐像素解析 SDF 更简单、更准、更便宜。 |
| 推荐路线 | 在 goglass 新增 `liquid` 包：默认用 `ui/shader`（Kage，单份源码编译到 Metal/HLSL/GLSL/CPU）实现参考参数；`Native` 只作为显式选项，用于需要采样窗口表面之下原生内容的场景；回退到 `glass.Glass` 或显式不透明。现有组件通过一个 `Face` 选项接入。 |
| 风险等级 | 中。性能预算、非 macOS 圆角、Native 采样范围、滤镜顺序与调参工作量都需要 M0 实测；没有阻断性技术风险。 |
| 待验证项 | Native 的默认策略、彩色 tone 误差、双模糊观感、整帧 P50/P95、总工期（初步 4.4–4.6 人周，按每周 5 天）。 |

---

## 1. 参考项目是怎么实现的

### 1.1 总体结构

参考项目不是“一个 CSS 类”，而是一条为浏览器限制量身定制的流水线：

```
live DOM content (GlassContent)
        │
        ├─ WebGPU: 每个形状预计算两张贴图（位移/法线场 + 边缘高光/阴影）
        │      · SDF 来自与 DOM clip 相同的连续圆角路径
        │      · 多形状打包进 atlas，异步 readback，按几何/外观缓存
        │
        └─ SVG filter（每个 surface 一个 <filter>）
               SourceGraphic
                 ├─ field 贴图（法线/距离，供位移）
                 └─ [regular] frost: blur 7.33 ─┐
                                fill:  blur 23  ─┴─ feBlend → feComposite → mix
                                                                    │
               feDisplacementMap(in=mix, in2=field, scale=2×refraction)
                 → feComponentTransfer（tone 表）→ feColorMatrix（chroma）
                 → [tint] tint → 与 overlay（rim/light）合成
```

关键点：

- **内容永远是活的 DOM**，不截图。玻璃只是对“它下面已经画好的内容”做滤镜。
- **顺序是“先霜面，后折射”**：Regular 的两路模糊并行读取同一份 `SourceGraphic`，混合结果才进入 `feDisplacementMap`。不是先位移再模糊，也不是先大模糊再小模糊。Clear 跳过 frost 分支，直接位移。
- GPU 只负责生成**静态的几何/光照贴图**；每帧真正昂贵的是 SVG filter 对整块内容层的重采样。
- 贴图按几何、外观、材质缓存；移动/缩放才重新生成。
- 为 Safari / Firefox 写了大量兼容层（镜像 canvas、`-moz-element()`、filter 预算、合成层逃逸处理）。这些是 Web 特有的补丁。

### 1.2 光学模型

1. **形状**：Lisse 生成的连续圆角路径（smoothing = 0.8125），同时用于 DOM `clip-path` 和 GPU 距离场，保证“看到的轮廓”和“折射的轮廓”是同一个。
2. **法线/距离场**：对路径线段求最近点，得到有符号距离 `d` 和外法线 `n`；写入贴图 RG，覆盖率写入 A。
3. **镜片**（`maps.wgsl`）：

   ```text
   depth = saturate(-d * 0.05)          // 20 CSS px 的镜片带
   edge  = 1 - sqrt((2 - depth) * depth) // 边缘位移 1，向内 20 px 衰减到 0
   offset = n * edge * refraction       // 默认 refraction = 60
   ```

   注意：位移方向是**向内**（压缩边缘、放大镜片带），不是向外采样。
4. **普通材质（Regular）的霜面**：
   - `feGaussianBlur stdDeviation=7.33` 得到 frost；
   - 另一路 `stdDeviation=23`（dark 21.8）得到 fill；
   - 两路都从同一份 `SourceGraphic` 出发（并行分支），`feBlend mode=lighten/darken` 合并，再按 `fillOpacity` 0.34（dark 0.65）混合；
   - 混合结果才进入 `feDisplacementMap`；
   - 效果是“近处细节被磨掉 + 远处大范围提亮/压暗”的双尺度霜面。串行叠加两次模糊会在面板中央得到 `√(7.33²+23²) ≈ 24.1` 的等效模糊，不能还原这种明暗混合。
5. **色调**：对每个通道查一张 33 级 table，再做 `saturate`：

   | 材质/外观 | tone 曲线 `a + b·v + q·v²` | table 权重 | chroma |
   | --- | --- | --- | --- |
   | Regular light | `0.36 + 0.67v − 0.1113v²` | 0.8 | 1.1031 |
   | Regular dark | `0.105 + 0.83v − 0.2091v²` | 0.9 | 1.0648 |
   | Clear light | `v + 0.18(1−v)³`（shadow lift） | — | — |
   | Clear dark | `v + 0.15(1−v)³ − 0.2v³` | — | — |

   在 light 下 Regular 把黑提到约 **0.288**、白压到约 **0.935**；Clear 把黑提到 0.18、白保持 1。也就是说参考的普通玻璃比多数“毛玻璃”更透、更不奶。

   Clear 的 table 之后还有一层浅色/深色混合，不能只看上面的 tone：
   - light：`0.94·tone + 0.06·tinted`，其中 `tinted = 0.78v + 0.26`；
   - dark：`0.86·tone + 0.14·tinted`，其中 `tinted = 0.38v + 0.2`；
   - dark 且嵌套在另一块玻璃里时，再加 `0.08(1−v)`。

   Regular 没有这一层：table 之后直接做 chroma `saturate`。
6. **着色（tint）**：先取背景亮度 `L`，再逐通道算 `out_c = tint_c · (body + (1−body)·L)`，`body` 为 Regular 0.78 / Clear 0.68。**颜料来自 tint，明暗由背景亮度调制**；色相不是从背景保留来的。同一 tint 在黑色背景上约 `0.78·tint`，在白色背景上接近 `tint`。
7. **边缘光**：贴图里预计算了 1 px 的 specular + shade：
   - 方向项 `spread = 1.08`，`pow(...,1.25)`；
   - 漫反射 `0.18 · pow(1 − sat(−d/4.5), 2)`；
   - 边缘描边约 1 px；
   - dark 下高光乘 0.82、漫反射乘 0.40；
   - 侧边阴影权重 `sideSpread = 0.98`，强度 0.48（light）/ 0.60（dark）。
8. **Specular 高光**：单独一层，不重绘玻璃；静止轴为 **−135°**（左上/右下各一个瓣），跟随指针或设备倾角，`specularResponse = smoothstep((|v|−0.12)/0.68)^1.3`，角度以 90 ms 时间常数靠近目标。

### 1.3 参数总表（Default）

| 参数 | 值 | 说明 |
| --- | --- | --- |
| `material` | `clear` | 组件默认继承 Scene 的 clear；Regular 用于面板/菜单 |
| `appearance` | `light` | light / dark 两套常量 |
| `radius` | 8（surface）/ capsule / circle | 连续圆角，smoothing 0.8125 |
| `refraction` | **60 CSS px** | 位移上限；嵌套时取 `min(8, inset*0.6)` |
| 镜片带深 | **20 CSS px** | `depth = saturate(−d * 0.05)` |
| Clear blur | **0** | 不模糊，只折射/色调/边缘光 |
| Regular blur | **7.33 px** | frost 的 σ |
| Regular fill blur | **23 / 21.8 px** | 第二路大模糊，light / dark |
| fillOpacity | **0.34 / 0.65** | light / dark |
| 滤镜顺序 | 霜面（并行 7.33 / 23）→ 位移 → tone → chroma → tint → overlay | 顺序错了就是另一种材质 |
| tone | 见上表 | 33 级 table + chroma |
| 边缘高光 | 1 px；高光 ≤1，侧影 0.48 / 0.60 | 随法线、外观变化 |
| specular | 关，−135°，90 ms | 开启后跟随指针/倾角 |
| 交互按下 | 整体 scale：`grow = min(0.16, 8/max(w,h))·press`，小控件可达 16%，并叠加随速度的弹性拉伸 | thumb 另有 +2.5×2 px，switch thumb +9×5.5 px |
| 交互曲线 | 通用 surface：弹簧 press .24/.20、release .50/.42；slider/switch 控件：200 ms `cubic-bezier(.42,0,.58,1)` | 短按有 287 ms 包络 |
| 弹簧 | press .24/.20，release .50/.42，glow .42/0，layout .40/.16，track .18/0 | duration(s)/bounce |
| 形状上限 | 32 shapes/batch，4096 segments，atlas 8192 行，4096² 贴图 | Web 工程约束 |
| surface 上限 | 默认 16，最大 64 | 每 surface 一个 filter |

### 1.4 参考项目的工程约束（不必移植）

- 贴图 8 bit，法线量化到 128 为中性；DPR 上限 2；大形状降采样。
- WebKit 的 filter buffer 4096² 预算，超了会拉伸、错位，因此有 `filterBudgetFactor`。
- Safari 合成层、视频、WebGL canvas 需要镜像层；Firefox 需要 `-moz-element()`。
- 这些复杂度全部来自“无法直接读写 backdrop”，而 mygo 的 renderer 可以直接提供 backdrop。

---

## 2. mygo 提供了什么

### 2.1 渲染管线

mygo 的材质是 `ui.Material`：

```go
type Material interface {
    PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32)
}
```

- `p.Effect(fx, rect, radii, blur, params)` 把一次 effect 交给 renderer：Metal / D3D11 / OpenGL / CPU 各有一份实现，效果由 `scene.Effect` 定义。
- effect 的 shader 可以读 `sampleBackdrop(e, q)`：**它下面的内容，已经按顺序画好的像素**，并按 `blur` 参数做高斯模糊；有 blur 时 backdrop 的采样区域按 `3σ` 外扩。
- effect 的 rect 可以带四个独立圆角；macOS 上按连续圆角覆盖。
- CPU renderer 有对应的 `EffectPixels`，测试可以在无窗口的 `ui.NewTester` 中逐像素验证。

### 2.2 公开的 shader 扩展点：`ui/shader`

这是自研 Liquid Glass 最关键的 API。它允许在 Go 源码里写 Kage 风格 fragment shader：

```go
sh := shader.MustCompile(`package main

var Refraction float

func Fragment(dst vec4, pos vec2) vec4 {
    offset := vec2(Refraction*0.01, 0)
    return backdropSample(pos + offset)   // 读底层内容
}`)

sh.Draw(p, rect, shader.Options{
    Radius:       28,
    BackdropBlur: 7.33,
    Uniforms:     map[string]any{"Refraction": float32(60)},
})
```

能力边界：

| 能力 | 支持情况 |
| --- | --- |
| 读 backdrop（`backdropAt/backdropSample`） | ✅ `Options.BackdropBlur` 指定 σ |
| 图像槽 | 共 4 个；读 backdrop 时 `image2` 被 backdrop 占用，自有图像可用 `image0`、`image1`、`image3` |
| 逐像素 SDF/法线/镜片 | ✅ 任意数学 |
| 多形状合并 | ✅ 如 `glass.Group` 用一个 rect + 数组 uniform |
| 实例化绘制 | ✅ 但读 backdrop 的 shader 只能单 rect |
| 编译到 Metal/HLSL/GLSL/CPU | ✅ 一份源码 |
| 作为 `ui.Material` | ✅ `PaintMaterial` 里 `sh.Draw` |
| 跟元素状态/动画结合 | ✅ `BuildMaterial` + `Spring` |
| 连续圆角 SDF | ⚠️ 需要自己实现；op 的 coverage 是连续圆角，但 shader 内一般按圆弧算 |

所有 `Options.Uniforms` 的 key 都必须在 shader 源码里以包级变量声明。`ui/shader` 在写入 uniform 时只处理已声明的变量，未声明的名字会被**静默忽略**（`shader.go` 的 `input` 循环 `if !ok { continue }`）；用同一 shader 做两组参数 A/B 时，如果变量名拼错或漏声明，两次输出会完全相同。

仓库内已有先例：`plugins/glass/group.go` 的 `groupShader` 就是一个用 `ui/shader` 实现“多矩形合并 + backdrop + 镜片 + rim + tint”的完整材质。这说明不需要修改 mygo 内部包。

### 2.3 状态、动效与可访问性

- `Element.PointerPosition()` 给出相对元素的位置，可驱动 specular 角度。
- `Element.Pressed()/Hovered()`、`BuildMaterial(e)` 可以在材质里读状态并启动动画。
- `AnimateTo` 支持 `Animation{Spring: ui.SpringOptions{Duration, Bounce}}`，与参考项目的 spring 参数是同一套语义，可直接用 `.24s/.2`、`.5s/.42`。
- `Preferences.ReduceTransparency` / `HighContrast` / `ReduceMotion` 已有，材质应分别回退不透明、加强 rim、停用动效。
- `NativeGlassMaterial` 的 `NativeGlass()` 只在明确要系统玻璃时返回 `true`；宿主把 `NSGlassEffectView` 放在窗口绘图表面**之下**，它采样的是表面之下的内容（如 `ui.WebView` 的页面），不是同一帧 mygo 画出的照片、渐变或控件。

### 2.4 现有 `plugins/glass` 的参数模型

| 项 | mygo 现值 |
| --- | --- |
| bezel | 36–48 DIPs（控件受 `min(m/2)` 限制；32 px 按钮 → 16） |
| refraction | `1.6 × bezel`（32 px 按钮 → 25.6；大面板 → 57.6–76.8） |
| 镜片曲线 | `⁴√(1−(1−x)⁴)` + Snell（n=1.5），除以 1.118034 |
| 法线 | 圆角半径 ×1.5 的平滑法线 |
| Regular light | low .541 / high 1 / curve 1.2 / sat 1；blur ≈ `min(max(.035m,1),10)` |
| Regular dark | low .15 / high .51 / curve 2 / sat 2.2 |
| Clear | blur = scale；low .125 / high 1.082 |
| tint | `c += (tint − c) · α`，α 再乘 0.88 |
| rim | `exp(−r²)`，默认光向 π/2，宽 1 px，strength .35/.5 |
| 交互 | 按下膨胀 1.1 × 0.45 DIPs，150 ms；hover rim +0.18，120 ms |
| 分组 | `glass.Group` 最多 8 个 pane，SDF 平滑合并，Merge 24 DIPs |

结论：mygo 的模型与参考**同源但调参不同**。参考更“清、更透、更强调边缘折射”，mygo 更“霜、更奶、更克制”。

---

## 3. 参数映射与差距

### 3.1 复用 `glass.Effect` 时的 tone 近似（不是自研 shader 的必选）

如果走方案 B（直接调 `glass.Effect` 的 low/high/curve/saturation），可以用下面的最小二乘拟合。它只对灰阶负责，**不能代表彩色误差**。

mygo 的色调是 `low + (high−low)·(1−(1−l)^curve)`，颜色再乘 `(high−low)·saturation`。对参考曲线做最小二乘，可直接得到：

| 材质 | low | high | curve | saturation | 拟合最大误差 |
| --- | --- | --- | --- | --- | --- |
| Regular light | **0.293** | **0.931** | **1.09** | **1.73** | 0.005 |
| Regular dark | **0.102** | **0.746** | **1.22** | **1.71** | 0.008 |
| Clear light | **0.152** | **1.000** | **0.81** | **0.99** | 0.028 |
| Clear dark | **0.136** | **0.814** | **1.07** | **1.02** | 0.014 |

（Regular 的 saturation 取 `1.1031 / (high−low)`，让 `(high−low)·sat` 等于参考的 chroma 1.1031；Clear 没有 chroma 矩阵，按逐通道曲线拟合出的等效 chroma 约 0.84 / 0.69，换算成 saturation 约 0.99 / 1.02。）

灰阶拟合误差：Regular 约 0.5–1%，Clear 约 1.5–3%。

彩色样本（Regular light，输入 sRGB `(0.5, 0, 0)`）：

- 参考：逐通道 table 后约为 `(0.634, 0.288, 0.288)`，再 `saturate 1.1031`，输出约 **`(0.662, 0.280, 0.280)`**；
- 上表参数：亮度 `l=0.106`，`t=0.367`，`k=1.104`，输出约 **`(0.801, 0.249, 0.249)`**；
- 红通道差 **约 35/255**，肉眼可见。

结论：

- **方案 B**：这张表只能当灰阶近似，验收必须加彩色样本；
- **方案 C**：自研 shader 直接实现 §1.2 的逐通道曲线 + `saturate`，不要用这张表；
- Clear 的拟合还缺少 §1.2 的 tintWeight 混合与 dark 嵌套项，偏差会更大。

### 3.2 差距矩阵

| 参考特性 | mygo 现状 | 建议 |
| --- | --- | --- |
| 20 px 镜片带、60 px 位移 | 36 DIP bezel、1.6× 位移 | 自研 shader 按参考值实现；或按控件尺寸 clamp |
| `1 − √((2−d)d)` 位移曲线 | Snell 曲线 | 自研 shader 可直接换公式；视觉差异主要在边缘过渡 |
| Regular 双模糊（同一源，并行 7.33 / 23） | 单模糊（≤10） | 首选 tone 拟合；串行“先 23 再 7.33”在面板中央等效 σ≈24.1，不能还原并行混合，只能标为视觉近似 |
| tint 语义 | `tint·(body+(1−body)·L)`，背景亮度调制颜料 | 自研 shader 实现参考公式；不要写成“保留背景色度” |
| 滤镜顺序 | 霜面 → 位移 → tone → tint | 自研时照此顺序；顺序错了比较的就不是同一种材质 |
| 跟随指针的双瓣 specular | 固定光向 + hover 增强 | 自研 shader 传 `PointerPosition` 角度；rim 与 lens 放在同一 shader，指针移动只改 uniform |
| 连续圆角（全平台） | 仅 macOS 连续，shader SDF 为圆弧 | 若要跨平台一致，shader 内实现 squircle SDF；否则接受平台差异 |
| 交互生长：整体 scale（≤16%）+ 弹性拉伸 | 盒体膨胀 1.1×0.45 DIPs | 优先盒体膨胀，文字不跟着缩放；按尺寸给 4–10% 的等效 |
| 弹簧 overshoot | 已支持 | 直接映射参考 spring 常量 |
| 前景内容折射（GlassForeground） | 先画（位于玻璃之下）的元素自然进入 backdrop | 不需要专门机制；后画（位于玻璃之上）的内容不折射，符合直觉 |

> goglass 的 `liquid` 收边与另外两种皮肤一致：高光是**顶边和底边各 1 个设备像素**的固定光，不再采用参考的 −135° 双瓣；两侧留绗缝（shade）。
| 嵌套玻璃限制 | 无专门规则 | 加 `min(8, inset*0.6)` 类似的嵌套位移限制 |
| Web 贴图/atlas/SVG filter | 不需要 | 不移植 |
| 原生 macOS 材质 | 可调 `NSGlassEffectView`，但只采样窗口表面**之下**的内容 | **不作为默认**；窗口内 mygo 绘制的照片/渐变/控件无法被它折射，只有显式需要原生内容时才选 |

### 3.3 为什么不能像素级 1:1

即使参数全对，仍有四类不可消除的差异：

1. **色调实现**：参考是逐通道 table + saturate；mygo 是亮度曲线 + chroma 缩放，拟合误差 ~0.5–3%。
2. **双模糊**：参考的 frost/fill 双路 `feBlend` 无法用一次 backdrop 采样精确复现。
3. **形状**：参考的 SDF 来自 Lisse 路径的线段最近点；mygo 的 SDF 是解析圆角（或需要自己写 squircle），圆角处的法线略有不同。
4. **合成**：SVG 的 sRGB filter 空间、8 bit 量化、浏览器 gamma 与 mygo 的线性/宽色域管线不同。

因此合理目标是“**同一设计语言 + 参数可对齐 + 并排看不出材质差异**”，而不是逐像素 diff。

---

## 4. 四种实现方案

| 方案 | 做法 | 可观察通过项（M0 验证） | 工作量 | 风险 | 适用 |
| --- | --- | --- | --- | --- | --- |
| **A. 现状：直接用 `glass.Glass`** | goglass 的 `Liquid(true)` | 现有截图、Reduce Transparency、原生回退；不承诺与参考并排一致 | 0 | 低 | 想快速拥有 macOS 26 风格 |
| **B. 参数化调用 `glass.Effect`** | 自己构造 `params` 调 `p.Effect(glass.Effect, ...)`，套参考 tone/bezel/refraction | 边缘位移方向与幅度；灰阶 + 彩色 tone；动态背景 | 2–3 天 | 中（依赖导出的 Effect，语义不受保证） | 验证参数、做 A/B |
| **C. goglass 自研 `liquid` 材质（推荐做原型）** | `ui/shader` 写一份 Kage shader；`BuildMaterial` 接状态；两路 backdrop 仍受引擎限制 | 彩色 tone、tint、双模糊近似、动态背景、整帧 P50/P95 | 1–2 周（待 spike 确认） | 中低 | 想要参考的观感与可调参数 |
| **D. 改 mygo 上游** | 增加双 backdrop 采样、squircle SDF、effect 输出缓存 | 上述全部 + Native 采样范围、双采样 | 3–6 周 + review（待评估） | 高 | 要做成 mygo 官方能力 |

**推荐 C 做原型，A 作为回退。** 但 C 的“90–95% 保真度”是待验证目标，不是已验证结论；是否继续投入由 M0 的通过项和整帧预算决定。不建议 B 作为长期方案：`glass.Effect` 是内部效果的导出指针，参数布局随时可能变；而 `ui/shader` 是公开 API，`glass.Group` 已经证明它足以做同类材质。

如果目标只是“goglass 的组件看起来像 Liquid Glass”，其实 A 已经够用；如果目标是“复刻参考项目的视觉参数”，才需要 C。

---

## 5. 推荐架构

```
goglass/liquid
  ├─ Material          // 实现 ui.Material + BuildMaterial
  │    ├─ Style       Clear | Regular
  │    ├─ Appearance  Light | Dark | Auto
  │    ├─ Refraction  默认 60 DIPs
  │    ├─ Bezel       默认 20 DIPs
  │    ├─ Tint        ui.Color
  │    ├─ Specular    bool
  │    ├─ Interactive bool
  │    └─ Native      bool
  ├─ lens + rim shader // 读 backdrop，SDF + 镜片 + tone + tint + 1 px 边缘光
  ├─ specular 角度     // PointerPosition → Light uniform
  └─ fallback          // shader → glass.Glass → 显式不透明；Native 为显式选项
```

要点：

1. **rim 与 lens 放在同一个 shader**。参考项目把 specular 拆成独立层，是因为 SVG filter 每重绘一次都很贵，移动光源不该重跑整块玻璃。mygo 的 effect 本来每帧重算，拆层只会多一次绘制；指针移动只需更新 `Light` uniform。只有需要“高光在子内容之上”的特殊层次时才拆。
2. **Regular 双模糊只做近似，不冒充保真**。参考是同一源并行 7.33 / 23 后 blend；mygo 一次 backdrop 采样做不到。不要用“先 23 再 7.33”的串行叠层当替代：中心等效 σ≈24.1，明暗混合也不同。默认 tone 拟合，把差异写进黑白分界验收；真要保真，只有上游支持两次 backdrop 采样。
3. **按尺寸 clamp**。60 px 位移对 32 px 高的按钮过大；参考自己的嵌套规则也做了收缩。建议 `refraction = min(60, 0.9 × min(w,h))`，小控件默认 16–24。
4. **Native 是显式选项，不是默认**。`NSGlassEffectView` 位于窗口绘图表面**之下**，只采样表面之下的内容（如 `ui.WebView` 的页面）；同一帧 mygo 绘制的照片、渐变、控件不会被它折射。窗口内 UI 默认走 shader，只有确实要显示底层原生内容时才选 Native。
5. **Native 选项要求最终材质实现 `ui.NativeGlassMaterial`**：`NativeGlass() (ui.NativeGlassSpec, bool)`。`BuildMaterial` 若再包一层状态材质，必须转发这个方法，否则宿主看不到；插件的 `pressed` 材质故意返回 `false`，避免按压动画与原生视图错位。`p.Hole` 只是挖洞，不负责放置视图。
6. **Reduce Transparency 的回退必须自己变不透明**。`theme.UI()` 把 `Surface` 设为 `Card`，亮/暗 alpha 分别 0.60 / 0.46；插件的 Regular 回退直接填 `Surface`，仍会透出背景。`m.opaque` 应把半透明色合成到 `Theme.Background`（或窗口底色）上并把 A 设为 255，再用纯黑/纯白背景验收。
7. **主题 token 化**。把参考的 tone 参数、blur、rim、refraction 放进 `theme.Theme`，让组件和 `theme.UI()` 共享；不要散落在组件里。
8. **调试开关**。提供 `liquid.Debug(true)` 输出 SDF/法线/位移量，否则调参只能靠肉眼。

API 草案：

```go
button.New(c, "Save", button.Primary, button.MD, button.LiquidFace(liquid.Material{
    Style:       liquid.Regular,
    Refraction:  24,
    Tint:        t.Primary,
    Specular:    true,
    Interactive: true,
    Native:      false, // 显式开启；只对窗口表面之下的原生内容有意义
}))
```

`Material.PaintMaterial` 的核心：

```go
func (m Material) PaintMaterial(p *ui.Painter, box ui.Rect, radii [4]float32) {
    if m.Native && p.NativeGlassSupported() && !p.Preferences().ReduceTransparency {
        // 显式选项：宿主根据 NativeGlass() 在表面之下放置 NSGlassEffectView；
        // 同帧绘制的内容不会被它采样。
        p.Hole(box, radii)
        return
    }
    if p.Preferences().ReduceTransparency {
        // m.opaque：先把半透明 Surface 合成到不透明底色，再设 A=255。
        p.FillRadii(box, radii, m.opaque(p.Theme()))
        return
    }
    // Regular 双模糊：参考是并行分支；这里单次采样，只能近似。
    lensShader.Draw(p, box, shader.Options{
        Radius:       radii[0],
        BackdropBlur: m.blur,
        Uniforms:     m.uniforms(p, box), // 含 Light 角度、tint、tone、rim
    })
}
```

---

## 6. 性能评估

| 项 | 参考项目 | mygo 预计 |
| --- | --- | --- |
| 每 surface 的固定成本 | SVG filter 对内容层重采样，Safari 很贵 | 一次 backdrop 捕获 + 一个 pane quad shader |
| 几何变化 | WebGPU 重算 map + readback | 无 map；SDF 逐像素解析 |
| 每帧成本 | filter + displacement + blur | backdrop 捕获 + 每像素 ~30 次 ALU + 1 次采样 |
| 多 surface | 默认 16，最多 64 | 每 pane 一次 effect；`Group` 可合并到 8 |
| 小控件 | 参考也开 filter | 建议关闭大 blur，只做折射 |
| CPU 回退 | 无（浏览器） | 有，且是主要风险：大面板 × 双模糊可能 5–15 ms/帧 |

M0 必须测**经过热身的整帧**，而不是单元测试总耗时：

- 规模：1 个 pane 与 16 个 pane；
- 状态：静止、背景滚动、指针连续移动；
- 后端：CPU（软件）与实际 GPU 后端各一套；
- 指标：P50 / P95 帧时间，先丢弃前十帧热身；
- 目标（待实测确认）：GPU 单 pane ≤ 1.5 ms，CPU 单 pane ≤ 4 ms；16 pane 页面 ≥ 60 fps（GPU）/ ≥ 30 fps（CPU）。

注意：`PointerPosition()` 会让元素在指针移动时请求新帧（`flagTrackPointer`），所以“只改 uniform”仍是一次整帧重绘，不能按 0 成本算。附录里 `go test` 的总耗时也不能换算成单帧延迟。

超过预算时自动降级：关闭双模糊 → 缩小 bezel/refraction → 回退 `glass.Glass`。specular 只是几次 ALU，不是降级重点。

---

## 7. 里程碑与工作量

| 阶段 | 内容 | 时间（每周 5 天） |
| --- | --- | --- |
| M0 Spike | 自定义 Kage shader 跑通；固定参考基线；彩色 tone / tint / 折射方向 / 双模糊近似 / 整帧预算 | 2–3 天 |
| M1 Material | `liquid.Material` + `BuildMaterial` + tone/tint/rim + 无窗口像素测试 | 1 周 |
| M2 组件接入 | button/card/input 的 `LiquidFace`；Native 显式选项；Reduce Transparency/Contrast/Motion | 1 周 |
| M3 手感与打磨 | specular 跟随、弹簧、按压生长、嵌套限制、Clarity | 1 周 |
| M4 性能与验收 | benchmark、降级策略、跨平台圆角、文档与示例 | 1 周 |

合计：**4.4–4.6 人周**（M0 2–3 天 + M1–M4 各 5 天），不含上游 mygo 改动。若 M2–M4 能并行，另列日历工期；不要用“3–4 周”的旧口径。

### M0 的三个交付物

1. **可复现的视觉基线**：锁定参考 commit（本报告为 `36c64e5`），保留完整 PoC 源码、运行命令，以及相同背景下的参考截图。折射用**带方向的条纹**（例如左下到右上的斜纹），能同时发现采样方向写反和位移幅度错误；不要只用同心圆或纯色块。
2. **经过热身的整帧数据**：1 / 16 个 pane，静止 / 背景滚动 / 指针连续移动，CPU 与实际 GPU 后端，P50 / P95；记录是否发生降级。`go test` 总耗时只说明编译与软件渲染能跑通，不是帧延迟。
3. **一致的验收口径**：把“保真度 90–95%”换成通过项（彩色 tone、tint、折射方向、动态背景、Reduce Transparency、Native 边界、整帧预算）；排期按每周 5 天计，M0 2–3 天、M1–M4 各 1 周。

**决策门**：M0 的彩色 tone、tint、折射方向、整帧预算任一项明显不达标，就停在方案 A（现有 `Liquid(true)`），不进入 M1–M4；不要用“先做出来再调”掩盖材质语义不对。

---

## 8. 验收标准

1. **几何**：用带方向的斜纹，`t=0` 处位移等于设定值、`t=bezel` 处为 0；同时检查**符号**（向内）与幅度。附录 PoC 只观察到“内部没有差值 >8/255 的像素”，**不等于逐像素相同**；正式验收要给出具体容差与样本。
2. **色调**：黑/白/中灰与参考 table 的误差 ≤ 2/255，**并加彩色样本**；例如 Regular light 的 `(0.5, 0, 0)` 应接近 `(0.662, 0.280, 0.280)`，不能用亮度拟合表交差。dark / light 分别验证。
3. **tint**：不要写“保留背景色度”。给同一 tint 输入黑、灰、白，以及两块等亮异色背景，逐通道对照 `tint·(body + (1−body)·L)`；预期色相来自 tint、明暗随 L 变化。
4. **rim**：1 px 宽；specular 角度跟随指针，90 ms 内到位；Reduce Motion 下固定 −135°。
5. **交互**：按下生长不改变布局；弹簧参数与参考一致；快速点击有短按包络。
6. **Reduce Transparency**：在纯黑和纯白两种背景下渲染同一个无 tint 面板，中央像素必须相同（容差 ≤1/255）；只检查“blur 已停用”不够。`theme.UI()` 的 `Surface` 是 `Card`（亮/暗 alpha 0.60 / 0.46），回退必须先合成到不透明底色。
7. **Native 边界**：同帧 mygo 照片/渐变/控件不被 `NSGlassEffectView` 折射，这是预期；测试只覆盖“表面之下的原生内容”场景，并验证 `NativeGlass()` 被最终材质转发。
8. **性能**：见第 6 节的 1 / 16 pane、静止/滚动/指针、CPU/GPU、P50/P95；不能用 `go test` 总耗时代替。
9. **回归**：现有 `go test ./...` 全绿；新增 Liquid 截图与像素断言。

---

## 9. 风险清单

| 风险 | 影响 | 缓解 |
| --- | --- | --- |
| 60 px 位移对小控件过大 | 观感“鱼眼” | 按尺寸 clamp；参考本身也有嵌套收缩 |
| 双模糊无法一次采样 | 霜面不如参考柔和 | tone 拟合为主；串行叠层只当视觉近似，并用黑白分界测试确认差异 |
| 非 macOS 圆角是圆弧 | 与 macOS 观感不一致 | shader 内 squircle SDF，或明确按平台区分 |
| Native 采样范围与预期不符 | 同帧照片/控件不被折射，演示会“穿帮” | 窗口内 UI 默认 shader；Native 显式选项；只对表面之下的原生内容验收 |
| 滤镜顺序理解错 | 调参比较的不是同一种材质 | 按“并行霜面 → 位移 → tone → tint”实现；方向条纹 + 黑白分界测试 |
| 指针移动触发整帧重绘 | 掉帧 | 把整帧重绘计入预算；只在 hover 变化时重建；specular 只改 uniform；实测再决定是否拆层 |
| CPU 回退慢 | 无 GPU 设备体验差 | 关闭双模糊、缩小镜片带；回退插件 |
| `ui/shader` 语言限制 | 复杂效果写不出来 | 现有 `groupShader` 已覆盖同类复杂度；必要时上游加 API |
| mygo API 演进 | 维护成本 | 锁定 v0.10.x；只用公开 API（`ui/shader`、`ui.Material`） |
| 许可证/设计归属 | 法律风险 | 两个项目均 MIT；文档注明设计来源，不使用 Apple 资产 |

---

## 10. 最终结论

**用 `ui/shader` 做原型可行，推荐先做 M0；生产化参数与工期仍是待验证项。**

- 参考项目的大量工程代码是在弥补 Web 平台看不到 backdrop 的缺陷（贴图、atlas、SVG filter、浏览器兼容层）；mygo 不需要这些。
- 真正值得拿过来的是：20 px 镜片带 + 60 px 位移的光学模型、**并行双模糊**的观感（只能近似）、**`tint·(body+(1−body)L)` 的 tint 语义**、1 px 边缘光、跟随指针的 specular、以及弹簧/按压参数。
- mygo 已经具备全部底层能力，`plugins/glass` 和 `glass.Group` 是现成参照；`ui/shader` 让 goglass 可以用一份 Go 源码同时覆盖 Metal/HLSL/GLSL/CPU。
- **默认走 shader，Native 只作为显式选项**：`NSGlassEffectView` 只采样窗口表面之下的内容，同帧照片/渐变/控件无法被它折射；`p.Hole` 之外还必须实现 `ui.NativeGlassMaterial`。
- 先做 M0（2–3 天）验证彩色 tone、tint、折射方向、双模糊近似和整帧 P50/P95，再决定是否投入 M1–M4。按每周 5 天计，完整交付约 **4.4–4.6 人周**，不是 3–4 周；若只是要让 goglass 的组件“有 Liquid Glass 的样子”，现有 `Liquid(true)` 已经够用。

---

## 附录 A：PoC 验证（评估期间的一次性探索）

> 状态：一次性 lab 代码，**未保留可复现脚本，也未生成参考项目截图**；M0 必须按 §7 重做并固化。下面的数字只能证明“链路能跑”，不能作为保真度或性能结论。

在 `ui.NewTester`（无窗口、CPU/软件路径）中编译并渲染了一个约 60 行的 Kage shader：

- 20 px 镜片带，60 px 位移，`1 − √((2−d)d)` 曲线；
- tone 用**亮度近似**（a=0.36, b=0.67, q=−0.1113, chroma=1.1031, weight=0.8），不是参考的逐通道 table；
- tint 是简化版，不是 §1.2 的 `tint·(body+(1−body)L)`；
- 1 px rim，`|n·light|`；
- 三个 pane：Clear、Regular、带 tint 的 Regular，放在渐变 + 竖条纹背景上，560×320 DIP、scale 2。

结果：

- `shader.MustCompile` 一次通过，`go test` 0.35 s 完成 3 个 pane 的渲染；这是测试总耗时，**不是帧延迟**；
- 与 `refraction=0` 的版本逐像素比较：面板内部没有差值 >8/255 的像素，边缘带（20 px 内）有数千个像素超过 8/255，最大差 81/255；
- 这只能说明“差异集中在边缘带”，**不能推出内部逐像素相同**；也没有做方向符号断言（竖纹对左右/上下方向不敏感）；
- 结论仅限：`ui/shader` 的 backdrop 采样、uniform、AA、tone 在 `ui.NewTester` 里可用，不需要修改 mygo。彩色 tone、tint、双模糊、Native 边界、整帧性能都未验证。

PoC 的核心（节选）：

```go
func Fragment(dst vec4, pos vec2) vec4 {
    size := rectSize()
    half := size * 0.5
    p := pos - half
    r := min(Radius, min(half.x, half.y))
    d := sdRoundRect(p, half, r)
    t := max(-d, 0)
    n := normalAt(p, half, r)
    depth := clamp(t*DepthInv, 0, 1)       // DepthInv = 0.05
    edge := 1 - sqrt((2-depth)*depth)
    q := p - n*(Refraction*edge)
    c := backdropSample(q+half).rgb
    l := dot(c, vec3(0.2126, 0.7152, 0.0722))
    tone := clamp(ToneA+ToneB*l+ToneQ*l*l, 0, 1)
    v := mix(l, tone, ToneWeight)
    c = clamp(vec3(v)+(c-vec3(l))*Chroma, 0, 1)
    // tint / rim 略
    alpha := clamp(0.5-d, 0, 1)
    return vec4(c*alpha, alpha)
}
```

> 注：这是评估用 lab 代码，不是生产实现；正式版本需要处理连续圆角、四角独立半径、双模糊、嵌套限制和指针高光。

## 附录 B：参考项目关键源码位置

参考 commit：`36c64e5676d9b92f1decedd12dd54ada5ae23204`（2026-11-16）。

- `packages/liquid-glass/src/core/materials.ts` — Clear/Regular 常量
- `packages/liquid-glass/src/core/optics.ts` — 边缘位移公式
- `packages/liquid-glass/src/gpu/maps.wgsl` — SDF/法线/rim 贴图
- `packages/liquid-glass/src/dom/material-graph.ts` — frost/tone/tint
- `packages/liquid-glass/src/dom/specular.ts` — 高光角度与响应
- `packages/liquid-glass/src/dom/lens-layers.ts` — SVG filter 链
- `packages/liquid-glass/src/core/spring.ts` — 弹簧参数
- `packages/liquid-glass/src/styles.css` — 按压生长尺寸

mygo 侧对照：

- `vendor/github.com/egoist/mygo/plugins/glass/glass.go` — 材质、镜片、tone
- `vendor/github.com/egoist/mygo/plugins/glass/glass.glsl` — 镜片 shader
- `vendor/github.com/egoist/mygo/plugins/glass/group.go` — `ui/shader` 多 pane 材质
- `vendor/github.com/egoist/mygo/ui/shader/shader.go` — 公开 shader API
- `vendor/github.com/egoist/mygo/internal/scene/effect.go` — effect/backdrop 语义
- `vendor/github.com/egoist/mygo/ui/motion.go` — 弹簧
- `vendor/github.com/egoist/mygo/ui/nativeglass.go` — `NativeGlassMaterial` 与宿主放置
- `vendor/github.com/egoist/mygo/ui/input.go` — `PointerPosition` 与 `flagTrackPointer`
