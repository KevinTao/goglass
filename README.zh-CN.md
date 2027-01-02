# <img src="docs/logo.svg" width="48" height="48" align="absmiddle" alt=""> goglass

[![Go Reference](https://pkg.go.dev/badge/github.com/kevintao/goglass.svg)](https://pkg.go.dev/github.com/kevintao/goglass)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

[English](README.md) | **简体中文** | [日本語](README.ja.md)

**面向 [mygo](https://github.com/egoist/mygo) 原生桌面应用的 Solid Glass & Liquid Glass UI 组件库。**

`goglass` 将 [solid-glass](https://deeplethe.github.io/solid-glass) 的磨砂玻璃质感与 Apple 风格 Liquid Glass 光学折射效果带入纯 Go 原生桌面界面 —— **无 HTML、无 JavaScript、无 WebView**。由 MyGo 直接进行原生 GPU 渲染，`goglass` 提供 57 个开箱即用的组件、统一的明暗色设计 Token 体系、实时折射材质以及弹簧物理交互动效。

| 浅色模式 (Light) | 深色模式 (Dark) |
| --- | --- |
| ![Light](docs/light.jpg) | ![Dark](docs/dark.jpg) |

| Liquid（磨砂玻璃插件） | Lens（液态玻璃光学折射） |
| --- | --- |
| ![Liquid](docs/liquid.jpg) | ![Lens](docs/lens.jpg) |

### 交互动效与液态玻璃物理

| Slider（液态放大镜旋钮拖拽与实时气泡） | Tabs（弹簧胶囊滑行与联动） |
| --- | --- |
| ![Slider Motion](docs/motion-slider.webp) | ![Tabs Motion](docs/motion-tabs.webp) |

| Buttons（悬停双轴膨胀与按压回弹） | Capsule（液态波浪晃动与弯液面高光） |
| --- | --- |
| ![Buttons Motion](docs/motion-buttons.webp) | ![Capsule Motion](docs/motion-capsule.webp) |

---

## 核心特性

- **57 个原生组件** — 覆盖表单输入、按钮、卡片、浮层弹窗、导航栏、数据表格、交互图表、仪表盘、液态胶囊计量条以及边缘日期轴等。
- **统一的三套玻璃皮肤** — 所有组件均支持无缝切换：
  - **Solid（默认）**：烟熏半透明玻璃面板，带有清晰的顶部高光线、外描边与柔和景深阴影。
  - **Liquid**：基于 `mygo/plugins/glass` 的实时背景毛玻璃效果。
  - **Lens**：基于 `goglass/liquid` 的实时边缘光学折射、连续超椭圆（Squircle）圆角与镜面高光。
  - **自定义（`LiquidWith`）**：支持传入自定义 `ui.Material`。
- **细腻的弹簧物理动效** — 按压放大、柔体拖动跟随与拉伸变形、光标跟随玻璃光晕、弹簧驱动的滑块/标签栏/仪表盘指针以及液体晃动波浪。
- **无障碍与系统偏好适配** — 自动跟随系统浅色/深色外观，完善的辅助功能角色/范围/标签与键盘导航，全面尊重系统的 `ReduceMotion`（减弱动态效果）与 `ReduceTransparency`（降低透明度）。

---

## 安装

需要 **Go 1.27.4+** 与 [mygo v1.0.0-beta.16](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.16)。

```bash
go get github.com/kevintao/goglass
```

---

## 快速开始

组件直接使用 MyGo 原生 Go DSL。把无参构建函数传给 `ui.View`，每个组件挂载时构建一次。迁移时去掉构造函数的上下文参数，把可变状态改成 `ui.Signal`，直接传给控件。用 `Element.Style` 设置布局，用事件回调更新状态。

```go
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/kevintao/goglass/components/button"
	"github.com/kevintao/goglass/components/card"
	"github.com/kevintao/goglass/components/input"
	"github.com/kevintao/goglass/theme"
)

func view() {
	email := ui.NewSignal("")
	saved := ui.NewSignal("")
	t := theme.Resolve(ui.Current())
	ui.Column().Style(
		style.Width(style.Fill), style.Height(style.Fill),
		style.Background(t.Background), style.Padding(24),
		style.Align(style.Center), style.Justify(style.Center),
	).Children(func() {
		card.New(
			card.Title("Contact"),
			card.Content(func() {
				input.New(email, input.Name("Email"),
					input.Placeholder("you@example.com"),
					input.Clearable(true)).Style(style.Width(260))
				ui.Text(saved)
			}),
			card.Footer(func() {
				ui.Spacer()
				button.New("Save", button.Primary,
					button.Disabled(func() bool { return email.Get() == "" }),
				).OnClick(func() { saved.Set("Saved " + email.Get()) })
			}),
		).Style(style.Width(320))
	})
}

func main() {
	mygo.App.WhenReady(func() {
		mygo.NewWindow(mygo.WindowOptions{
			Title: "goglass",
			Width: 640, Height: 420,
			Content: ui.View(view),
		})
	})
	if err := mygo.App.Run(); err != nil {
		panic(err)
	}
}
```

---

## 交互式 Gallery 示例

仓库在 [`examples/gallery`](examples/gallery) 提供了全部 57 个组件的交互式展示画廊：

```bash
go run ./examples/gallery
```

常用启动参数：

```bash
# 指定默认皮肤、背景材质或直接打开某个组件页
go run ./examples/gallery -skin lens -backdrop photo -page "Capsule"
go run ./examples/gallery -skin lens -backdrop mesh -page Picker
go run ./examples/gallery -skin lens -backdrop mesh -page "Tag Bar"
go run ./examples/gallery -skin lens -backdrop mesh -page "Vertical Text"
go run ./examples/gallery -skin lens -backdrop mesh -page Typography
go run ./examples/gallery -skin lens -backdrop mesh -page Filmstrip
go run ./examples/gallery -skin lens -backdrop mesh -page Transitions
go run ./examples/gallery -skin lens -backdrop mesh -page "Photo Gallery"
go run ./examples/gallery -skin lens -backdrop mesh -page "Date Picker"
go run ./examples/gallery -skin liquid -backdrop prism -page "Gauge"

# 使用自定义图片作为背景
go run ./examples/gallery -photo /path/to/wallpaper.jpg

# 无窗口离线渲染全部示例截图
go run ./examples/gallery -shot ./out
```

| 滑块与进度 | 仪表盘与时间轴 |
| --- | --- |
| ![Sliders](docs/sliders.jpg) | ![Gauge](docs/gauge-lens.jpg) |

| 吸附式标签栏 | 侧边导航栏 |
| --- | --- |
| ![Tabs](docs/tabs-docked.jpg) | ![Sidebar](docs/sidebar-lens.jpg) |

---

## 组件示例截图

### 基础控件与容器

| 按钮 (Button) | 卡片 (Card) |
| --- | --- |
| ![Buttons](docs/buttons.jpg) | ![Cards](docs/cards.jpg) |

| 圆形玻璃按钮 (Round Buttons) | 下拉选择器 (Dropdown / Select) |
| --- | --- |
| ![Round Buttons](docs/rounds.jpg) | ![Selects](docs/selects.jpg) |

### 进度、液态胶囊与滑块

| 液态胶囊 (Capsule 浅色) | 液态胶囊 (Capsule 深色) |
| --- | --- |
| ![Capsule](docs/capsule.jpg) | ![Capsule Dark](docs/capsule-dark.jpg) |

| 进度条 (Progress) | 滑块按压形变 (Slider Pressed) |
| --- | --- |
| ![Progress](docs/progress.jpg) | ![Sliders Pressed](docs/sliders-pressed.jpg) |

### 导航与布局

| 分段控制器 (Segmented) | 堆叠模块导航器 (Navigator) |
| --- | --- |
| ![Segmented](docs/segmented.jpg) | ![Modules](docs/modules-stacked.jpg) |

| 贴边时间轴 (Timebar) | 棱镜焦散背景 (Prism Backdrop) |
| --- | --- |
| ![Timebar](docs/timebar.jpg) | ![Prism](docs/prism.jpg) |

| 单行标签条 | 展开的玻璃浮层 |
| --- | --- |
| ![Tag Bar](docs/tagbar.jpg) | ![Tag Bar Open](docs/tagbar-open.jpg) |

| Vertical Text | Empty |
| --- | --- |
| ![Vertical Text](docs/verticaltext.jpg) | ![Empty](docs/empty-illustration.jpg) |

| Time bar | Photo Card |
| --- | --- |
| ![Time bar](docs/timebar-seasons.jpg) | ![Photo Card](docs/photocard-favorites.jpg) |

[相册示例、接口和验收记录](docs/photo-components.zh-CN.md)

| Typography | Filmstrip | Transitions |
| --- | --- | --- |
| ![Typography](docs/typography.jpg) | ![Filmstrip](docs/filmstrip-chapters.jpg) | ![Transitions](docs/transitions.jpg) |

[文字角色、相册章节、同窗过渡与验收记录](docs/album-tools.zh-CN.md)

| 照片长卷 | 分组色板 | 日期附加信息 |
| --- | --- | --- |
| ![Photo Gallery](docs/photo-gallery.jpg) | ![Picker](docs/picker-grid.jpg) | ![Date Picker](docs/datepicker-meta.jpg) |

[照片长卷、二维色板和日期附加信息的用法、键盘操作与性能记录](docs/photo-library.zh-CN.md)

### 图表与数据表格

| 折线图与面积图 (Line Chart) | 柱状图 (Bar Chart) |
| --- | --- |
| ![Line Chart](docs/linechart.jpg) | ![Bar Chart](docs/barchart.jpg) |

| 饼图 / 环形图 / 玫瑰图 (Pie Chart) | 数据表格 (Table) |
| --- | --- |
| ![Pie Chart](docs/piechart.jpg) | ![Table](docs/table.jpg) |

---

## 组件一览

所有 UI 组件统一位于 `github.com/kevintao/goglass/components/<name>`，遵循一致的 `Option`、`Size`、`Solid`/`Liquid`/`Lens`/`LiquidWith` 接口规范，并内嵌 `ui.Element`。

### 基础操作与容器
| 包路径 | 说明 |
| --- | --- |
| `components/button` | 7 种变体（`Primary`/`Outline`/`Secondary`/`Ghost`/`Destructive`/`Glass`/`Link`）、8 种尺寸、圆形图标按钮、加载态、按压放大与拖动跟随 |
| `components/glasspair` | 共享液态玻璃边缘的一对操作按钮 |
| `components/toolbar` | 支持键盘导航、无障碍名称和原生溢出菜单的分组工具栏 |
| `components/card` | 烟熏玻璃卡片容器，支持标题、描述、右上操作区、正文与页脚 |
| `components/separator` | 水平、带标签及垂直玻璃发丝分割线 |

### 表单与输入
| 包路径 | 说明 |
| --- | --- |
| `components/form` | 响应式表单分区，支持标签、说明、错误关联与首个无效字段聚焦 |
| `components/input` | 单行玻璃输入框，支持前后图标、清除按钮、密码显隐切换、校验态与只读态 |
| `components/textarea` | 多行玻璃文本域，支持行数配置、字数统计与校验态 |
| `components/checkbox` | 玻璃复选框，支持半选态（indeterminate）、描述文案、自定义着色与校验态 |
| `components/radio` | 纵向/横向单选框组，带平滑动画指示器与描述文案 |
| `components/choicecard` | 单选卡片，支持整行高亮拖动和动态选项 |
| `components/toggle` | 弹簧动画玻璃开关，支持多尺寸与自定义着色 |
| `components/slider` | 玻璃滑块，拖拽时旋钮绽放并沿拖动方向拉伸倾斜，支持刻度与数值提示 |
| `components/stepper` | [数值步进器](#自定义-stepper)，支持玻璃粘连、上下限、小数步长和自定义读数 |
| `components/dropdown` | 玻璃下拉选择器与动画弹层，支持搜索、分组、分割线与选中标记 |
| `components/datepicker` | 单日弹出日历，支持含首尾的日期上下限、键盘导航与指定时区，可为每天添加数量、指示点和读屏描述 |
| `components/picker` | 星级评分、可拖动的颜色标签与自定义内容，可选带名称和十六进制色值的分组二维色板 |

### 导航与筛选
| 包路径 | 说明 |
| --- | --- |
| `components/tabs` | 悬浮式或贴边吸附式（`Top`/`Bottom`）标签栏，滑动选中块可选 Flat 或 Glass |
| `components/segmented` | 受控 2–4 项分段控制器，支持异步 Pending 预览与拒绝抖动反馈 |
| `components/sidebar` | 可折叠侧边导航栏，支持分组、徽章、子菜单与滑动选中面板 |
| `components/navigator` | 折叠书脊式多模块导航器，支持弹簧宽度切换 |
| `components/breadcrumb` | 玻璃胶囊或纯文本面包屑导航，支持图标与自定义分隔符 |
| `components/pagination` | 智能省略折叠分页栏，支持多尺寸配置 |
| `components/command` | `⌘K` 命令面板，支持实时搜索过滤、分组与快捷键提示 |
| `components/tagbar` | 浮动标签条，支持流式换行、分组搜索、组合筛选与标签管理 |
| `components/steps` | 多步骤玻璃进度指示器，支持发光双环当前态、光感连接线与平滑跟随气泡卡片 |

### 浮层与菜单
| 包路径 | 说明 |
| --- | --- |
| `components/dialog` | 标准模态玻璃弹窗与警告确认框 |
| `components/drawer` | 左/右侧滑出式玻璃抽屉，支持滚动内容 |
| `components/popover` | 锚定任意触发元素的悬浮玻璃气泡层，支持多方向定位 |
| `components/popup` | 液态玻璃弹层，从触发元素变形展开，关闭时重新融入触发元素 |
| `components/bubble` | 带指向箭头的对话气泡，可锚定元素或窗口坐标，支持自定义页脚 |
| `components/menu` | 按钮触发的操作菜单，支持图标、快捷键提示、勾选项、分组与危险操作 |
| `components/contextmenu` | 右键触发或按窗口坐标定位的上下文菜单，支持多级子菜单 |

### 展示与反馈
| 包路径 | 说明 |
| --- | --- |
| `components/accordion` | 单开/多开可折叠玻璃手风琴面板 |
| `components/alert` | 内联语义提示条，支持操作按钮与关闭 |
| `components/toast` | 自动消失的浮层消息队列与内联通知横幅 |
| `components/badge` | 语义状态徽章、状态圆点与可关闭标签 |
| `components/avatar` | 图片/首字母头像，支持在线状态点与重叠头像组 |
| `components/skeleton` | 带玻璃扫光动画的骨架屏占位符 |
| `components/empty` | 居中空状态，支持等比插画或图标、标题与说明样式、操作按钮 |
| `components/progress` | 确定进度弹簧动画条与不确定滑动进度条 |

### 数据与可视化
| 包路径 | 说明 |
| --- | --- |
| `components/table` | 玻璃数据表格，支持排序、行选择、固定行高视口构建、斑马纹与紧凑模式 |
| `components/listbox` | 高密度多列紧凑选择网格，支持响应式分列、实时过滤与虚拟滚动 |
| `components/linechart` | 平滑/折线/阶梯折线图与面积图，支持参考线、悬浮提示与交互图例 |
| `components/barchart` | 分组、堆叠、百分比堆叠及水平玻璃柱状图 |
| `components/piechart` | 饼图、环形图与南丁格尔玫瑰图，支持径向弹开与平滑形变 |
| `components/gauge` | 仪表盘表盘，支持分区着色、红线警示、弹簧指针与鼠标/键盘交互 |
| `components/capsule` | 液态玻璃垂直胶囊计量条，支持单层动态波浪、悬停/按压放大/拖动变形与自动语义着色 |
| `components/route` | 通用多跳链路与路径可视化组件，支持流光连线动画、自适应横纵切换、中间节点折叠与语义状态 |

### 媒体与相册
| 包路径 | 说明 |
| --- | --- |
| `components/photocard` | 可组合暗室微玻璃相框图片卡片（`Frame`、`Viewport`、`Info`），支持可重复状态联动叠层（`Layer`/`OverlaySlot`）、自定义 `Media`/`Bottom` 区域，以及自动继承皮肤的 `Scrim`、`Pill`、`IconButton` 原语 |
| `components/filmstrip` | 支持 2,400+ 张照片的虚拟化胶片条，可选平铺或弧形、自适应箭头、拖拽透镜、章节标记与可见项角标 |
| `components/gallery` | 等高可变宽的虚拟化横向画廊，支持居中吸附、反向阅读及胶片条联动 |
| `components/timebar` | [贴边日期时间轴](#自定义-timebar)，支持连续日期、按 ID 设置离散刻度样式、磨砂日期浮层、拖拽滚动和自动隐藏 |

### 图标与文字
| 包路径 | 说明 |
| --- | --- |
| `components/sfsymbol` | 原生 Apple 符号，支持主题着色与 SVG 回退 |
| `components/pulsoicon` | 集成 `mygo-pulsoicon` 的 10,380 个微动效矢量图标，支持 Outline/Solid、祖先 `Within` 悬停联动与响应式选项 |
| `components/verticaltext` | 单列竖排题签，按字素簇省略，支持数字并排和完整读屏名称 |

### 领域/业务组合
| 包路径 | 说明 |
| --- | --- |
| `components/diagnostics` | 可单独摆放的公网 IP、归属地、站点检测区、刷新及详情入口 |
| `components/sitecheck` | 双行站点检测小卡片，玻璃底、状态圆点和结果文字可独立组合 |

### 基础能力层
| 包路径 | 说明 |
| --- | --- |
| `theme` | 明暗两套设计 Token（`theme.Light()`、`theme.Dark()`、`theme.Resolve(c)`）与皮肤/表面/高亮策略 |
| `liquid` | 可复用的 Liquid Glass 光学 `ui.Material`（折射、倒角、镜面高光、水印雕刻与连续超椭圆圆角） |
| `motion` | 弹簧与时间预设、可中断驱动器及 `motion/fx` 高级动效原语 |
| `transition` | 同窗可逆过渡、共享图片、焦点交接和减少动态效果 |
| `feedback` | 交互反馈强度策略与上下文分发（`Off`/`Subtle`/`Balanced`/`Full`） |
| `curve` | 连续圆角与贝塞尔/缓动曲线工具 |
| `typography` | 九种可选文字角色，支持主题作用域和局部属性覆盖 |
| `icon` | 统一图标描述符，桥接 SVG、SF Symbols 与 PulsoIcon 动效配置 |

---

## 自定义 Picker 内容

[Flat 和 Glass](docs/picker.jpg) 共用同一套手势。调用 `variant.Set(picker.Glass)` 可以原地切换外观。`Item.Active()` 包含悬停和拖动预览，`Item.Selected()` 只表示已确认的选择。

`Item.Highlight()` 返回 0 到 1 的连续高亮进度，可用于混合颜色或切换图标。评分模式下，从第一颗星到当前星级都会高亮，选中圆底只跟随最后一颗。

```go
variant := ui.NewSignal(picker.Flat)
picker.Rating(ui.NewSignal(4), 5, picker.Variant(variant))
picker.ColorTag(ui.NewSignal(4), nil, picker.Variant(variant), picker.Clearable(true))
picker.New(ui.NewSignal(1), []string{"S", "M", "L"}, picker.Variant(variant),
    picker.Content(func(item picker.Item) {
        ui.Text(item.Label).Style(style.Opacity(func() float32 {
            return .55 + .45*item.Highlight()
        }))
    }))
```

`Rating` 从 1 开始计分，清空后为 0。`ColorTag` 和 `New` 的索引从 0 开始，清空后为 -1。传入 `Clearable(true)` 可再次点击清空。参见 [Gallery 示例](examples/gallery/picker.go) 和[深色预览](docs/picker-dark.jpg)。

## 浮动标签条

标签条只占一行，高 52 DIP。点击剩余数量即可展开浮层，搜索和滚动都不会推移下方内容。进入 **Combine** 后，点击 **Apply** 才提交多选结果。`selection.Get().Any` 为真时匹配任一标签，为假时匹配所有选中标签。

```go
selection := tagbar.NewSelection("mist")
tagbar.New(selection, []tagbar.Item{
    {ID: "mist", Name: "Mist", Group: "Light", Count: 4},
    {ID: "dunes", Name: "Dunes", Group: "Places", Count: 3},
}, tagbar.Lens(true), tagbar.Rows(4))
```

传入标签列表信号和 `tagbar.Management` 即可按需启用管理操作。回调应同步更新列表。`Merge` 接收要保留的 ID 和要移除的 ID 列表，`UnionCount` 为合并预览提供去重后的数量。[Gallery 示例](examples/gallery/tagbar_page.go) 还演示了如何给照片打标和撤销操作。

---

## 切换玻璃皮肤

组件各有默认皮肤。按钮默认使用 **Solid**，Tabs 和 Segmented 默认使用磨砂玻璃外框。

```go
// Solid（默认）
button.New("Save", button.Primary)

// Liquid（mygo 毛玻璃插件）
button.New("Save", button.Primary, button.Liquid(true))

// Lens（goglass 液态玻璃光学折射）
button.New("Save", button.Primary, button.Lens(true))

// 自定义材质
capsule.New(0.83, capsule.LiquidWith(func(t theme.Theme) ui.Material {
	return liquid.Material{
		Style:      liquid.Clear,
		Refraction: 16,
		Bezel:      11,
		Specular:   true,
	}
}))
```

### 玻璃水印

在 Gallery 的 **Experiments → Glass Etching** 中试用不同纹样。蒙版可复用同一张 `*ui.Bitmap`，默认读取 Alpha 通道。不透明的灰度图请设置 `UseLuminance: true`。

```go
card.New(card.Lens(true), card.Etching(&liquid.Etching{
    Mask: mask, Mode: liquid.EtchingEtched,
    Placement: liquid.EtchingBottom, Opacity: 0.08,
    FollowLight: true,
}), card.Title("Album"))
```

示例使用阴刻。将模式换成 `EtchingWatermark` 可显示平面暗纹，换成 `EtchingEmbossed` 可显示阳刻。通过 `card.LiquidWithFunc` 读取信号并更新自定义 `liquid.Material`，卡片内容会保留。高对比度、降低透明度和快速软件渲染会跳过水印。软件截图可设置 `SoftwareLens: true` 启用完整镜片效果。

### 共享玻璃表面

在 [Gallery](docs/surface-gallery.png) 右上角的皮肤选择器下方切换 **Surface**。**Auto** 让玻璃容器内的内置表面自动使用 Flat。**Flat** 关闭该面的背景采样，包括自定义材质。**Glass** 即使在玻璃容器内也保留所选皮肤。选中高亮独立控制。

用 `theme.WithSurface` 共享默认策略。组件显式设置优先。下面的示例中，切到 Glass 时“保存”恢复 Lens，“取消”仍保持 Flat。

```go
mode := ui.NewSignal(theme.SurfaceAuto)
ui.Themed(theme.WithSurface(theme.Light().UI(), mode.Get)).Children(func() {
    card.New(card.Lens(true), card.Content(func() {
        button.New("保存", button.Secondary, button.Lens(true))
        button.New("取消", button.Surface(theme.SurfaceFlat))
    }))
})
```

### 切换 Tabs 和 Segmented 的高亮样式

用 `tabs.Highlight(tabs.Flat)` 或 `segmented.Highlight(segmented.Glass)` 指定静止选中块的样式，外框和按压动效仍由皮肤决定。两个选项都接受 `"flat"`、`"glass"` 或共享信号。内置玻璃皮肤默认使用 Flat。省略选项时，Solid 和自定义 `LiquidWith` 保留原样。

```go
mode := ui.NewSignal(tabs.Flat)
page, period := ui.NewSignal(0), ui.NewSignal(0)

tabs.New(page, tabs.Labels("Inbox", "Sent"), tabs.Lens(true), tabs.Highlight(mode))
segmented.New(period, segmented.Labels("Day", "Week"), segmented.Highlight(mode),
	segmented.OnSelect(period.Set))

button.New("Glass").OnClick(func() { mode.Set(tabs.Glass) })
button.New("Flat").OnClick(func() { mode.Set(tabs.Flat) })
```

### 切换 Sidebar、Pagination 和 Table 的高亮样式

[Sidebar](docs/sidebar-lens.jpg)、[Pagination](docs/pagination.jpg) 和 [Table](docs/table.jpg) 同样支持上面的共享信号。分别传入 `sidebar.Highlight(mode)`、`pagination.Highlight(mode)` 和 `table.Highlight(mode)` 即可。Liquid 和 Lens 默认使用 Flat，省略选项时 Solid 和 `LiquidWith` 保留原有样式。Table 的 Flat 选中行使用 `Row.Tint` 或主题强调色，只有拖动排序时才抬起整行透镜。

### 自定义 Timebar

`New` 和 `NewDiscrete` 共用日期浮层和刻度选项。轨道保持通透，日期浮层使用主题的面板模糊半径（默认 26 DIP）。在 Gallery 的 **Time bar → Date preview** 中调整模糊和间距，再将指针移到刻度上查看效果。

```go
blur := ui.NewSignal(26.0)
timebar.New(day, dateRange, timebar.Right,
    timebar.Label("浏览日期"),
    timebar.PreviewBlur(blur), timebar.PreviewGap(12),
    timebar.Preview{
        Style:     []sty.Attr{sty.Padding(6, 12), sty.Radius(16)},
        TextStyle: []sty.Attr{sty.FontSize(13), sty.FontWeight(600)},
    },
    timebar.TickStyle{Length: 6, MonthLength: 10, ActiveLength: 18, MinGap: 5},
)
```

- `PreviewBlur`、`PreviewGap` 和 `ShowPreview` 支持响应式信号。`PreviewBlur(0)` 关闭磨砂，保留玻璃边缘。`Surface(theme.SurfaceFlat)` 关闭背景采样。高对比度或减少透明度下使用不透明底色。
- `Preview.Tint` 和 `TintFunc` 设置浮层底色。`LiquidWith(Face{Label: ...})` 指定的自定义材质优先。只改日期格式用 `Format`，它也更新读屏内容。使用 `Preview.Content` 可替换默认滚动文字，加入图标或其他只读内容。
- `TickStyle` 控制刻度的长度、宽度、颜色和最小间距。隐藏部分密集刻度后，每个日期仍可选中。`Tint` 继续控制激活刻度的颜色。

自定义内容通过 `ui.Reader[timebar.PreviewValue]` 订阅当前预览，悬停不会改变选中值。连续日期提供 `Day`，离散刻度提供 `Tick`，两者均提供 `Index`、`Text` 和 `Dragging`。

```go
timebar.NewDiscrete(ticks, selectedID, timebar.Preview{
    Content: func(current ui.Reader[timebar.PreviewValue]) {
        ui.Text(func() string { return current.Get().Text })
    },
}, timebar.OnSeekID(selectedID.Set))
```

### 自定义 Stepper

左右圆钮与中间的数字胶囊共用 Glass Pair 的粘连效果。点击按钮时，组件先在上下限内更新信号，再调用 `OnChange`。从外部修改信号只更新显示。自定义内容同样保留按钮焦点、边界禁用和小数步进。

```go
qty := ui.NewSignal(3.0)
merge := ui.NewSignal(14.0)
stepper.New(qty, 1, 99,
    stepper.Label("份数"), stepper.Gap(5), stepper.Merge(merge),
    stepper.Decrease(stepper.Part{Label: "减少一份"}),
    stepper.Readout(stepper.Part{
        Style: []sty.Attr{sty.MinWidth(72), sty.Gap(4)},
        Content: func(s stepper.State) {
            ui.Text(s.Text)
            ui.Text("份").Style(sty.FontSize(12))
        },
    }),
    stepper.Increase(stepper.Part{Label: "增加一份"}),
)
```

- `Height`、`Gap`、`Merge` 接受数值或响应式信号。两侧间距默认 5 DIP，粘连半径默认 14 DIP。`Merge(0)` 断开连接，`GroupBlend(false)` 改用局部粘连，`Pill(false)` 使用主题圆角。
- 只改数字格式可用 `Format`，替换两侧图标可用 `Icons`。三个区域都支持 `Part` 的样式、着色、提示和自定义内容。`Content` 构建一次，在响应式文本或样式中读取 `s.Value()`、`s.Text()`、`s.Disabled()`、`s.Hovered()` 和 `s.Pressed()`。
- `Feedback` 控制按压、拖动和数字跳动。Solid、Liquid、Lens 和 `LiquidWith(liquid.Material{…})` 支持粘连。其他 MyGo 材质逐区绘制。Flat、高对比度或减少透明度下，三个区域独立显示。

### 切换 Slider 和 Toggle 的旋钮样式

[Slider](docs/sliders.jpg) 和 [Toggle](docs/switches-dark.jpg) 支持同一个信号、组件常量或字符串 `"flat"` 和 `"glass"`。Liquid 和 Lens 默认使用 Flat，滑块旋钮沿用进度色，开关用白色旋钮和轨道颜色表达状态。省略 `Highlight` 时，Solid 和自定义 `LiquidWith` 保留原有样式。

抬升高亮共用[非球面透镜](docs/lens-optical-gap.zh-CN.md)，光学距离为 3.0 DIP，中央倍率为 0.96×，整圈灰影跟随轮廓。Tabs 和 Segmented 的高亮随当前槽位宽度自适应，抬升时四边等量扩展。旋钮、[导航控件和表格排序行](docs/lens-navigation-light.png)保留自身形状。

```go
mode := ui.NewSignal(theme.HighlightFlat)
level, enabled := ui.NewSignal(0.6), ui.NewSignal(true)

slider.New(level, 0, 1, slider.Lens(true), slider.Highlight(mode), slider.Label("Volume"))
toggle.New(enabled, toggle.Lens(true), toggle.Highlight(mode), toggle.Label("Audio"))

button.New("Glass").OnClick(func() { mode.Set(theme.HighlightGlass) })
button.New("Flat").OnClick(func() { mode.Set(theme.HighlightFlat) })
```

### 切换弹层、列表和仪表的高亮样式

Dropdown、Command、Progress 和 Capsule 使用 `Highlight(mode)`，Listbox 使用 `SelectionHighlight(mode)`。它们接受同一个 `theme.HighlightMode` 信号。Liquid 和 Lens 默认使用 Flat。`listbox.Highlight(false)` 会隐藏内置高亮。

带外框的柱状图和仪表默认共用外框玻璃。需要独立折射时，可显式设置 `barchart.GlassBars(true)` 或 `gauge.GlassDetails(true)`。详见[组件审查记录](docs/component-glass-audit.zh-CN.md)。

---

## 项目结构

```text
goglass/
├── components/         # 57 个原生 UI 组件包
│   ├── accordion/
│   ├── button/
│   ├── capsule/
│   ├── card/
│   ├── gauge/
│   ├── ...
│   └── toggle/
├── examples/
│   └── gallery/        # 全组件交互式展示画廊示例
├── theme/              # 明暗色设计 Token
├── liquid/             # Liquid Glass 光学折射 ui.Material
├── internal/           # 共享渲染与交互物理原语
│   ├── chart/          # 图表比例尺、色板与坐标轴
│   ├── corner/         # 连续超椭圆圆角绘制与裁剪
│   ├── face/           # Solid Glass 边线、高光与发丝边框渲染
│   ├── follow/         # 按压放大与柔体拖动变形
│   ├── glow/           # 光标跟随径向玻璃光晕
│   └── motion/         # 共享弹簧/缓动曲线预设
├── docs/               # 展示截图与光学设计文档
├── doc.go
├── CONTRIBUTING.md
├── LICENSE
├── README.md
├── README.zh-CN.md
└── README.ja.md
```

---

## 设计与规划

- [GoGlass GPU 渲染与玻璃性能最佳实践指南](docs/glass-performance-guide.zh-CN.md) — 参考 iOS Liquid Glass 分层规范，提供 GPU 成本分级、组件皮肤选型矩阵、长列表虚拟化与零模糊极速模式建议。
- [GoGlass 液态玻璃实现原理、组件设计与开发路线](docs/glass-lab/liquid-glass-roadmap.zh-CN.md) — 汇总 liquid_glass_widgets 与 Liquidum 的对照分析、渲染与交互设计、实验数据、组件补全计划和验收方法。
- [Liquid Popup 动画封装与全组件 PopupMotion 使用说明](docs/popup-motion-guide.zh-CN.md) — 详解 `LiquidPreset` / `DropPreset` / `IOSPreset` / `CustomMotion` 封装参数、时间控制及全库 12 个组件的真 Morph 接入方式。
- [Listbox 分组标题栏使用说明](docs/listbox-section-header.zh-CN.md) — 介绍 `SectionHeader` 保留玻璃背景、独立三选一皮肤（`SectionHeaderSkin`）及 `SectionHeaderFramed(false)` 贴边完全自绘用法。
- [TagBar 组件化 API 使用说明](docs/tagbar-guide.zh-CN.md) — 涵盖 `Size` 预设、几何/浮层微调、`Framed(false)`、`Labels` 本地化、自定义插槽、`PopupMotion` 与事件回调。
- [SF Symbols 未实现能力与演进 TODO](docs/sfsymbol-limitations-todo.zh-CN.md) — 记录原生 SF Symbols 能力边界、内置跨平台自动 SVG 回退机制与后续动效规划。

[开发顺序](docs/glass-lab/liquid-glass-roadmap.zh-CN.md#plan) · [实验结论](docs/glass-lab/liquid-glass-roadmap.zh-CN.md#evidence) · [组件清单](docs/glass-lab/liquid-glass-roadmap.zh-CN.md#components) · [复测命令](docs/glass-lab/liquid-glass-roadmap.zh-CN.md#reproduce)

## 运行测试

```bash
go test ./...
go vet ./...
```

---

## 参与贡献

欢迎提交 Issue、功能建议与 Pull Request！提交前请先阅读 [CONTRIBUTING.md](CONTRIBUTING.md) 了解代码规范与组件设计约定。

## 致谢

- [mygo](https://github.com/egoist/mygo) — 原生 GPU 加速 Go UI 框架。
- [solid-glass](https://deeplethe.github.io/solid-glass) — Solid Glass 材质与设计系统灵感来源。
- [Glass-HQ/liquid-glass](https://github.com/Glass-HQ/liquid-glass) — 连续超椭圆折射与高光参考实现。

## 开源协议

本项目基于 [MIT License](LICENSE) 开源。
