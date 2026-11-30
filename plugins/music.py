#!/usr/bin/env python3
# PLUGIN_META: {"name": "music", "title": "网易云歌单", "description": "填歌单链接或 ID 即可播放；自建 NeteaseCloudMusicApi 后可扫码登录，自动获取 Cookie 并绑定「我喜欢的音乐」", "size": "large", "refresh": 3600, "fields": [{"key": "playlist", "label": "歌单链接 / ID", "placeholder": "https://music.163.com/#/playlist?id=24381616", "hint": "复制分享链接或只填数字 ID"}, {"key": "adapter", "label": "接口类型", "type": "select", "default": "meting", "options": [{"value": "meting", "label": "Meting（免登录）"}, {"value": "ncm", "label": "NeteaseCloudMusicApi（可登录）"}]}, {"key": "api", "label": "接口地址", "placeholder": "https://api.injahow.cn/meting/", "hint": "默认用公共 Meting，可换成自建实例"}, {"key": "cookie", "label": "网易云 Cookie", "placeholder": "MUSIC_U=...", "hint": "仅 NeteaseCloudMusicApi 模式使用，可扫码自动填，读私密歌单时必填"}, {"key": "autoBind", "label": "自动绑定歌单", "type": "switch", "default": true, "hint": "填了 Cookie 且歌单留空时，自动读取「我喜欢的音乐」"}, {"key": "bilingual", "label": "双语歌词", "type": "switch", "default": true, "hint": "NCM 接口会读取网易云翻译；Meting 公共接口没有翻译数据"}, {"key": "level", "label": "音质", "type": "select", "default": "standard", "options": [{"value": "standard", "label": "标准"}, {"value": "higher", "label": "较高"}, {"value": "exhigh", "label": "极高"}]}, {"key": "limit", "label": "最多曲目", "type": "number", "default": 50}, {"key": "list", "label": "显示歌单列表", "type": "switch", "default": true}], "defaultOptions": {"adapter": "meting", "api": "https://api.injahow.cn/meting/", "level": "standard", "limit": 50, "list": true, "autoBind": true, "bilingual": true}, "settingsHtml": "<div class=\"ncm-login\">\n  <p class=\"css-hint\">只填歌单 ID 也能用。要读账号歌单，把接口地址换成自建 NeteaseCloudMusicApi，然后扫码登录：自动写入 Cookie，并绑定「我喜欢的音乐」。</p>\n  <div class=\"ncm-tools\">\n    <button type=\"button\" class=\"btn tiny\" data-ncm-login>扫码登录网易云</button>\n    <button type=\"button\" class=\"btn tiny ghost\" data-ncm-detect>检测本机接口</button>\n  </div>\n  <div class=\"ncm-status\" data-ncm-detect-status></div>\n  <div class=\"ncm-box\" data-ncm-box></div>\n</div>"}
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
FALLBACK_LRC = "https://api.injahow.cn/meting/?server=netease&type=lrc&id="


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
        m = re.search(r"[?&]id=([^&]+)", str(item.get("url") or ""))
        sid = str(item.get("id") or (m.group(1) if m else ""))
        tracks.append({
            "id": sid,
            "name": item.get("name") or item.get("title") or "",
            "artist": item.get("artist") or item.get("author") or "",
            "url": item.get("url") or "",
            "cover": item.get("pic") or item.get("cover") or "",
            "lrc": item.get("lrc") or ((FALLBACK_LRC + urllib.parse.quote(sid)) if sid else ""),
            "tlrc": item.get("tlyric") or "",
        })
    return tracks


