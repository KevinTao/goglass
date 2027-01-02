# goglass 提交说明规范（Commit Message Convention）

本规范基于 **Conventional Commits 1.0** 并结合 `goglass` 的组件库目录结构与语义化版本（SemVer）发布流程制定，旨在让 `git log`、Changelog 与 GitHub Release 保持清晰可读、可追溯、可自动汇总。

---

## 1. 标准格式

```text
<type>(<scope>): <subject>

<body>

<footer>
```

- **Header（必填）**：`<type>(<scope>): <subject>`（或无 scope 时 `<type>: <subject>`），单行不超过 **72–100 字符**，末尾**不加句号**。
- **Body（建议填写，复杂提交必填）**：与 Header 空一行，说明**改动内容、设计动机与关键取舍**，推荐按模块分组列出要点。
- **Footer（按需填写）**：声明破坏性变更（`BREAKING CHANGE:`）或关联 Issue/PR（如 `Closes #123`）。

---

## 2. Type 词表

| Type | 适用场景 | 版本影响（SemVer） |
| --- | --- | --- |
| `feat` | 新增组件、新公开 API、新交互/动效能力、新 Gallery 展示页 | Minor（`v0.x.0`） |
| `fix` | 修复渲染、布局、交互、响应式、无障碍或内存泄漏等缺陷 | Patch（`v0.x.y`） |
| `perf` | 纯性能优化（减少重绘、降低离屏采样/模糊面积、减少分配） | Patch |
| `refactor` | 不改变外部行为的内部结构重构、提取 `internal/*` 公共逻辑 | 无 / Patch |
| `style` | 仅代码格式、注释对齐、gofmt 等不影响逻辑的改动 | 无 |
| `test` | 仅新增或调整测试（单元测试、渲染矩阵、生命周期/响应式测试） | 无 |
| `docs` | 文档、README（中/英/日）、规范（`COMPONENT_GUIDE.md`）与截图更新 | 无 |
| `chore` | 依赖升级（`go.mod`/`vendor`）、CI、构建脚本、发版杂项 | 无 |
| `revert` | 回滚既有提交（Header 写 `revert: <原提交 Header>`，Body 注明原 Commit SHA） | 视原提交而定 |

---

## 3. Scope 约定（贴合 goglass 目录结构）

Scope 使用**全小写短名**，优先对应真实包目录名；涉及多个包时用英文逗号 `,` 分隔（不超过 4 个；超过 4 个组件时用 `components` 概括）：

- **单个组件**：`button`、`listbox`、`popup`、`contextmenu`、`datepicker`、`tagbar`、`photocard`、`sfsymbol`、`pulsoicon` 等（对应 `components/<name>`）。
- **多个组件**：`callout,popup,button,badge` 或大范围统一时用 `components`。
- **基础能力层**：`theme`、`liquid`、`motion`、`transition`、`feedback`、`curve`、`typography`、`icon`。
- **内部共享层**：`callout`、`face`、`optics`、`lifted`、`follow`、`glow`、`light`、`morph`（对应 `internal/<name>`）。
- **示例与文档**：`gallery`、`surface`、`docs`、`deps`。

---

## 4. Subject（标题）编写规则

1. **祈使句动词开头**（英文推荐全小写动词原形：`add`、`fix`、`upgrade`、`unify`、`pass`、`animate`、`prune`、`sync`、`refactor`；如团队统一使用中文也保持动宾短语一致）。
2. **描述“做了什么用户可感知的变化”**，而非“改了哪个文件”。
3. **禁止含糊表述**：禁止 `update code`、`fix bug`、`misc changes`、`wip`、`修改` 等无信息量标题。
4. 涉及破坏性变更时，可在 `type(scope)` 后加 `!`，例如 `feat(listbox)!: ...`，并在 Footer 写明 `BREAKING CHANGE:` 与迁移步骤。

---

## 5. Body（正文）编写模板

改动超过 2 个文件或包含设计决策时，必须编写分层 Body，覆盖 **What（做了什么）+ Why（为什么）+ Verification（关键边界/测试）**：

```text
<type>(<scope>): <简明扼要的标题>

- <模块/主题 A>:
  - 说明具体改动与根因/意图。
  - 说明对无障碍（ReduceMotion / ReduceTransparency）、性能或兼容性的保障。

- <模块/主题 B>:
  - 说明新增或更新的 Gallery 演示与回归测试。
```

---

## 6. 正反例对照

### ✅ 推荐示例

**新特性（多模块）**
```text
feat(listbox,gallery): add iOS-style 2D spring reflow, enter/exit, and window-resize grid animations

- iOS-style 2D FLIP grid layout engine (components/listbox/layout_anim.go):
  - Replace rigid row-by-column slot rebuilds with a stable-keyed virtualized 2D absolute grid so cells smoothly spring across (x, y, width) on insert, delete, filter, and column-count changes.
  - Keep idle same-column width drags 1:1 (Jump) while keeping in-flight column-change springs uninterrupted during continuous window resizing.
  - Respect Animated(false) and ReduceMotion preferences.

- Gallery & regression tests:
  - Add interactive + Insert, − Remove, and Cols: Auto/2/3 controls to Gallery Listbox page.
  - Add layout_anim_test.go verifying mid-flight trajectories, ghost cleanup, and zero reactivity diagnostics.
```

**缺陷修复（明确根因）**
```text
fix(callout,popup,button,badge): animate initially open overlays and pass variant ink color to icons

- Fix internal/callout.Animate and components/popup.animatePopup to immediately drive open springs when visible.Peek() is already true on mount.
- Pass Button's active variant ink color (b.ink) and Badge's variant text color to icon.MountOptions.Color so native SF Symbols match button/badge foreground ink in dark and colored variants.
- Add regression tests with Untracked/OwnedWrites/StaticEffects diagnostics.
```

**纯文档 / 纯测试**
```text
docs: sync PopupMotion real-morph behavior, TagBar PopupMotion, and README doc index
test(button): move dialog surface test to button_test to avoid test import cycle
```

### ❌ 不推荐示例

- `fix: fix bug`（缺少 scope，未说明修了什么问题）
- `update listbox.go and gallery.go`（缺少 type，只列文件名无语义）
- `feat(button,card,tabs,sidebar,dropdown,menu,input,badge): stuff`（scope 过多，应合并为 `components`；标题含糊）

---

## 7. 提交前自检清单

1. **原子性**：一次提交聚焦一个逻辑主题，不混入无关调试代码或临时构建产物。
2. **测试与静态检查**：受影响包执行 `go test -count=1 ./...` 与 `go vet ./...` 全部通过。
3. **响应式诊断**：涉及 UI/Signal 改动时确认 `tt.Untracked()`、`tt.OwnedWrites()`、`tt.StaticEffects()` 均为空。
4. **文档同步**：新增公开组件或变更公开 API 时同步更新 `README.md`、`README.zh-CN.md`、`README.ja.md` 及 `examples/gallery`。

---

## 8. 启用仓库内置 Git 模板与校验 Hook

仓库已内置提交模板 [.gitmessage](../.gitmessage) 与校验脚本 [.githooks/commit-msg](../.githooks/commit-msg)，克隆后执行一次即可生效：

```bash
git config --local commit.template .gitmessage
git config --local core.hooksPath .githooks
```
