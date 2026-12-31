# Listbox 分组标题栏（Section Header）使用说明

`components/listbox` 通过 `Item.Section` 自动将列表项分组，并为每个非空分组渲染标题栏（支持粘性吸顶与点击平滑回顶）。本文档说明如何自定义分组标题栏的**内容**、**内置皮肤（三选一 / 自定义材质）**以及**隐藏内置皮肤并完全自绘**。

---

## 一、选项一览

| 选项 | 说明 | 支持响应式 | 默认值 |
| --- | --- | --- | --- |
| `SectionHeader(fn func(title string, count int))` | 自定义标题栏内部渲染内容（文字排版、徽章、右侧按钮、图标等）。默认保留内置玻璃表面和水平内边距。 | `count` 变化时自动更新 | 默认渲染左对齐标题 + 右侧计数 |
| `SectionHeaderFramed(framed)` | 控制是否绘制内置背景表面、圆角裁切与标准水平内边距。传 `false` 时完全隐藏内置皮肤并将左右内边距归零。 | 是 (`ui.BoolValue`) | `true` |
| `SectionHeaderSkin(skin)` | 独立指定标题栏皮肤：`theme.SkinSolid`、`theme.SkinLiquid`、`theme.SkinLens`，或 `theme.SkinDefault`（继承 Listbox 皮肤）。 | 是 (`theme.SkinValue`) | `theme.SkinDefault` |
| `SectionHeaderSolid(on)` | 将标题栏设为 Solid 磨砂玻璃皮肤。 | 是 (`ui.BoolValue`) | 跟随 Listbox |
| `SectionHeaderLiquid(on)` | 将标题栏设为 Liquid 原生玻璃插件皮肤。 | 是 (`ui.BoolValue`) | 跟随 Listbox |
| `SectionHeaderLens(on)` | 将标题栏设为 Lens Liquid Glass 折射透镜皮肤。 | 是 (`ui.BoolValue`) | 跟随 Listbox |
| `SectionHeaderLiquidWith(mat)` | 为标题栏指定自定义 `ui.Material`。 | 静态 | `nil` |
| `SectionHeaderHeight(dips)` | 设置标题栏高度（DIP）。 | 是 (`values.Float32Value`) | `34` |
| `SectionHeaderOffset(dips)` | 设置粘性吸顶时距滚动视口顶部的垂直偏移（DIP）。 | 是 (`values.Float32Value`) | `0` |
| `StickyHeaders(on)` | 开启或关闭分组标题栏粘性吸顶。 | 静态 (`bool`) | `true` |

---

## 二、常见使用场景

### 1. 只自定义标题栏内容，保留默认玻璃背景
当只需要调整标题文字样式（如弱化副标题）或在右侧加入操作按钮/徽章时，直接传 `SectionHeader` 即可。外层容器会自动保留内置玻璃表面与标准水平内边距：

```go
listbox.New(selected, items,
    listbox.Columns(3),
    listbox.MaxHeight(480),
    listbox.SectionHeader(func(title string, count int) {
        ui.Row().Style(sty.Width(sty.Fill), sty.Align(sty.Center), sty.Gap(8)).Children(func() {
            ui.Text("节气 · " + title).Style(
                sty.FontSize(13),
                sty.FontWeight(600),
                sty.TextColor(func() sty.Color { return theme.Resolve(c).MutedText }),
                sty.Grow(1),
                sty.Shrink(1),
                sty.SingleLine(true),
                sty.Ellipsis("…"),
            )
            ui.Text(fmt.Sprintf("%d 项", count)).Style(
                sty.FontSize(11),
                sty.TextColor(func() sty.Color { return theme.Resolve(c).MutedText }),
            )
            button.New("查看全部", button.SM, button.OnClick(func() {
                openSection(title)
            }))
        })
    }),
)
```

---

