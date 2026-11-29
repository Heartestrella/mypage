#!/usr/bin/env python3
# PLUGIN_META: {"name":"disk","title":"磁盘用量（Python）","description":"用 Python 读取指定挂载点的容量与使用率","size":"medium","refresh":120,"fields":[{"key":"path","label":"挂载点","type":"text","default":"/","hint":"例如 / 或 /home"}]}
"""磁盘用量插件示例：展示 Python 计算 + kv 视图。"""

import json
import os
import shutil
import sys


def human(n: float) -> str:
    units = ["B", "KB", "MB", "GB", "TB", "PB"]
    i = 0
    while n >= 1024 and i < len(units) - 1:
        n /= 1024
        i += 1
    return f"{n:.1f} {units[i]}"


def main() -> None:
    payload = json.load(sys.stdin)
    path = str((payload.get("options") or {}).get("path") or "/")
    if not os.path.isdir(path):
        print(json.dumps({"view": "text", "text": f"目录不存在：{path}"}, ensure_ascii=False))
        return

    usage = shutil.disk_usage(path)
    percent = usage.used / usage.total * 100 if usage.total else 0
    values = [
        {"label": "挂载点", "value": path},
        {"label": "总容量", "value": human(usage.total)},
        {"label": "已使用", "value": human(usage.used)},
        {"label": "可用", "value": human(usage.free)},
        {"label": "使用率", "value": f"{percent:.1f}", "unit": "%"},
    ]
    print(json.dumps({"view": "kv", "values": values}, ensure_ascii=False))


if __name__ == "__main__":
    main()
