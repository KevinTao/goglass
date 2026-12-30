# 照片长卷、二维色板与日期附加信息

G08–G10 在 goglass 的 `main` 工作树内实现，基线为 `0ee0cd0`（`v0.2.14`）。这些接口尚未提交、打标签、发布或接入图卷。P2 没有引入新依赖。

## Gallery 与接口对照

在 goglass 根目录运行下列任一命令。Overview 的 **Photo library** 展示三个组件的组合。[演示源码](../examples/gallery/photo_gallery.go)使用仓库图片与模拟数据。

```sh
go run ./examples/gallery -page "Photo Gallery" -skin lens -backdrop mesh
go run ./examples/gallery -page Picker -skin lens -backdrop mesh
go run ./examples/gallery -page "Date Picker" -skin lens -backdrop mesh
```

| 任务与截图 | 最终接口 | 草案取舍 |
| --- | --- | --- |
| G08 [Photo Gallery](photo-gallery.jpg) | [gallery.New](../components/gallery/gallery.go) 返回嵌入 `ui.Element` 的 `Gallery` | `AspectRatio` 随 `Item` 提供，`ScrollToID` 是实例方法。实现了 `Overlay`，暂未增加可选的 `EdgeFade`、`Section`。示例用 Tabs 和 Filmstrip 表达章节 |
| G09 [Picker](picker-grid.jpg) | [picker.ColorTag](../components/picker/presets.go) 加 [Columns 等选项](../components/picker/grid.go) | 实现七个候选选项，另提供 `Palette` 更新数据。保留一维色标和评分控件 |
| G10 [Date Picker](datepicker-meta.jpg) | [datepicker.DayDecoration](../components/datepicker/decoration.go) | 用一个回调返回 `DayMeta`，合并副标题、标记、颜色、提示及读屏描述，无需为每格挂载按钮 |

以下代码可放在 MyGo 视图构建函数中。组件包以 `github.com/kevintao/goglass/components/` 为前缀，按需导入 `gallery`、`filmstrip`、`picker`、`datepicker`。另用到标准库 `time`、`github.com/egoist/mygo/ui` 及别名为 `sty` 的 `github.com/egoist/mygo/style`。

## G08　浏览长卷

长卷与底部索引共享一个信号即可联动。下例省略图片，先用占位块核对各张的比例。传入已准备好的 `Item.Image` 后，默认以 `ui.Contain` 绘制。

```go
active := ui.NewSignal(0)
photos := []gallery.Item{
    {ID: "lake", Label: "西湖", AspectRatio: 1.5},
    {ID: "tower", Label: "塔影", AspectRatio: 0.7},
    {ID: "ridge", Label: "远山全景", AspectRatio: 3.2},
}
view := gallery.New(active, photos, gallery.Name("江南纪行"),
    gallery.ItemHeight(180), gallery.ItemGap(8), gallery.Snap(true),
    gallery.Overlay(func(s gallery.Slot) {
        ui.Text(func() string { return s.Item().Label }).AccessHidden(true)
    }))
filmstrip.New(active, len(photos), func(i int) filmstrip.Item {
    return filmstrip.Item{Label: photos[i].Label, Image: photos[i].Image}
})
ui.Button("查看全景").OnClick(func() { view.ScrollToID("ridge") })
```

- **数据与尺寸**　提供唯一、非空 ID。名称依次取 `Label`、ID、从 1 开始的位置。空 ID 与重复 ID 的后续项按位置识别。宽度为高度乘宽高比，非有限或超出 1–32768 DIP 的计算结果用方形占位。`SM/MD/LG` 高度为 120/180/260 DIP，默认 MD。`ItemHeight` 优先于预设，非正或非有限值回退 180，有效值限制在 1–4096。`ItemGap` 默认 8，范围 0–4096。
- **写回与定位**　索引从 0 开始。传入 nil 时内部持有。键盘、点击和滚动改变当前项后先写回再调用 `OnChange`。外部信号变更、索引修正和 `ScrollToID` 不触发该回调。后者在 UI 线程选择并居中首个匹配项，未挂载、空 ID 或未命中时返回 false。`Disabled` 阻止用户操作，仍可程序定位。
- **尺寸和顺序变化**　用 `Items` 传入信号或读取函数，更新时发布新切片。视口改变宽度时保持逻辑中心。列表、图片高度或间距变化时将当前项居中。重排时按 ID 跟随照片，同步传入不同索引时按新索引。删除当前项后取原位置的下一张，越界取末张，清空归零。等长重排时胶片条也要更新 `filmstrip.ItemsVersion`。
- **操作**　水平滚动、垂直滚轮或拖动可连续浏览，中心落入间隙时选最近的边缘，点击间隙不选择。方向默认跟随窗口，`Direction(ui.RightToLeft)` 镜像排列、左右键和水平滚动。Home / End 直达首尾。`KeyboardNav` 默认开启。`Snap` 默认关闭，开启时拖动结束或滚轮停下约 120 ms 后吸附，过渡 160 ms，减少动态效果时直接定位。
- **加载边界**　[布局](../components/gallery/layout.go)在数据或尺寸参数变化时一次计算各项边界，滚动时二分查找，左右各多挂载两项。`OnVisibleRange(first, end)` 报告不含缓冲的半开区间，空列表为 `(0, 0)`。在应用中按范围预取、去重并控制预览分辨率。避免在滚动回调或绘制中同步读文件、解码。
- **插槽**　`Content` 替换比例有效项的默认图片。`Overlay` 也能装饰占位项。两者随单元格裁切，输入交给画廊。用 `Slot.Item()`、`Index()`、`Selected()` 绑定最新数据，避免在构建时缓存索引。按稳定 ID 订阅应用的预览缓存，在 `ui.OnCleanup` 中释放订阅、取消任务。

