# 抬升高亮的非球面透镜

Tabs、Segmented、Slider、Toggle、Sidebar、Pagination 和 Table 玻璃排序行共用[抬升透镜](../internal/lifted/lens.go)和[双界面折射计算](../liquid/aspheric.go)。抬升时使用当前轮廓和下方真实像素，保留原有静止材质、命中区域和选择行为。独立调用底层 `liquid.LiftedLens` 的默认行为保持不变。

| 完全抬升时的参数 | 取值 |
| --- | --- |
| 材质和曲面 | Clear，正面三次曲面，背面平面 |
| 基准折射率、色散 | 1.50、0.32 |
| 中央倍率、悬浮距离 | 0.96×、3.0 DIP |
| 倒角宽度 | 短边的 20% |
| 边缘厚度 | Tabs、Segmented、Pagination 和 Toggle 取短边的 14%，其他组件取 55%，均不超过 17.6 DIP |
| 阴影 | Floating，沿当前轮廓投影 |

倍率、色散和悬浮距离跟随抬升权重。厚度上限防止大透镜将文字和图标重复投射到边缘。实际厚度和基准光线在轮廓处的位移分别可从 `ResolveOptics` 的 `EdgeThickness` 和 `Refraction` 读取。

## 组件预览

- Tabs 和 Segmented 按[当前槽位](../internal/lifted/strip.go)自动确定宽度，每边扩展槽高的 32%，最少 9 DIP、最多 14 DIP。84 × 40 DIP 槽位抬起后为 109.6 × 65.6 DIP。标签按覆盖程度最多预放大 5%，额外宽度最多 6 DIP。贴边 Tabs 关闭浮影。
- Slider 和 Toggle 保留旋钮跟手形变。Sidebar、Pagination 和 Table 保留各自的行宽、槽宽和圆角。Table 的 Solid 排序行仍用底色和描边。
- 减少透明度和高对比度模式跳过抬升折射。软件简化路径与完整着色器共享曲面和光线公式，省略分色采样。

下面分别展示按住控件和拖动排序行时的离屏效果。另见[深色标签与旋钮](lens-components-dark.png)和[深色导航与表格](lens-navigation-dark.png)。

![Tabs、Segmented、Slider 和 Toggle](lens-components-light.png)

![Sidebar、Pagination 和 Table](lens-navigation-light.png)

## Tabs 和 Segmented 的薄截面

托盘的上下边线靠近透镜边缘。沿用 Slider 的厚截面时，光线会越过边线，采到托盘内部的颜色，边线在高亮内只剩一小段。两个组件通过 `OverlaySpec.Strip` 选择 `BezelAsphericThin`，玻璃边缘更薄，曲面在倒角中段改变倾斜方向。这样可以在上下两侧保留连续的托盘边线，并让它们在两端沿轮廓转弯。

下图从左至右依次为原始拟合曲线、统一厚截面、当前薄截面。上下两组分别为深色和浅色，每组依次为 Tabs 和 Segmented。

![两种主题下 Tabs 和 Segmented 的三版折射对照](lens-strip-comparison.png)

[托盘折射测试](../internal/lifted/lens_test.go) 使用 66 DIP 和 44 DIP 高的透镜，检查上下边线在中轴上各自只出现一次，向内移动 0.5–2 DIP。完整着色器和简化软件渲染均须通过。

## Pagination 的抬升高亮

[Pagination](../components/pagination/pagination.go) 使用 `lifted.PaintThinLens`。完全抬升时，MD 单位数页码的高亮仍为 45 × 45 DIP，悬浮距离仍为 3 DIP。玻璃边缘厚度从 17.6 DIP 降至 6.3 DIP。高亮随页码按钮的实际宽度变化，保留圆形和圆角矩形两种外形。

下图左列为原来的厚截面，右列为薄截面。按住第 3 页时，分页条的上下边线在玻璃内仍然可见。[回归测试](../components/pagination/pagination_test.go) 检查 SM、MD 和 LG 三种尺寸的边线对比度。

![浅色和深色主题下分页高亮的厚薄截面对照](lens-pagination.png)

## Switch / Toggle 的抬升高亮

[开关](../components/toggle/toggle.go) 使用 `lifted.PaintThinLens`，与 Tabs 和 Segmented 共用薄截面。按住或拖动时，玻璃随旋钮中心移动，折射轨道的上下边线和圆形端部。默认反馈强度下，完全抬升的旋钮在静止尺寸基础上左右各扩展轨道高度的 46%，上下各扩展 32%。以 MD 为例，玻璃胶囊为 42.08 × 33.36 DIP。SM、MD 和 LG 的玻璃轮廓分别高出轨道约 3.4、4.7 和 6.0 DIP。切换值、拖动阈值和可点击范围沿用原有逻辑。