def from_ncm(api: str, pid: str, cookie: str, level: str, limit: int, bilingual: bool = True) -> list:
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
    picked = songs[:limit]
    lyrics = {}
    translations = {}
    for song in picked[:12]:
        sid = str(song.get("id") or "")
        if not sid:
            continue
        try:
            lq = "?id=" + urllib.parse.quote(sid) + "&lv=-1&kv=-1&tv=-1"
            if cookie:
                lq += "&cookie=" + urllib.parse.quote(cookie)
            data = get_json(base + "/lyric" + lq, cookie)
            text = ((data or {}).get("lrc") or {}).get("lyric") or ""
            if text:
                lyrics[sid] = text
            if bilingual:
                trans = ((data or {}).get("tlyric") or {}).get("lyric") or ""
                if trans:
                    translations[sid] = trans
        except Exception:  # noqa: BLE001 - 歌词失败不影响播放
            pass
    tracks = []
    for song in picked:
        sid = str(song.get("id") or "")
        album = song.get("al") or song.get("album") or {}
        artists = song.get("ar") or song.get("artists") or []
        tracks.append({
            "id": song.get("id"),
            "name": song.get("name") or "",
            "artist": " / ".join(a.get("name") or "" for a in artists if a),
            "url": by_id.get(sid) or "",
            "cover": album.get("picUrl") or "",
            "lrc": lyrics.get(sid, "") or ((FALLBACK_LRC + urllib.parse.quote(sid)) if sid else ""),
            "tlrc": translations.get(sid, "") or (
                (base + "/lyric?id=" + urllib.parse.quote(sid) + "&lv=-1&kv=-1&tv=-1"
                 + (("&cookie=" + urllib.parse.quote(cookie)) if cookie else ""))
                if bilingual and sid else ""
            ),
        })
    return tracks


def resolve_playlist(base: str, cookie: str) -> tuple[str, str]:
    """用 Cookie 自动读取账号歌单，优先返回「我喜欢的音乐」。"""
    if not cookie:
        return "", ""
    ck = "cookie=" + urllib.parse.quote(cookie)
    acc = get_json(base + "/user/account?" + ck, cookie)
    profile = (acc or {}).get("profile") or {}
    account = (acc or {}).get("account") or {}
    uid = profile.get("userId") or account.get("id") or ""
    if not uid:
        return "", ""
    data = get_json(base + "/user/playlist?uid=" + urllib.parse.quote(str(uid)) + "&limit=1000&" + ck, cookie)
    playlists = (data or {}).get("playlist") or []
    if not playlists:
        return "", ""
    liked = next((p for p in playlists if int(p.get("specialType") or 0) == 5), playlists[0])
    return str(liked.get("id") or ""), str(liked.get("name") or "")


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get("options") or {}
    adapter = str(opt.get("adapter") or "meting").lower()
    api = str(opt.get("api") or "").strip() or DEFAULT_API
    cookie = str(opt.get("cookie") or "").strip()
    level = str(opt.get("level") or "standard")
    pid = playlist_id(str(opt.get("playlist") or ""))
    bound_name = ""
    if not pid and adapter == "ncm" and cookie and opt.get("autoBind", True):
        try:
            pid, bound_name = resolve_playlist(api, cookie)
        except Exception:  # noqa: BLE001 - 自动绑定失败不阻塞手动配置
            pid, bound_name = "", ""
    if not pid:
        hint = "Cookie 已填，但没有读到歌单，请检查接口或手动填歌单 ID" if (adapter == "ncm" and cookie) else "在组件设置里填歌单链接或 ID"
        print(json.dumps({"view": "audio", "tracks": [], "hint": hint}, ensure_ascii=False))
        return
    try:
        limit = max(1, min(200, int(opt.get("limit") or 50)))
    except (TypeError, ValueError):
        limit = 50

    try:
        if adapter == "ncm":
            tracks = from_ncm(api, pid, cookie, level, limit, bool(opt.get("bilingual", True)))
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
    hint = f"已自动绑定「{bound_name}」" if bound_name else ""
    if skipped and playable:
        hint = f"{hint} · {skipped} 首没有播放地址（VIP/版权限制）" if hint else f"{skipped} 首没有播放地址（VIP/版权限制）"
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
