# Python 插件

从零开发的完整流程（含 JS 插件、调试与发布）见 [`PLUGIN-DEV.md`](PLUGIN-DEV.md)；本文只讲 Python 侧的目录、协议与自带插件。

插件放在 `plugins/` 下，启动时自动扫描。单文件和目录两种写法都支持：

```text
plugins/
├── hello.py            # 单文件：元信息写在首行注释
├── disk.py
└── myplugin/
    ├── plugin.json     # 可选；不写就全用脚本里的 PLUGIN_META
    └── main.py
```

单文件示例：

```python
#!/usr/bin/env python3
# PLUGIN_META: {"name":"hello","title":"Python 插件示例","size":"small","refresh":60,"fields":[{"key":"name","label":"称呼","type":"text","default":"世界"}]}
import json, sys

payload = json.load(sys.stdin)
options = payload.get("options") or {}
print(json.dumps({
    "view": "kv",
    "values": [
        {"label": "问候", "value": f"你好，{options.get('name', '世界')}！"},
    ],
}, ensure_ascii=False))
```

Go 通过 stdin 传入：

```json
{"version":1,"plugin":"hello","options":{"name":"世界"}}
```

插件把 JSON 打到 stdout 即可。

## 输出视图

| view | 输出形状 |
| --- | --- |
| `kv` | `{"values":[{"label","value","unit"}]}` |
| `chart` | 与图表组件相同：`series:[{name,values}]`、`kind`、`labels`、`unit`、`max` |
| `table` | `columns:[{key,label}]`、`rows:[{key:value}]` 或二维数组 |
| `list` | `items:[{title,meta,url}]` |
| `text` | `{"text":"多行文本"}` |
| `audio` | `{"tracks":[{"name","artist","url","cover"}],"list":true,"hint":""}`，由核心画成播放器 |
| `html` | `{"html":"..."}` 原样插入，仅给可信插件用 |
| `raw` | 其他 JSON 原样展示 |

## 元信息

可以写在脚本首行 `# PLUGIN_META: {...}`，也可以放到目录的 `plugin.json`：

| 字段 | 说明 |
| --- | --- |
| `name` | 插件名，组件类型会变成 `plugin-<name>` |
| `title` | 默认卡片标题 |
| `description` | 添加组件面板里的说明 |
| `size` | `small` / `medium` / `large` / `full` |
| `refresh` | 默认刷新秒数，5~86400 |
| `entry` | 目录插件的入口脚本，默认 `main.py` |
| `fields` | 配置字段，和内置组件的表单字段相同；`"secret": true` 会渲染成密码框 |
| `settingsHtml` | 追加在设置表单末尾的自定义 HTML，用来写说明或放自己的控件 |
| `defaultOptions` | 默认参数 |

`fields` 会自动生成设置表单；没写 `refresh` 字段时，Go 会补一个数字输入。

## 添加组件

重启服务后，新插件会出现在「添加组件」列表，类型为 `plugin-<name>`。配置写法和普通组件一致：

```yaml
widgets:
  - id: plugin-disk
    type: plugin-disk
    title: 磁盘用量
    size: medium
    options:
      path: /
      refresh: 120
```

## 按钮与动作

插件返回里可以带 `actions`，卡片底部会长出按钮；列表项也能各自带 `actions`：

```json
{
  "view": "list",
  "items": [
    {"title": "Ubuntu ISO", "meta": "下载中 · 42%", "id": "hash0", "actions": [{"key": "pause", "label": "暂停"}]}
  ],
  "actions": [{"key": "pause_all", "label": "全部暂停"}, {"key": "resume_all", "label": "全部继续", "kind": "primary"}]
}
```

点按钮后，服务端会带着 `__action` 和 `__payload` 重新执行插件（不走缓存）：

```json
{"version":1,"plugin":"qbittorrent","options":{"__action":"pause","__payload":{"id":"hash0"},"url":"..."}}
```

插件自己判断 `options["__action"]`，执行完返回新的完整视图即可，前端会整块重绘。`kind` 可选 `primary` / `danger`，只影响按钮配色。

## 播放器视图

`view: "audio"` 只负责给数据，播放/暂停、上下曲、进度条、歌单高亮都由前端统一处理：

```json
{
  "view": "audio",
  "tracks": [
    {"name": "夜航星", "artist": "不才", "url": "https://.../1.mp3", "cover": "https://.../1.jpg"}
  ],
  "list": true,
  "hint": "抓取失败或跳过版权曲目时的提示"
}
```

没有 `url` 的曲目会被前端过滤；`list: false` 只留播放条。仓库自带 `plugins/music.py`：

- `adapter: meting` + 公共接口 `https://api.injahow.cn/meting/`，免登录抓公开歌单。
- `adapter: ncm` 指向自建 [NeteaseCloudMusicApi](https://github.com/Binaryify/NeteaseCloudMusicApi)，`cookie` 填 `MUSIC_U=...` 可读自己的私密歌单，`level` 选音质。
- 服务端 `urllib` 请求，没有 CORS 限制；插件本身只做「歌单 ID → 可播地址」的转换。

## 自带插件

| 插件 | 说明 |
| --- | --- |
| `github.py` | 仓库 stars / fork / issue / 最近提交 / 最新 Release，填 token 可提高限额 |
| `lunar.py` | 二十四节气 + 倒计时；装了 `lunardate` 或 `zhdate` 时显示农历 |
| `qbittorrent.py` | 下载速度、任务进度，支持单个任务和全部暂停 / 继续 |
| `jellyfin.py` | 正在播放的会话、进度、设备 |
| `uptime.py` | Uptime Kuma 状态页心跳与 24 小时可用率 |
| `dnscheck.py` | 域名 A/AAAA 解析、期望 IP 对比、HTTPS 证书剩余天数 |
| `music.py` | 网易云歌单播放器 |
| `exchange.py` | 汇率换算（currency-api） |
| `crypto.py` | 加密货币价格、24h 涨跌、市值（Coinlore） |
| `hackernews.py` | Hacker News 首页头条（Algolia） |
| `github_user.py` | GitHub 用户资料 |
| `npm.py` | npm 包版本 / 许可证 / 体积 |
| `rss.py` | RSS / Atom 订阅列表（rss2json） |

![Python 插件](preview-plugins.png)

## 限制与安全

- 单次执行超时 20 秒，stdout 上限 4MB；非 0 退出码会把 stderr 摘要显示在卡片错误里。
- 结果按 `refresh` 走组件缓存，不会每次刷新都起进程。
- 插件以服务进程的用户身份执行，**没有沙箱**，只放可信脚本；公网部署前先加认证。
- 改脚本内容即时生效；新增插件 / 改元信息后重启服务或容器。
- Docker 镜像已装 `python3`，`docker-compose.yml` 默认把 `./plugins` 只读挂进容器。

运行参数：

```bash
./go-homepage -plugins ./plugins -python python3
```
