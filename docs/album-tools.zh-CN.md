# 相册排版、章节与同窗过渡

P1 的 G05–G07 基于 `main` 的 `0ee0cd0`（`v0.2.14`）开发。以下 API 位于本地工作树，尚未提交、发布或接入图卷。已有版本不包含这些接口。P1 没有新增依赖，也没有修改应用工程。

## Gallery 与接口对照

在 goglass 根目录运行下列任一命令。Overview 的 **Album chapters** 将题字、章节和揭开展示组合在一起。示例使用系统字体、仓库图片和合成素材。

```sh
go run ./examples/gallery -page Typography -skin lens -backdrop mesh
go run ./examples/gallery -page Filmstrip -skin lens -backdrop mesh
go run ./examples/gallery -page Transitions -skin lens -backdrop mesh
```

| 任务与截图 | 实现 | 与草案的对应关系 |
| --- | --- | --- |
| G05 [Typography](typography.jpg) | [typography](../typography/typography.go) | 九个角色均可用。通过 `Role.Style` 或 `Track` 返回 `sty.Attr`，沿用 G01 和 G02 的文字插槽 |
| G06 [Filmstrip](filmstrip-chapters.jpg) | [components/filmstrip](../components/filmstrip/overlay.go) | `ItemOverlay` 为绘制回调，`ChapterStart` 以索引查询章节。增加 `ItemsVersion` 通知等长数据更新。保留原有 `Badge`，暂缓 `SectionGap`、`SectionLabel`、`ItemIndicator` |
| G07 [Transitions](transitions.jpg) | [transition](../transition/transition.go) 和 [共享照片](../transition/shared.go) | 五个效果常量加可组合的 `CrossFade(from)`。实现图片专用的 `SharedElement` 和纯进度函数 `Stagger`。仅限同一窗口 |

下列 Go 示例在 MyGo 视图构建函数中使用。`sty` 指 `github.com/egoist/mygo/style`，`ui` 指 `github.com/egoist/mygo/ui`。新包的完整路径为 `github.com/kevintao/goglass/typography`、`github.com/kevintao/goglass/components/filmstrip` 和 `github.com/kevintao/goglass/transition`。原有文字插槽见 [G01 和 G02](photo-components.zh-CN.md)。

## G05　文字角色

| 角色 | 字号 DIP | 字重 | 字距 DIP | 行高倍数 | 用途 |
| --- | ---: | ---: | ---: | ---: | --- |
| Display | 32 | 700 | -0.6 | 1.15 | 封面大标题 |
| Heading | 22 | 600 | -0.3 | 1.25 | 章节标题 |
| Title | 17 | 600 | 0 | 1.30 | 作品名、空状态标题 |
| Body | 14 | 400 | 0 | 1.45 | 正文，零值与未知角色的回退 |
| Caption | 12 | 400 | 0.1 | 1.40 | 注释、空状态说明 |
| Label | 13 | 500 | 0 | 1.30 | 短标签 |
| Numeric | 13 | 500 | 0 | 1.30 | 拍摄参数，启用 OpenType `tnum` |
| Monospace | 13 | 400 | 0 | 1.40 | 文件编号，使用系统 `monospace` |
| Editorial | 20 | 500 | 1 | 1.50 | 题字、落款 |

`Role.Style` 只组合内置值与局部属性。需要跟随嵌套主题时，在该作用域中创建一次 `Track`，复用于多个插槽。后传入的局部属性优先，其次是主题覆盖、角色默认值、组件原有值。内层 `WithRoles` 替换外层读取函数。省略新 API 时，G01、G02 的字号、间距、换行与省略规则不变。

```go
size := ui.NewSignal(float32(18))
scope := typography.WithRoles(ui.LightTheme(), func(r typography.Role) sty.Attr {
    if r == typography.Editorial {
        return sty.FontSize(size.Get())
    }
    return sty.Attr{}
})
ui.Themed(scope).Children(func() {
    style := typography.Track(ui.Current())
    verticaltext.New("山海之间", verticaltext.MaxGlyphs(4),
        verticaltext.TextStyle(style(typography.Editorial, sty.LineHeight(1.2))))
    empty.New("暂无作品", empty.TitleStyle(style(typography.Title)),
        empty.Description("导入照片后会在这里显示。"),
        empty.DescriptionStyle(style(typography.Caption)))
    ui.Text("1/125 s · ISO 800").Style(typography.Numeric.Style())
})
```