在 Gallery 的 Switch 页面按住任一尺寸即可观察。下图从上到下是 SM、MD、LG，每行从左到右分别是浅色关闭、浅色开启、深色关闭和深色开启。[回归测试](../components/toggle/refraction_test.go) 检查轨道外的标记在按住和拖动时发生折射，取消后回到原位。

![三种尺寸开关的抬升高亮](lens-toggle.png)

## 用轨道和网格观察折射

下图固定透镜为 38 × 27 DIP，三列的悬浮距离依次为 **0、1.5、3 DIP**。上排使用 6 DIP 轨道，下排换成 5 DIP 网格。悬浮距离增加时，离开玻璃的光线在空气中传播得更远，边缘弧带随之展开。中心光线垂直穿过平面，采样位置不随距离改变。

![同一透镜下的轨道和网格随悬浮距离变化](slider-optical-gap.png)

### 从曲面到背景采样点

模型假设正视、平底、空气折射率为 1。正面沿轮廓向内采用三次曲线。设短边为 `H`，倒角宽度为 `B`，像素到轮廓的内距为 `t`，令 `u = max(0, 1 − t/B)`。两种截面共用同一光线计算，局部玻璃厚度 `h` 和沿内法线的斜率 `s = dh/dt` 由几何决定。

| 截面 | 厚度 h（DIP） | 斜率 s |
| --- | --- | --- |
| `BezelAspheric` | `min(0.55H, 17.6) + (2B/3)(1 − u³)` | `2u²` |
| `BezelAsphericThin` | `min(0.14H, 17.6) + (2B/3)(1 − u³) − (B/2)(1 − u²)` | `2u² − u` |

1. 由斜率求入射角 `θ = atan(s)`。按斯涅尔定律，玻璃内光线与竖直方向的夹角为 `g = θ − asin(sin(θ)/n)`，平底出射角为 `a = asin(n sin(g))`。
2. 沿轮廓内法线移动 `h tan(g) + OpticalGap tan(a)`，得到背景平面交点。两轴共用同一条光线。采样时保留设计预设的中央倍率 0.96×，跳过原先固定的折射位移和距离补偿。
3. 完整着色器取绿色通道折射率 `n = 1.50`，红、蓝分别减、加 `0.015 × Dispersion`。简化软件渲染用同一公式追踪单条光线。模型只计算透射路径，未模拟多次内反射。

[光学测试](../liquid/aspheric_test.go) 用灰度编码背景位置，在 0、3、6 DIP 间距下检验着色器交点。[Slider 测试](../components/slider/refraction_test.go) 覆盖三种尺寸、左右布局和拖动过程。

下图左列为上一版按轨道高度补偿的效果，右列为曲面折射，由上至下分别是 SM、MD 和 LG。运行 `go run ./examples/gallery -page Slider -skin lens`，在 Sizes 中按住或拖动滑块即可观察。

![三种尺寸的 Slider 轨道折射对照](slider-refraction.png)

## 悬浮阴影

使用当前高亮的宽高及四个圆角，在玻璃下层绘制整圈中性灰渐变。设有效悬浮距离为 `z`，阴影下移 `0.52 × z` DIP，沿轮廓向内外渐淡，模糊参数为 `6 + 0.65 × z` DIP。默认满抬升时下移 1.56 DIP，模糊参数为 7.95 DIP，中心透明。

下图从左到右单独显示宽度为 72、88、109.6 DIP 的投影，最后一项叠加 109.6 DIP 的玻璃轮廓线。

![三种宽度的投影和轮廓对照](lens-shadow-contour.png)

## 复现与测试

在 Gallery 中按住或拖动标签，切换到 Sidebar、Pagination、Slider、Switch 和 Table 页面可检查其他轮廓。测试覆盖曲面交点、厚度上限、标签倒影和滑块拖动。

```sh
go run ./examples/gallery -page "Tab bars" -skin lens
go test -count=1 -run '^Test(SharedAsphericLens|StackedTabKeepsInkOutOfRim|StripTrayRefraction|FirstStripGeometry|AsphericRayIntersection|TrackRefractsUnderThumb|LiftRefractsBeyondTrack|RaisedPageKeepsTrayEdgesVisible)$' ./internal/lifted ./liquid ./components/slider ./components/toggle ./components/pagination
```
