package widgets

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Python 插件：每个插件实现为一个脚本，Go 通过 stdin/stdout 交换 JSON。
// 插件可以返回 kv / chart / table / list / text / raw 视图，前端按 view 渲染。

const (
	pluginViewKV    = "kv"
	pluginViewChart = "chart"
	pluginViewTable = "table"
	pluginViewList  = "list"
	pluginViewText  = "text"
	pluginViewRaw   = "raw"
	pluginViewAudio = "audio" // 播放器：{tracks:[{name,artist,url,cover}],list}
	pluginViewHTML  = "html"  // 插件自带 HTML，仅信任本地插件

	pluginTimeout = 20 * time.Second
	pluginMaxOut  = 4 << 20
	pluginMaxErr  = 4 << 10
)

var (
	pluginNameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,40}$`)
	pluginKeyRe  = regexp.MustCompile(`^[A-Za-z0-9_-]{1,40}$`)
)

// pluginManifest 来自 plugin.json 或脚本首部的 `# PLUGIN_META: {...}`。
type pluginManifest struct {
	Name           string         `json:"name"`
	Title          string         `json:"title"`
	Description    string         `json:"description"`
	Size           string         `json:"size"`
	Refresh        int            `json:"refresh"`
	Entry          string         `json:"entry"`
	Fields         []Field        `json:"fields"`
	DefaultOptions map[string]any `json:"defaultOptions"`
	SettingsHTML   string         `json:"settingsHtml"`
}

type pluginWidget struct {
	name     string // 插件短名，如 disk
	typ      string // 注册类型，如 plugin-disk
	dir      string // 工作目录
	script   string // 相对 dir 的脚本名
	python   string // python 可执行文件
	manifest pluginManifest
}

// LoadPlugins 扫描插件目录。支持两种写法：
//  1. plugins/hello.py（可选首行 `# PLUGIN_META: {...}`）
//  2. plugins/hello/plugin.json + main.py（plugin.json 也可省略）
func LoadPlugins(root, python string) ([]Widget, []error) {
	if root == "" {
		return nil, nil
	}
	absRoot, err := filepath.Abs(root)
	if err != nil {
		return nil, []error{fmt.Errorf("插件目录路径无效: %w", err)}
	}
	entries, err := os.ReadDir(absRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, []error{fmt.Errorf("读取插件目录失败: %w", err)}
	}
	if python == "" {
		python = "python3"
	}
	if _, err := exec.LookPath(python); err != nil {
		return nil, []error{fmt.Errorf("找不到 Python 解释器 %q: %w", python, err)}
	}

	var (
		out  []Widget
		errs []error
		seen = map[string]bool{}
	)
	for _, ent := range entries {
		name := ent.Name()
		if strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") {
			continue
		}
		var w *pluginWidget
		if ent.IsDir() {
			w, err = loadPluginDir(absRoot, name, python)
		} else if strings.EqualFold(filepath.Ext(name), ".py") {
			w, err = loadPluginFile(absRoot, name, python)
		} else {
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", name, err))
			continue
		}
		if w == nil {
			continue
		}
		if seen[w.typ] {
			errs = append(errs, fmt.Errorf("%s: 插件类型 %s 重复", name, w.typ))
			continue
		}
		seen[w.typ] = true
		out = append(out, w)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Preset().Name < out[j].Preset().Name })
	return out, errs
}

func loadPluginDir(root, name, python string) (*pluginWidget, error) {
	dir := filepath.Join(root, name)
	m := pluginManifest{}
	hasManifest := false
	if raw, err := os.ReadFile(filepath.Join(dir, "plugin.json")); err == nil {
		if err := json.Unmarshal(raw, &m); err != nil {
			return nil, fmt.Errorf("plugin.json 不是合法 JSON: %w", err)
		}
		hasManifest = true
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("读取 plugin.json 失败: %w", err)
	}

	script := strings.TrimSpace(m.Entry)
	if script == "" {
		script = "main.py"
	}
	if !safeEntry(script) {
		return nil, fmt.Errorf("entry 只能指向插件目录内的 .py 文件")
	}
	if _, err := os.Stat(filepath.Join(dir, script)); err != nil {
		if script == "main.py" {
			script = "plugin.py"
			if _, err2 := os.Stat(filepath.Join(dir, script)); err2 != nil {
				return nil, fmt.Errorf("缺少 main.py")
			}
		} else {
			return nil, fmt.Errorf("入口脚本不存在: %s", script)
		}
	}
	if m.Name == "" {
		m.Name = name
	}
	if m.Title == "" {
		m.Title = name
	}
	if !hasManifest {
		// 没写 plugin.json 时，也可以把元信息写在脚本首部
		if meta, err := readScriptMeta(filepath.Join(dir, script)); err == nil && meta != nil {
			m = *meta
			if m.Name == "" {
				m.Name = name
			}
			if m.Title == "" {
				m.Title = name
			}
		}
	}
	return newPluginWidget(name, dir, script, python, m)
}