### 2. 独立修改标题栏皮肤（Solid / Liquid / Lens 三选一）
可以通过 `SectionHeaderSkin`（或 `SectionHeaderSolid` / `SectionHeaderLiquid` / `SectionHeaderLens` / `SectionHeaderLiquidWith`）单独控制标题栏背景样式，无需改动整个 Listbox 的外框皮肤：

```go
headerSkin := ui.NewSignal(theme.SkinLens)

listbox.New(selected, items,
    listbox.Frameless(true),
    listbox.MaxHeight(480),
    listbox.SectionHeaderSkin(headerSkin), // 运行时可随时切回 SkinSolid / SkinLiquid / SkinLens
    listbox.SectionHeaderOffset(10),
    listbox.SectionHeader(func(title string, count int) {
        ui.Text(title).Style(sty.Grow(1), sty.FontWeight(600))
        ui.Text(strconv.Itoa(count)).Style(sty.FontSize(12))
    }),
)
```

> **规则说明**：当未显式指定标题栏皮肤且 Listbox 处于有外框（`!Frameless`）的 `Liquid` / `Lens` 模式时，标题栏会自动压平为实色遮挡层以避免玻璃叠玻璃；**一旦显式传入 `SectionHeaderSkin` / `SectionHeaderSolid` / `SectionHeaderLiquid` / `SectionHeaderLens` / `SectionHeaderLiquidWith`，则直接按调用方指定的皮肤渲染**。

---

### 3. 隐藏内置皮肤，完全贴边重写自定义皮肤
传 `SectionHeaderFramed(false)` 会关闭内置背景/边框，并把外层容器的左右 `Padding` 归零、取消圆角和 `Overflow(Clip)` 裁切。此时回调内用 `sty.Width(sty.Fill), sty.Height(sty.Fill)` 编写的自定义皮肤可 **100% 贴齐标题栏边界**，同时保留粘性定位、高度、点击回顶和 `RoleHeading` 无障碍语义：

```go
listbox.New(selected, items,
    listbox.Frameless(true),
    listbox.MaxHeight(480),
    listbox.SectionHeaderFramed(false),
    listbox.SectionHeaderHeight(40),
    listbox.SectionHeader(func(title string, count int) {
        // 完全自定义皮肤：贴齐边界，无多余内缩
        ui.Row().Style(
            sty.Width(sty.Fill),
            sty.Height(sty.Fill),
            sty.Padding(0, 16),
            sty.Radius(12),
            sty.Align(sty.Center),
            sty.Background(sty.RGBA(24, 32, 48, 0.85)),
        ).Children(func() {
            ui.Text(title).Style(sty.Grow(1), sty.TextColor(sty.RGB(255, 255, 255)))
            ui.Text(fmt.Sprintf("%d", count)).Style(sty.TextColor(sty.RGBA(255, 255, 255, 0.7)))
        })
    }),
)
```

如果只需要一个极薄的隐形分组占位（例如平铺网格不显示标题条），同样组合使用即可：

```go
listbox.New(selected, items,
    listbox.SectionHeaderFramed(false),
    listbox.SectionHeaderHeight(1),
    listbox.SectionHeader(func(string, int) {}),
)
```

---

## 三、行为细节与注意事项

- **点击回顶与内部按钮**：标题栏默认绑定了点击滚动到该分组顶部（`MaxHeight > 0` 时生效）；放在 `SectionHeader` 内部的子按钮（如 `button.New`、`ui.ButtonBase`）会优先响应自身点击。
- **响应式原地更新**：`SectionHeaderFramed`、`SectionHeaderSkin`、`SectionHeaderHeight` 和 `SectionHeaderOffset` 均支持传入 `*ui.Signal` / `*ui.Memo` / getter，变更时原地更新样式与材质，不重建列表根节点且不丢失滚动位置。
- **无障碍与偏好设置**：内置皮肤在系统开启 `ReduceTransparency` 时自动降级为不透明 `Panel` 填充，确保文字清晰可读。
