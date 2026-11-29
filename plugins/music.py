#!/usr/bin/env python3
# PLUGIN_META: {"name":"music","title":"网易云歌单","description":"填歌单链接或 ID 即可播放：Meting 公共接口开箱可用，也可指向自建 NeteaseCloudMusicApi 并带上 cookie 读私密歌单","size":"large","refresh":3600,"fields":[{"key":"playlist","label":"歌单链接 / ID","placeholder":"https://music.163.com/#/playlist?id=24381616","hint":"复制分享链接或只填数字 ID"},{"key":"adapter","label":"接口类型","type":"select","default":"meting","options":[{"value":"meting","label":"Meting（免登录）"},{"value":"ncm","label":"NeteaseCloudMusicApi（可登录）"}]},{"key":"api","label":"接口地址","placeholder":"https://api.injahow.cn/meting/","hint":"默认用公共 Meting，可换成自建实例"},{"key":"cookie","label":"网易云 Cookie","placeholder":"MUSIC_U=...","hint":"仅 NeteaseCloudMusicApi 模式使用，读私密歌单时必填"},{"key":"level","label":"音质","type":"select","default":"standard","options":[{"value":"standard","label":"标准"},{"value":"higher","label":"较高"},{"value":"exhigh","label":"极高"}]},{"key":"limit","label":"最多曲目","type":"number","default":50},{"key":"list","label":"显示歌单列表","type":"switch","default":true}],"defaultOptions":{"adapter":"meting","api":"https://api.injahow.cn/meting/","level":"standard","limit":50,"list":true}}
"""网易云歌单：抓歌单 + 取播放地址。

免登录走 Meting 公共接口（服务端请求，无 CORS 限制）；
需要读私密歌单时把接口换成自建 NeteaseCloudMusicApi，并填 MUSIC_U。
"""

import json
import re
import sys
import urllib.parse
import urllib.request

UA = "Mozilla/5.0 (compatible; go-homepage/1.0)"
TIMEOUT = 8
DEFAULT_API = "https://api.injahow.cn/meting/"


def get_json(url: str, cookie: str = "") -> object:
    req = urllib.request.Request(url, headers={"User-Agent": UA, "Accept": "application/json"})
    if cookie:
        req.add_header("Cookie", cookie)
    with urllib.request.urlopen(req, timeout=TIMEOUT) as resp:
        raw = resp.read(4 << 20)
        ctype = resp.headers.get("Content-Type", "")
    text = raw.decode("utf-8", "replace").strip()
    if not ctype.startswith("application/json") and not text.startswith(("[", "{")):
        raise ValueError("接口返回的不是 JSON，检查地址是否填错")
    return json.loads(text)


def playlist_id(raw: str) -> str:
    raw = (raw or "").strip()
    if not raw:
        return ""
    if raw.isdigit():
        return raw
    m = re.search(r"[?&#]id=(\d+)", raw) or re.search(r"/playlist/(\d+)", raw)
    return m.group(1) if m else ""


def fmt_artist(text: str) -> str:
    return str(text or "").split("/")[0].strip()


def from_meting(api: str, pid: str) -> list:
    url = api.rstrip("/") + "/?type=playlist&id=" + urllib.parse.quote(pid)
    data = get_json(url)
    if isinstance(data, dict):
        data = data.get("data") or data.get("songs") or []
    tracks = []
    for item in data or []:
        if not isinstance(item, dict):
            continue
        tracks.append({
            "name": item.get("name") or item.get("title") or "",
            "artist": item.get("artist") or item.get("author") or "",
            "url": item.get("url") or "",
            "cover": item.get("pic") or item.get("cover") or "",
        })
    return tracks


def from_ncm(api: str, pid: str, cookie: str, level: str, limit: int) -> list:
    base = api.rstrip("/")
    q = "?id=" + urllib.parse.quote(pid)
    if cookie:
        q += "&cookie=" + urllib.parse.quote(cookie)
    detail = get_json(base + "/playlist/detail" + q, cookie)
    playlist = (detail or {}).get("playlist") or {}
    songs = playlist.get("tracks") or []
    if not songs:
        return []
    ids = [str(s.get("id")) for s in songs if s.get("id")][:limit]
    if not ids:
        return []
    urlq = "?id=" + ",".join(ids) + "&level=" + urllib.parse.quote(level or "standard")
    if cookie:
        urlq += "&cookie=" + urllib.parse.quote(cookie)
    urls = get_json(base + "/song/url/v1" + urlq, cookie)
    by_id = {}
    for row in (urls or {}).get("data") or []:
        by_id[str(row.get("id"))] = row.get("url") or ""
    tracks = []
    for song in songs[:limit]:
        sid = str(song.get("id") or "")
        album = song.get("al") or song.get("album") or {}
        artists = song.get("ar") or song.get("artists") or []
        tracks.append({
            "name": song.get("name") or "",
            "artist": " / ".join(a.get("name") or "" for a in artists if a),
            "url": by_id.get(sid) or "",
            "cover": album.get("picUrl") or "",
        })
    return tracks


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    pid = playlist_id(str(opt.get("playlist") or ""))
    if not pid:
        print(json.dumps({
            "view": "audio",
            "tracks": [],
            "hint": "在组件设置里填歌单链接或 ID",
        }, ensure_ascii=False))
        return

    adapter = str(opt.get("adapter") or "meting").lower()
    api = str(opt.get("api") or "").strip() or DEFAULT_API
    cookie = str(opt.get("cookie") or "").strip()
    level = str(opt.get("level") or "standard")
    try:
        limit = max(1, min(200, int(opt.get("limit") or 50)))
    except (TypeError, ValueError):
        limit = 50

    try:
        if adapter == "ncm":
            tracks = from_ncm(api, pid, cookie, level, limit)
        else:
            tracks = from_meting(api, pid)
    except Exception as exc:  # noqa: BLE001 - 插件边界，统一转成可读错误
        print(json.dumps({
            "view": "audio",
            "tracks": [],
            "hint": f"抓取歌单失败：{exc}",
        }, ensure_ascii=False))
        return

    playable = [t for t in tracks if t.get("url")]
    skipped = len(tracks) - len(playable)
    hint = ""
    if skipped and playable:
        hint = f"{skipped} 首没有播放地址（VIP/版权限制）"
    if not playable:
        hint = hint or "接口没返回播放地址，可能是版权限制或需要 cookie"

    print(json.dumps({
        "view": "audio",
        "tracks": playable[:limit],
        "list": bool(opt.get("list", True)),
        "hint": hint,
    }, ensure_ascii=False))


if __name__ == "__main__":
    main()
