// 设置读写：保存历史、外观、布局、面板尺寸与快捷键，修改后立即生效。
package config

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"os"
	"path/filepath"
	"sync"
)

// 面板宽高占屏幕工作区的百分比范围。
const (
	PanelSizeMinPercent = 20
	PanelSizeMaxPercent = 100
)

type AppSettings struct {
	HistoryRetentionDays         int      `json:"historyRetentionDays"`
	HistoryMaxItems              int      `json:"historyMaxItems"`
	IgnoredApps                  []string `json:"ignoredApps"`
	Appearance                   string   `json:"appearance"`
	DefaultAction                string   `json:"defaultAction"`
	Language                     string   `json:"appLanguage"`
	Layout                       string   `json:"historyLayoutStyle"`
	PanelPositionVertical        float64  `json:"panelPositionVertical"`
	PanelPositionHorizontal      float64  `json:"panelPositionHorizontal"`
	PanelCornerRadius            float64  `json:"panelCornerRadius"`
	PanelHorizontalWidthPercent  float64  `json:"panelHorizontalWidthPercent"`
	PanelHorizontalHeightPercent float64  `json:"panelHorizontalHeightPercent"`
	PanelVerticalWidthPercent    float64  `json:"panelVerticalWidthPercent"`
	PanelVerticalHeightPercent   float64  `json:"panelVerticalHeightPercent"`
	PanelGridWidthPercent        float64  `json:"panelGridWidthPercent"`
	PanelGridHeightPercent       float64  `json:"panelGridHeightPercent"`
	ShowPanelShortcut            string   `json:"showPanelShortcut"`
	StackShortcut                string   `json:"stackShortcut"`
	SidebarCollapsed             bool     `json:"sidebarCollapsed"`
	SidebarWidth                 float64  `json:"sidebarWidth"`
}

func defaultSettings() AppSettings {
	return AppSettings{
		HistoryRetentionDays:         30,
		HistoryMaxItems:              100,
		IgnoredApps:                  []string{},
		Appearance:                   "system",
		DefaultAction:                "paste",
		Language:                     "zh-Hans",
		Layout:                       "horizontal",
		PanelPositionVertical:        100,
		PanelPositionHorizontal:      0,
		PanelCornerRadius:            16,
		PanelHorizontalWidthPercent:  100,
		PanelHorizontalHeightPercent: 40,
		PanelVerticalWidthPercent:    40,
		PanelVerticalHeightPercent:   100,
		PanelGridWidthPercent:        70,
		PanelGridHeightPercent:       70,
		ShowPanelShortcut:            "shift+cmd+c",
		StackShortcut:                "shift+cmd+x",
		SidebarWidth:                 180,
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
	v.PanelCornerRadius = checkRange(v.PanelCornerRadius, 0, 48, d.PanelCornerRadius)
	v.PanelHorizontalWidthPercent = checkRange(v.PanelHorizontalWidthPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelHorizontalWidthPercent)
	v.PanelHorizontalHeightPercent = checkRange(v.PanelHorizontalHeightPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelHorizontalHeightPercent)
	v.PanelVerticalWidthPercent = checkRange(v.PanelVerticalWidthPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelVerticalWidthPercent)
	v.PanelVerticalHeightPercent = checkRange(v.PanelVerticalHeightPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelVerticalHeightPercent)
	v.PanelGridWidthPercent = checkRange(v.PanelGridWidthPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelGridWidthPercent)
	v.PanelGridHeightPercent = checkRange(v.PanelGridHeightPercent, PanelSizeMinPercent, PanelSizeMaxPercent, d.PanelGridHeightPercent)
	v.PanelPositionVertical = checkRange(v.PanelPositionVertical, -100, 100, d.PanelPositionVertical)
	v.PanelPositionHorizontal = checkRange(v.PanelPositionHorizontal, -100, 100, d.PanelPositionHorizontal)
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

// checkRange 保留范围内的数值，越界时回退到默认值。
func checkRange(v, lo, hi, def float64) float64 {
	if v < lo || v > hi {
		return def
	}
	return v
}