**Year review** 用三张本地图片模拟一万条记录，示例通过 `Content` 和 `ui.Cover` 裁切出不同画幅。点击 Summer 可跳到第 2501 张，试用 Reverse reading、Toggle snap 和 Empty / restore，再用下方胶片条定位。章节和清空前的位置都由示例保存。

## G09　选择颜色

```go
selected := ui.NewSignal(-1)
columns := ui.NewSignal(3)
colors := []picker.Color{
    {Label: "无色标", Color: sty.Transparent},
    {Label: "朱砂", Color: sty.Hex("#E87A72")},
    {Label: "琥珀", Color: sty.Hex("#E2B06B")},
    {Label: "竹青", Color: sty.Hex("#7EBD9C")},
    {Label: "群青", Color: sty.Hex("#7CA6E8")},
}
picker.ColorTag(selected, colors, picker.Columns(columns),
    picker.Group(func(i int) string {
        if i == 0 { return "" }
        if i < 3 { return "暖色" }
        return "冷色"
    }),
    picker.SwatchSize(28), picker.RowGap(8), picker.ShowLabel(true),
    picker.ShowHex(true), picker.SelectedIndicator(picker.Check),
    picker.Clearable(true), picker.Name("照片色标"))
```

省略 `Columns` 保持一维拖动透镜。`picker.New`、`Rating` 忽略网格选项。列数至少为 1，分组名称改变时换行，空名称省略标题，标题不占索引。列数可绑定窗口宽度。行距默认 6 DIP，限制在 0–128，色块默认沿用尺寸预设，显式尺寸限制在 12–128。名称和十六进制色值默认隐藏。选中项默认有黑白勾和底部名称，可用 `Ring` 切换外环、`ValueText` 自定义名称。自定义 `Content` 时保留外环。所有色块共用托盘。

左右键在当前行移动焦点，上下键保留列号，短行停在最后一项。Home / End 跳转首尾。点击、Enter 或空格确认后写回，值变化时通知 `OnChange`。再次确认已选色且启用 `Clearable` 时写入 **-1**。示例的 **0** 表示主动选择「无色标」，两者由应用分别映射。

`ColorTag` 的第二个参数为 nil 时提供五个默认色，空切片表示无项。网格另可传 `Palette` 覆盖它，此时读取到 nil 或空切片均为空。网格挂载全部传入的选项，大色谱可由应用搜索、筛选或分页。用稳定色标 ID 映射到当前切片索引。越界时显示未选中，组件不会因过滤改写信号。见 Picker 页 **Grouped palette** 的 Change columns 和 Warm / all。

## G10　按日查询照片

```go
loc := time.FixedZone("UTC+8", 8*3600)
leap := time.Date(2024, 2, 29, 0, 0, 0, 0, loc)
day := ui.NewSignal(leap)
count := ui.NewSignal("18 张")
datepicker.New(day, datepicker.Location(loc), datepicker.Name("归档日期"),
    datepicker.Min(leap.AddDate(0, 0, -27)), datepicker.Max(leap),
    datepicker.DayDecoration(func(s datepicker.DayState) datepicker.DayMeta {
        if s.Disabled || !s.InMonth || !s.Date.Equal(leap) {
            return datepicker.DayMeta{}
        }
        return datepicker.DayMeta{Subtitle: count.Get(), Indicator: true,
            Tint: sty.Hex("#257A71"), Tooltip: "闰日", Description: "照片 " + count.Get()}
    }))
```

