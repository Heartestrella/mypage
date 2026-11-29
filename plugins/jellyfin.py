#!/usr/bin/env python3
# PLUGIN_META: {"name":"jellyfin","title":"Jellyfin 正在播放","description":"读取 Jellyfin 会话，显示谁在放什么、进度和设备，可跳转到详情页","size":"medium","refresh":30,"fields":[{"key":"url","label":"Jellyfin 地址","placeholder":"http://192.168.1.10:8096"},{"key":"apiKey","label":"API Key","type":"text","secret":true,"hint":"控制台 → API 密钥"},{"key":"limit","label":"最多显示","type":"number","default":5}],"defaultOptions":{"limit":5,"refresh":30}}
"""Jellyfin 正在播放：/Sessions?api_key=..."""

import json
import sys
import urllib.parse
import urllib.request

TIMEOUT = 8
UA = "go-homepage/1.0"


def get(url: str):
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        return json.loads(resp.read(4 << 20).decode("utf-8", "replace"))


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    base = str(opt.get("url") or "").strip().rstrip('/')
    key = str(opt.get("apiKey") or "").strip()
    limit = max(1, min(20, int(opt.get("limit") or 5)))
    if not base or not key:
        print(json.dumps({"view": "kv", "values": [{"label": "Jellyfin", "value": "填地址和 API Key"}]}, ensure_ascii=False))
        return

    try:
        sessions = get(base + "/Sessions?" + urllib.parse.urlencode({"api_key": key}))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": "Jellyfin", "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return

    items = []
    for s in sessions if isinstance(sessions, list) else []:
        item = s.get("NowPlayingItem") or {}
        if not item:
            continue
        play_state = s.get("PlayState") or {}
        pos = play_state.get("PositionTicks") or 0
        total = item.get("RunTimeTicks") or 0
        pct = int(pos / total * 100) if total else 0
        kind = item.get("Type") or ''
        sub = item.get("SeriesName") or item.get("Album") or ''
        user = s.get("UserName") or ''
        device = s.get("DeviceName") or ''
        state = "暂停" if play_state.get("IsPaused") else "播放中"
        meta = [user, sub, kind, f"{pct}%", state, device]
        items.append({
            "title": item.get("Name") or "未知条目",
            "meta": " · ".join([m for m in meta if m]),
            "id": item.get("Id") or '',
        })

    print(json.dumps({
        "view": "list" if items else "kv",
        "values": [{"label": "在线会话", "value": len(sessions) if isinstance(sessions, list) else 0}],
        "items": items,
        "hint": "" if items else "当前没有正在播放的内容",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
