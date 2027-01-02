# 相册组件与 P0 验收记录

G01–G04 在 `main` 的 `v0.2.14`（`0ee0cd0`）基础上开发，包含工作树中已有的密集月界抽稀。此处记录的是未发布接口。集成时请使用包含这些接口的正式版本。没有新增本地 `replace`。`go-text/typesetting v0.3.5` 从间接依赖改为直接依赖，版本不变。

## 运行示例

在仓库根目录任选一条命令。也可从 Overview 的 **Photo albums** 区域查看组合示例。图片来自仓库素材和合成数据。

```sh
go run ./examples/gallery -page "Vertical Text" -backdrop mesh -skin lens
go run ./examples/gallery -page Empty
go run ./examples/gallery -page "Time bar"
go run ./examples/gallery -page "Photo Card"
```

| 项目 | Gallery 位置及截图 | 交接草案与最终接口 |
| --- | --- | --- |
| G01 | [Vertical Text · Album covers](verticaltext.jpg) | 采用 `New`、`GlyphGap`、`MaxGlyphs`、`TextStyle`、`Align`、`Overflow`、`LatinMode`，增加 `Decorative` |
| G02 | [Empty · Landscape illustration](empty-illustration.jpg) | 采用 `Illustration`、`TitleStyle`、`DescriptionStyle`。外围布局和文字属性足以调整宽度与间距 |
| G03 | [Time bar · Seasonal timeline](timebar-seasons.jpg) | `TickAppearance(func(TickContext) TickOverride)`，不改 `Tick` 或 `TickStyle` 字段 |
| G04 | [Photo Card · Favorite feedback](photocard-favorites.jpg) | 采用 `FavoriteFeedback`、`FavoriteLabels`，增加 `OnFavoriteRequest`、`FavoriteCommit` 和 `FavoriteID`。使用预设时长和缩放，未加光晕参数 |

截图由 `go run ./examples/gallery -shot <目录>` 生成。窗口为 960 × 680 DIP，软件渲染 2×，Mesh 背景，Surface Auto。题签使用深色 Lens，空状态使用浅色 Solid，季节轨道使用深色 Solid，收藏使用浅色 Lens 页面中的 Flat 卡片。默认示例不指定字体。

## G01 单列题签

在 MyGo 视图中调用。以下代码中的 `sty` 为 `github.com/egoist/mygo/style`，`ui` 为 `github.com/egoist/mygo/ui`，各组件包位于 `github.com/kevintao/goglass/components/`。

```go
name := ui.NewSignal("江南纪行")
verticaltext.New(name, verticaltext.GlyphGap(3), verticaltext.MaxGlyphs(6),
    verticaltext.LatinMode(verticaltext.Pairs),
    verticaltext.TextStyle(sty.FontSize(14)),
).Style(sty.Width(26))
```

- 组件只读文本。支持字符串、getter、Signal、Memo 或 Async。默认使用主题前景色、14 DIP、水平居中。空串无文字行，也没有读屏名称。高度不足时从底部裁切，显式设置 `MaxGlyphs` 可控制省略位置。
- `GlyphGap` 默认为 0，负数或非有限值按 0 处理。`MaxGlyphs <= 0` 不限制长度。按 Unicode 字素簇计数，空白占一行。`Ellipsis` 的省略号占一格，`Truncate` 直接截断。组合音标和 ZWJ 表情保留完整。
- `Upright` 每行一簇。`Pairs` 将相邻 ASCII 字母和数字两两并排，仍按合并前的簇数计数。未知策略回退到直立、省略、居中。缺字回退依赖 MyGo 与系统字体。暂不处理多列、竖排标点或字体竖排特性。
- 独立标签只暴露完整名称，不接收输入。封面在 `photocard.Layer(photocard.AnchorFill, ...)` 内加 `Decorative(true)`，由父按钮提供完整名称；纯装饰图层默认保持按钮角色。有独立操作的卡片给对应图层传 `photocard.LayerInteractive(true)` 以保留可访问子按钮的容器角色（见 [示例](../examples/gallery/verticaltext_page.go)）。

## G02 任意比例插画

```go
art := ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 156 64">
  <path fill="#587C81" d="M2 54L52 9L98 45L126 25L154 54Z"/>
</svg>`))
empty.New("此卷尚空", empty.Framed(false),
    empty.Illustration(func() { ui.Image(art).Style(sty.Width(156), sty.Height(64)) }),
    empty.TitleStyle(sty.LetterSpacing(1.5)),
    empty.Description("选择照片开始整理相册"),
    empty.DescriptionStyle(sty.FontSize(13)))
