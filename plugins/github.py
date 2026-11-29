#!/usr/bin/env python3
# PLUGIN_META: {"name":"github","title":"GitHub 仓库","description":"stars / fork / issue / 最近提交 / 最新 Release，公共 API 无需登录，填 token 可提高限额","size":"medium","refresh":1800,"fields":[{"key":"repo","label":"仓库","placeholder":"Heartstrella/mypage","hint":"owner/repo 格式"},{"key":"token","label":"GitHub Token","type":"text","secret":true,"hint":"可选，只读公共仓库不需要"},{"key":"release","label":"显示最新 Release","type":"switch","default":true}],"defaultOptions":{"release":true,"refresh":1800}}
"""GitHub 仓库卡片：只读公共 API，可带 token 提高限额。"""

import json
import sys
import urllib.request

UA = "go-homepage/1.0"
TIMEOUT = 10


def get(url: str, token: str) -> dict:
    req = urllib.request.Request(url, headers={
        "User-Agent": UA,
        "Accept": "application/vnd.github+json",
    })
    if token:
        req.add_header("Authorization", f"Bearer {token}")
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        return json.loads(resp.read(1 << 20).decode("utf-8", "replace"))


def ago(iso: str) -> str:
    from datetime import datetime, timezone
    try:
        t = datetime.fromisoformat(str(iso).replace("Z", "+00:00"))
    except ValueError:
        return ""
    diff = (datetime.now(timezone.utc) - t).total_seconds()
    if diff < 3600:
        return f"{max(1, int(diff // 60))} 分钟前"
    if diff < 86400:
        return f"{int(diff // 3600)} 小时前"
    return f"{int(diff // 86400)} 天前"


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    repo = str(opt.get("repo") or "").strip().strip("/")
    if not repo:
        print(json.dumps({
            "view": "kv",
            "values": [{"label": "仓库", "value": "在设置里填 owner/repo"}],
        }, ensure_ascii=False))
        return

    token = str(opt.get("token") or "").strip()
    try:
        data = get(f"https://api.github.com/repos/{repo}", token)
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({
            "view": "kv",
            "values": [{"label": repo, "value": "读取失败"}],
            "hint": str(exc),
        }, ensure_ascii=False))
        return

    values = [
        {"label": "Stars", "value": data.get("stargazers_count", 0)},
        {"label": "Forks", "value": data.get("forks_count", 0)},
        {"label": "Issues", "value": data.get("open_issues_count", 0)},
        {"label": "最近提交", "value": ago(data.get("pushed_at"))},
        {"label": "语言", "value": data.get("language") or "—"},
    ]
    desc = data.get("description")
    if desc:
        values.insert(0, {"label": "简介", "value": desc})

    if opt.get("release", True):
        try:
            rel = get(f"https://api.github.com/repos/{repo}/releases/latest", token)
            values.append({"label": "最新版本", "value": rel.get("tag_name") or "—"})
        except Exception:  # noqa: BLE001 - 没有 release 就算了
            pass

    print(json.dumps({
        "view": "kv",
        "values": values,
        "hint": "",
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
