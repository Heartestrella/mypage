#!/usr/bin/env python3
# PLUGIN_META: {"name":"uptime","title":"Uptime Kuma","description":"读取状态页的心跳与 24 小时可用率，按监控项列出当前状态","size":"medium","refresh":60,"fields":[{"key":"url","label":"Kuma 地址","placeholder":"https://status.example.com","hint":"不填则用官方演示站"},{"key":"slug","label":"状态页 slug","placeholder":"my-status"},{"key":"onlyDown","label":"只看异常","type":"switch","default":false}],"defaultOptions":{"url":"https://status.example.com","onlyDown":false,"refresh":60}}
"""Uptime Kuma 状态页：/api/status-page/{slug} + /api/status-page/heartbeat/{slug}。"""

import json
import sys
import urllib.request

TIMEOUT = 10
UA = "go-homepage/1.0"


def get(url: str):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        return json.loads(resp.read(2 << 20).decode("utf-8", "replace"))


STATE = {0: ("故障", "down"), 1: ("正常", "up"), 2: ("等待", "pending"), 3: ("维护", "maintenance")}


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    base = str(opt.get("url") or "").strip().rstrip("/")
    slug = str(opt.get("slug") or "").strip()
    if not base or not slug:
        print(json.dumps({"view": "kv", "values": [{"label": "Uptime Kuma", "value": "填地址和状态页 slug"}]}, ensure_ascii=False))
        return

    try:
        page = get(f"{base}/api/status-page/{slug}")
        beat = get(f"{base}/api/status-page/heartbeat/{slug}")
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": "Uptime Kuma", "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return

    heartbeats = beat.get("heartbeatList") or {}
    uptimes = beat.get("uptimeList") or {}
    names = {}
    for group in (page.get("publicGroupList") or []):
        for mon in group.get("monitorList") or []:
            names[str(mon.get("id"))] = mon.get("name") or str(mon.get("id"))

    items = []
    up = down = 0
    for mid, name in names.items():
        beats = heartbeats.get(mid) or []
        last = beats[-1].get("status") if beats else None
        label, _cls = STATE.get(last, ("未知", ""))
        if last == 1:
            up += 1
        elif last == 0:
            down += 1
        pct = uptimes.get(f"{mid}_24")
        try:
            pct_text = f"{float(pct):.2f}%"
        except (TypeError, ValueError):
            pct_text = "—"
        if opt.get("onlyDown") and last != 0:
            continue
        items.append({
            "title": name,
            "meta": f"{label} · 24h {pct_text}",
        })

    values = [
        {"label": "正常", "value": up},
        {"label": "异常", "value": down},
        {"label": "监控项", "value": len(names)},
    ]
    print(json.dumps({
        "view": "list" if items else "kv",
        "values": values,
        "items": items,
        "hint": "" if items else "全部正常",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
