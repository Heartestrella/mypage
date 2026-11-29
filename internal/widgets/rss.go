package widgets

import (
	"context"
	"encoding/xml"
	"fmt"
	"html"
	"regexp"
	"strings"
	"time"
)

// RSS 订阅阅读器（RSS 2.0 / Atom）
type RSS struct{}

// RSSItem 单条文章
type RSSItem struct {
	Title   string `json:"title"`
	Link    string `json:"link"`
	Date    string `json:"date"`
	PubAt   int64  `json:"pubAt"`
	Summary string `json:"summary"`
}

// RSSData 返回给前端的数据
type RSSData struct {
	Items     []RSSItem `json:"items"`
	FeedTitle string    `json:"feedTitle"`
	UpdatedAt int64     `json:"updatedAt"`
}

func (RSS) Type() string { return "rss" }

func (RSS) Preset() Preset {
	return Preset{
		Type:         "rss",
		Name:         "RSS 订阅",
		Description:  "读取 RSS / Atom 源，展示最新文章",
		DefaultTitle: "资讯",
		DefaultSize:  "large",
		DefaultTTL:   600,
		Fields: []Field{
			{Key: "url", Label: "Feed 地址", Type: "text", Placeholder: "https://rsshub.app/..."},
			{Key: "limit", Label: "显示条数", Type: "number", Default: 8},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 600},
		},
		DefaultOptions: map[string]any{"limit": 8, "refresh": 600},
	}
}

func (RSS) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	url := optString(opt, "url", "")
	if url == "" {
		return nil, fmt.Errorf("未配置 Feed 地址")
	}
	limit := optInt(opt, "limit", 8)
	if limit <= 0 {
		limit = 8
	}
	if limit > 50 {
		limit = 50
	}

	body, err := httpGet(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("抓取订阅失败: %w", err)
	}

	items, feedTitle, err := parseFeed(body)
	if err != nil {
		return nil, err
	}
	if len(items) > limit {
		items = items[:limit]
	}
	return &RSSData{Items: items, FeedTitle: feedTitle, UpdatedAt: time.Now().Unix()}, nil
}

// ---------- 解析 ----------

type rssDoc struct {
	Channel struct {
		Title string    `xml:"title"`
		Items []rssItem `xml:"item"`
	} `xml:"channel"`
}

type rssItem struct {
	Title       string `xml:"title"`
	Link        string `xml:"link"`
	Description string `xml:"description"`
	PubDate     string `xml:"pubDate"`
}

type atomDoc struct {
	Title string `xml:"title"`
	Entry []struct {
		Title string `xml:"title"`
		Links []struct {
			Rel  string `xml:"rel,attr"`
			Href string `xml:"href,attr"`
		} `xml:"link"`
		Updated string `xml:"updated"`
		Publish string `xml:"published"`
		Summary string `xml:"summary"`
		Content string `xml:"content"`
	} `xml:"entry"`
}

func parseFeed(data []byte) ([]RSSItem, string, error) {
	trimmed := strings.TrimSpace(string(data))
	if trimmed == "" {
		return nil, "", fmt.Errorf("订阅源为空")
	}
	if strings.Contains(trimmed[:min(len(trimmed), 512)], "<feed") {
		var doc atomDoc
		if err := xml.Unmarshal(data, &doc); err != nil {
			return nil, "", fmt.Errorf("解析 Atom 失败: %w", err)
		}
		items := make([]RSSItem, 0, len(doc.Entry))
		for _, e := range doc.Entry {
			link := ""
			for _, l := range e.Links {
				if l.Rel == "" || l.Rel == "alternate" {
					link = l.Href
					break
				}
			}
			date := e.Updated
			if date == "" {
				date = e.Publish
			}
			summary := e.Summary
			if summary == "" {
				summary = e.Content
			}
			items = append(items, RSSItem{
				Title:   cleanText(e.Title),
				Link:    strings.TrimSpace(link),
				Date:    date,
				PubAt:   parseTime(date),
				Summary: truncate(cleanText(summary), 160),
			})
		}
		if len(items) == 0 && strings.TrimSpace(doc.Title) == "" {
			return nil, "", fmt.Errorf("无法识别的订阅格式")
		}
		return items, cleanText(doc.Title), nil
	}

	var doc rssDoc
	if err := xml.Unmarshal(data, &doc); err != nil {
		return nil, "", fmt.Errorf("解析 RSS 失败: %w", err)
	}
	items := make([]RSSItem, 0, len(doc.Channel.Items))
	for _, it := range doc.Channel.Items {
		items = append(items, RSSItem{
			Title:   cleanText(it.Title),
			Link:    strings.TrimSpace(it.Link),
			Date:    it.PubDate,
			PubAt:   parseTime(it.PubDate),
			Summary: truncate(cleanText(it.Description), 160),
		})
	}
	if len(items) == 0 && strings.TrimSpace(doc.Channel.Title) == "" {
		return nil, "", fmt.Errorf("无法识别的订阅格式")
	}
	return items, cleanText(doc.Channel.Title), nil
}

var (
	tagRe       = regexp.MustCompile(`<[^>]*>`)
	spaceRe     = regexp.MustCompile(`\s+`)
	timeLayouts = []string{
		time.RFC1123Z, time.RFC1123, time.RFC822Z, time.RFC822,
		time.RFC3339, "2006-01-02T15:04:05Z0700", "2006-01-02T15:04:05",
		"2006-01-02 15:04:05", "2006-01-02",
	}
)

func cleanText(s string) string {
	s = tagRe.ReplaceAllString(s, " ")
	s = html.UnescapeString(s)
	s = spaceRe.ReplaceAllString(s, " ")
	return strings.TrimSpace(s)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

func parseTime(s string) int64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	for _, layout := range timeLayouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.Unix()
		}
	}
	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