```

最后一个 `Illustration` 生效。非 nil 时替换整个图标托底，和 `Icon` 的顺序无关。传 nil 恢复自定义或默认图标，`Icon(nil)` 可去掉图标。内容以自身尺寸居中，在布局测得宽度后仅缩小，不放大。多色 SVG 用 `ui.Image`，单色图形用 `ui.Icon`。插画不接收输入和读屏焦点，操作放入 `Action`。

标题和说明保留原有静态或响应式入口，只读不写回。空串移除对应行。文字样式在常规或 `Small` 默认值之后应用。说明默认最大宽度 360 DIP。没有插画时仍使用原图标、间距和框架。

## G03 离散刻度

```go
ticks := []timebar.Tick{
    {ID: "a", Label: "Spring", Level: timebar.TickMonth},
    {ID: "b", Label: "Summer"},
    {ID: "undated", Label: "No date"},
}
active := ui.NewSignal("b")
timebar.NewDiscrete(ticks, active, timebar.Bottom, timebar.OnSeekID(active.Set),
    timebar.TickAppearance(func(v timebar.TickContext) timebar.TickOverride {
        if v.Tick.ID == "a" {
            return timebar.TickOverride{Color: sty.RGB(145, 182, 154), Marker: true, Emphasis: 1}
        }
        return timebar.TickOverride{}
    }))
```

- 列表按挂载时快照使用，ID 唯一且稳定。重排时按新顺序构建轨道。销毁旧轨道会取消正在进行的拖动。缺失 ID 无高亮。空列表不接受输入，单项可点击和键盘定位。组件不写回活动 ID。拖动预览和确认分开保存，取消时丢弃预览。
- 回调接收原始 `Tick`、索引、实际月界标记 `MonthMark`、静止色和长度，以及活动、预览、拖动、禁用状态。零色、非正或非有限长度继承默认值。局部长度受轨道峰值和活动长度限制。波形、活动色 `Tint`、线宽和最小间距仍由轨道控制。`Marker` 画端点，`Description` 补充活动项的读屏描述。
- 同槽按活动 ID、保留的月界、较大静止 `Emphasis`、原始顺序选择。压缩后的长月界至少相隔两个槽，并沿用 20 DIP 的抽稀目标。指针、键盘和日期浮层仍使用完整列表。浮层内容继续用 `Preview`。
- 建立静止网格时每个 ID 调用一次，网格密度、主题或回调读取的依赖变化会重新计算。交互时只重算活动项与可见的预览项。每次返回完整局部覆盖。不要在回调中写信号、做 I/O 或查历法。示例由应用预先计算四季颜色。

## G04 收藏确认

> [!NOTE]
> `photocard` 后续已将内置收藏与角标按钮收口为开放叠层 API（`Layer` + `IconButton` / `Pill`），以下为 G04 历史验收记录，最新用法见 [PhotoCard 组件化与自定义叠层使用说明](photocard-composable.zh-CN.md)。

```go
favorite := ui.NewSignal(false)
photocard.New(nil, photocard.Interactive(false), photocard.Favorite(favorite),
    photocard.FavoriteFeedback(photocard.Stamp),
    photocard.FavoriteLabels("收藏", "取消收藏"),
    photocard.OnFavorite(favorite.Set)).Style(sty.Width(180))
```

原 `OnFavorite(func(bool))` 每次激活提交一次，调用方同步写回 `Favorite` 才有反馈。原有延迟写回仍能显示正确状态，但按外部同步处理。需要异步确认动效时使用下面的入口。例中两个按钮用来模拟保存结果，真实回调须回到 UI 线程。

```go
id, favorite := ui.NewSignal("photo-1"), ui.NewSignal(false)
var finish func(bool)
photocard.New(nil, photocard.FavoriteID(id), photocard.Favorite(favorite),
    photocard.FavoriteFeedback(photocard.Stamp),
    photocard.OnFavoriteRequest(func(next bool, commit photocard.FavoriteCommit) {
        finish = func(ok bool) {
            if ok {
                commit(func() { favorite.Set(next) })
            } else {
                commit(nil)
            }
        }
    })).Style(sty.Width(180))
