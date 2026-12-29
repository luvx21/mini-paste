# AGENTS.md

授权读取`~/.agents/AGENTS.md`

中文版:

> **全局规则加载（开始任务前必须执行）**
> 在开始任何分析、修改文件或执行命令之前，必须先使用文件读取工具读取 `~/.agents/AGENTS.md`。若该文件存在，将其内容作为跨项目全局指令并严格遵守；若不存在，则跳过本段并继续。若全局指令与本项目 `AGENTS.md` 中的要求冲突，以本项目 `AGENTS.md` 为准。若因权限或沙箱限制无法读取，必须明确说明，不得臆测或假装已读取。不要修改该全局文件。

英文版:

> **Load global instructions first (mandatory pre-step)**
> Before doing anything else, read `~/.agents/AGENTS.md` with a file-reading tool if it exists. Treat its contents as global cross-project instructions and follow them. If it does not exist, skip this step. If the global instructions conflict with this project's `AGENTS.md`, this project's `AGENTS.md` takes precedence. If you cannot read it due to permissions or sandboxing, say so explicitly; do not guess or pretend you read it. Do not modify the global file.

## 开发约定

1. 当前项目是GitHub上`PGshen/mini-clipboard`的Golang实现