`DayState.Date` 取构建时指定时区的日历日，通常为零点。若零点落入前一天则尝试正午，整天不存在时禁用并跳过装饰。默认时区取初始日期所属时区，空日期用 `time.Local`。应用切换时区时可用 `ui.DynamicOn(zone.Get, ...)` 重建该控件。`Today` 在打开弹层时采样。`InMonth` 区分邻月，`Disabled` 包含上下限之外的日期，首尾可选。`Current` 跟随键盘光标，`Selected` 代表已提交日期。

回调可读取信号及预先整理的日期索引，节气和活动规则归应用。空 `DayMeta` 隐藏该日附加信息。启用回调时行高 40 DIP，窄于 32 DIP 的单元格隐藏副标题，仍保留读屏描述。未给 `Description` 时使用副标题，MyGo 同时提供提示内容。强调色只影响指示点，禁用、选中、今天及高对比度优先。高对比度或减少透明度时使用不透明底色。

日期格仍是唯一点击目标，键盘焦点留在日历网格。方向键预览，Enter 或空格确认，Escape 取消。选择其他日期时先写回再调用 `OnChange`。省略回调或传 nil 保留原有 28 DIP 紧凑日历。Date Picker 页的 Archive date 和 Compact date 共享日期，Toggle counts 可切换数量显示。

## 验收记录

平台为 Apple M4 Pro、macOS arm64、Go 1.27.4。独立模块使用 go.mod 固定的 MyGo v1.0.0-beta.16。截图由 `go run ./examples/gallery -shot .cache/p2-shots` 生成，960 × 680 DIP，2× 软件渲染，Lens、Mesh、Surface Auto、默认偏好。照片长卷用深色，其余两页用浅色。

| 范围 | 检查内容 |
| --- | --- |
| [G08](../components/gallery/lifecycle_test.go) | 可见范围、挂载和释放、比例异常、重排、缩放、删除、反向阅读、胶片条同步、精确滚动、拖动、禁用中断及吸附 |
| [G09](../components/picker/grid_test.go) | 不满行、空色板、同色不同名、键盘提交、清空、过滤、动态重排、焦点与挂载数 |
| [G10](../components/datepicker/decoration_test.go) | 闰日、跨月、时区、日期上下限、空元数据、宽窄布局、读屏描述、动态更新及关闭后的订阅释放 |
| [Gallery](../examples/gallery/gallery_test.go) | 从侧栏进入三页，跨季定位、清空恢复、变更列数及过滤、键盘选日及焦点恢复。检查未跟踪读取、作用域内写入及无依赖副作用 |

**一万条样本**　`TestVirtualWindow` 在 640 × 140 DIP 的测试器中从索引 5000 开始，图片高 100 DIP、间隔 8，宽高比依次为 1、0.5、2、4。一次独立运行中，创建测试器到首帧约 6.85 ms，可见范围 [4999, 5003)，挂载 8 项。定位到索引 9998 后连续横滚 40 次，每次 -1234 DIP，稳定后挂载 9 项，更新期间峰值 16，累计构建 267。清空后挂载归零。清空前后经 GC 的进程堆占用从 9,409,544 降至 6,859,808 字节。该样本使用文字插槽，未解码原图，耗时和堆占用只供本机回归参考。

**复核命令**　常规测试、静态检查、Gallery 深浅主题与三种皮肤、全仓渲染矩阵和本批定向竞态检查均通过。首次矩阵在 SF Symbols 示例的六个局部主题切换用例中发现颜色没有更新，示例改用 `theme.Track` 后复跑通过。另在本机默认 Go 工作区复测了三个组件包。上方三段 Go 示例均已用 `ui.NewTester` 单独编译、挂载并执行点击。

```sh
export GOWORK=off GOFLAGS=-mod=mod
go test -count=1 ./...
go vet ./...
go test -count=1 -v -run '^TestVirtualWindow$' ./components/gallery
GOGLASS_RENDER_MATRIX=1 go test -count=1 -run '^TestGalleryRenderMatrix$' ./examples/gallery
GOGLASS_RENDER_MATRIX=1 go test -count=1 ./...
go test -race -timeout=30m -count=1 ./components/gallery ./components/picker ./components/datepicker
go test -race -timeout=30m -count=1 -run '^Test(PhotoLibraryPages|PickerPage|OverviewReactivity)$' ./examples/gallery
```

**验收边界**　未执行全仓竞态检查。原生 Gallery 已构建并启动，窗口检查工具两次返回 `cgWindowNotFound`。原生触控板、VoiceOver 实际播报及逐背景文字对比度仍需人工核验。精确滚动事件、焦点和可访问性树已在测试器中检查。
