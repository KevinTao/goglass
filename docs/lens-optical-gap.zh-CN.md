# 抬升高亮的 First 预设

在 Gallery 中打开 **Tab bars → Lens comparison**。下排 Experimental 默认展示组件正式参数，上排 Original 保留早期 1.08× 的放大效果。临时调节只影响预览，点击 **Reset preset** 恢复下表的值。选择 Surface Flat 或启用高对比度、减少透明度时，对照面板暂停透镜预览。

```sh
go run ./examples/gallery -page "Tab bars" -skin lens
```

| Lift | Optical gap | Shadow | Profile | Height | Width |
| --- | --- | --- | --- | --- | --- |
| 100% | 3.0 DIP | Floating | First | 65.6 DIP | Auto |

![默认参数与原效果对照](lens-comparison-light.png)

## 正式组件如何适配

[共享的交互透镜](../internal/lifted/lens.go) 用 Clear 圆弧倒角，满抬升时中央倍率为 0.96×，色散为 0.32，倒角宽度和折射位移分别取短边的 20% 和 16%。按下和回落时，光学距离、倍率与色散跟随当前抬升权重。静止材质和底层通用函数 `liquid.LiftedLens` 保留原来的默认行为。

- Tabs、Segmented 沿用[槽位中心](../internal/lifted/strip.go)，宽度采用 Auto。以运动中的实际槽宽为基准，满抬升时上下左右各扩展槽高的 32%，每侧最少 9 DIP、最多 14 DIP。84 × 40 DIP 槽位抬起后为 109.6 × 65.6 DIP，128 × 40 DIP 槽位则为 153.6 × 65.6 DIP。Gallery 中的 72 和 88 DIP 仅供对照。标签按覆盖程度最多预放大 5%，额外宽度最多 6 DIP。数值为局部尺寸，父级缩放和拖动拉伸仍然生效。
- Sidebar、Pagination、Slider、Toggle 和 Table 排序行保留各自的布局、形变与圆角。阴影使用当帧高亮轮廓。贴边 Tabs 关闭浮影，避免超出贴边边界。静止选择、键盘焦点和悬停保持各自的原有反馈。
- 完整折射依赖着色器。简化软件绘制使用轮廓和亮度反馈，Table 的 Solid 或软件排序预览保留原来的行底色或描边。减少透明度和高对比度时跳过抬升折射。

下图使用软件着色器，在控件按住 450 ms 时截取。另见[深色组件](lens-components-dark.png)和[深色面板](lens-comparison-dark.png)。

![四种控件按住时的高亮](lens-components-light.png)

## 保持尺寸不变时，边线能内移多少

选择 First、Width Auto 和 100% 抬升，使用 84 × 40 DIP 槽位（透镜为 109.6 × 65.6 DIP），关闭阴影。用 4 倍分辨率的软件着色器在黑底上绘制 46 DIP 高的白色导航栏，在玻璃中轴线上测量灰度跨过一半的位置。正值表示向导航栏中心移动。

| 光学距离（DIP） | 上边线内移（DIP） | 下边线内移（DIP） | 上边线内移占玻璃高度 |
| ---: | ---: | ---: | ---: |
| 0 | 0.72 | 0.73 | 1.1% |
| **3（正式值）** | **1.45** | **1.44** | **2.2%** |
| 5 | 1.77 | 1.76 | 2.7% |
| 9.5 | 2.45 | 2.38 | 3.7% |
| 14 | 2.79 | 2.75 | 4.3% |

在同一采样点，着色器沿外法线增加的取样距离为 `z × slope`。其中 `z = Optical gap × 抬升权重`，上限为玻璃短边的四分之一。`slope` 用边缘曲线近似出射角的正切，在中央平坦区为零。边线向内移动后，落到斜率更小的区域，可见位移的增幅逐渐减小。

![不同光学距离，开启联动投影](lens-optical-gap-dark.png)

## 固定光学距离，比较阴影

Fixed 保留原有固定阴影，Off 关闭阴影。Floating 在玻璃下层绘制整圈中性灰渐变，使用高亮的实际宽高和四个圆角。整圈下移 `0.52 × z` DIP，沿轮廓向内外同时渐淡，模糊参数为 `6 + 0.65 × z` DIP。默认距离下，偏移为 1.56 DIP，模糊参数为 7.95 DIP，中心透明。

下图从左到右单独显示宽度为 72、88、109.6 DIP 的投影，最后一项叠加 109.6 DIP 的玻璃轮廓线。

![三种宽度的投影和轮廓对照](lens-shadow-contour.png)

![相同光学距离，三种阴影](lens-shadow-light.png)

运行下列测试可复测正式几何、边线位移、阴影轮廓和预览复位。

```sh
go test -count=1 -v -run '^Test(FirstProfile|FirstStripGeometry|OpticalGapProjection|ProjectedShadow|LensComparisonControls)$' ./internal/lifted ./examples/gallery
```