ui.ButtonBase().Label("确认").OnClick(func() {
    if finish != nil { finish(true) }
}).Children(func() { ui.Text("确认") })
ui.ButtonBase().Label("拒绝").OnClick(func() {
    if finish != nil { finish(false) }
}).Children(func() { ui.Text("拒绝") })
```

- 两个事件选项以最后一个为准。将写回放在 `commit` 内，每个请求只可消费一次。新请求、禁用、外部收藏变化、换 ID 和卸载会使旧确认失效。持久化与服务端冲突处理仍由应用负责。复用节点绑定 `FavoriteID`，稳定 ID 的独立列表行可省略。
- 默认 `Pop`。另有 `Pulse`、`Stamp`、`None`。Stamp 在 0、65、120、180 ms 的缩放依次为 1.12、0.94、1.03、1。取消收藏淡出实心图标。挂载、批量同步、未确认和禁用时不播放确认动画。未知模式、`Animated(false)`、ReduceMotion 直接更新。
- `TopRight` 替换内置操作。`Interactive(false)` 让整卡选择留给外层，收藏按钮仍可点击和聚焦。按钮显示名称由目标动作决定，空标签使用原有英文。保留自定义图标、颜色和受控状态。确认动画不缩放照片、按钮热区或卡片。

## 验收记录

| 项目 | 回归证据 |
| --- | --- |
| G01 | [字素与语义测试](../components/verticaltext/verticaltext_test.go)、[反复挂载](../components/verticaltext/lifecycle_test.go)。覆盖中文、组合音标、Emoji、缺失字体、动态改名、1× / 2×、深浅主题和三种承载表面 |
| G02 | [宽度与交互测试](../components/empty/empty_test.go)。156 × 64 DIP 插画在 118 DIP 内容宽度内约为 118 × 48，验证换行、空行移除、键盘动作、原地换肤和自定义材质降级 |
| G03 | [样式与性能测试](../components/timebar/appearance_test.go)、[重排与取消](../components/timebar/lifecycle_test.go)、[原有密集轨道](../components/timebar/discrete_test.go)。10,000 个 ID、360 DIP 高度、83 个绘制槽，首次 10,000 次回调，两次切换活动 ID 共 2 次，静止 1 秒 0 次 |
| G04 | [确认反馈](../components/photocard/favorite_test.go)、[请求生命周期](../components/photocard/lifecycle_test.go)。覆盖动画中段和终态、快速反向、外部同步、过期确认、键盘、焦点与系统偏好 |

原生 macOS 检查确认三张封面分别提供一个完整名称的按钮，激活“江南纪行”后状态更新。其余交互由 MyGo Tester 验证。未人工试听 VoiceOver，未逐像素测量所有背景的 4.5∶1 对比度，未进行跨平台字体或 GPU 性能验收。

### 验证环境和命令

macOS arm64，Go 1.27.4。常规回归和 vet 在当前工作区及独立模块中均通过。为排除上级 Go 工作区及本地 vendor 目录影响，独立验证设置了 `GOWORK=off GOFLAGS=-mod=mod`，使用 `go.mod` 指定的 MyGo v1.0.0-beta.16。本文五段 Go 示例已在独立模块中逐段编译并用 Tester 挂载。

| 命令 | 结果 |
| --- | --- |
| `go test -count=1 ./...` | 通过 |
| `go vet ./...` | 通过 |
| `GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestGalleryRenderMatrix$' ./examples/gallery` | 通过，深浅主题 × Solid、Liquid、Lens |
| `GOGLASS_RENDER_MATRIX=1 go test -count=1 ./...` | 通过，包括 Gallery 的主题和表面切换矩阵。后续补充局部调色板解析后，单独复测了全页面渲染以及 Overview 和 Time bar 的切换矩阵 |
| `go test -race -timeout=30m -count=1 ./...` | 首轮未报告数据竞争，两个旧导航用例因固定滚动距离失败。改为按条目位置滚动后，这两个用例、四项功能相关测试、Gallery 新组件页和 TimeBar 包在 `-race` 下复测通过。未再次运行全仓竞态检查 |

完整矩阵还发现 Gallery 的 Filmstrip 页面在切换主题后保留了旧的说明文字颜色。该页已改用当前作用域的 `sty.Palette.TextMuted`。组件本身未改动。Tag Bar 沿用工作树中已有的实现，随仓库回归通过，未单独发布。

### 后续接入

待发布后，应用可在相册封面使用装饰题签，在空视口替换图标，在日期轨道传入按 ID 预计算的色彩，在照片网格将保存结果交给收藏确认回调。相册标题、图像来源、日期与节气数据、收藏持久化均由应用持有。本次没有修改或接入应用项目。
