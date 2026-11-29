package widgets

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// Custom 通用 API 组件：任意 JSON 接口 + 字段提取
type Custom struct{}

// CustomValue 提取出的字段
type CustomValue struct {
	Label string `json:"label"`
	Value string `json:"value"`
	Unit  string `json:"unit,omitempty"`
}

// CustomData 返回给前端的数据
type CustomData struct {
	Values    []CustomValue `json:"values"`
	Status    int           `json:"status"`
	LatencyMs int64         `json:"latencyMs"`
	UpdatedAt int64         `json:"updatedAt"`
}

func (Custom) Type() string { return "custom" }

func (Custom) Preset() Preset {
	return Preset{
		Type:         "custom",
		Name:         "自定义 API",
		Description:  "请求任意 JSON 接口，用 GJSON 路径提取字段",
		DefaultTitle: "自定义数据",
		DefaultSize:  "medium",
		DefaultTTL:   60,
		Fields: []Field{
			{Key: "url", Label: "接口地址", Type: "text", Placeholder: "https://api.github.com/repos/go-gitea/gitea"},
			{Key: "method", Label: "请求方法", Type: "select", Default: "GET", Options: []Option{
				{Value: "GET", Label: "GET"}, {Value: "POST", Label: "POST"},
			}},
			{Key: "headers", Label: "请求头（JSON）", Type: "textarea", Hint: `例如 {"Authorization":"Bearer xxx"}`, Placeholder: `{"Authorization":"Bearer xxx"}`},
			{Key: "body", Label: "请求体（可选）", Type: "textarea"},
			{Key: "fields", Label: "提取字段", Type: "list", Hint: "路径示例：data.list.0.name，数组长度用 #", Columns: []Column{
				{Key: "label", Label: "显示名", Placeholder: "Stars"},
				{Key: "path", Label: "GJSON 路径", Placeholder: "stargazers_count"},
				{Key: "unit", Label: "单位", Placeholder: "★"},
			}},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 60},
		},
		DefaultOptions: map[string]any{"method": "GET", "refresh": 60},
	}
}

func (Custom) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	rawURL := optString(opt, "url", "")
	if rawURL == "" {
		return nil, fmt.Errorf("未配置接口地址")
	}
	method := strings.ToUpper(optString(opt, "method", "GET"))
	if method != http.MethodPost {
		method = http.MethodGet
	}

	var body io.Reader
	if b := optString(opt, "body", ""); b != "" {
		body = strings.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "go-homepage/1.0")
	req.Header.Set("Accept", "application/json")
	if h := optString(opt, "headers", ""); h != "" {
		if !gjson.Valid(h) {
			return nil, fmt.Errorf("请求头不是合法 JSON")
		}
		gjson.Parse(h).ForEach(func(key, value gjson.Result) bool {
			req.Header.Set(key.String(), value.String())
			return true
		})
	}

	start := time.Now()
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}
	defer resp.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return nil, fmt.Errorf("读取响应失败: %w", err)
	}
	latency := time.Since(start).Milliseconds()

	data := &CustomData{Status: resp.StatusCode, LatencyMs: latency, UpdatedAt: time.Now().Unix()}
	for _, f := range optMaps(opt, "fields") {
		path := optString(f, "path", "")
		if path == "" {
			continue
		}
		res := gjson.GetBytes(raw, path)
		if !res.Exists() {
			continue
		}
		val := res.String()
		if res.Type == gjson.Number {
			if n := res.Float(); n == float64(int64(n)) {
				val = fmt.Sprintf("%d", int64(n))
			} else {
				val = fmt.Sprintf("%.2f", n)
			}
		}
		data.Values = append(data.Values, CustomValue{
			Label: optString(f, "label", path),
			Value: val,
			Unit:  optString(f, "unit", ""),
		})
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("接口返回 HTTP %d", resp.StatusCode)
	}
	return data, nil
}
