#!/usr/bin/env python3
# PLUGIN_META: {"name":"dnscheck","title":"域名解析与证书","description":"检查 A/AAAA 解析、HTTPS 证书剩余天数，可对照期望 IP 判断 ddns 是否生效","size":"medium","refresh":600,"fields":[{"key":"domains","label":"域名","type":"list","columns":[{"key":"name","label":"域名","placeholder":"home.example.com"},{"key":"expect","label":"期望 IP","placeholder":"1.2.3.4（可空）"}]},{"key":"port","label":"HTTPS 端口","type":"number","default":443}],"defaultOptions":{"port":443,"refresh":600}}
"""域名解析 + 证书到期检查，纯标准库。"""

import json
import socket
import ssl
import sys
from datetime import datetime, timezone


def resolve(domain: str, port: int):
    infos = socket.getaddrinfo(domain, port, proto=socket.IPPROTO_TCP)
    v4, v6 = [], []
    for info in infos:
        ip = info[4][0]
        (v6 if ':' in ip else v4).append(ip)
    return sorted(set(v4)), sorted(set(v6))


def cert_days(domain: str, port: int):
    ctx = ssl.create_default_context()
    with socket.create_connection((domain, port), timeout=8) as sock:
        with ctx.wrap_socket(sock, server_hostname=domain) as tls:
            cert = tls.getpeercert()
    not_after = cert.get('notAfter')
    if not not_after:
        return None, ''
    expire = datetime.strptime(not_after, '%b %d %H:%M:%S %Y %Z').replace(tzinfo=timezone.utc)
    days = int((expire - datetime.now(timezone.utc)).total_seconds() // 86400)
    issuer = ''
    for part in cert.get('issuer') or []:
        for key, value in part:
            if key == 'organizationName':
                issuer = value
    return days, issuer


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    port = int(opt.get("port") or 443)
    rows = [r for r in (opt.get("domains") or []) if isinstance(r, dict) and r.get("name")]

    if not rows:
        print(json.dumps({"view": "kv", "values": [{"label": "域名", "value": "在设置里添加域名"}]}, ensure_ascii=False))
        return

    items = []
    warn = 0
    for row in rows[:20]:
        domain = str(row.get("name")).strip()
        expect = str(row.get("expect") or "").strip()
        parts = []
        try:
            v4, v6 = resolve(domain, port)
        except Exception as exc:  # noqa: BLE001
            items.append({"title": domain, "meta": f"解析失败：{exc}"})
            warn += 1
            continue
        if v4:
            parts.append("A " + ", ".join(v4[:3]))
        if v6:
            parts.append("AAAA " + ", ".join(v6[:2]))
        if expect:
            hit = expect in v4 or expect in v6
            parts.append("期望 IP 一致" if hit else f"期望 {expect} 未命中")
            if not hit:
                warn += 1
        try:
            days, issuer = cert_days(domain, port)
            if days is not None:
                parts.append(f"证书 {days} 天" + (f" · {issuer}" if issuer else ""))
                if days < 14:
                    warn += 1
        except Exception as exc:  # noqa: BLE001
            parts.append(f"证书读取失败：{exc}")
        items.append({"title": domain, "meta": " · ".join(parts)})

    print(json.dumps({
        "view": "list",
        "values": [
            {"label": "域名", "value": len(items)},
            {"label": "需要关注", "value": warn},
        ],
        "items": items,
        "hint": "" if items else "没有可检查的域名",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
