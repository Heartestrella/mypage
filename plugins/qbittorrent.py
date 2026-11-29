#!/usr/bin/env python3
# PLUGIN_META: {"name":"qbittorrent","title":"qBittorrent","description":"下载速度、活动任务与进度，可一键暂停 / 继续，支持单个任务操作","size":"large","refresh":15,"fields":[{"key":"url","label":"Web UI 地址","placeholder":"http://192.168.1.10:8080","hint":"不带 /api/v2"},{"key":"username","label":"用户名","default":"admin"},{"key":"password","label":"密码","type":"text","secret":true},{"key":"limit","label":"最多显示","type":"number","default":6},{"key":"showPaused","label":"包含已暂停","type":"switch","default":false}],"defaultOptions":{"username":"admin","limit":6,"showPaused":false,"refresh":15}}
"""qBittorrent 状态与操作：走 Web API v2，支持暂停/继续。"""

import json
import sys
import urllib.parse
import urllib.request
import http.cookiejar

TIMEOUT = 8


class Client:
    def __init__(self, base: str, user: str, pwd: str):
        self.base = base.rstrip('/')
        self.jar = http.cookiejar.CookieJar()
        self.opener = urllib.request.build_opener(urllib.request.HTTPCookieProcessor(self.jar))
        self.user = user
        self.pwd = pwd

    def call(self, path: str, params=None, form: bool = False) -> bytes:
        url = self.base + '/api/v2/' + path.lstrip('/')
        data = None
        headers = {'Referer': self.base, 'User-Agent': 'go-homepage/1.0'}
        if params:
            body = urllib.parse.urlencode(params)
            if form:
                data = body.encode()
                headers['Content-Type'] = 'application/x-www-form-urlencoded'
            else:
                url += ('&' if '?' in url else '?') + body
        req = urllib.request.Request(url, data=data, headers=headers,
                                     method='POST' if form else 'GET')
        with self.opener.open(req, timeout=TIMEOUT) as resp:
            return resp.read(2 << 20)

    def login(self) -> None:
        out = self.call('auth/login', {'username': self.user, 'password': self.pwd}, form=True)
        if out.strip().lower() not in (b'ok.', b'ok'):
            raise RuntimeError('登录失败，检查用户名或密码')

    def maindata(self) -> dict:
        return json.loads(self.call('sync/maindata', {'rid': 0}).decode('utf-8', 'replace'))


def fmt_speed(v) -> str:
    n = float(v or 0)
    for unit in ('B/s', 'KB/s', 'MB/s', 'GB/s'):
        if n < 1024 or unit == 'GB/s':
            return f"{n:.1f} {unit}" if unit != 'B/s' else f"{int(n)} B/s"
        n /= 1024
    return f"{n:.1f} GB/s"


def fmt_size(v) -> str:
    n = float(v or 0)
    for unit in ('B', 'KB', 'MB', 'GB', 'TB'):
        if n < 1024 or unit == 'TB':
            return f"{n:.1f} {unit}"
        n /= 1024
    return f"{n:.1f} TB"


def fmt_eta(v) -> str:
    try:
        sec = int(v)
    except (TypeError, ValueError):
        return ''
    if sec <= 0 or sec >= 8640000:
        return '∞'
    if sec < 60:
        return f'{sec}s'
    if sec < 3600:
        return f'{sec // 60}m'
    return f'{sec // 3600}h{(sec % 3600) // 60:02d}m'


STATE_LABEL = {
    'downloading': '下载中', 'stalledDL': '等待种子', 'metaDL': '取元数据',
    'uploading': '做种', 'stalledUP': '等待做种', 'pausedDL': '已暂停', 'pausedUP': '已完成',
    'queuedDL': '排队', 'queuedUP': '排队', 'checkingDL': '校验中', 'checkingUP': '校验中',
    'error': '出错', 'missingFiles': '文件丢失', 'moving': '移动中',
}


def build(opt: dict, action: str, payload: dict, client: Client) -> dict:
    limit = max(1, min(50, int(opt.get('limit') or 6)))
    show_paused = bool(opt.get('showPaused'))
    data = client.maindata()
    state = data.get('server_state') or {}
    torrents = data.get('torrents') or {}

    if action == 'pause_all':
        client.call('torrents/pause', {'hashes': 'all'}, form=True)
    elif action == 'resume_all':
        client.call('torrents/resume', {'hashes': 'all'}, form=True)
    elif action in ('pause', 'resume'):
        h = str(payload.get('id') or '')
        if h:
            client.call(f'torrents/{action}', {'hashes': h}, form=True)
    if action:
        data = client.maindata()
        state = data.get('server_state') or {}
        torrents = data.get('torrents') or {}

    rows = []
    for h, t in torrents.items():
        if not isinstance(t, dict):
            continue
        st = str(t.get('state') or '')
        if not show_paused and st.startswith('paused'):
            continue
        rows.append((h, t, st))
    rows.sort(key=lambda x: (-float(x[1].get('dlspeed') or 0), -float(x[1].get('added_on') or 0)))

    items = []
    for h, t, st in rows[:limit]:
        progress = float(t.get('progress') or 0) * 100
        speed = float(t.get('dlspeed') or 0)
        meta_parts = [STATE_LABEL.get(st, st or '—'), f'{progress:.0f}%', fmt_size(t.get('size'))]
        if speed > 0:
            meta_parts.insert(1, f'↓ {fmt_speed(speed)}')
        eta = fmt_eta(t.get('eta')) if speed > 0 else ''
        if eta and eta != '∞':
            meta_parts.append(f'剩 {eta}')
        paused = st.startswith('paused')
        items.append({
            'title': t.get('name') or h[:8],
            'meta': ' · '.join(meta_parts),
            'id': h,
            'actions': [{
                'key': 'resume' if paused else 'pause',
                'label': '继续' if paused else '暂停',
            }],
        })

    values = [
        {'label': '下载', 'value': fmt_speed(state.get('dl_info_speed'))},
        {'label': '上传', 'value': fmt_speed(state.get('up_info_speed'))},
        {'label': '任务', 'value': f"{len(torrents)} 个"},
    ]
    return {
        'view': 'list' if items else 'kv',
        'values': values,
        'items': items,
        'hint': '' if items else ('没有正在下载的任务' if not show_paused else '没有任务'),
        'actions': [
            {'key': 'pause_all', 'label': '全部暂停'},
            {'key': 'resume_all', 'label': '全部继续', 'kind': 'primary'},
        ],
    }


def main() -> None:
    payload = json.load(sys.stdin)
    opt = payload.get('options') or {}
    action = str(opt.get('__action') or '')
    raw_payload = opt.get('__payload') or {}
    base = str(opt.get('url') or '').strip()
    if not base:
        print(json.dumps({'view': 'kv', 'values': [{'label': 'qBittorrent', 'value': '在设置里填 Web UI 地址'}]}, ensure_ascii=False))
        return
    client = Client(base, str(opt.get('username') or 'admin'), str(opt.get('password') or ''))
    try:
        client.login()
        print(json.dumps(build(opt, action, raw_payload if isinstance(raw_payload, dict) else {}, client), ensure_ascii=False))
    except Exception as exc:  # noqa: BLE001
        print(json.dumps({'view': 'kv', 'values': [{'label': 'qBittorrent', 'value': '连接失败'}], 'hint': str(exc)}, ensure_ascii=False))


if __name__ == '__main__':
    main()
