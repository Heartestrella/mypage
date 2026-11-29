package widgets

import "testing"

func TestWeatherDesc(t *testing.T) {
	cases := []struct {
		code int
		desc string
	}{
		{0, "晴"},
		{3, "阴"},
		{61, "小雨"},
		{95, "雷暴"},
		{999, "未知"},
	}
	for _, c := range cases {
		desc, icon := weatherDesc(c.code)
		if desc != c.desc {
			t.Errorf("weatherDesc(%d) desc = %q, want %q", c.code, desc, c.desc)
		}
		if icon == "" {
			t.Errorf("weatherDesc(%d) icon is empty", c.code)
		}
	}
}

func TestCacheKeyChangesWithOptions(t *testing.T) {
	a := cacheKey("custom", "w1", map[string]any{"url": "https://a"})
	b := cacheKey("custom", "w1", map[string]any{"url": "https://b"})
	if a == b {
		t.Fatal("不同配置应产生不同缓存 key")
	}
	if a != cacheKey("custom", "w1", map[string]any{"url": "https://a"}) {
		t.Fatal("相同配置应产生相同缓存 key")
	}
}
