// 设置读写：保存历史、外观、布局、面板尺寸与快捷键，修改后立即生效。
package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"sync"
)

type AppSettings struct {
	HistoryRetentionDays        int      `json:"historyRetentionDays"`
	HistoryMaxItems             int      `json:"historyMaxItems"`
	IgnoredApps                 []string `json:"ignoredApps"`
	Appearance                  string   `json:"appearance"`
	DefaultAction               string   `json:"defaultAction"`
	Language                    string   `json:"appLanguage"`
	Layout                      string   `json:"historyLayoutStyle"`
	PanelPositionVertical       float64  `json:"panelPositionVertical"`
	PanelPositionHorizontal     float64  `json:"panelPositionHorizontal"`
	PanelCornerRadius           float64  `json:"panelCornerRadius"`
	PanelHorizontalWidthPercent float64  `json:"panelHorizontalWidthPercent"`
	PanelVerticalHeightPercent  float64  `json:"panelVerticalHeightPercent"`
	PanelGridWidthPercent       float64  `json:"panelGridWidthPercent"`
	PanelGridHeightPercent      float64  `json:"panelGridHeightPercent"`
	ShowPanelShortcut           string   `json:"showPanelShortcut"`
	StackShortcut               string   `json:"stackShortcut"`
	SidebarCollapsed            bool     `json:"sidebarCollapsed"`
	SidebarWidth                float64  `json:"sidebarWidth"`
}

func defaultSettings() AppSettings {
	return AppSettings{
		HistoryRetentionDays:        30,
		HistoryMaxItems:             100,
		IgnoredApps:                 []string{},
		Appearance:                  "system",
		DefaultAction:               "paste",
		Language:                    "zh-Hans",
		Layout:                      "horizontal",
		PanelPositionVertical:       100,
		PanelPositionHorizontal:     0,
		PanelCornerRadius:           16,
		PanelHorizontalWidthPercent: 90,
		PanelVerticalHeightPercent:  100,
		PanelGridWidthPercent:       80,
		PanelGridHeightPercent:      80,
		ShowPanelShortcut:           "shift+cmd+c",
		StackShortcut:               "shift+cmd+x",
		SidebarWidth:                180,
	}
}

type SettingsStore struct {
	mu   sync.Mutex
	path string
}

func NewSettingsStore(dir string) *SettingsStore {
	return &SettingsStore{path: filepath.Join(dir, "settings.json")}
}

func (s *SettingsStore) Load() AppSettings {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := os.ReadFile(s.path)
	if err != nil {
		return defaultSettings()
	}
	out := defaultSettings()
	if err := json.Unmarshal(data, &out); err != nil {
		return defaultSettings()
	}
	return normalizeSettings(out)
}

func (s *SettingsStore) Save(v AppSettings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v = normalizeSettings(v)
	data, err := json.Marshal(v, jsontext.WithIndent("  "))
	if err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o644)
}

func normalizeSettings(v AppSettings) AppSettings {
	d := defaultSettings()
	if v.HistoryRetentionDays < 1 {
		v.HistoryRetentionDays = d.HistoryRetentionDays
	}
	if v.HistoryMaxItems < 0 {
		v.HistoryMaxItems = d.HistoryMaxItems
	}
	if v.PanelCornerRadius < 0 || v.PanelCornerRadius > 48 {
		v.PanelCornerRadius = d.PanelCornerRadius
	}
	if v.PanelHorizontalWidthPercent < 40 || v.PanelHorizontalWidthPercent > 100 {
		v.PanelHorizontalWidthPercent = d.PanelHorizontalWidthPercent
	}
	if v.PanelVerticalHeightPercent < 40 || v.PanelVerticalHeightPercent > 100 {
		v.PanelVerticalHeightPercent = d.PanelVerticalHeightPercent
	}
	if v.PanelGridWidthPercent < 40 || v.PanelGridWidthPercent > 100 {
		v.PanelGridWidthPercent = d.PanelGridWidthPercent
	}
	if v.PanelGridHeightPercent < 40 || v.PanelGridHeightPercent > 100 {
		v.PanelGridHeightPercent = d.PanelGridHeightPercent
	}
	if v.PanelPositionVertical < -100 || v.PanelPositionVertical > 100 {
		v.PanelPositionVertical = d.PanelPositionVertical
	}
	if v.PanelPositionHorizontal < -100 || v.PanelPositionHorizontal > 100 {
		v.PanelPositionHorizontal = 0
	}
	if v.SidebarWidth < 44 || v.SidebarWidth > 480 {
		v.SidebarWidth = d.SidebarWidth
	}
	if v.Appearance == "" {
		v.Appearance = d.Appearance
	}
	if v.DefaultAction == "" {
		v.DefaultAction = d.DefaultAction
	}
	if v.Language == "" {
		v.Language = d.Language
	}
	if v.Layout == "" {
		v.Layout = d.Layout
	}
	// 迁移旧默认值：面板呼出曾为 shift+cmd+p / shift+cmd+v，顺序粘贴栈曾为 shift+cmd+c。
	if v.ShowPanelShortcut == "" || v.ShowPanelShortcut == "shift+cmd+p" || v.ShowPanelShortcut == "shift+cmd+v" {
		v.ShowPanelShortcut = d.ShowPanelShortcut
	}
	if v.StackShortcut == "" || v.StackShortcut == "shift+cmd+c" {
		v.StackShortcut = d.StackShortcut
	}
	if v.ShowPanelShortcut == v.StackShortcut {
		v.StackShortcut = ""
	}
	return v
}
