#!/usr/bin/env python3
# PLUGIN_META: {"name":"lunar","title":"节气与倒计时","description":"二十四节气、农历（装了 lunardate/zhdate 时）和自定义倒计时，纯本地计算","size":"medium","refresh":3600,"fields":[{"key":"countdowns","label":"倒计时","type":"list","columns":[{"key":"name","label":"名称","placeholder":"发版"},{"key":"date","label":"日期","placeholder":"12-31 或 2027-01-01"}]}],"defaultOptions":{"refresh":3600}}
"""节气、农历（可选依赖）与倒计时，全部本地计算。"""

import json
import sys
from datetime import date, datetime

TERMS = ['小寒', '大寒', '立春', '雨水', '惊蛰', '春分', '清明', '谷雨', '立夏', '小满', '芒种', '夏至',
         '小暑', '大暑', '立秋', '处暑', '白露', '秋分', '寒露', '霜降', '立冬', '小雪', '大雪', '冬至']
C = [5.4055, 20.12, 3.87, 18.73, 5.63, 20.646, 4.81, 20.1, 5.52, 21.04, 5.678, 21.37,
     7.108, 22.83, 7.5, 23.13, 7.646, 23.042, 8.318, 23.438, 7.438, 22.36, 7.18, 21.94]


def term_date(year: int, i: int) -> date:
    y = year % 100
    day = int(y * 0.2422 + C[i]) - int(y / 4)
    if year == 2026 and i == 0:
        day = 5
    return date(year, i // 2 + 1, day)


def next_term(today: date):
    for year in (today.year, today.year + 1):
        for i in range(24):
            d = term_date(year, i)
            if d > today:
                return TERMS[i], d
    return None


def lunar_text(today: date) -> str:
    try:
        from lunardate import LunarDate  # type: ignore
        ld = LunarDate.fromSolarDate(today.year, today.month, today.day)
        months = ['正月', '二月', '三月', '四月', '五月', '六月', '七月', '八月', '九月', '十月', '冬月', '腊月']
        days = ['初一', '初二', '初三', '初四', '初五', '初六', '初七', '初八', '初九', '初十',
                '十一', '十二', '十三', '十四', '十五', '十六', '十七', '十八', '十九', '二十',
                '廿一', '廿二', '廿三', '廿四', '廿五', '廿六', '廿七', '廿八', '廿九', '三十']
        leap = '闰' if getattr(ld, 'isLeapMonth', False) else ''
        return f"{months[ld.month - 1] if 1 <= ld.month <= 12 else ld.month}{leap}{days[ld.day - 1] if 1 <= ld.day <= 30 else ld.day}"
    except Exception:  # noqa: BLE001 - 没装可选依赖
        pass
    try:
        from zhdate import ZhDate  # type: ignore
        return ZhDate.from_datetime(datetime(today.year, today.month, today.day)).chinese()
    except Exception:  # noqa: BLE001
        return ''


def next_occurrence(raw: str, today: date):
    text = (raw or '').strip()
    try:
        if len(text.split('-')) == 3:
            y, m, d = (int(x) for x in text.split('-'))
            return date(y, m, d)
        if len(text.split('-')) == 2:
            m, d = (int(x) for x in text.split('-'))
            target = date(today.year, m, d)
            if target < today:
                target = date(today.year + 1, m, d)
            return target
    except ValueError:
        return None
    return None


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    today = date.today()

    values = []
    lunar = lunar_text(today)
    if lunar:
        values.append({"label": "农历", "value": lunar})
    values.append({"label": "今天", "value": f"{today.month} 月 {today.day} 日"})
    term = next_term(today)
    if term:
        name, d = term
        values.append({"label": "下一个节气", "value": f"{name} · {d.month}/{d.day}（{(d - today).days} 天后）"})

    items = []
    for row in opt.get("countdowns") or []:
        if not isinstance(row, dict):
            continue
        target = next_occurrence(str(row.get("date") or ""), today)
        if not target:
            continue
        days = (target - today).days
        items.append({
            "title": row.get("name") or "倒计时",
            "meta": "就是今天" if days == 0 else f"还有 {days} 天 · {target.month}/{target.day}",
        })

    print(json.dumps({
        "view": "list" if items else "kv",
        "values": values,
        "items": items,
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
