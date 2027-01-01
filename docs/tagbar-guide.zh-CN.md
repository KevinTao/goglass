# TagBar 组件化 API 使用说明

`components/tagbar` 提供单行可展开的玻璃标签选择器（支持快速点击、浮层搜索、多选组合、分组筛选与标签管理）。所有外观几何、皮肤材质、功能开关、文案本地化、自定义插槽、图标与事件回调均通过 Functional Options 开放配置。

---

## 一、开放 API 分类一览

### 1. 尺寸预设与几何参数
| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `SM` / `MD` / `LG` | 预设紧凑 / 标准 / 宽松密度（bar 高 42 / 52 / 58 DIP，chip 高 26 / 30 / 34 DIP） | `MD` |
| `Height(dips)` | 自定义工具栏高度（支持静态或响应式 `values.Float32Value`） | 跟随 `Size` |
| `ChipHeight(dips)` | 自定义标签芯片高度（未设 `ChipRadius` 时自动取一半保持胶囊圆角） | 跟随 `Size` |
| `ChipGap(dips)` | 标签芯片之间的间距（DIP） | 跟随 `Size` |
| `ChipMaxWidth(dips)` | 单个芯片最大宽度，超出自动省略 | `188`（MD） |
| `ChipRadius(dips)` | 芯片圆角半径（DIP） | `ChipHeight / 2` |
| `Padding(vertical, horizontal)` | 工具栏内边距（DIP） | `0, 10`（MD） |
| `Rows(n)` | 展开浮层中滚动区域最多显示的标签行数（最小 `1`） | `4` |
| `PopupRadius(dips)` / `PopupPadding(dips)` | 展开浮层的圆角与内边距 | `21` / `14` |
| `PopupDuration(open, close)` | 展开与收起动画时长 | `300ms` / `210ms` |

### 2. 皮肤、外框与强调色
| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `Skin(v)` / `Solid(on)` / `Liquid(on)` / `Lens(on)` / `LiquidWith(mat)` | 设置工具栏（及默认浮层）的玻璃皮肤或自定义材质 | `SkinSolid` |
| `PopupSkin(v)` / `PopupLiquidWith(mat)` | **独立**指定展开浮层的皮肤或自定义材质 | 继承工具栏皮肤 |
| `PopupMotion(m)` | 选择浮层打开/关闭动画（`popup.LiquidPreset`、`popup.DropPreset`、`popup.IOSPreset` 或 `popup.CustomMorphMotion`） | `IOSMorph` 配合 `MorphPull`，标签栏收缩并拉出浮层，浮层再回弹覆盖标签栏 |
| `Surface(mode)` | 设置共享 / 扁平 / 独立玻璃表面模式 | 跟随主题 |
| `Framed(on)` | 控制收起态工具栏是否绘制自身外框玻璃卡；设为 `false` 可直接嵌入已有玻璃容器，浮层仍保持完整玻璃质感 | `true` |
| `Tint(color)` / `Accent(color)` | 覆盖选中芯片与图标的强调色 | `theme.Link` |

### 3. 功能开关与行为控制
| 选项 | 说明 | 默认值 |
| --- | --- | --- |
| `ShowTitle(on)` | 是否显示左侧默认标签图标与标题 | `true` |
| `ShowCounts(on)` | 是否在芯片内显示数量 | `true` |
| `ShowSearch(on)` | 是否显示工具栏右侧搜索图标按钮 | `true` |
| `ShowAllButton(on)` | 是否显示 `All / +N` 展开按钮 | `true` |
| `ShowGroups(on)` | 展开浮层内是否显示分组筛选条 | `true` |
| `AllowCombine(on)` | 是否允许进入多选组合模式（Combine） | `true` |
| `AllowClear(on)` | 是否显示清空选择按钮（Clear） | `true` |
| `PrioritizeSelected(on)` | 是否将已选与最近点击标签自动置顶；设为 `false` 严格保持输入顺序 | `true` |
| `SearchShortcut(on)` | 是否绑定 `/` 键快捷展开搜索 | `true` |

### 4. 文案本地化与图标替换
- `Title(text)` / `Placeholder(text)` / `EmptyText(text)`：常用文案快捷修改。
- `WithLabels(tagbar.Labels{...})`：按需覆盖全部内置文案（空字段自动回退英文默认值，支持一键中文化）。
- `WithIcons(tagbar.Icons{...})`：替换内置 `Tag`、`Check`、`Down`、`Search`、`Plus`、`Close` SVG 图标（`nil` 字段保留默认图标）。

### 5. 自定义插槽（Slots）
- `Leading(func())`：在标签轨左侧插入自定义内容。
- `Trailing(func())`：在工具栏最右侧插入自定义按钮或控件。
- `PanelFooter(func())`：在浮层底部操作栏（浏览模式下）插入自定义操作。
- `ChipContent(func(it tagbar.Item, active bool))`：自定义单个标签芯片的内部渲染内容，同时完整保留外层点击、hover、选中态、按压弹簧与无障碍语义。

### 6. 事件回调与编程控制方法
- `OnChange(func(Selection))`：选择变化时触发（点击、应用组合、清空、编辑/删除/合并或调用 `Select`/`Clear`）。
- `OnOpenChange(func(open bool))`：浮层展开/收起状态变化时触发。
- `TagBar` 方法：`Open()`、`Close()`、`Toggle()`、`Expanded()`、`Select(ids...)`、`Clear()`、`SetQuery(q)`、`Edit()`、`Merge()`。

---

## 二、典型组合示例

```go
bar := tagbar.New(sel, items,
    tagbar.SM,
    tagbar.Framed(false),               // 无外框，直接嵌入页面顶部工具栏
    tagbar.PopupSkin(theme.SkinLens),   // 展开浮层使用 Lens 玻璃
    tagbar.PopupMotion(popup.DropPreset), // 使用 DropMorph 浮层动画
    tagbar.Tint(sty.RGB(235, 110, 75)), // 自定义强调色
    tagbar.ShowTitle(false),
    tagbar.PrioritizeSelected(false),
    tagbar.WithLabels(tagbar.Labels{
        All:               "全部",
        AllTags:           "全部标签",
        SearchPlaceholder: "搜索标签",
        Empty:             "没有匹配的标签",
        Combine:           "多选组合",
        Clear:             "清空",
        Apply:             "应用",
        Cancel:            "取消",
    }),
    tagbar.Trailing(func() {
        button.New("排序", button.SM, button.Ghost, button.OnClick(onSort))
    }),
    tagbar.OnChange(func(s tagbar.Selection) {
        reloadPhotos(s)
    }),
)
```
