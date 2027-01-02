# PhotoCard 组件化与自定义叠层使用说明

`components/photocard` 已拆分为**快捷入口 + 可自由拼装骨架 + 响应式状态上下文 + 同款皮肤叠层原语**，不再内置固定的勾选、收藏、角标装饰件，所有叠放与内容均由调用方按需组合。

```sh
go run ./examples/gallery -page "Photo Card"
```

---

## 1. 两种使用方式

### 1.1 快捷入口：`photocard.New`

适合标准「上方视口 + 可选底部信息区」卡片：

- **默认底部快捷入口**：传入 `Title`、`Subtitle`、`Trailing`、`Footer` 即可渲染内置 `Info` 信息条；都不传时为无底部条的纯相框。
- **完全接管底部区域**：传入 `Bottom(func(*photocard.State))` 时，内置快捷信息条不会渲染，底部区域完全交由调用方自由排布组件。
- **替换照片视口内容**：传入 `Media(func(*photocard.State))` 可在同心内圆角裁切区域内放置视频预览、拼图或自定义画布。
- **照片叠放内容**：通过可重复的 `Layer(anchor, func(*photocard.State), opts...)` 叠放任意多个图层。

```go
pinned := ui.NewSignal(false)

photocard.New(photo,
    photocard.Lens(true),
    photocard.Title("DSC04821.ARW"),
    photocard.Subtitle("4000 × 6000 · f/1.8"),
    photocard.Selected(isSelected),
    photocard.OnSelect(isSelected.Set),
    // 左下角标签
    photocard.Layer(photocard.AnchorBottomLeft, func(*photocard.State) {
        photocard.Pill("RAW")
    }),
    // 右下角等宽数字标签
    photocard.Layer(photocard.AnchorBottomRight, func(*photocard.State) {
        photocard.Pill("0:18", photocard.PillNumeric(true))
    }),
    // 悬停时淡入的交互按钮（点击事件与卡片本体隔离）
    photocard.Layer(photocard.AnchorTopRight, func(s *photocard.State) {
        photocard.IconButton(icon.Pulso(icons.Heart(), pulsoicon.Solid(true)),
            photocard.IconButtonLabel("Pin photo"),
            photocard.IconButtonActive(pinned),
            photocard.IconButtonTint(sty.Oklch(0.68, 0.21, 18)),
            photocard.IconButtonOnClick(func() { pinned.Set(!pinned.Peek()) }),
        )
    }, photocard.LayerVisibility(photocard.OnHoverOrSelected), photocard.LayerInteractive(true)),
).Style(sty.Width(210))
```

自定义底部区域示例（覆盖 `Title` / `Subtitle` 快捷入口）：

```go
photocard.New(photo,
    photocard.Name("Kyoto Dusk"),
    photocard.Selected(isSelected),
    photocard.Bottom(func(s *photocard.State) {
        ui.Row().Style(sty.Width(sty.Fill), sty.Padding(6, 4), sty.Align(sty.Center), sty.Justify(sty.SpaceBetween)).Children(func() {
            ui.Text("Kyoto Dusk").Style(sty.FontSize(12.5), sty.FontWeight(600))
            badge.New("f/1.4", badge.SM, badge.Secondary)
        })
    }),
).Style(sty.Width(210))
```

### 1.2 自由拼装骨架：`Frame` + `Viewport` + `OverlaySlot` + `Info`

当需要彻底自定义卡片内部排布（例如把标题直接叠放在照片内、顶部放工具条、或多视口结构）时，直接组合骨架组件：

```go
photocard.Frame(
    photocard.Lens(true),
    photocard.MD,
    photocard.Name("Kyoto Twilight"),
    photocard.OnClick(openPhoto),
).Style(sty.Width(210)).Children(func() {
    photocard.Viewport(photo).Children(func() {
        photocard.Scrim(photocard.ScrimEdge(photocard.ScrimBottom), photocard.ScrimHeight(0.58))
        photocard.OverlaySlot(photocard.AnchorTopLeft, func(*photocard.State) {
            photocard.Pill("EDITORIAL")
        })
        photocard.OverlaySlot(photocard.AnchorBottomCenter, func(*photocard.State) {
            photocard.Info(
                photocard.InfoTitle("Kyoto Twilight"),
                photocard.InfoSubtitle("35mm · f/1.4"),
                photocard.InfoOnMedia(true),
            )
        }, photocard.LayerInsetXY(6, 4))
    })
})
```

---

## 2. 响应式卡片状态：`*State` 与 `Use`

