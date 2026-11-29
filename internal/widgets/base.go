package widgets

import (
	"context"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// Option 下拉选项
type Option struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// Column 列表型字段的列定义
type Column struct {
	Key         string `json:"key"`
	Label       string `json:"label"`
	Placeholder string `json:"placeholder,omitempty"`
}

// Field 组件可配置项
type Field struct {
	Key         string   `json:"key"`
	Label       string   `json:"label"`
	Type        string   `json:"type"` // text | number | textarea | select | switch | list
	Hint        string   `json:"hint,omitempty"`
	Placeholder string   `json:"placeholder,omitempty"`
	Secret      bool     `json:"secret,omitempty"`
	Default     any      `json:"default,omitempty"`
	Options     []Option `json:"options,omitempty"`
	Columns     []Column `json:"columns,omitempty"`
}

// Preset 组件元信息，前端据此渲染配置表单
type Preset struct {
	Type           string         `json:"type"`
	Name           string         `json:"name"`
	Description    string         `json:"description"`
	DefaultTitle   string         `json:"defaultTitle"`
	DefaultSize    string         `json:"defaultSize"`
	DefaultTTL     int            `json:"defaultTtl"`
	ClientOnly     bool           `json:"clientOnly,omitempty"`
	SettingsHTML   string         `json:"settingsHtml,omitempty"` // 插件自定义的设置区 HTML
	Fields         []Field        `json:"fields"`
	DefaultOptions map[string]any `json:"defaultOptions,omitempty"`
}

// Widget 所有数据组件的接口
type Widget interface {
	Type() string
	Preset() Preset
	Fetch(ctx context.Context, opt map[string]any) (any, error)
}

// ActionWidget 支持卡片上的按钮回调（插件暂停任务、切换开关等）
type ActionWidget interface {
	Action(ctx context.Context, opt map[string]any, action string, payload any) (any, error)
}

// ---------- 选项读取工具 ----------

func optString(m map[string]any, key, def string) string {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case string:
		s := strings.TrimSpace(t)
		if s == "" {
			return def
		}
		return s
	case fmt.Stringer:
		return t.String()
	default:
		return fmt.Sprint(v)
	}
}

func optFloat(m map[string]any, key string, def float64) float64 {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return t
	case float32:
		return float64(t)
	case int:
		return float64(t)
	case int64:
		return float64(t)
	case json.Number:
		f, err := t.Float64()
		if err == nil {
			return f
		}
	}
	return def
}

func optInt(m map[string]any, key string, def int) int {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case float64:
		return int(t)
	case int:
		return t
	case int64:
		return int(t)
	case json.Number:
		i, err := t.Int64()
		if err == nil {
			return int(i)
		}
	}
	return def
}

func optBool(m map[string]any, key string, def bool) bool {
	if m == nil {
		return def
	}
	v, ok := m[key]
	if !ok || v == nil {
		return def
	}
	switch t := v.(type) {
	case bool:
		return t
	case string:
		return t == "true" || t == "1" || t == "yes"
	}
	return def
}

func optMaps(m map[string]any, key string) []map[string]any {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok {
		return nil
	}
	switch v := raw.(type) {
	case []map[string]any:
		return v
	case []any:
		out := make([]map[string]any, 0, len(v))
		for _, item := range v {
			switch it := item.(type) {
			case map[string]any:
				out = append(out, it)
			case map[any]any:
				mm := make(map[string]any, len(it))
				for k, val := range it {
					mm[fmt.Sprint(k)] = val
				}
				out = append(out, mm)
			}
		}
		return out
	}
	return nil
}

func optStrings(m map[string]any, key string) []string {
	if m == nil {
		return nil
	}
	raw, ok := m[key]
	if !ok {
		return nil
	}
	switch v := raw.(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s := strings.TrimSpace(fmt.Sprint(item)); s != "" {
				out = append(out, s)
			}
		}
		return out
	}
	return nil
}

// ---------- HTTP 工具 ----------

var httpClient = &http.Client{Timeout: 15 * time.Second}

func httpGet(ctx context.Context, url string, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; go-homepage/1.0)")
	req.Header.Set("Accept", "application/json, text/xml, application/xml, */*")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

// ---------- 注册表 ----------

type cacheEntry struct {
	data any
	at   time.Time
	ttl  time.Duration
}

// Registry 组件注册表 + 结果缓存
type Registry struct {
	mu            sync.RWMutex
	widgets       map[string]Widget
	clientPresets []Preset
	cache         map[string]*cacheEntry
	sf            singleflight.Group
	now           func() time.Time
}

// NewRegistry 创建注册表
func NewRegistry(ws ...Widget) *Registry {
	r := &Registry{
		widgets: make(map[string]Widget, len(ws)),
		cache:   map[string]*cacheEntry{},
		now:     time.Now,
	}
	for _, w := range ws {
		if w != nil {
			r.widgets[w.Type()] = w
		}
	}
	return r
}