func loadPluginFile(root, file, python string) (*pluginWidget, error) {
	name := strings.TrimSuffix(file, filepath.Ext(file))
	m := pluginManifest{}
	if meta, err := readScriptMeta(filepath.Join(root, file)); err == nil && meta != nil {
		m = *meta
	} else if err != nil {
		return nil, err
	}
	if m.Name == "" {
		m.Name = name
	}
	if m.Title == "" {
		m.Title = name
	}
	return newPluginWidget(name, root, file, python, m)
}

func newPluginWidget(fallbackName, dir, script, python string, m pluginManifest) (*pluginWidget, error) {
	name := strings.ToLower(strings.TrimSpace(m.Name))
	if name == "" {
		name = strings.ToLower(fallbackName)
	}
	name = regexp.MustCompile(`[^a-z0-9-]+`).ReplaceAllString(name, "-")
	name = strings.Trim(name, "-")
	if !pluginNameRe.MatchString(name) {
		return nil, fmt.Errorf("插件 name 非法（只允许小写字母、数字和短横线）")
	}

	m.Fields = sanitizePluginFields(m.Fields)
	m.Size = normalizePluginSize(m.Size)
	if m.Refresh <= 0 {
		m.Refresh = 60
	}
	if m.Refresh < 5 {
		m.Refresh = 5
	}
	if m.Refresh > 86400 {
		m.Refresh = 86400
	}

	return &pluginWidget{
		name:     name,
		typ:      "plugin-" + name,
		dir:      dir,
		script:   script,
		python:   python,
		manifest: m,
	}, nil
}

func normalizePluginSize(s string) string {
	switch s {
	case "small", "medium", "large", "full":
		return s
	default:
		return "medium"
	}
}

func sanitizePluginFields(fields []Field) []Field {
	out := make([]Field, 0, len(fields))
	for _, f := range fields {
		if len(out) >= 24 {
			break
		}
		f.Key = strings.TrimSpace(f.Key)
		if !pluginKeyRe.MatchString(f.Key) {
			continue
		}
		switch f.Type {
		case "text", "number", "textarea", "select", "switch", "list":
		default:
			f.Type = "text"
		}
		if f.Label == "" {
			f.Label = f.Key
		}
		out = append(out, f)
	}
	return out
}

// readScriptMeta 读取脚本开头 `# PLUGIN_META: {json}` 一行。
func readScriptMeta(path string) (*pluginManifest, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	raw, err := io.ReadAll(io.LimitReader(f, 64<<10))
	if err != nil {
		return nil, err
	}
	const prefix = "# PLUGIN_META:"
	for _, line := range strings.Split(string(raw), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		m := &pluginManifest{}
		if err := json.Unmarshal([]byte(strings.TrimSpace(strings.TrimPrefix(line, prefix))), m); err != nil {
			return nil, fmt.Errorf("PLUGIN_META 不是合法 JSON: %w", err)
		}
		return m, nil
	}
	return nil, nil
}

func (p *pluginWidget) Type() string { return p.typ }

func (p *pluginWidget) Preset() Preset {
	fields := make([]Field, len(p.manifest.Fields))
	copy(fields, p.manifest.Fields)
	opts := map[string]any{}
	for _, f := range fields {
		if f.Default != nil {
			opts[f.Key] = f.Default
			if f.Key == "refresh" && optInt(opts, "refresh", 0) <= 0 {
				opts["refresh"] = p.manifest.Refresh
			}
		}
	}
	for k, v := range p.manifest.DefaultOptions {
		opts[k] = v
	}
	hasRefresh := false
	for _, f := range fields {
		if f.Key == "refresh" {
			hasRefresh = true
		}
	}
	if !hasRefresh {
		fields = append(fields, Field{Key: "refresh", Label: "刷新间隔（秒）", Type: "number", Default: p.manifest.Refresh})
	}
	if _, ok := opts["refresh"]; !ok {
		opts["refresh"] = p.manifest.Refresh
	}
	return Preset{
		Type:           p.typ,
		Name:           p.manifest.Title,
		Description:    p.manifest.Description,
		DefaultTitle:   p.manifest.Title,
		DefaultSize:    p.manifest.Size,
		DefaultTTL:     p.manifest.Refresh,
		Fields:         fields,
		DefaultOptions: opts,
		SettingsHTML:   p.manifest.SettingsHTML,
	}
}