除 Monospace 外，角色继承字体。宿主可在题字或作品名单独传入 `sty.Font` 指定已安装的楷体或宋体。缺失字族和字形由 MyGo 与系统处理，跨平台字形与宽度可能不同。字体不支持 `tnum` 时可改用 Monospace。内置角色沿用组件颜色。玻璃背景上的说明文字需结合实际底图检查对比度。

## G06　章节与角标

```go
active := ui.NewSignal(0)
version := ui.NewSignal(0)
ids := []string{"west", "river", "lake", "dawn"}
starts := map[string]bool{"west": true, "lake": true}
filmstrip.New(active, len(ids), func(i int) filmstrip.Item {
    return filmstrip.Item{Label: ids[i], Badge: "RAW"}
}, filmstrip.ItemsVersion(version),
    filmstrip.ChapterStart(func(i int) bool { return starts[ids[i]] }),
    filmstrip.ItemOverlay(func(p *ui.Painter, r ui.Rect, i int) {
        if ids[i] == "river" {
            dot := ui.Rect{X: r.X + r.W - 13, Y: r.Y + 5, W: 8, H: 8}
            p.Fill(dot, sty.RGB(255, 207, 88), 4)
        }
    }))
```

- 在 UI 线程重排 `ids` 后调用 `version.Set(version.Peek()+1)`。版本只通知重绘。应用若希望继续选中同一照片，需按 ID 找到新索引并更新 `active`。数量变化时仍可传响应式 count。空集合没有装饰回调，原有选中索引归零和收缩钳制继续生效。
- 回调仅处理与轨道视口相交的缩略图，曲线模式使用旋转后的外接矩形。原有图片提供器仍可预取少量邻项。角标直接在照片局部旋转和圆角裁切内绘制，随后绘制章节短线、原有格式标签、暗化和选中边框。第 0 张也可标为起点。
- 绘制时读取预先准备的快照或 `Peek()`，避免解码图片、创建节点、写信号和逐项采样玻璃。装饰没有交互或读屏节点。需要可操作的章节入口时，在外部使用 tabs。没有改变 `Item` 字段、间距、滚动几何或选中语义。

## G07　同窗过渡

```go
open := ui.NewSignal(false)
var cover, detail ui.Element
tr := transition.New(open, func() {
    detail = ui.ButtonBase().Label("返回").OnClick(func() { open.Set(false) }).
        Children(func() { ui.Text("返回") })
}, transition.Reveal, transition.Duration(240*time.Millisecond),
    transition.Easing(ui.EaseInOut),
    transition.CrossFade(func() {
        cover = ui.ButtonBase().Label("打开相册").OnClick(func() { open.Set(true) }).
            Children(func() { ui.Text("打开相册") })
    }),
    transition.OnEscape(func() { open.Set(false) }),
    transition.FocusTarget(func(on bool) ui.Element {
        if on { return detail }
        return cover
    }))
ui.Text(func() string { return fmt.Sprintf("%.0f%%", tr.Progress()*100) })
```

- `New` 只读开关，接受布尔值、getter 或响应式值。首次挂载直接位于端点。默认 Fade、180 ms、EaseOut。ScaleFade 从 96% 放大，Slide 从右侧 16 DIP 开始，Reveal 从中心揭开，Collapse 按实测高度展开。CrossFade 指定关闭时的内容，可以和其他效果组合。两层高度不同时可为容器指定固定高度以避免相邻内容移动。Collapse 使用自然高度的子内容。
- `Open()` 表示目标方向，`Progress()` 给出缓动后的 0–1 进度，`Settled()` 表示已到达目标。`Duration()` 和 `Easing()` 返回配置。中途反向沿同一条曲线返回，时长按剩余线性距离缩短。非正时长与 ReduceMotion 直接到达目标。未知效果使用 Fade。
- `OnInterrupt(func(bool))` 收到被打断的方向。`OnComplete(func(bool))` 只报告本次到达的端点，首次挂载和卸载不触发。旧层停止响应输入、取消未释放的按压、退出读屏树，在结束时释放。需要焦点交接时，`FocusTarget` 返回目标控件或外部触发器。焦点位于过渡内部且子控件未消费 Escape 时才调用 `OnEscape`，关闭信号由宿主写回。
- 少量元素可用 `transition.Stagger(tr.Progress(), i, 3, .45)` 绑定透明度。最后一项从总进度的 45% 处开始，反向时顺序自然反转。分布范围限制为 0–0.95，数量不足两项时返回钳制后的原进度。

