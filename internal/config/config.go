package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var accentRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

// 自定义字体族只允许常见字体名字符，避免把任意 CSS 写进样式变量
var fontFamilyRe = regexp.MustCompile(`^[\p{Han}A-Za-z0-9 ,._'"+-]{1,120}$`)

// 组件尺寸
const (
	SizeSmall  = "small"
	SizeMedium = "medium"
	SizeLarge  = "large"
	SizeFull   = "full"
)

// SearchEngine 搜索引擎
type SearchEngine struct {
	Name string `yaml:"name" json:"name"`
	Key  string `yaml:"key" json:"key"`
	URL  string `yaml:"url" json:"url"`
}

// Search 搜索配置
type Search struct {
	Engine  string         `yaml:"engine" json:"engine"`
	Engines []SearchEngine `yaml:"engines" json:"engines"`
}

// Widget 单个组件
type Widget struct {
	ID      string         `yaml:"id" json:"id"`
	Type    string         `yaml:"type" json:"type"`
	Title   string         `yaml:"title" json:"title"`
	Size    string         `yaml:"size" json:"size"`
	X       int            `yaml:"x,omitempty" json:"x,omitempty"` // 窗口列坐标（0 起）
	Y       int            `yaml:"y,omitempty" json:"y,omitempty"` // 窗口行坐标（0 起）
	W       int            `yaml:"w,omitempty" json:"w,omitempty"` // 窗口列跨度
	H       int            `yaml:"h,omitempty" json:"h,omitempty"` // 窗口行跨度
	Options map[string]any `yaml:"options,omitempty" json:"options,omitempty"`
}

// Config 全局配置
type Config struct {
	Title      string   `yaml:"title" json:"title"`
	Subtitle   string   `yaml:"subtitle" json:"subtitle"`
	Theme      string   `yaml:"theme" json:"theme"` // auto | dark | light
	Accent     string   `yaml:"accent" json:"accent"`
	Font       string   `yaml:"font" json:"font"`             // sans | serif | kai | mono | rounded | custom
	FontCustom string   `yaml:"fontCustom" json:"fontCustom"` // 自定义 font-family 栈
	FontSize   int      `yaml:"fontSize" json:"fontSize"`     // 基础字号 12~18
	Motion     string   `yaml:"motion" json:"motion"`         // full | subtle | off，界面动效
	Skin       string   `yaml:"skin" json:"skin"`             // zcode | vercel | linear | github | catppuccin | nord
	Columns    int      `yaml:"columns" json:"columns"`
	Search     Search   `yaml:"search" json:"search"`
	Widgets    []Widget `yaml:"widgets" json:"widgets"`
}

// Default 返回一份开箱可用的默认配置
func Default() *Config {
	return &Config{
		Title:    "我的主页",
		Subtitle: "欢迎回来",
		Theme:    "auto",
		Accent:   "",
		Font:     "sans",
		FontSize: 14,
		Motion:   "full",
		Skin:     "zcode",
		Columns:  4,
		Search: Search{
			Engine: "bing",
			Engines: []SearchEngine{
				{Name: "必应", Key: "bing", URL: "https://www.bing.com/search?q={q}"},
				{Name: "百度", Key: "baidu", URL: "https://www.baidu.com/s?wd={q}"},
				{Name: "谷歌", Key: "google", URL: "https://www.google.com/search?q={q}"},
				{Name: "GitHub", Key: "github", URL: "https://github.com/search?q={q}"},
			},
		},
		Widgets: []Widget{
			{
				ID: "bookmarks", Type: "bookmarks", Title: "常用导航", Size: SizeLarge,
				Options: map[string]any{
					"links": []any{
						map[string]any{"group": "开发", "title": "GitHub", "url": "https://github.com"},
						map[string]any{"group": "开发", "title": "Go", "url": "https://go.dev"},
						map[string]any{"group": "开发", "title": "Docker Hub", "url": "https://hub.docker.com"},
						map[string]any{"group": "工具", "title": "知乎", "url": "https://www.zhihu.com"},
						map[string]any{"group": "工具", "title": "Bilibili", "url": "https://www.bilibili.com"},
						map[string]any{"group": "工具", "title": "YouTube", "url": "https://www.youtube.com"},
					},
				},
			},
			{
				ID: "weather", Type: "weather", Title: "天气", Size: SizeMedium,
				Options: map[string]any{
					"latitude": 26.64, "longitude": 118.17, "location": "南平", "unit": "celsius",
				},
			},
			{
				ID: "system", Type: "system", Title: "本机状态", Size: SizeMedium,
				Options: map[string]any{"path": "/", "refresh": 10},
			},
			{
				ID: "rss", Type: "rss", Title: "资讯", Size: SizeLarge,
				Options: map[string]any{
					"url":     "https://sspai.com/feed",
					"limit":   6,
					"refresh": 600,
				},
			},
			{
				ID: "httpcheck", Type: "httpcheck", Title: "服务状态", Size: SizeMedium,
				Options: map[string]any{
					"urls": []any{
						map[string]any{"name": "GitHub", "url": "https://github.com"},
						map[string]any{"name": "Bilibili", "url": "https://www.bilibili.com"},
					},
					"refresh": 60,
				},
			},
			{
				ID: "ipinfo", Type: "ipinfo", Title: "网络信息", Size: SizeSmall,
				Options: map[string]any{"refresh": 3600},
			},
		},
	}
}

