#!/usr/bin/env python3
# PLUGIN_META: {"name":"exchange","title":"汇率","description":"用 currency-api 换算主要货币，免密钥、支持 CORS","size":"medium","refresh":900,"fields":[{"key":"base","label":"基准货币","type":"text","default":"USD","placeholder":"USD","hint":"ISO 代码，例如 USD / CNY / EUR"},{"key":"targets","label":"目标货币","type":"text","default":"CNY,JPY,EUR,GBP,HKD","hint":"逗号分隔的 ISO 代码"},{"key":"amount","label":"金额","type":"number","default":1,"hint":"按这个金额换算"}],"defaultOptions":{"base":"USD","targets":"CNY,JPY,EUR,GBP,HKD","amount":1,"refresh":900}}
"""汇率卡片：currency-api 的静态 JSON，无需 token。"""

import json
import sys
import urllib.parse
import urllib.request

API = "https://cdn.jsdelivr.net/npm/@fawazahmed0/currency-api@latest/v1/currencies/"
UA = "go-homepage/1.0"


def fmt(n: float) -> str:
    if abs(n) >= 100:
        return f"{n:.2f}"
    if abs(n) >= 1:
        return f"{n:.3f}"
    return f"{n:.6f}"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    base = str(opt.get("base") or "USD").strip().lower()
    amount = float(opt.get("amount") or 1)
    targets = [x.strip().lower() for x in str(opt.get("targets") or "CNY,JPY,EUR").replace("，", ",").replace(" ", ",").split(",") if x.strip()][:12]
    if not base or not targets:
        print(json.dumps({"view": "kv", "values": [{"label": "汇率", "value": "在设置里填基准和目标货币"}]}, ensure_ascii=False))
        return
    try:
        req = urllib.request.Request(API + urllib.parse.quote(base) + ".json", headers={"User-Agent": UA})
        with urllib.request.urlopen(req, timeout=12) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": base.upper(), "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return
    rates = data.get(base) or {}
    values = []
    for code in targets:
        try:
            rate = float(rates.get(code))
        except (TypeError, ValueError):
            continue
        values.append({
            "label": f"{fmt(amount)} {base.upper()} → {code.upper()}",
            "value": fmt(rate * amount),
            "unit": code.upper(),
        })
    print(json.dumps({
        "view": "kv",
        "values": values,
        "hint": f"数据日期 {data.get('date') or '—'} · 数据源 currency-api",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
