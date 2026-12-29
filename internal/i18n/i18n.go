// 本地化：中文界面文案。
package i18n

import (
	"fmt"

	"mini-paste/internal/platform"
)

var zhStrings = map[string]string{
	"menu.panel":                      "面板",
	"menu.settings":                   "设置",
	"menu.quit":                       "退出",
	"settings.title":                  "设置",
	"settings.unit.days":              "天",
	"settings.unit.items":             "条",
	"settings.unit.percent":           "%",
	"settings.unit.px":                "px",
	"settings.mark.top":               "上",
	"settings.mark.center":            "居中",
	"settings.mark.bottom":            "下",
	"settings.mark.left":              "左",
	"settings.mark.right":             "右",
	"settings.section.general":        "通用",
	"settings.section.general.hint":   "历史保留与默认行为",
	"settings.accessibility":          "辅助功能权限",
	"settings.permission.granted":     "已开启",
	"settings.permission.denied":      "未开启",
	"settings.permission.enable":      "去开启",
	"settings.section.panel.hint":     "面板位置、尺寸与圆角",
	"settings.section.shortcuts.hint": "自定义全局快捷键",
	"settings.section.ref.hint":       "应用支持的全部快捷键",
	"settings.section.about":          "关于",
	"settings.about.summary":          "轻量剪贴板历史工具",
	"settings.about.repo":             "项目主页",
	"settings.about.repoLabel":        "github.com/luvx21/mini-paste",
	"settings.about.stack":            "技术栈",
	"settings.about.stackValue":       "Golang · MyGo",
	"settings.retentionDays":          "保留天数",
	"settings.maxItems":               "保留条数",
	"settings.appearance":             "外观",
	"settings.defaultAction":          "默认动作",
	"settings.historyLayout":          "历史布局",
	"settings.panelPosition":          "面板位置",
	"settings.panel.cornerRadius":     "面板圆角",
	"settings.panel.width":            "面板宽度",
	"settings.panel.height":           "面板高度",
	"settings.panel.length":           "面板长度",
	"settings.panelPosition.vert":     "垂直位置",
	"settings.panelPosition.hori":     "水平位置",
	"shortcuts.title":                 "快捷键",
	"shortcuts.ref":                   "快捷键速查",
	"shortcuts.ref.global":            "全局",
	"shortcuts.ref.panel":             "面板内",
	"shortcuts.unset":                 "未设置",
	"shortcuts.showPanel":             "呼出面板",
	"shortcuts.openSettings":          "打开设置",
	"shortcuts.panel":                 "面板",
	"shortcuts.stack":                 "顺序粘贴栈",
	"shortcuts.quickPaste":            "快速粘贴",
	"shortcuts.pastePlain":            "纯文本粘贴",
	"shortcuts.directPaste":           "直接粘贴",
	"shortcuts.defaultAction":         "默认动作",
	"shortcuts.search":                "搜索",
	"shortcuts.preview":               "快速预览",
	"shortcuts.close":                 "关闭面板",
	"shortcuts.delete":                "删除所选",
	"shortcuts.move":                  "切换选择",
	"appearance.system":               "跟随系统",
	"appearance.light":                "浅色",
	"appearance.dark":                 "深色",
	"defaultAction.copy":              "复制到剪贴板",
	"defaultAction.paste":             "直接粘贴",
	"layout.horizontal":               "横向列表",
	"layout.grid":                     "网格布局",
	"layout.vertical":                 "纵向列表",
	"toast.copied":                    "已复制到剪贴板",
	"toast.copiedPlain":               "已复制为纯文本",
	"toast.deleted":                   "已删除",
	"toast.addedToBoard":              "已添加到分组",
	"toast.removedFromFavorites":      "已取消收藏",
	"toast.pasted":                    "已粘贴",
	"toast.stackOn":                   "已开启顺序粘贴栈",
	"toast.stackOff":                  "已退出顺序粘贴栈",
	"toast.accessibility":             "请在「%s」中勾选本应用",
	"panel.search":                    "搜索",
	"panel.newBoard":                  "新增分组",
	"panel.pin":                       "钉住面板",
	"panel.unpin":                     "取消钉住",
	"panel.collapse":                  "折叠侧栏",
	"panel.expand":                    "展开侧栏",
	"panel.collapsedHint":             "右键更多操作",
	"panel.layout":                    "切换布局",
	"panel.selection.mode":            "多选",
	"panel.name":                      "名称",
	"panel.cancel":                    "取消",
	"panel.add":                       "添加",
	"panel.clear":                     "清除",
	"panel.rename":                    "重命名",
	"panel.deleteBoard":               "删除分组",
	"panel.editName":                  "编辑名称…",
	"panel.renameBoard":               "编辑分组名称",
	"panel.changeColor":               "修改分组颜色",
	"panel.renameCardHint":            "修改卡片显示名称",
	"panel.colorHint":                 "选择预设颜色或输入色值",
	"panel.color.hexPlaceholder":      "颜色名称或 #RRGGBB",
	"panel.selection.count":           "已选 %d 项",
	"panel.selection.plain":           "复制为纯文本",
	"panel.selection.rich":            "复制为图文",
	"panel.selection.direct":          "直接粘贴",
	"panel.selection.delete":          "删除所选",
	"panel.selection.board":           "加入分组",
	"panel.selection.clear":           "清空选择",
	"timeline.rename.save":            "保存",
	"timeline.rename.cancel":          "取消",
	"timeline.count.chars":            "字符",
	"timeline.addToFavorites":         "收藏",
	"timeline.removeFromFavorites":    "取消收藏",
	"timeline.help.copy":              "复制到剪贴板",
	"timeline.help.directPaste":       "直接粘贴",
	"timeline.help.pastePlain":        "以纯文本复制",
	"timeline.help.delete":            "删除",
	"timeline.help.addToBoard":        "添加至分组",
	"preview.title":                   "预览",
	"preview.edit":                    "编辑文本",
	"alert.accessibility.title":       "需要辅助权限",
	"alert.accessibility.message":     "请在系统设置的%s中勾选本应用，以使用直接粘贴。",
	"alert.accessibility.open":        "打开设置",
	"alert.cancel":                    "取消",
	"alert.deleteTitle":               "确定删除所选项？",
	"alert.deleteMessage":             "这将删除 %d 项，操作不可撤销。",
	"alert.delete":                    "删除",
}

func L(key string, args ...any) string {
	v, ok := zhStrings[key]
	if !ok || v == "" {
		return key
	}
	if len(args) > 0 {
		return fmt.Sprintf(v, args...)
	}
	return v
}

// accessibilitySettingFor 返回不同 macOS 版本下系统设置项的名称标签与路径。
func accessibilitySettingFor(major, minor int) (label, path string) {
	switch {
	case major > 27 || (major == 27 && minor >= 3):
		return "系统与 App 保护覆盖", "系统与 App 保护覆盖"
	case major >= 27:
		return "设备控制和数据访问权限", "隐私与安全性 → 设备控制和数据访问"
	default:
		return "辅助功能权限", "隐私与安全性 → 辅助功能"
	}
}

// AccessibilityL 返回按当前系统版本适配的权限文案。
func AccessibilityL(key string) string {
	label, path := accessibilitySettingFor(platform.MacOSVersion())
	switch key {
	case "settings.accessibility":
		return label
	case "toast.accessibility", "alert.accessibility.message":
		return fmt.Sprintf(L(key), path)
	default:
		return L(key)
	}
}
