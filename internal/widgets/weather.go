package widgets

import (
	"context"
	"encoding/json"
	"fmt"
	"time"
)

// Weather 天气组件（Open-Meteo，无需 API Key）
type Weather struct{}

type weatherResp struct {
	Current struct {
		Time        string  `json:"time"`
		Temperature float64 `json:"temperature_2m"`
		Humidity    int     `json:"relative_humidity_2m"`
		Apparent    float64 `json:"apparent_temperature"`
		Code        int     `json:"weather_code"`
		WindSpeed   float64 `json:"wind_speed_10m"`
	} `json:"current"`
	Daily struct {
		Time []string  `json:"time"`
		Code []int     `json:"weather_code"`
		Max  []float64 `json:"temperature_2m_max"`
		Min  []float64 `json:"temperature_2m_min"`
	} `json:"daily"`
}

// WeatherData 返回给前端的数据
type WeatherData struct {
	Location  string       `json:"location"`
	Temp      float64      `json:"temp"`
	FeelsLike float64      `json:"feelsLike"`
	Humidity  int          `json:"humidity"`
	WindSpeed float64      `json:"windSpeed"`
	Code      int          `json:"code"`
	Desc      string       `json:"desc"`
	Icon      string       `json:"icon"`
	Unit      string       `json:"unit"`
	Daily     []WeatherDay `json:"daily"`
	UpdatedAt int64        `json:"updatedAt"`
}

// WeatherDay 预报
type WeatherDay struct {
	Date    string  `json:"date"`
	Weekday string  `json:"weekday"`
	Icon    string  `json:"icon"`
	Min     float64 `json:"min"`
	Max     float64 `json:"max"`
}

func (Weather) Type() string { return "weather" }

func (Weather) Preset() Preset {
	return Preset{
		Type:         "weather",
		Name:         "天气",
		Description:  "Open-Meteo 实况 + 5 日预报，免 Key",
		DefaultTitle: "天气",
		DefaultSize:  "medium",
		DefaultTTL:   900,
		Fields: []Field{
			{Key: "location", Label: "显示地名", Type: "text", Placeholder: "南平", Default: "南平"},
			{Key: "latitude", Label: "纬度", Type: "number", Placeholder: "26.64", Default: 26.64},
			{Key: "longitude", Label: "经度", Type: "number", Placeholder: "118.17", Default: 118.17},
			{Key: "unit", Label: "温度单位", Type: "select", Default: "celsius", Options: []Option{
				{Value: "celsius", Label: "摄氏度 °C"},
				{Value: "fahrenheit", Label: "华氏度 °F"},
			}},
			{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: 900},
		},
		DefaultOptions: map[string]any{"location": "南平", "latitude": 26.64, "longitude": 118.17, "unit": "celsius", "refresh": 900},
	}
}

func (Weather) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	lat := optFloat(opt, "latitude", 26.64)
	lon := optFloat(opt, "longitude", 118.17)
	unit := optString(opt, "unit", "celsius")
	location := optString(opt, "location", "本地")

	url := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%s&longitude=%s&current=temperature_2m,relative_humidity_2m,apparent_temperature,weather_code,wind_speed_10m&daily=weather_code,temperature_2m_max,temperature_2m_min&timezone=auto&forecast_days=6&temperature_unit=%s",
		fmtNumber(lat), fmtNumber(lon), unit,
	)

	body, err := httpGet(ctx, url, nil)
	if err != nil {
		return nil, fmt.Errorf("天气接口请求失败: %w", err)
	}
	var resp weatherResp
	if err := json.Unmarshal(body, &resp); err != nil {
		return nil, fmt.Errorf("天气数据解析失败: %w", err)
	}

	desc, icon := weatherDesc(resp.Current.Code)
	data := &WeatherData{
		Location:  location,
		Temp:      resp.Current.Temperature,
		FeelsLike: resp.Current.Apparent,
		Humidity:  resp.Current.Humidity,
		WindSpeed: resp.Current.WindSpeed,
		Code:      resp.Current.Code,
		Desc:      desc,
		Icon:      icon,
		Unit:      map[string]string{"celsius": "°C", "fahrenheit": "°F"}[unit],
		UpdatedAt: time.Now().Unix(),
	}
	if data.Unit == "" {
		data.Unit = "°C"
	}
	for i := range resp.Daily.Time {
		if i >= len(resp.Daily.Code) || i >= len(resp.Daily.Max) || i >= len(resp.Daily.Min) {
			break
		}
		_, icon := weatherDesc(resp.Daily.Code[i])
		data.Daily = append(data.Daily, WeatherDay{
			Date:    resp.Daily.Time[i],
			Weekday: weekdayCN(resp.Daily.Time[i], i),
			Icon:    icon,
			Min:     resp.Daily.Min[i],
			Max:     resp.Daily.Max[i],
		})
	}
	return data, nil
}

func weatherDesc(code int) (string, string) {
	switch code {
	case 0:
		return "晴", "☀\uFE0E"
	case 1:
		return "大部晴朗", "☀\uFE0E"
	case 2:
		return "局部多云", "☁\uFE0E"
	case 3:
		return "阴", "☁\uFE0E"
	case 45, 48:
		return "雾", "≡"
	case 51, 53, 55:
		return "毛毛雨", "☂\uFE0E"
	case 56, 57:
		return "冻雨", "☂\uFE0E"
	case 61:
		return "小雨", "☂\uFE0E"
	case 63:
		return "中雨", "☂\uFE0E"
	case 65:
		return "大雨", "☂\uFE0E"
	case 66, 67:
		return "冻雨", "☂\uFE0E"
	case 71, 73:
		return "小雪", "❄\uFE0E"
	case 75, 77:
		return "大雪", "❄\uFE0E"
	case 80, 81, 82:
		return "阵雨", "☂\uFE0E"
	case 85, 86:
		return "阵雪", "❄\uFE0E"
	case 95:
		return "雷暴", "⚡\uFE0E"
	case 96, 99:
		return "雷暴冰雹", "⚡\uFE0E"
	default:
		return "未知", "◌"
	}
}

func weekdayCN(dateStr string, idx int) string {
	if t, err := time.ParseInLocation("2006-01-02", dateStr, time.Local); err == nil {
		names := [...]string{"周日", "周一", "周二", "周三", "周四", "周五", "周六"}
		if idx == 0 {
			return "今天"
		}
		return names[t.Weekday()]
	}
	return dateStr
}

func fmtNumber(f float64) string {
	return fmt.Sprintf("%.4f", f)
}
