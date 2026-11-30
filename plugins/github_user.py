#!/usr/bin/env python3
# PLUGIN_META: {"name":"github-user","title":"GitHub 用户","description":"用户仓库数、关注者、简介，公共 API 免登录，token 可选","size":"medium","refresh":1800,"fields":[{"key":"user","label":"用户名","type":"text","placeholder":"torvalds","hint":"GitHub login"},{"key":"token","label":"GitHub Token","type":"text","secret":true,"hint":"可选，提高 API 限额"}],"defaultOptions":{"refresh":1800}}
"""GitHub 用户资料卡。"""

import json
import sys
import urllib.parse
import urllib.request

UA = "go-homepage/1.0"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    user = str(opt.get("user") or "").strip().lstrip("@")
    if not user:
        print(json.dumps({"view": "kv", "values": [{"label": "GitHub 用户", "value": "在设置里填用户名"}]}, ensure_ascii=False))
        return
    req = urllib.request.Request(
        "https://api.github.com/users/" + urllib.parse.quote(user),
        headers={"User-Agent": UA, "Accept": "application/vnd.github+json"},
    )
    token = str(opt.get("token") or "").strip()
    if token:
        req.add_header("Authorization", "Bearer " + token)
    try:
        with urllib.request.urlopen(req, timeout=12) as resp:
            data = json.loads(resp.read(1 << 20).decode("utf-8", "replace"))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({"view": "kv", "values": [{"label": user, "value": "读取失败"}], "hint": str(exc)}, ensure_ascii=False))
        return
    values = [
        {"label": "用户", "value": data.get("login") or user},
        {"label": "仓库", "value": data.get("public_repos", 0)},
        {"label": "关注者", "value": data.get("followers", 0)},
        {"label": "正在关注", "value": data.get("following", 0)},
        {"label": "加入", "value": str(data.get("created_at") or "")[:10] or "—"},
    ]
    if data.get("bio"):
        values.insert(0, {"label": "简介", "value": data["bio"]})
    if data.get("location"):
        values.append({"label": "位置", "value": data["location"]})
    print(json.dumps({"view": "kv", "values": values, "hint": data.get("html_url") or ""}, ensure_ascii=False))


if __name__ == "__main__":
    main()
