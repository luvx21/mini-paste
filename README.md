<p align="center">
  <img src="resources/icon.png" width="180" alt="Mini Paste" />
</p>

<h1 align="center">Mini Paste</h1>

<p align="center">菜单栏剪贴板历史管理工具，使用 Go + MyGo 原生界面，简体中文</p>

## 功能

- 自动收录文本、链接、图片、文件引用与颜色，重复内容去重置顶，保留富文本原样式复制
- 浮层面板支持横向、纵向、网格三种布局，以及搜索、多选、分组、收藏与重命名
- 一键复制、纯文本粘贴、直接粘贴到前台应用，支持 `⌘1…9` 快速粘贴与顺序粘贴栈
- 设置页可调整历史保留、面板位置与尺寸、自定义全局快捷键，并实时显示辅助功能权限状态

## 构建与运行

需要 Go 1.27.3 及以上。

```bash
make run      # 直接运行
make build    # 编译当前平台可执行文件
make app      # 构建桌面应用包（默认 darwin/arm64）
make install  # 构建并安装到 /Applications（macOS）
make check    # 运行测试与静态检查
```

跨平台打包用 `make app-all`，或指定平台：`make app PLATFORM=darwin/amd64`、`make app PLATFORM=linux/amd64`。

## 首次使用（macOS）

直接粘贴需要辅助功能权限。用 `make app` 生成 `build/darwin-arm64/Mini Paste.app`（Intel 机型为 `build/darwin-amd64/Mini Paste.app`）并运行，按 macOS 版本在系统设置中勾选 **Mini Paste**：27 之前为「隐私与安全性 → 辅助功能」，27.0–27.2 为「隐私与安全性 → 设备控制和数据访问」，27.3 起为「系统与 App 保护覆盖」；也可在设置页「通用」区查看权限状态并点「去开启」。

直接运行裸二进制 `./mini-paste` 时，TCC 常绑定到终端或旧二进制，重新编译后容易失效；若已勾选仍失败，移除旧条目后重新勾选当前 `.app` 并重启。

## 快捷键

| 快捷键 | 作用 |
| --- | --- |
| `⇧⌘C` | 呼出 / 隐藏面板（可在设置中修改） |
| `⌘,` | 打开设置（面板或设置窗口聚焦时） |
| `↵` | 执行默认动作 |
| `⌘↵` | 直接粘贴到前台应用 |
| `⇧↵` | 纯文本粘贴 |
| `⌘1…9` | 快速粘贴第 N 项 |
| `⇧⌘X` | 开启 / 投递顺序粘贴栈 |
| `Space` | 预览条目 |
| `Esc` | 关闭搜索或面板 |

设置页「快捷键速查」列出全部快捷键。

## 数据与文档

本地数据保存在 `~/Library/Application Support/MiniPaste/`。完整功能与实现说明见 [FEATURE.md](FEATURE.md)。