### 共享图片

下例的 `thumb` 和 `full` 是宿主管理的 `*ui.Bitmap`。容器必须有可用尺寸。矩形以容器左上角为原点，单位为 DIP。

```go
open := ui.NewSignal(false)
zoomed := ui.NewSignal(false)
transition.New(open, nil, transition.Duration(260*time.Millisecond),
    transition.SharedElement("lake", func(bounds ui.Rect) (transition.Photo, transition.Photo) {
        return transition.Photo{ID: "lake", Image: thumb,
                Rect: ui.Rect{W: 84, H: 64}, Radius: 10},
            transition.Photo{ID: "lake", Image: full,
                Rect: bounds, Radius: 4, Zoomed: zoomed.Get()}
    })).Style(sty.Height(220)).Role(ui.RoleImage).Label("湖面晨光")
```

宿主传入本次过渡的稳定 ID。两端匹配且可见时，图片以 `ui.Cover` 等比居中裁切，矩形和圆角随进度插值。容器缩放或解析函数读取的信号改变时重新求值。滚出父级视口时传 `Offscreen: true`，放大时传 `Zoomed: true`。身份不匹配、图片缺失、端点不可见或已放大时，仍可见的图片在各自原位淡入淡出。装饰图片不接收输入，名称由宿主提供。

图卷可按需替换题签样式、缩略图装饰和同窗预览插值。应用仍持有数据顺序、图像缓存、当前照片、放大状态、焦点目的地和返回策略。原生窗口创建、首帧、激活、关闭及故障恢复由宿主处理。现有 popup 的 LiquidMorph、DropMorph 路径保持独立。

## 验收记录

平台为 macOS arm64，Go 1.27.4。回归使用 `GOWORK=off GOFLAGS=-mod=mod`，按 go.mod 的 MyGo v1.0.0-beta.16 验证。另在本机默认工作区复测三个包。截图来自 `go run ./examples/gallery -shot .cache/p1-shots`，960 × 680 DIP、2× 软件渲染、Mesh 背景、Lens 皮肤、Surface Auto、默认系统偏好。Typography 采用浅色，Filmstrip 和 Transitions 采用深色。截图记录静态外观，中间帧由测试驱动。

| 范围 | 已验证行为 |
| --- | --- |
| [G05 测试](../typography/typography_test.go) | 主题、组件默认值及局部字号优先级，原地换肤，三种表面，混排长文、缺失字体、题签省略和 1× / 2× 单行文字墨迹下沿与裁切 |
| [G06 测试](../components/filmstrip/overlay_test.go) | 2,400 项下的可见回调范围、首尾与连续章节、曲线和平铺、自动退隐、点击、拖动、滚动、键盘、等长重排、视口缩窄、清空与重新挂载 |
| [G07 测试](../transition/lifecycle_test.go) | 中途反向、Escape、旧回调失效、方向切换时取消旧按压、焦点恢复、读屏树、卸载、运行时减少动态效果、共享照片的裁切、圆角、缩放与身份变化 |
| [Gallery 测试](../examples/gallery/gallery_test.go) | 从侧栏进入三页，调整题签、切换照片和降级模式、反向播放、定位末张，切换高对比度、减少透明度和减少动态效果。检查未跟踪读取、只读作用域写入和无依赖副作用 |

常规测试、静态检查、Gallery 深浅主题与三种皮肤、全仓渲染矩阵及本批定向竞态检查均通过。可按下列命令复核。

```sh
export GOWORK=off GOFLAGS=-mod=mod
go test -count=1 ./...
go vet ./...
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestGalleryRenderMatrix$' ./examples/gallery
GOGLASS_RENDER_MATRIX=1 go test -count=1 ./...
go test -race -timeout=30m -count=1 ./typography ./components/filmstrip ./transition
go test -race -timeout=30m -count=1 -run '^Test(AlbumToolsPages|OverviewReactivity)$' ./examples/gallery
```

未执行全仓竞态检查。原生 Gallery 已构建，本批未完成原生窗口与 VoiceOver 人工验收，也未逐底图测量文字对比度。可在 Transitions 页面快速切换照片、按 Escape 返回，再启用放大降级。Filmstrip 页面关闭 Curved Wheel 后可检查平铺模式，白线标记章节起点，金点标记选片。