// Load 读取配置；文件不存在时写入默认配置
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := Default()
			if err := cfg.Save(path); err != nil {
				return nil, fmt.Errorf("写入默认配置失败: %w", err)
			}
			return cfg, nil
		}
		return nil, fmt.Errorf("读取配置失败: %w", err)
	}
	cfg := &Config{}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("解析配置 %s 失败: %w", path, err)
	}
	cfg.Normalize()
	return cfg, nil
}

// Save 原子写入配置文件
func (c *Config) Save(path string) error {
	c.Normalize()
	data, err := yaml.Marshal(c)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, append([]byte("# go-homepage 配置文件，修改后重启或保存即可生效\n"), data...), 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Normalize 补全缺省值、校验字段合法性
func (c *Config) Normalize() {
	if c.Title == "" {
		c.Title = "我的主页"
	}
	if c.Theme != "dark" && c.Theme != "light" {
		c.Theme = "auto"
	}
	// 空字符串表示跟随主题品牌色（ZCode 的单色品牌：深色白 / 浅色黑）
	if c.Accent != "" && !accentRe.MatchString(c.Accent) {
		c.Accent = ""
	}
	switch c.Font {
	case "sans", "serif", "kai", "mono", "rounded", "custom":
	default:
		c.Font = "sans"
	}
	c.FontCustom = strings.TrimSpace(c.FontCustom)
	if c.Font == "custom" && !fontFamilyRe.MatchString(c.FontCustom) {
		c.Font = "sans"
		c.FontCustom = ""
	}
	if c.FontSize == 0 {
		c.FontSize = 14
	}
	if c.FontSize < 12 {
		c.FontSize = 12
	}
	if c.FontSize > 18 {
		c.FontSize = 18
	}
	switch c.Motion {
	case "full", "subtle", "off":
	default:
		c.Motion = "full"
	}
	if c.Columns < 1 {
		c.Columns = 4
	}
	if c.Columns > 8 {
		c.Columns = 8
	}
	if len(c.Search.Engines) == 0 {
		c.Search = Default().Search
	}
	if c.Search.Engine == "" && len(c.Search.Engines) > 0 {
		c.Search.Engine = c.Search.Engines[0].Key
	}
	seen := map[string]bool{}
	for i := range c.Widgets {
		w := &c.Widgets[i]
		if w.ID == "" {
			w.ID = fmt.Sprintf("%s-%d", w.Type, i+1)
		}
		if _, dup := seen[w.ID]; dup {
			w.ID = fmt.Sprintf("%s-%d", w.ID, i+1)
		}
		seen[w.ID] = true
		if w.Title == "" {
			w.Title = w.Type
		}
		switch w.Size {
		case SizeSmall, SizeMedium, SizeLarge, SizeFull:
		default:
			w.Size = SizeMedium
		}
		if w.Options == nil {
			w.Options = map[string]any{}
		}
	}
}

// Validate 使用已知类型集合校验组件
func (c *Config) Validate(knownTypes map[string]bool) error {
	if len(c.Widgets) == 0 {
		return nil
	}
	for _, w := range c.Widgets {
		if !knownTypes[w.Type] {
			return fmt.Errorf("未知的组件类型: %q", w.Type)
		}
	}
	return nil
}

// Find 按 ID 查找组件
func (c *Config) Find(id string) (Widget, bool) {
	for _, w := range c.Widgets {
		if w.ID == id {
			return w, true
		}
	}
	return Widget{}, false
}

// WidgetTypeLabel 返回组件类型的中文说明（用于列表展示）
func WidgetTypeLabel(t string) string {
	return strings.TrimSpace(t)
}
