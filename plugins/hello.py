#!/usr/bin/env python3
# PLUGIN_META: {"name":"hello","title":"Python 插件示例","description":"读取传入参数，返回问候和运行环境","size":"small","refresh":60,"fields":[{"key":"name","label":"称呼","type":"text","default":"世界"},{"key":"mood","label":"语气","type":"select","default":"normal","options":[{"value":"normal","label":"普通"},{"value":"happy","label":"热情"}]}]}
"""最小 Python 插件：stdin 收 JSON，stdout 回 JSON。"""

import datetime
import json
import platform
import sys


def main() -> None:
    payload = json.load(sys.stdin)
    options = payload.get("options") or {}
    name = str(options.get("name") or "世界")[:40]
    mood = options.get("mood") or "normal"
    greeting = f"你好，{name}！" if mood != "happy" else f"嗨，{name}！今天也要开心～"
    now = datetime.datetime.now().strftime("%H:%M:%S")
    values = [
        {"label": "问候", "value": greeting},
        {"label": "运行环境", "value": f"Python {platform.python_version()}"},
        {"label": "当前时间", "value": now},
    ]
    print(json.dumps({"view": "kv", "values": values}, ensure_ascii=False))


if __name__ == "__main__":
    main()
