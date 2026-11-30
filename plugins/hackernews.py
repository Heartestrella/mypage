#!/usr/bin/env python3
# PLUGIN_META: {"name":"hackernews","title":"Hacker News","description":"HN 首页头条：分数、评论数、原文链接，Algolia 公共接口","size":"medium","refresh":600,"fields":[{"key":"limit","label":"条数","type":"number","default":8},{"key":"minPoints","label":"最低分数","type":"number","default":0,"hint":"0 表示不过滤"}],"defaultOptions":{"limit":8,"minPoints":0,"refresh":600}}
"""Hacker News 首页头条：Algolia 搜索 API。"""

import json
import sys
import urllib.parse
import urllib.request

UA = "go-homepage/1.0"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    limit = max(1, min(20, int(opt.get("limit") or 8)))
    min_points = max(0, int(opt.get("minPoints") or 0))
    url = "https://hn.algolia.com/api/v1/search?tags=front_page&hitsPerPage=" + str(min(30, limit + 8))
    try:
        req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
        with urllib.request.urlopen(req, timeout=12) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": "Hacker News", "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return
    items = []
    for hit in (data.get("hits") or []):
        try:
            points = int(hit.get("points") or 0)
        except (TypeError, ValueError):
            points = 0
        if points < min_points:
            continue
        oid = hit.get("objectID")
        items.append({
            "title": hit.get("title") or hit.get("story_title") or "无标题",
            "meta": f"{points} 分 · {hit.get('num_comments') or 0} 评论 · {hit.get('author') or ''}",
            "url": hit.get("url") or (f"https://news.ycombinator.com/item?id={oid}" if oid else ""),
        })
        if len(items) >= limit:
            break
    print(json.dumps({"view": "list", "items": items, "hint": "Hacker News 首页 · via Algolia"}, ensure_ascii=False))


if __name__ == "__main__":
    main()