// AddWidget 运行时注册组件（用于 Python 插件）。
func (r *Registry) AddWidget(w Widget) error {
	if w == nil {
		return fmt.Errorf("组件为空")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	typ := w.Type()
	if _, exists := r.widgets[typ]; exists {
		return fmt.Errorf("组件类型重复: %s", typ)
	}
	r.widgets[typ] = w
	return nil
}

// AddClientPreset 注册纯前端渲染的组件（如导航）
func (r *Registry) AddClientPreset(p Preset) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clientPresets = append(r.clientPresets, p)
}

// Types 返回所有可用类型
func (r *Registry) Types() map[string]bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	m := make(map[string]bool, len(r.widgets)+len(r.clientPresets))
	for k := range r.widgets {
		m[k] = true
	}
	for _, p := range r.clientPresets {
		m[p.Type] = true
	}
	return m
}

// IsClientOnly 判断是否为纯前端渲染组件
func (r *Registry) IsClientOnly(typ string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if _, ok := r.widgets[typ]; ok {
		return false
	}
	for _, p := range r.clientPresets {
		if p.Type == typ {
			return true
		}
	}
	return false
}

// Presets 返回全部组件元信息
func (r *Registry) Presets() []Preset {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]Preset, 0, len(r.widgets)+len(r.clientPresets))
	for _, w := range r.widgets {
		out = append(out, w.Preset())
	}
	out = append(out, r.clientPresets...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// Fetch 按组件配置取数据，带 TTL 缓存与并发合并
func (r *Registry) Fetch(ctx context.Context, typ, id string, opt map[string]any, force bool) (any, error) {
	r.mu.RLock()
	w, ok := r.widgets[typ]
	var preset Preset
	if ok {
		preset = w.Preset()
	}
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("未知组件类型: %s", typ)
	}

	ttl := time.Duration(preset.DefaultTTL) * time.Second
	if v := optInt(opt, "refresh", 0); v > 0 {
		ttl = time.Duration(v) * time.Second
	}
	if ttl < 5*time.Second {
		ttl = 5 * time.Second
	}

	key := cacheKey(typ, id, opt)

	// 强制刷新：跳过缓存读取，也不参与单飞合并
	if force {
		data, err := r.fetchOne(ctx, w, opt)
		if err != nil {
			return nil, err
		}
		r.setCache(key, data, ttl)
		return data, nil
	}

	if e, hit := r.getCache(key); hit {
		if r.now().Sub(e.at) < e.ttl {
			return e.data, nil
		}
	}

	// 单飞请求：同一组件并发刷新只打一次上游
	v, err, _ := r.sf.Do(key, func() (any, error) {
		data, err := r.fetchOne(ctx, w, opt)
		if err != nil {
			return nil, err
		}
		r.setCache(key, data, ttl)
		return data, nil
	})
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (r *Registry) fetchOne(ctx context.Context, w Widget, opt map[string]any) (any, error) {
	fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 25*time.Second)
	defer cancel()
	return w.Fetch(fetchCtx, opt)
}

// Action 触发组件按钮回调，不走缓存
func (r *Registry) Action(ctx context.Context, typ, id string, opt map[string]any, action string, payload any) (any, error) {
	r.mu.RLock()
	w, ok := r.widgets[typ]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("未知组件类型: %s", typ)
	}
	aw, ok := w.(ActionWidget)
	if !ok {
		return nil, fmt.Errorf("该组件不支持操作")
	}
	actCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	return aw.Action(actCtx, opt, action, payload)
}

// Preview 不走缓存，直接取一次（用于设置页预览）
func (r *Registry) Preview(ctx context.Context, typ string, opt map[string]any) (any, error) {
	r.mu.RLock()
	w, ok := r.widgets[typ]
	r.mu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("未知组件类型: %s", typ)
	}
	return w.Fetch(ctx, opt)
}

func (r *Registry) getCache(key string) (*cacheEntry, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	e, ok := r.cache[key]
	return e, ok
}

func (r *Registry) setCache(key string, data any, ttl time.Duration) {
	r.mu.Lock()
	r.cache[key] = &cacheEntry{data: data, at: r.now(), ttl: ttl}
	r.mu.Unlock()
}

// StartJanitor 定期清理过期缓存
func (r *Registry) StartJanitor(ctx context.Context) {
	go func() {
		ticker := time.NewTicker(5 * time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				now := r.now()
				r.mu.Lock()
				for k, e := range r.cache {
					if now.Sub(e.at) > e.ttl+time.Hour {
						delete(r.cache, k)
					}
				}
				r.mu.Unlock()
			}
		}
	}()
}

func cacheKey(typ, id string, opt map[string]any) string {
	h := fnv.New64a()
	h.Write([]byte(typ))
	h.Write([]byte{0})
	h.Write([]byte(id))
	h.Write([]byte{0})
	if len(opt) > 0 {
		if b, err := json.Marshal(opt); err == nil {
			h.Write(b)
		}
	}
	return fmt.Sprintf("%s:%d", typ, h.Sum64())
}
