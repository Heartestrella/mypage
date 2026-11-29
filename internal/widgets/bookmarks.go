package widgets

// All 返回全部需要后端取数的组件实例
func All() []Widget {
	return []Widget{
		Weather{},
		System{},
		Docker{},
		RSS{},
		IPInfo{},
		HTTPCheck{},
		Custom{},
		Chart{},
	}
}

// ClientPresets 返回纯前端渲染的组件元信息
func ClientPresets() []Preset {
	return []Preset{bookmarksPreset()}
}

func bookmarksPreset() Preset {
	return Preset{
		Type:         "bookmarks",
		Name:         "导航书签",
		Description:  "按分组展示常用网站，图标可用 Emoji 或图片链接",
		DefaultTitle: "常用导航",
		DefaultSize:  "large",
		DefaultTTL:   0,
		ClientOnly:   true,
		Fields: []Field{
			{Key: "links", Label: "链接列表", Type: "list", Columns: []Column{
				{Key: "group", Label: "分组", Placeholder: "开发"},
				{Key: "title", Label: "名称", Placeholder: "GitHub"},
				{Key: "url", Label: "地址", Placeholder: "https://github.com"},
				{Key: "icon", Label: "图标", Placeholder: "🐙"},
			}},
			{Key: "columns", Label: "每行列数", Type: "number", Default: 3},
		},
		DefaultOptions: map[string]any{
			"columns": 3,
			"links": []any{
				map[string]any{"group": "开发", "title": "GitHub", "url": "https://github.com", "icon": "🐙"},
				map[string]any{"group": "开发", "title": "Go", "url": "https://go.dev", "icon": "🦫"},
				map[string]any{"group": "工具", "title": "Bilibili", "url": "https://www.bilibili.com", "icon": "📺"},
			},
		},
	}
}
