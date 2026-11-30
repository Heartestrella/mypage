#!/usr/bin/env python3
# PLUGIN_META: {"name":"npm","title":"npm 包","description":"读取 npm registry 的版本、许可证、依赖数和包体积，免密钥","size":"medium","refresh":3600,"fields":[{"key":"package","label":"包名","type":"text","default":"echarts","placeholder":"echarts","hint":"支持 scoped 包，例如 @vitejs/plugin-vue"}],"defaultOptions":{"package":"echarts","refresh":3600}}
"""npm 包信息：registry.npmjs.org。"""

import json
import sys
import urllib.parse
import urllib.request

UA = "go-homepage/1.0"


def fmt_bytes(n: int) -> str:
    units = ["B", "KB", "MB", "GB"]
    value = float(n)
    for unit in units:
        if value < 1024 or unit == units[-1]:
            return f"{value:.0f} {unit}" if unit == "B" else f"{value:.1f} {unit}"
        value /= 1024
    return f"{n} B"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    name = str(opt.get("package") or "echarts").strip()
    if not name:
        print(json.dumps({"view": "kv", "values": [{"label": "npm 包", "value": "在设置里填包名"}]}, ensure_ascii=False))
        return
    url = "https://registry.npmjs.org/" + urllib.parse.quote(name, safe="@") + "/latest"
    try:
        req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
        with urllib.request.urlopen(req, timeout=12) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": name, "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return
    values = [
        {"label": "包", "value": name},
        {"label": "版本", "value": data.get("version") or "—"},
        {"label": "许可证", "value": data.get("license") or "—"},
        {"label": "依赖", "value": f"{len(data.get('dependencies') or {})} 个"},
    ]
    size = (data.get("dist") or {}).get("unpackedSize")
    if size:
        values.append({"label": "体积", "value": fmt_bytes(int(size))})
    print(json.dumps({"view": "kv", "values": values, "hint": data.get("description") or ""}, ensure_ascii=False))


if __name__ == "__main__":
    main()
