# GoGlass 设计、路线与实验

- [完整文档 · 液态玻璃实现原理、组件设计与开发路线](liquid-glass-roadmap.zh-CN.md)
- [组件补全计划与分阶段验收](component-roadmap.zh-CN.md)
- [分步开发任务与验证记录](development-plan.zh-CN.md)

## 本地复测

从仓库根目录运行[实验程序](probe.go)，详见[环境与命令](liquid-glass-roadmap.zh-CN.md#reproduce)。

| 运行参数 | 对应实验 |
| --- | --- |
| `labels`、`preview` | [导航文字遮挡](liquid-glass-roadmap.zh-CN.md#labels) · [基线图](pressed.png) · [临时变体](underlay.png) |
| `morph` | [弹层边缘高光](liquid-glass-roadmap.zh-CN.md#morph) |
| `rows` | [表格构建](liquid-glass-roadmap.zh-CN.md#rows) · [Listbox 状态维护](liquid-glass-roadmap.zh-CN.md#listbox) |
| `concave` | [凹面采样范围](liquid-glass-roadmap.zh-CN.md#concave) |
| `uniforms` | [着色器参数分配](liquid-glass-roadmap.zh-CN.md#uniforms) |
