#!/usr/bin/env python3
# PLUGIN_META: {"name":"rss","title":"RSS 订阅","description":"读取 RSS / Atom 订阅，列出最新文章，rss2json 免密钥","size":"medium","refresh":600,"fields":[{"key":"url","label":"订阅地址","type":"text","default":"https://sspai.com/feed"},{"key":"limit","label":"最多条数","type":"number","default":6,"min":1,"max":20},{"key":"refresh","label":"刷新间隔（秒）","type":"number","default":600,"min":300,"step":300}],"defaultOptions":{"url":"https://sspai.com/feed","limit":6,"refresh":600}}
"""RSS 订阅卡片。"""

import json
import sys
import urllib.parse
import urllib.request

API = "https://api.rss2json.com/v1/api.json?rss_url="
UA = "go-homepage-rss/1.0"


def fmt_date(value):
    text = str(value or "").strip()
    if not text:
        return ""
    # rss2json 一般返回 RFC822 / ISO，截取日期与时间，避免依赖 dateutil
    return text.replace("T", " ")[:16]


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    url = str(opt.get("url") or "").strip()
    if not url:
        print(json.dumps({"view": "list", "items": [], "hint": "请填写 RSS / Atom 地址"}, ensure_ascii=False))
        return
    try:
        limit = max(1, min(20, int(opt.get("limit") or 6)))
    except ValueError:
        limit = 6
    try:
        req = urllib.request.Request(API + urllib.parse.quote(url, safe="") + f"&count={limit}", headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=15) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "list", "items": [], "hint": f"订阅读取失败：{exc}"}, ensure_ascii=False))
        return
    if data.get("status") != "ok":
        print(json.dumps({"view": "list", "items": [], "hint": data.get("message") or "订阅读取失败"}, ensure_ascii=False))
        return
    items = []
    for it in (data.get("items") or [])[:limit]:
        items.append({"title": it.get("title") or "无标题", "url": it.get("link") or "", "meta": fmt_date(it.get("pubDate"))})
    feed = data.get("feed") or {}
    print(json.dumps({"view": "list", "items": items, "hint": f"{feed.get('title') or url} · {len(items)} 条 · rss2json"}, ensure_ascii=False))


if __name__ == "__main__":
    main()
