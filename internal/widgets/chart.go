package widgets

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/tidwall/gjson"
)

// Chart 通用图表组件：请求任意 JSON 接口，把数组映射成多序列折线 / 面积 / 柱状图。
type Chart struct{}

// ChartSeries 一条曲线的数据
type ChartSeries struct {
	Name   string    `json:"name"`
	Color  string    `json:"color,omitempty"`
	Values []float64 `json:"values"`
}

// ChartData 返回给前端的数据
type ChartData struct {
	Kind      string        `json:"kind"`
	Unit      string        `json:"unit,omitempty"`
	Labels    []string      `json:"labels,omitempty"`
	Series    []ChartSeries `json:"series"`
	Max       float64       `json:"max"`
	Min       float64       `json:"min"`
	Points    int           `json:"points"`
	Status    int           `json:"status"`
	LatencyMs int64         `json:"latencyMs"`
	UpdatedAt int64         `json:"updatedAt"`
}

func (Chart) Type() string { return "chart" }

func (Chart) Preset() Preset {
	return Preset{
		Type:         "chart",
		Name:         "图表 API",
		Description:  "请求任意 JSON 接口，把数组映射成多序列图表",
		DefaultTitle: "趋势",
		DefaultSize:  "medium",
		DefaultTTL:   60,
		Fields: []Field{
			{Key: "url", Label: "接口地址", Type: "text", Placeholder: "https://api.open-meteo.com/v1/forecast?latitude=26.64&longitude=118.17&hourly=temperature_2m"},
			{Key: "method", Label: "请求方法", Type: "select", Default: "GET", Options: []Option{
				{Value: "GET", Label: "GET"}, {Value: "POST", Label: "POST"},
			}},
			{Key: "headers", Label: "请求头（JSON）", Type: "textarea", Hint: `例如 {"Authorization":"Bearer xxx"}`, Placeholder: `{"Authorization":"Bearer xxx"}`},
			{Key: "body", Label: "请求体（可选）", Type: "textarea"},
			{Key: "series", Label: "数据序列", Type: "list", Hint: "path 指向数字数组；Prometheus 的 [时间, 值] 数组也支持，留空表示整个响应就是数组", Columns: []Column{
				{Key: "name", Label: "名称", Placeholder: "CPU"},
				{Key: "path", Label: "GJSON 路径", Placeholder: "data.values"},
				{Key: "color", Label: "颜色", Placeholder: "#4099ff"},
			}},
			{Key: "labelsPath", Label: "X 轴标签路径（可选）", Type: "text", Hint: "例如 hourly.time，留空则只显示点数", Placeholder: "hourly.time"},
			{Key: "kind", Label: "图表类型", Type: "select", Default: "area", Options: []Option{
				{Value: "area", Label: "面积图"}, {Value: "line", Label: "折线图"}, {Value: "bar", Label: "柱状图"},
			}},
			{Key: "unit", Label: "数值单位", Type: "text", Placeholder: "°C"},
			{Key: "max", Label: "Y 轴最大值（0 为自动）", Type: "number", Default: 0},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 60},
		},
		DefaultOptions: map[string]any{"method": "GET", "kind": "area", "refresh": 60},
	}
}

func (Chart) Fetch(ctx context.Context, opt map[string]any) (any, error) {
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
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("接口返回 HTTP %d", resp.StatusCode)
	}
	if !gjson.ValidBytes(raw) {
		return nil, fmt.Errorf("响应不是合法 JSON")
	}

	root := gjson.ParseBytes(raw)
	data := &ChartData{
		Kind:      optString(opt, "kind", "area"),
		Unit:      optString(opt, "unit", ""),
		Status:    resp.StatusCode,
		LatencyMs: latency,
		UpdatedAt: time.Now().Unix(),
	}
	if data.Kind != "line" && data.Kind != "bar" {
		data.Kind = "area"
	}

	for _, s := range optMaps(opt, "series") {
		path := optString(s, "path", "")
		var res gjson.Result
		if path == "" || path == "." {
			res = root
		} else {
			res = gjson.GetBytes(raw, path)
		}
		values := chartValues(res)
		if len(values) == 0 {
			continue
		}
		name := optString(s, "name", path)
		if name == "" {
			name = fmt.Sprintf("系列 %d", len(data.Series)+1)
		}
		data.Series = append(data.Series, ChartSeries{
			Name:   name,
			Color:  optString(s, "color", ""),
			Values: values,
		})
	}
	if len(data.Series) == 0 {
		return nil, fmt.Errorf("没有取到数字数组，请检查序列的 GJSON 路径")
	}

	// 多条序列按最短长度对齐，避免前端画半截
	points := len(data.Series[0].Values)
	for _, s := range data.Series[1:] {
		if len(s.Values) < points {
			points = len(s.Values)
		}
	}
	for i := range data.Series {
		data.Series[i].Values = data.Series[i].Values[:points]
	}
	data.Points = points

	if lp := optString(opt, "labelsPath", ""); lp != "" {
		labels := chartLabels(gjson.GetBytes(raw, lp))
		if len(labels) > points {
			labels = labels[:points]
		}
		data.Labels = labels
	}

	minV := 0.0
	for _, s := range data.Series {
		for _, v := range s.Values {
			if v < minV {
				minV = v
			}
		}
	}
	data.Max = optFloat(opt, "max", 0)
	data.Min = minV
	return data, nil
}

// chartValues 从 GJSON 结果里提取数字数组。支持纯数字数组、字符串数字、
// Prometheus 的 [timestamp, "value"] 二元组，以及 {value: n} 对象数组。
func chartValues(res gjson.Result) []float64 {
	out := make([]float64, 0, 32)
	if !res.Exists() {
		return out
	}
	if res.IsArray() {
		res.ForEach(func(_, item gjson.Result) bool {
			if v, ok := chartNumber(item); ok {
				out = append(out, v)
			}
			return true
		})
		return out
	}
	if res.IsObject() {
		if inner := res.Get("values"); inner.IsArray() {
			return chartValues(inner)
		}
	}
	if v, ok := chartNumber(res); ok {
		out = append(out, v)
	}
	return out
}

func chartNumber(res gjson.Result) (float64, bool) {
	switch {
	case res.Type == gjson.Number:
		return res.Float(), true
	case res.Type == gjson.String:
		f, err := strconv.ParseFloat(strings.TrimSpace(res.String()), 64)
		return f, err == nil
	case res.IsArray():
		arr := res.Array()
		if len(arr) >= 2 {
			return chartNumber(arr[1])
		}
	case res.IsObject():
		for _, key := range []string{"value", "v", "y"} {
			if v := res.Get(key); v.Exists() {
				return chartNumber(v)
			}
		}
	}
	return 0, false
}

func chartLabels(res gjson.Result) []string {
	out := make([]string, 0, 32)
	if !res.Exists() || !res.IsArray() {
		return out
	}
	res.ForEach(func(_, item gjson.Result) bool {
		switch item.Type {
		case gjson.String:
			out = append(out, item.String())
		case gjson.Number:
			n := item.Int()
			if n > 1_000_000_000 {
				out = append(out, time.Unix(n, 0).Format("15:04"))
			} else {
				out = append(out, item.String())
			}
		default:
			out = append(out, item.String())
		}
		return true
	})
	return out
}
