package widgets

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"sync"
	"time"
)

// HTTPCheck 站点可用性监控
type HTTPCheck struct{}

// CheckResult 单个站点检测结果
type CheckResult struct {
	Name      string `json:"name"`
	URL       string `json:"url"`
	OK        bool   `json:"ok"`
	Status    int    `json:"status"`
	LatencyMs int64  `json:"latencyMs"`
	Error     string `json:"error,omitempty"`
}

// HTTPCheckData 返回给前端的数据
type HTTPCheckData struct {
	Results   []CheckResult `json:"results"`
	UpdatedAt int64         `json:"updatedAt"`
}

func (HTTPCheck) Type() string { return "httpcheck" }

func (HTTPCheck) Preset() Preset {
	return Preset{
		Type:         "httpcheck",
		Name:         "服务监控",
		Description:  "批量检测网站 / 接口可用性与响应时间",
		DefaultTitle: "服务状态",
		DefaultSize:  "medium",
		DefaultTTL:   60,
		Fields: []Field{
			{Key: "urls", Label: "监控列表", Type: "list", Columns: []Column{
				{Key: "name", Label: "名称", Placeholder: "GitHub"},
				{Key: "url", Label: "地址", Placeholder: "https://github.com"},
			}},
			{Key: "timeout", Label: "超时（秒）", Type: "number", Default: 8},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 60},
		},
		DefaultOptions: map[string]any{"timeout": 8, "refresh": 60},
	}
}

func (HTTPCheck) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	urls := optMaps(opt, "urls")
	if len(urls) == 0 {
		return nil, fmt.Errorf("未配置监控地址")
	}
	if len(urls) > 30 {
		urls = urls[:30]
	}
	timeout := time.Duration(optInt(opt, "timeout", 8)) * time.Second
	if timeout < time.Second {
		timeout = 8 * time.Second
	}

	client := &http.Client{Timeout: timeout}
	defer client.CloseIdleConnections()

	results := make([]CheckResult, len(urls))
	var wg sync.WaitGroup
	for i, u := range urls {
		name := optString(u, "name", "")
		rawURL := optString(u, "url", "")
		if rawURL == "" {
			results[i] = CheckResult{Name: name, URL: rawURL, Error: "地址为空"}
			continue
		}
		if name == "" {
			name = rawURL
		}
		wg.Add(1)
		go func(i int, name, rawURL string) {
			defer wg.Done()
			results[i] = checkURL(ctx, client, name, rawURL)
		}(i, name, rawURL)
	}
	wg.Wait()

	sort.SliceStable(results, func(i, j int) bool { return results[i].Name < results[j].Name })
	return &HTTPCheckData{Results: results, UpdatedAt: time.Now().Unix()}, nil
}

func checkURL(ctx context.Context, client *http.Client, name, rawURL string) CheckResult {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return CheckResult{Name: name, URL: rawURL, Error: err.Error()}
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; go-homepage/1.0)")
	start := time.Now()
	resp, err := client.Do(req)
	latency := time.Since(start).Milliseconds()
	if err != nil {
		return CheckResult{Name: name, URL: rawURL, OK: false, LatencyMs: latency, Error: shortenErr(err)}
	}
	defer resp.Body.Close()
	// 只取响应头，不读 body
	return CheckResult{
		Name:      name,
		URL:       rawURL,
		OK:        resp.StatusCode >= 200 && resp.StatusCode < 400,
		Status:    resp.StatusCode,
		LatencyMs: latency,
	}
}

func shortenErr(err error) string {
	s := err.Error()
	if len(s) > 80 {
		s = s[:80] + "…"
	}
	return s
}
