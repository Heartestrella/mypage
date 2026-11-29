package widgets

import (
	"context"
	"fmt"

	"github.com/tidwall/gjson"
)

// IPInfo 公网 IP 与归属地
type IPInfo struct{}

// IPData 返回给前端的数据
type IPData struct {
	IP       string `json:"ip"`
	City     string `json:"city"`
	Region   string `json:"region"`
	Country  string `json:"country"`
	ISP      string `json:"isp"`
	Timezone string `json:"timezone"`
	Source   string `json:"source"`
}

func (IPInfo) Type() string { return "ipinfo" }

func (IPInfo) Preset() Preset {
	return Preset{
		Type:         "ipinfo",
		Name:         "网络信息",
		Description:  "公网 IP、归属地与运营商",
		DefaultTitle: "网络信息",
		DefaultSize:  "small",
		DefaultTTL:   3600,
		Fields: []Field{
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 3600},
		},
		DefaultOptions: map[string]any{"refresh": 3600},
	}
}

func (IPInfo) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	// 依次尝试多个免费源，任一成功即可
	sources := []struct {
		name string
		url  string
	}{
		{"ipapi.co", "https://ipapi.co/json/"},
		{"ipwho.is", "https://ipwho.is/"},
		{"ip-api.com", "http://ip-api.com/json/?lang=zh-CN"},
	}

	var lastErr error
	for _, src := range sources {
		body, err := httpGet(ctx, src.url, nil)
		if err != nil {
			lastErr = err
			continue
		}
		if data := parseIP(src.name, body); data != nil {
			return data, nil
		}
		lastErr = fmt.Errorf("返回内容无法解析")
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("无可用数据源")
	}
	return nil, fmt.Errorf("获取公网 IP 失败: %w", lastErr)
}

func parseIP(source string, body []byte) *IPData {
	if !gjson.ValidBytes(body) {
		return nil
	}
	j := gjson.ParseBytes(body)
	if j.Get("error").Bool() && j.Get("message").String() != "" {
		return nil
	}
	data := &IPData{Source: source}
	switch source {
	case "ipapi.co":
		data.IP = j.Get("ip").String()
		data.City = j.Get("city").String()
		data.Region = j.Get("region").String()
		data.Country = j.Get("country_name").String()
		data.ISP = j.Get("org").String()
		data.Timezone = j.Get("timezone").String()
	case "ipwho.is":
		data.IP = j.Get("ip").String()
		data.City = j.Get("city").String()
		data.Region = j.Get("region").String()
		data.Country = j.Get("country").String()
		data.ISP = j.Get("connection.isp").String()
		data.Timezone = j.Get("timezone.id").String()
	case "ip-api.com":
		data.IP = j.Get("query").String()
		data.City = j.Get("city").String()
		data.Region = j.Get("regionName").String()
		data.Country = j.Get("country").String()
		data.ISP = j.Get("isp").String()
		data.Timezone = j.Get("timezone").String()
	}
	if data.IP == "" {
		return nil
	}
	return data
}
