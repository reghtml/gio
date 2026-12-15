# Gio 定制版维护说明

本仓库以 Gio v0.6.0 为基础，保留原始 `gioui.org` 模块路径与上游许可证，加入 GO 助手项目使用的 Windows 兼容性调整：

- Direct3D 硬件设备或交换链初始化失败时，尝试 WARP 软件渲染。
- Windows 7 使用兼容的窗口启动方式，并避免焦点变化时系统标题栏覆盖自定义标题栏。
- 首次创建窗口时按当前显示器工作区域居中。
- Windows 的 `widget.Editor` 自带中文右键菜单，支持撤销、重做、剪切、复制、粘贴、删除和全选。只读框仅允许复制和全选，掩码框禁用菜单中的复制和剪切。
- Windows 8 及以上版本在首帧呈现前保持窗口透明，以减少启动白屏。

以上是库级行为，使用本定制版的其他 Gio 项目也会受到影响。Windows 7 的实际兼容性取决于 Go 版本、显卡驱动和系统环境，需要在目标环境测试。

## 其他项目如何使用

在项目的 `go.mod` 中保留 `gioui.org` 原有导入路径，用 `replace` 指向此仓库的版本：

```go
require gioui.org v0.6.0

replace gioui.org => github.com/reghtml/gio v0.6.0-reghtml.2
```

然后运行 `go mod download` 和 `go test ./...`。项目代码和 Gio 内部导入仍然使用 `gioui.org/...`，不要直接将导入改成 `github.com/reghtml/gio/...`；保留原模块路径可维持 Gio 内部包引用的兼容性。`replace` 需要写在实际构建项目的 `go.mod` 中。

## 本地修改与发布

在 `E:\Go\GitHub.reghtml\gio` 修改源代码、运行相关测试，再提交并推送到 `https://github.com/reghtml/gio`。发布新版本时创建新的版本标签，例如 `v0.6.0-reghtml.3`，并让需要更新的项目将 `replace` 指向新标签。不要改写已发布的版本标签，Go 模块缓存和代理可能长期保留旧内容。

Windows 7 目标需要使用支持 Windows 7 的 Go 工具链。本仓库保留 Gio 原有 `LICENSE`；具体使用和分发遵循其中的许可证。
