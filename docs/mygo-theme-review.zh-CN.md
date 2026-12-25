# GoGlass 响应式主题审查与修复清单

本次复核使用 MyGo [`v1.0.0-beta.16`](https://github.com/egoist/mygo/releases/tag/v1.0.0-beta.16)，通过 `GOWORK=off` 隔离本地联合开发工作区。49 个组件包均已迁移。48 个使用 `theme.Track`，Toolbar 使用 `theme.TrackUI`，Form 同时使用两者。组件和内部包的生产代码不再调用 `theme.Resolve(c)`、`face.ApplyPane` 或 `face.FocusInset`。

**版本进展**　已接入 [#4278](https://github.com/egoist/mygo/pull/4278) 和 [#4279](https://github.com/egoist/mygo/pull/4279)。自定义令牌随 MyGo 主题副本继承，交互式 Glass 在原元素上更新。另两项接口尚未进入 beta.16，保留局部主题探针和 Button 私有行失效处理。详见[上游问题跟踪](mygo-upstream-issues.zh-CN.md)。

下表的“可独立修复”指仅改 GoGlass 即可完成。“有条件”表示需要调用方提供主题来源，或需限定支持场景。

## 1. 作用域和扩展令牌

| 问题 | 当前状态及证据 | 可独立修复 | 建议 |
|---|---|---|---|
| 固定浅色子树随窗口变暗 | 试点已通过。窗口变暗后，主题读取和绘制保持浅色，挂载一次 | 是，现有探针覆盖该场景 | 保留隔离测试，增加嵌套和浮层用例 |
| 动态局部主题与布局不同步 | 部分修复。切换后首帧颜色已变，宽度仍为 40，下一帧才到 120 | 有条件 | 让局部主题和布局绑定订阅同一个显式信号。任意祖先自动继承需要元素级主题读取 |
| Lens 首帧 Tint | 试点已通过。探针移到按钮之前，局部切换首帧的 SurfaceTint 与绘制外观一致 | 是 | 保留首帧断言。此结果不代表布局也同步更新 |
| 单个自定义主题失活后令牌丢失 | 已修复。`Theme.UI` 给自定义主题附加私有 `ThemeKey[Theme]`，`FromUI(p.Theme())` 直接读取。失活副本、强调色及偏好设置派生副本均保留原令牌 | 依赖 #4278，已接入 | 保留 [TestFromUIDerivedThemes](../theme/theme_test.go) 和 Card 像素检查 |
| 失活时两个相似主题串用令牌 | 已修复。同一作用域在失活时切换，仅改变扩展令牌，圆角依次为 3、6、默认值、3，重新激活仍为 3 | 依赖 #4278，已接入 | [TestInactiveScopeReplacesTokens](../theme/theme_test.go) 同时验证直接绘制、探针读取及挂载次数 |
| 默认主题误用其他主题的令牌 | 已修复。默认明暗主题无须扩展表，键不存在时按 `u.Dark` 回退 | 是 | 保留同类型不同键隔离测试 |
| 探针节点与全局查找开销 | 全局弱指针注册表、清理回调、原主题缓存和字段匹配均已移除。两类 reader 共用探针逻辑 | 部分 | 等待 #4277 后再移除主树和浮层探针 |

对应实现见 [theme.go](../theme/theme.go#L303)、[Button 的创建顺序](../components/button/button.go#L519) 和 [Lens 材质更新](../components/button/button.go#L838)。

## 2. 组件、测试和迁移遗漏

| 问题 | 当前状态 | 可独立修复 | 建议 |
|---|---|---|---|
| Resolve 屏蔽响应式依赖 | 已修复窗口级订阅，另有 Snapshot 用于一次性读取 | 是 | 保留两者的语义边界。Resolve 无法自动定位后续运行的闭包所属局部作用域 |
| Track(nil) 崩溃 | 已修复。Track、Resolve、Snapshot 对空上下文均回退到 Light | 是 | 保留空值测试 |
| Button.CornerRadius 持有初始值 | 试点已修复绘制后的读取。SetTheme 后、绘制前仍可能读到旧值 | 部分 | 对即时读取有要求时，直接读取权威主题来源。该方法通过 Untrack 读取，不能单独建立绑定依赖 |
| Popup 保存按钮初始圆角和 Tint | 默认 Liquid Morph 已修复。进度固定在 0.45 时，切换主题后圆角从 3 变为 6，颜色也随之更新 | 是 | 保留 [默认模式回归测试](../components/popup/popup_test.go#L513) |
| iOS Morph 锚点颜色 | 已修复。[iOS 分支](../components/popup/popup.go#L802) 读取当前锚点颜色，Drop 分支保留原有订阅。进度固定在 0.45 时，切换主题后圆角与颜色均更新 | 是 | 保留 [iOS 固定进度回归测试](../components/popup/theme_switch_test.go#L67) 和 [Drop 交互测试](../components/popup/drop_morph_test.go#L14) |
| 已打开的 Popup 面板样式 | 已修复。[mountPanel](../components/popup/popup.go#L827) 与 [buildPanel](../components/popup/popup.go#L967) 动态读取主题，面板圆角、标题、描述、关闭按钮和页脚随主题更新 | 是 | [标题像素测试](../components/popup/theme_switch_test.go#L14) 覆盖 Liquid、Drop、iOS 三种模式。面板完全展开时，只改变同一明暗模式下的前景色，三个标题均从红色变为蓝色 |
| 内置 Lens / Liquid 按压动画 | Lens 保留每个控件的交互状态。Button 静态及动态皮肤、Checkbox 和 Radio 已移除 Glass 参数缓存 | 已接入 #4279 | [等值参数及中途换色对照](../internal/face/glass_integration_test.go) |
| Liquid 实际改变 Tint | 已修复。内置 Liquid 的 `UpdateMaterial` 转发给已挂载的交互实例。按压中途换色与从开始使用目标色的控件对照，中间帧和稳定帧均一致 | 依赖 #4279，已接入 | `face.GlassValue` 仅用于读取 Tint 和交互属性 |
| 自定义材质双向切换 | 已修复。Tabs、Segmented、Sidebar 恢复默认背景，Menu、Dropdown 的触发器与已打开浮层同步更新，按下时读取当前 `NoGrow` | 是 | 已加强 [Dropdown 边框对照](../components/dropdown/theme_reactive_test.go#L47) 和 [Segmented 底色与阴影对照](../components/segmented/theme_reactive_test.go#L19) |
| Form / Toolbar 局部主题间距 | 已修复。新增 `theme.TrackUI` 追踪作用域 `*ui.Theme`，`form` 与 `toolbar` 统一使用 `readUI().Space(...)` | 是 | 已合入 `TrackUIScopedSpacing` 回归测试 |
| SiteCheck 三皮肤首帧旧颜色 | 已修复。Solid、Liquid 和 Lens 在绘制时从 `p.Theme()` 取令牌，激活和失活使用同一条路径 | 是 | [首帧对照](../components/sitecheck/sitecheck_test.go#L117) |
| Button 半透明缓存、外部 Draw 和 Material | 已规避按压重绘时的覆盖。缓存失效改由[私有内容行](../components/button/button.go#L917) 发出。换肤时的材质覆盖另见第 5 节 | 是 | [三项回归](../components/button/theme_reactive_test.go#L91) 验证禁用态清除模糊、保留外部绘制回调以及四种按钮按压后保留材质。私有行若增加绘制回调，须同步调整失效方式 |
| 构建期主题快照 | 49 个组件包已完成迁移 | 是 | 在同一作用域对照 306 组切换后的稳定帧 |
| Gallery 亮暗切换重建展示子树 | 已修复。[根部 ui.Themed](../examples/gallery/gallery.go#L574) 订阅当前外观，Auto 跟随窗口，Glitter 始终使用深色。只有皮肤和背景类型变化会重建整片展示内容 | 是 | 外观选项改变仅局部刷新选择按钮，保留页面和滚动容器。见[焦点、输入和滚动测试](../examples/gallery/appearance_test.go#L16) |
| 示例文字、图片和着色器颜色 | 普通样式使用 `sty.Palette` 和 [LightDark 色对](../examples/gallery/appearance.go)，绘制时读取当前主题。PhotoCard 可用 `DarkImage` 切换照片，Lens 和 Morph 在生成着色器参数前解析主题色 | 是 | [照片与覆盖层](../components/photocard/photocard_test.go#L474) 和 [软件着色器](../liquid/liquid_test.go#L769) 已通过 |
| 文档仍展示旧构造方式 | 已更新 [theme 包注释](../theme/theme.go#L16)，使用原生 DSL | 是 | 示例适用于窗口主题，嵌套作用域另行说明 |

## 3. 仍需保留的两项处理

- **MG-01，[#4277](https://github.com/egoist/mygo/pull/4277)**　`Track` 和 `TrackUI` 仍通过主树与浮层探针同步局部主题。换肤首帧布局可能滞后，严格同步场景可显式传递同一信号。`ThemeKey` 只解决令牌继承。待 `Element.Theme()` 发布后再迁移绑定并移除探针。
- **MG-04，[#4281](https://github.com/egoist/mygo/pull/4281)**　`Repaint()` 可能复用半透明组的缓存。[Button.repaintSurface](../components/button/button.go#L917) 继续在默认无材质且私有行有效时调用 `b.contentRow.Draw(nil)`，保留业务方的绘制回调和材质。待 `InvalidateContent()` 发布后再替换。

## 4. 验收与复现

在 GoGlass 根目录运行以下命令。完整验证时设置 `CGO_ENABLED=0`，使用发布模块。已有本地 vendor 时先以 `GOWORK=off go mod vendor` 刷新。两组 Gallery 矩阵共用 `GOGLASS_RENDER_MATRIX=1`，无需使用临时源码覆盖。

```sh
export CGO_ENABLED=0
GOWORK=off go vet -mod=readonly -buildvcs=false ./...
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=readonly -buildvcs=false -count=1 -timeout=20m ./...
# 已刷新 vendor 时，独立复验原地换肤
GOWORK=off GOGLASS_RENDER_MATRIX=1 go test -mod=vendor -buildvcs=false -count=1 -timeout=15m -run '^TestGalleryThemeSwitchMatrix$' ./examples/gallery
```

| 验收项 | 结果与范围 |
|---|---|
| 全量回归 | beta.16 发布模块下 66 个包通过，`internal/glow` 和 `internal/itemstate` 无测试文件。`go vet ./...`、`go mod verify` 和 `go mod tidy -diff` 通过 |
| 专项验证 | `theme`、`internal/face`、`components/popup`、`examples/gallery` 的主题、材质和交互专项用例通过 `-race` 检查（`CGO_ENABLED=1`）。MyGo 的两项 ThemeKey 和两项 Glass 上游回归也通过 |
| [页面渲染矩阵](../examples/gallery/gallery_test.go#L19) | 51 页 × 3 皮肤 × 2 外观，306/306 通过。检查页面说明、滚动前后渲染和异常信号写入 |
| [页面内容原地换肤矩阵](../examples/gallery/appearance_test.go#L85) | 51 页 × 3 皮肤 × 2 种变更，发布模块和本地 `vendor` 两轮各 306/306 通过。浅色切深色及深色切自定义深色。直接挂载 `app.pageContent`，检查外层挂载次数和稳定帧，未覆盖页头、左侧导航及完整滚动容器 |
| 早期迁移视觉基线 | beta.14 阶段额外对比 306 组相同页面、皮肤、外观的截图。超阈值像素数为 0。改造前截图仅用于本地复核 |
| 早期回归测试有效性 | beta.14 阶段临时撤回对应修复后，Dropdown、Segmented、SiteCheck 的正式测试均能报告原问题。撤回补丁后，四种按钮材质和三个控件的等值 Glass 动画测试也均能报告回归 |

页面内容换肤对照使用 MyGo Tester，检查 900 × 780 可见区域，关闭过渡动画。RGB 任一通道相差超过 12 即计为差异。该结果仅覆盖 CPU 渲染稳定帧。首帧、交互过程和软件着色器另有专项测试，未做真实 GPU 设备验收。

## 5. 全面复核待办

以下保留早期问题的复现数据及已落地的专项验证。

### P1 · 裁剪容器内的主题探针失效

- [x] **先修 Gallery 导航。** 在 [sidebarRail](../examples/gallery/navigation.go#L67) 的 `ScrollView` 内增加普通内容列，用 `sty.Width(196)` 和 `sty.Shrink(0)` 保持原宽度，让 Sidebar 与它的探针位于同一非裁剪父容器中。
- [x] **再处理组件库通用场景。** [Track](../theme/theme.go#L319) 和 [TrackUI](../theme/theme.go#L324) 在保留主树首帧探针的同时，补充零绘制 `ui.Overlay` 兜底探针（自动继承 `l.from` 的 `ui.Themed` 作用域并随 `Owner` 清理），在 `Overflow(Clip)` 与 `ScrollView` 深滚动（1020px）下均不再被裁剪；已补入 [ClippedAndDeepScrollTrack](../theme/theme_test.go#L359) 回归测试。

| 完整窗口复现方式 | 原实现 | 临时导航补丁 |
|---|---|---|
| `app.view`，960 × 680，Grid，关闭过渡动画。51 页 × 3 皮肤，分别从浅色、深色独立启动，切到相反模式，与目标模式直接启动的稳定帧比较 | 浅转深 153/153、深转浅 153/153 有差异，均集中在左栏 | 306/306 通过 |
| Photo 背景，手动选择及 Auto 跟随系统，3 皮肤 × 3 个滚动位置（0、380、1020）。分别比较导航区和内容区 | 18/18 左栏有差异 | 18/18 通过 |

**通用方案验收**　让主题观察与可见控件共享绘制生命周期。覆盖裁剪、深滚动、滚出后换肤再滚回、固定局部主题隔离和响应式局部主题切换。检查颜色、间距、滚动位置和命中行为。仅把探针扩大到 1×1 仍有 12/18 组失败。改为 Fill 并关闭命中后，独立长内容深滚动用例仍失败。现有浮层探针覆盖这些滚动与裁剪场景。

### P2 · 自定义 Lens 换肤时重置交互动画

- [x] 新增 [liquid.PreserveInteraction](../liquid/liquid.go#L283) 并在 `button`、`dropdown`、`menu`、`sidebar`、`tabs`、`segmented`、`checkbox`、`radio` 的 `LiquidWith` 路径统一复用每个交互表面专属的交互对象，换肤时只更新材质参数不重置按压/悬停动画。

按压或悬停 32 ms 后切换主题，继续绘制两帧，与同时序、不换肤的对照比较。观察交互对象身份和动画进度，稳定帧截图无法检出中途跳变。

| 复现场景 | 切换前 | 切换后 | 未换肤对照 |
|---|---:|---:|---:|
| Gallery Button、Dropdown、Sidebar 工厂及自定义 Menu 按压 | 0.399 | 0.070 | 0.705 |
| 自定义 Checkbox、Radio 悬停 | 0.562 | 0.131 | 0.821 |

**验收**　六个组件均应延续原动画，松开或移出后正常恢复。内置 `button.Lens(true)` 和每个按钮仅初始化一次 `WithInteraction()` 的临时对照均通过。GoGlass Lens 与 MyGo Glass 各自管理交互状态。

### P2 · Button 换肤时覆盖调用方材质

- [x] 已修复 [paintSolid 的模糊材质更新](../components/button/button.go#L743)：仅在 `ControlBlur` 实际变化时更新默认模糊材质（初始或保持为 0 时不再调用 `el.Material(nil)`），保留 `b.contentRow.Draw(nil)` 缓存失效方案，已补入 [TestCallerMaterialPreservedWhenBlurUnchanged](../components/button/theme_reactive_test.go#L148)。

**修复与验收**　明确组件默认模糊材质与外部材质的优先级，避免在模糊参数未变时重复调用 `el.Material(b.surface.restore)`。补测模糊保持为零、非零值不变、零与非零互切，以及 `ReplaceSurface` 接管和恢复。保留[私有行的 `b.contentRow.Draw(nil)`](../components/button/button.go#L922) 及有效性检查，避免改回 `el.Material(nil)` 清除外部材质。复测按压、禁用和加载态的缓存失效及外部 Draw 回调。

### P3 · Gauge 重复读取未绑定信号

- [x] [Gauge 展示页](../examples/gallery/gallery.go#L5037) 已改用 `ui.DynamicOn` 回调参数 `halo` 计算 `gauge.LightBloomWidth(float32(halo / 100))`，彻底消除未绑定读取。

### 正式矩阵的像素差异与交互回归

- [x] [TestGalleryThemeSwitchMatrix](../examples/gallery/appearance_test.go#L92) 保留原阈值 12、挂载次数和信号写入检查。beta.16 初次运行时，Overview 和 Site Checks 的 `14:02` 时间分隔符出现 12–14 个差异像素，Photo Card 的时长区域也出现差异。诊断时间及照片右下角元数据使用等宽数字并关闭上下文替换。
- [x] 使用升级前工作区与 beta.14 复现了 Drop Morph 展开后偏移 0.88 DIP、最小窗口底部触发器被裁剪以及拖动位移不足。按钮由 Morph 接管时暂停悬停放大，Gallery 窄屏为两行换行控件留出高度，卡片及把手共享 4 DIP 跟随上限。沿用原有 `TestDropMorphInteraction`、`TestCardPullClick` 和 `TestCardPullPressAndDrag` 断言。

### 修复时应保留的交互行为

三种皮肤共 21 组操作通过，覆盖外观按钮键盘焦点、搜索框插入点、折叠项开合、菜单到抽屉及确认框的层级与 Escape 行为、传输浮层展开动画及关闭、按下后换肤再松开、导航滚动位置。另有 15 组展开状态视觉对照通过，比较时排除了已知异常的左栏。后续应同时验证交互结果和动画连续性。