type pluginRequest struct {
	Version int            `json:"version"`
	Plugin  string         `json:"plugin"`
	Options map[string]any `json:"options"`
}

func (p *pluginWidget) Fetch(ctx context.Context, opt map[string]any) (any, error) {
	return p.run(ctx, opt)
}

// Action 把动作塞进 options 的 __action / __payload，插件自己判断怎么处理
func (p *pluginWidget) Action(ctx context.Context, opt map[string]any, action string, payload any) (any, error) {
	merged := make(map[string]any, len(opt)+2)
	for k, v := range opt {
		merged[k] = v
	}
	merged["__action"] = action
	merged["__payload"] = payload
	return p.run(ctx, merged)
}

func (p *pluginWidget) run(ctx context.Context, opt map[string]any) (any, error) {
	req := pluginRequest{Version: 1, Plugin: p.name, Options: opt}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	runCtx, cancel := context.WithTimeout(ctx, pluginTimeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, p.python, p.script)
	cmd.Dir = p.dir
	cmd.Stdin = bytes.NewReader(body)
	stdout := &limitedBuffer{max: pluginMaxOut}
	stderr := &limitedBuffer{max: pluginMaxErr}
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.Env = append(os.Environ(),
		"HOMEPAGE_PLUGIN="+p.name,
		"PYTHONIOENCODING=utf-8",
		"PYTHONUNBUFFERED=1",
	)

	start := time.Now()
	err = cmd.Run()
	latency := time.Since(start).Milliseconds()
	if errors.Is(runCtx.Err(), context.DeadlineExceeded) {
		return nil, fmt.Errorf("插件执行超时（%s）", pluginTimeout)
	}
	if err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			msg = err.Error()
		}
		return nil, fmt.Errorf("插件执行失败: %s", truncateRunes(msg, 300))
	}

	raw := bytes.TrimSpace(stdout.Bytes())
	if len(raw) == 0 {
		return nil, fmt.Errorf("插件没有输出")
	}
	var payload any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, fmt.Errorf("插件输出不是合法 JSON: %w", err)
	}

	data, ok := payload.(map[string]any)
	if !ok {
		data = map[string]any{"view": pluginViewRaw, "data": payload}
	}
	view, _ := data["view"].(string)
	switch view {
	case pluginViewKV, pluginViewChart, pluginViewTable, pluginViewList, pluginViewText, pluginViewRaw, pluginViewAudio, pluginViewHTML:
	default:
		view = inferPluginView(data)
	}
	if view == pluginViewKV {
		if _, ok := data["values"]; !ok {
			view = pluginViewRaw
		}
	}
	data["view"] = view
	data["latencyMs"] = latency
	data["updatedAt"] = time.Now().Unix()
	return data, nil
}

func inferPluginView(data map[string]any) string {
	if _, ok := data["values"]; ok {
		return pluginViewKV
	}
	if _, ok := data["series"]; ok {
		return pluginViewChart
	}
	if _, ok := data["rows"]; ok {
		return pluginViewTable
	}
	if _, ok := data["items"]; ok {
		return pluginViewList
	}
	if _, ok := data["text"]; ok {
		return pluginViewText
	}
	return pluginViewRaw
}

func safeEntry(name string) bool {
	if name == "" || strings.ContainsAny(name, `/\`) || !strings.EqualFold(filepath.Ext(name), ".py") {
		return false
	}
	return filepath.Base(name) == name
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "…"
}

// limitedBuffer 限制插件输出，避免失控脚本把服务内存打满。
type limitedBuffer struct {
	buf bytes.Buffer
	max int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.buf.Len()+len(p) > b.max {
		room := b.max - b.buf.Len()
		if room > 0 {
			b.buf.Write(p[:room])
		}
		return room, fmt.Errorf("输出超过 %d 字节", b.max)
	}
	return b.buf.Write(p)
}

func (b *limitedBuffer) String() string { return b.buf.String() }
func (b *limitedBuffer) Bytes() []byte  { return b.buf.Bytes() }
