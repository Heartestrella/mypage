package widgets

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestLoadPluginFile(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 不可用")
	}
	dir := t.TempDir()
	script := `#!/usr/bin/env python3
# PLUGIN_META: {"name":"echo","title":"回声插件","description":"测试","size":"small","refresh":30,"fields":[{"key":"word","label":"内容","type":"text","default":"hi"}]}
import json, sys
p = json.load(sys.stdin)
print(json.dumps({"view":"kv","values":[{"label":"echo","value":(p.get("options") or {}).get("word","")}]}, ensure_ascii=False))
`
	if err := os.WriteFile(filepath.Join(dir, "echo.py"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}

	ws, errs := LoadPlugins(dir, "python3")
	if len(errs) != 0 {
		t.Fatalf("加载错误: %v", errs)
	}
	if len(ws) != 1 {
		t.Fatalf("插件数量 = %d", len(ws))
	}
	if ws[0].Type() != "plugin-echo" {
		t.Fatalf("type = %s", ws[0].Type())
	}
	p := ws[0].Preset()
	if p.Name != "回声插件" || p.DefaultTTL != 30 {
		t.Fatalf("preset = %+v", p)
	}
	if _, ok := p.DefaultOptions["word"]; !ok {
		t.Error("缺少字段默认值")
	}
	if _, err := ws[0].Fetch(context.Background(), map[string]any{"word": "测试"}); err != nil {
		t.Fatalf("执行插件失败: %v", err)
	}
}

func TestInferPluginView(t *testing.T) {
	cases := map[string]map[string]any{
		pluginViewKV:    {"values": []any{}},
		pluginViewChart: {"series": []any{}},
		pluginViewTable: {"rows": []any{}},
		pluginViewList:  {"items": []any{}},
		pluginViewText:  {"text": "hello"},
		pluginViewRaw:   {"foo": "bar"},
	}
	for want, data := range cases {
		if got := inferPluginView(data); got != want {
			t.Errorf("inferPluginView(%v) = %s, want %s", data, got, want)
		}
	}
}

func TestSafeEntry(t *testing.T) {
	for _, ok := range []string{"main.py", "plugin.py"} {
		if !safeEntry(ok) {
			t.Errorf("%s 应该合法", ok)
		}
	}
	for _, bad := range []string{"../evil.py", "dir/main.py", "main.js", ""} {
		if safeEntry(bad) {
			t.Errorf("%s 应该被拒绝", bad)
		}
	}
}
