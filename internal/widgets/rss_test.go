package widgets

import "testing"

const rssSample = `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>示例站点</title>
    <item>
      <title><![CDATA[第一篇文章]]></title>
      <link>https://example.com/1</link>
      <pubDate>Sat, 28 Nov 2026 08:00:00 +0800</pubDate>
      <description><![CDATA[<p>带 <b>HTML</b> 的摘要</p>]]></description>
    </item>
    <item>
      <title>第二篇文章</title>
      <link>https://example.com/2</link>
    </item>
  </channel>
</rss>`

const atomSample = `<?xml version="1.0" encoding="utf-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>Atom 源</title>
  <entry>
    <title>Atom 文章</title>
    <link rel="alternate" href="https://example.com/a1"/>
    <updated>2026-11-27T10:00:00Z</updated>
    <summary>摘要内容</summary>
  </entry>
</feed>`

func TestParseFeedRSS(t *testing.T) {
	items, title, err := parseFeed([]byte(rssSample))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if title != "示例站点" {
		t.Errorf("title = %q", title)
	}
	if len(items) != 2 {
		t.Fatalf("items = %d, want 2", len(items))
	}
	if items[0].Title != "第一篇文章" {
		t.Errorf("item title = %q", items[0].Title)
	}
	if items[0].Link != "https://example.com/1" {
		t.Errorf("item link = %q", items[0].Link)
	}
	if items[0].PubAt == 0 {
		t.Error("item pubAt should be parsed")
	}
	if items[0].Summary != "带 HTML 的摘要" {
		t.Errorf("summary = %q, 应去除 HTML 标签", items[0].Summary)
	}
}

func TestParseFeedAtom(t *testing.T) {
	items, title, err := parseFeed([]byte(atomSample))
	if err != nil {
		t.Fatalf("parseFeed: %v", err)
	}
	if title != "Atom 源" {
		t.Errorf("title = %q", title)
	}
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].Link != "https://example.com/a1" {
		t.Errorf("link = %q", items[0].Link)
	}
	if items[0].PubAt == 0 {
		t.Error("pubAt should be parsed")
	}
}

func TestParseFeedInvalid(t *testing.T) {
	if _, _, err := parseFeed([]byte("")); err == nil {
		t.Error("空内容应报错")
	}
	if _, _, err := parseFeed([]byte("<html>not a feed</html>")); err == nil {
		t.Error("非 Feed 内容应报错")
	}
}
