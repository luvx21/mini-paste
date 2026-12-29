// 数据模型：剪贴条目、看板、搜索过滤条件与应用状态枚举。
package model

import "time"

type ClipType string

const (
	TypeText  ClipType = "text"
	TypeLink  ClipType = "link"
	TypeImage ClipType = "image"
	TypeFile  ClipType = "file"
	TypeColor ClipType = "color"
)

// ClipItem 是一条剪贴历史。ContentRef 为大内容落盘路径或链接/文件的地址。
type ClipItem struct {
	ID         string            `json:"id"`
	Type       ClipType          `json:"type"`
	Name       string            `json:"name"`
	ContentRef string            `json:"contentRef,omitempty"`
	Text       string            `json:"text,omitempty"`
	SourceApp  string            `json:"sourceApp"`
	CopiedAt   time.Time         `json:"copiedAt"`
	Metadata   map[string]string `json:"metadata,omitempty"`
	Tags       []string          `json:"tags,omitempty"`
	IsPinned   bool              `json:"isPinned"`
}

type Pinboard struct {
	ID    string  `json:"id"`
	Name  string  `json:"name"`
	Color *string `json:"color,omitempty"`
	Order int     `json:"order"`
}

type SearchFilters struct {
	Types      []ClipType `json:"types,omitempty"`
	SourceApps []string   `json:"sourceApps,omitempty"`
}

type Snapshot struct {
	Items             []ClipItem          `json:"items"`
	Pinboards         []Pinboard          `json:"pinboards"`
	BoardItems        map[string][]string `json:"boardItems"`
	HiddenFromHistory []string            `json:"hiddenFromHistory,omitempty"`
}
