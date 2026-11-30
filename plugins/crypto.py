#!/usr/bin/env python3
# PLUGIN_META: {"name":"crypto","title":"加密货币","description":"Coinlore 公共接口：价格、24h 涨跌、市值，免密钥","size":"medium","refresh":300,"fields":[{"key":"ids","label":"币种 ID","type":"text","default":"90,80,48543,2751","hint":"Coinlore ID，逗号分隔；默认 BTC / ETH / SOL / LINK"},{"key":"limit","label":"最多显示","type":"number","default":4}],"defaultOptions":{"ids":"90,80,48543,2751","limit":3,"refresh":300}}
"""加密货币卡片：Coinlore 公共 API。"""

import json
import sys
import urllib.parse
import urllib.request

UA = "go-homepage/1.0"
DEFAULT_IDS = "90,80,48543,2751"


def money(n: float) -> str:
    if n >= 1000:
        return f"{n:,.0f}"
    if n >= 1:
        return f"{n:.2f}"
    return f"{n:.6f}"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    ids = [x for x in str(opt.get("ids") or DEFAULT_IDS).replace("，", ",").replace(" ", ",").split(",") if x.strip().isdigit()][:12]
    limit = max(1, min(12, int(opt.get("limit") or 3)))
    if not ids:
        print(json.dumps({"view": "kv", "values": [{"label": "加密货币", "value": "在设置里填 Coinlore 币种 ID"}]}, ensure_ascii=False))
        return
    url = "https://api.coinlore.net/api/ticker/?id=" + urllib.parse.quote(",".join(ids))
    try:
        req = urllib.request.Request(url, headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=12) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": "加密货币", "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return
    rows = []
    for coin in (data or [])[:limit]:
        try:
            price = float(coin.get("price_usd") or 0)
            cap = float(coin.get("market_cap_usd") or 0)
        except (TypeError, ValueError):
            price = cap = 0
        change = coin.get("percent_change_24h")
        try:
            change_s = f"{float(change):+.2f}%" if change not in (None, "") else "—"
        except (TypeError, ValueError):
            change_s = "—"
        rows.append({
            "symbol": f"{coin.get('symbol') or '—'} · {coin.get('name') or ''}",
            "price": f"${money(price)}",
            "change": change_s,
            "cap": f"${money(cap)}",
        })
    if not rows:
        print(json.dumps({"view": "table", "columns": [], "rows": [], "hint": "接口没有返回币种数据"}, ensure_ascii=False))
        return
    print(json.dumps({
        "view": "table",
        "columns": [
            {"key": "symbol", "label": "币种"},
            {"key": "price", "label": "价格 USD"},
            {"key": "change", "label": "24h"},
            {"key": "cap", "label": "市值"},
        ],
        "rows": rows,
        "hint": "Coinlore · 价格与 24h 涨跌",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
