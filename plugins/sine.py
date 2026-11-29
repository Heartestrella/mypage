#!/usr/bin/env python3
# PLUGIN_META: {"name":"sine","title":"正弦波（Python）","description":"本地生成正弦 / 余弦曲线，演示 chart 视图","size":"medium","refresh":60,"fields":[{"key":"points","label":"数据点数","type":"number","default":24},{"key":"amplitude","label":"振幅","type":"number","default":1}]}
"""图表视图示例：插件直接返回 chart 数据。"""

import json
import math
import sys


def main() -> None:
    payload = json.load(sys.stdin)
    options = payload.get("options") or {}
    try:
        points = max(8, min(240, int(options.get("points") or 24)))
    except (TypeError, ValueError):
        points = 24
    try:
        amplitude = float(options.get("amplitude") or 1)
    except (TypeError, ValueError):
        amplitude = 1.0

    labels = [f"{i:02d}:00" for i in range(points)]
    sin_values = [round(amplitude * math.sin(i / points * math.pi * 2), 3) for i in range(points)]
    cos_values = [round(amplitude * math.cos(i / points * math.pi * 2), 3) for i in range(points)]
    print(json.dumps({
        "view": "chart",
        "kind": "area",
        "unit": "",
        "labels": labels,
        "series": [
            {"name": "sin", "values": sin_values},
            {"name": "cos", "values": cos_values},
        ],
        "max": 0,
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
