package config

import "testing"

func TestNormalizeFillsDefaults(t *testing.T) {
	c := &Config{
		Widgets: []Widget{
			{Type: "weather", Size: "huge"},
			{ID: "dup", Type: "system"},
			{ID: "dup", Type: "rss", Title: "资讯"},
		},
	}
	c.Normalize()

	if c.Title != "我的主页" {
		t.Errorf("title = %q", c.Title)
	}
	if c.Theme != "auto" {
		t.Errorf("theme = %q", c.Theme)
	}
	if c.Columns != 4 {
		t.Errorf("columns = %d", c.Columns)
	}
	if len(c.Search.Engines) == 0 {
		t.Error("搜索应补全默认值")
	}
	if c.Widgets[0].Size != SizeMedium {
		t.Errorf("非法尺寸应回落为 medium, got %q", c.Widgets[0].Size)
	}
	if c.Widgets[0].ID == "" {
		t.Error("空 ID 应自动生成")
	}
	if c.Widgets[1].ID == c.Widgets[2].ID {
		t.Error("重复 ID 应被重新编号")
	}
	if c.Widgets[2].Title != "资讯" {
		t.Error("已有标题不应被覆盖")
	}
}

func TestValidateUnknownType(t *testing.T) {
	c := &Config{Widgets: []Widget{{ID: "x", Type: "nope"}}}
	c.Normalize()
	if err := c.Validate(map[string]bool{"weather": true}); err == nil {
		t.Error("未知类型应返回错误")
	}
	if err := c.Validate(map[string]bool{"nope": true}); err != nil {
		t.Errorf("已知类型不应报错: %v", err)
	}
}

func TestDefaultConfigIsValid(t *testing.T) {
	c := Default()
	c.Normalize()
	known := map[string]bool{
		"weather": true, "system": true, "docker": true, "rss": true,
		"ipinfo": true, "httpcheck": true, "custom": true, "bookmarks": true,
	}
	if err := c.Validate(known); err != nil {
		t.Fatalf("默认配置应合法: %v", err)
	}
	if len(c.Widgets) == 0 {
		t.Error("默认配置应包含示例组件")
	}
}

func TestNormalizeFont(t *testing.T) {
	c := &Config{Font: "custom", FontCustom: `url(https://evil.example/font.css)`, FontSize: 99}
	c.Normalize()
	if c.Font != "sans" || c.FontCustom != "" {
		t.Errorf("非法字体栈应回落为 sans, got font=%q custom=%q", c.Font, c.FontCustom)
	}
	if c.FontSize != 18 {
		t.Errorf("字号应被夹到 18, got %d", c.FontSize)
	}

	c = &Config{Font: "custom", FontCustom: `"LXGW WenKai", "Noto Serif SC", serif`, FontSize: 16}
	c.Normalize()
	if c.Font != "custom" || c.FontCustom == "" || c.FontSize != 16 {
		t.Errorf("合法自定义字体应保留, got %q %q %d", c.Font, c.FontCustom, c.FontSize)
	}
}