在 `Layer`、`OverlaySlot`、`Media`、`Bottom`、`Content` 回调中可直接获得 `*photocard.State`，在任意后代组件中也可以调用 `photocard.Use(ui.Current())` 获取。所有方法均为只读响应式 getter，可直接用于 `sty.Dynamic`、`ui.Show`、`ui.Effect`、`ui.Text`：

| 方法 | 说明 |
| --- | --- |
| `Hovered() bool` / `HoverProgress() float32` | 悬停状态与 0..1 平滑过渡进度（交互态卡片生效） |
| `Pressed() bool` | 当前按压状态 |
| `Selected() bool` / `SelectionProgress() float32` | 选中状态与 0..1 平滑过渡进度 |
| `Focused() bool` / `FocusProgress() float32` | 键盘焦点可见状态与 0..1 过渡进度 |
| `Disabled() bool` / `Interactive() bool` / `Animated() bool` | 禁用、交互与动效开关 |
| `Size() Size` / `Skin() theme.Skin` / `Flat() bool` | 尺寸预设、当前有效材质皮肤及扁平降级状态 |
| `OuterRadius()` / `FramePadding()` / `InnerRadius()` / `CornerInset()` / `IconButtonSize()` | 同心几何与角标尺寸度量（DIP） |

---

## 3. 叠层定位与原语参考

### 3.1 `Layer` / `OverlaySlot` 选项

- **锚点 `Anchor`**：`AnchorTopLeft`、`AnchorTopCenter`、`AnchorTopRight`、`AnchorCenterLeft`、`AnchorCenter`、`AnchorCenterRight`、`AnchorBottomLeft`、`AnchorBottomCenter`、`AnchorBottomRight`、`AnchorFill`。
- **可见性 `LayerVisibility(Visibility)`**：`Always`（默认）、`OnHover`（悬停或聚焦时淡入）、`OnSelected`（选中时淡入）、`OnHoverOrSelected`。
- **条件挂载 `LayerWhen(func(*State) bool)`**：按自定义响应式条件挂载/卸载图层。
- **布局与裁切**：`LayerInset(dips)`、`LayerInsetXY(x, y)`、`LayerGap(dips)`、`LayerVertical(bool)`、`LayerZIndex(z)`、`LayerClip(bool)`（`AnchorFill` 默认开启内圆角裁切）。
- **无障碍角色 `LayerInteractive(bool)`**：纯装饰图层默认为 `false`（保持卡片为 `RoleButton`）；包含可聚焦/可点击按钮时设为 `true`（卡片自动切换为 `RoleCell` 以保证子按钮可被辅助技术访问）。

### 3.2 同款皮肤叠层原语

均自动继承外层 `PhotoCard` 的 `Skin`（`Solid` / `Liquid` / `Lens` / `LiquidWith`）、`Surface` 扁平策略、`Size` 与 `ReduceTransparency` / `HighContrast` 降级：

- **`Scrim(opts...)`**：零模糊、自动按 `InnerRadius` 裁切的渐变遮罩（`ScrimEdge`、`ScrimHeight`、`ScrimOpacity`、`ScrimColor`、`ScrimZIndex`、`ScrimRadius`、`ScrimVisibility`、`ScrimWhen`）。
- **`Pill(label, opts...)`**：深暗房胶囊标签（`PillContent`、`PillTint`、`PillNumeric`、`PillSize`）。
- **`IconButton(iconSpec, opts...)`**：圆形玻璃图标按钮，点击自动与卡片本体隔离（`IconButtonLabel`、`IconButtonActive`、`IconButtonDisabled`、`IconButtonTint`、`IconButtonOnClick`、`IconButtonSize`、`IconButtonIconSize`）。

---

## 4. 旧 API 迁移对照

| 旧 API（已移除） | 新写法 |
| --- | --- |
| `Badge("RAW")` | `Layer(AnchorBottomLeft, func(*State) { Pill("RAW") })` |
| `Meta("0:18")` | `Layer(AnchorBottomRight, func(*State) { Pill("0:18", PillNumeric(true)) })` |
| `TopLeft(fn)` / `TopRight(fn)` / `BottomLeft(fn)` / `BottomRight(fn)` | `Layer(AnchorTopLeft / ..., func(*State) { fn() })` |
| `Overlay(fn)` | `Layer(AnchorFill, func(*State) { fn() })` |
| `Favorite` / `OnFavorite` / `Selectable` / `CheckIcon*` | `Layer(AnchorTopRight, func(*State) { IconButton(...) }, LayerInteractive(true))` |
