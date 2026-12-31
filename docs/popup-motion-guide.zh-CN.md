# Liquid Popup 动画封装与全组件 `PopupMotion` 使用说明

`components/popup` 将内置的三种 Liquid Popup 动画（**LiquidMorph**、**DropMorph**、**IOSMorph**）以及**自定义动画**统一封装为可复用、可跨组件传递的 `popup.Motion`，所有涉及浮层/弹窗打开动画的组件均已开放 `PopupMotion(m popup.Motion)` 接口。

---

## 一、三种系统内置动画与可调参数

### 1. 开箱即用的系统三预设
```go
popup.LiquidPreset // LiquidMorph：弹簧驱动的液态桥接分离动画
popup.DropPreset   // DropMorph：圆润液滴拉离触发器的分离动画
popup.IOSPreset    // IOSMorph：触发器自身原地展开为面板（iOS 风格）
```

### 2. 参数精细调优构造器
每个系统动画结构体均实现了 `popup.Option`，既可直接作为 `popup.New` 的选项，也可以通过构造器包装成 `popup.Motion` 传给任意其他组件：

- **`popup.LiquidMorphMotion(popup.LiquidMotion{...})`**
  - `OpenDuration` / `CloseDuration`（默认 `550ms` / `350ms`）
  - `Bounce`（`[0, 0.6]`，默认 `0.24`）
  - `Gap`（静止间距 DIP，默认 `20`）
  - `Merge`（液态颈部平滑并集半径 DIP，默认 `56`）
  - `Groups`（Liquidum 宽并集模式）
  - `PinchStart` / `PinchEnd`（液态桥拉细起止相位，默认 `0.60` / `0.95`）
  - `LeadPower`（近端拉离指数，默认 `0.88`）
  - `SizeStart`（液滴开始膨胀相位，默认 `0.10`）
  - `Refraction` / `Bezel` / `Dispersion` / `ExcludeAnchor`
- **`popup.DropMorphMotion(popup.DropMotion{...})`**
  - `OpenDuration` / `CloseDuration`（默认 `560ms` / `560ms`）
  - `Gap` / `Refraction` / `Bezel` / `Dispersion`
- **`popup.IOSMorphMotion(popup.IOSMotion{...})`**
  - `OpenDuration` / `CloseDuration`（默认 `420ms` / `560ms`）
  - `Bounce`（默认 `0.12`）、`Gap`（默认 `0`）
  - `Contraction`（横向收缩比 `[0, 0.8]`，默认 `0.366`）
  - `Tail`（液态拖尾强度 `[0, 1]`，默认 `1`）
  - `Blur`（最终背景模糊 DIP，默认 `13`）
  - `Curve`（自定义 `ui.Easing` 时间曲线）
  - `Refraction` / `Bezel` / `Dispersion`

### 3. 用户自定义动画：`popup.CustomMorphMotion(popup.CustomMotion{...})`
提供三个层次的自定义入口（按需填写其一即可）：
- `Frame func(fc popup.FrameContext) float32`：在 `popup.New` / `popup.NewAnchor` 中完全接管每一帧（可同时操作 `Panel`、`Canvas`、`Anchor`、`Progress`、`Theme`、`ReduceMotion`）。
- `Apply func(panel ui.Element, progress float32, open bool)`：对任意独立浮层组件（`dialog`、`drawer`、`popover`、`dropdown`、`menu`、`contextmenu`、`bubble`、`command`、`datepicker` 等）按进度 `0..1` 施加自定义变换。
- `Transition *ui.Transition`：直接提供 `mygo` 原生 `*ui.Transition`。

---

## 二、已支持 `PopupMotion` 的全部组件（12 个）

| 组件 | 选项名 | 默认行为（不传时 100% 兼容） |
| --- | --- | --- |
| `components/popup` | `popup.WithMotion(m)`（或直接传 `LiquidMotion` / `DropMotion` / `IOSMotion` / `CustomMotion`） | `LiquidMorph` |
| `components/tagbar` | `tagbar.PopupMotion(m)` | `IOSMorph` |
| `components/steps` | `steps.PopupMotion(m)` | `LiquidMorph`（`CardPopup` 模式） |
| `components/popover` | `popover.PopupMotion(m)` | 默认轻缩放淡入 |
| `components/datepicker` | `datepicker.PopupMotion(m)` | 透传给内部 `popover` |
| `components/dialog` | `dialog.PopupMotion(m)` | `motion.Pop` 缩放淡入 |
| `components/drawer` | `drawer.PopupMotion(m)` | `motion.Slide` 侧滑淡入 |
| `components/command` | `command.PopupMotion(m)` | 轻下滑缩放淡入 |
| `components/dropdown` | `dropdown.PopupMotion(m)` | `popSpring` 下拉展开 |
| `components/menu` | `menu.PopupMotion(m)` | `motion.Pop` 下拉展开 |
| `components/bubble` | `bubble.PopupMotion(m)` | `callout` 气泡弹簧展开 |
| `components/contextmenu` | `contextmenu.PopupMotion(m)` | `callout` 右键菜单弹簧展开 |

---

## 三、使用示例

```go
// 1. 直接给任意组件传入系统三种预设动画之一
tagbar.New(sel, items, tagbar.PopupMotion(popup.DropPreset))
popover.New(btn.Element, open, body, popover.PopupMotion(popup.IOSPreset))
dropdown.New(sel, items, dropdown.PopupMotion(popup.LiquidPreset))
dialog.New(open, dialog.Title("提示"), dialog.PopupMotion(popup.DropPreset))

// 2. 微调系统动画参数后复用给多个组件
bounce := 0.30
customIOS := popup.IOSMorphMotion(popup.IOSMotion{
    OpenDuration:  280 * time.Millisecond,
    CloseDuration: 200 * time.Millisecond,
    Bounce:        &bounce,
    Curve:         ui.EaseOut,
})
menu.New("操作", menuItems, menu.PopupMotion(customIOS))
datepicker.New(day, datepicker.PopupMotion(customIOS))

// 3. 传入用户完全自定义的打开动画
myMotion := popup.CustomMorphMotion(popup.CustomMotion{
    OpenDuration: 220 * time.Millisecond,
    Apply: func(panel ui.Element, p float32, open bool) {
        panel.Style(
            sty.Opacity(p),
            sty.Scale(0.88+0.12*p),
            sty.Translate(0, (1-p)*14),
        )
    },
})
drawer.New(open, drawer.Title("设置"), drawer.PopupMotion(myMotion))
command.New(open, cmdItems, command.PopupMotion(myMotion))
```
