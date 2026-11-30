# 配置与组件

配置文件默认是 `config.yaml`，首次启动自动生成。页面上保存设置会重写整个文件，手写注释会丢失；想保留注释就手动改文件后重启。

## 全局配置

```yaml
title: 我的主页            # 页面标题
subtitle: 欢迎回来         # 副标题
theme: auto               # auto | dark | light
skin: zcode              # 界面主题：zcode | vercel | linear | github | catppuccin | nord
accent: ""                # 强调色，留空跟随主题品牌色（深色白 / 浅色黑）
font: sans                # sans | serif | kai | mono | rounded | custom
fontCustom: ""            # font 为 custom 时生效，填 font-family 栈
fontSize: 14              # 基础字号 12~18，全站字号标度跟着缩放
motion: full              # 界面动效 full | subtle | off
columns: 4                # 每行列数（移动端自动降为 1~2 列）

search:
  engine: bing
  engines:
    - {name: 必应,  key: bing,   url: "https://www.bing.com/search?q={q}"}
    - {name: 百度,  key: baidu,  url: "https://www.baidu.com/s?wd={q}"}
    - {name: 谷歌,  key: google, url: "https://www.google.com/search?q={q}"}

widgets:
  - id: weather            # 唯一 ID，留空会自动生成
    type: weather          # 组件类型
    title: 天气
    size: medium           # small | medium | large（2 列） | full（整行）
    x: 0                   # 窗口列坐标，0 起，可省略
    y: 0                   # 窗口行坐标，0 起，可省略
    w: 1                   # 窗口跨列，省略时按 size 推导
    h: 3                   # 窗口跨行，省略时按 size 推导
    options: {}            # 组件参数，见下表
```

## 窗口布局

桌面端（列数 ≥ 2、非触屏）每个组件都是一扇窗口：拖标题栏移动，拖上下左右和四角缩放，按 76px 行高和当前列宽吸附，窗口之间不允许重叠，落点被占用时预览框会变红并回弹。移动或缩放结束后，`x` `y` `w` `h` 写回 `config.yaml`；首次加载没有这些字段时按 `size` 自动排布并补全。

`size` 仍然保留，作为窄屏和首次排布的宽度提示：`small` 1 列 2 行、`medium` 1 列 3 行、`large` 2 列 3 行、`full` 整行 3 行。窗口最小 1 列 × 2 行；内容超出时卡片内部滚动。设置面板在桌面端从左侧滑入，打开时为主区让出 360px，但列数尽量保持不变，因此所有窗口仍然可见、可拖动和缩放；主题 / 列数 / 版本在左下角；屏幕窄于 760px 或触屏设备才回退成普通流式布局；设置面板左置只在 ≥961px 生效，更窄时仍从右侧滑出。卡片右键菜单提供编辑、刷新、重置窗口、删除和添加组件。

## 组件与参数

| 类型 | 说明 | 关键 options |
| --- | --- | --- |
| `weather` | 实况 + 5 日预报 | `latitude` `longitude` `location` `unit`(celsius/fahrenheit) `refresh` |
| `system` | CPU / 内存 / 磁盘 / 网络 / 负载 / 运行时长 | `path`(磁盘挂载点) `display`(graph 曲线 / bars 进度条 / rings 圆环) `refresh` |
| `docker` | 容器列表与状态（走 unix socket） | `socket` `all`(是否显示已停止) `refresh` |
| `rss` | RSS 2.0 / Atom 阅读器 | `url` `limit` `refresh` |
| `ipinfo` | 公网 IP 与归属地 | `refresh` |
| `httpcheck` | 批量站点可用性 | `urls`:[{name,url}] `timeout` `refresh` |
| `custom` | 任意 JSON 接口 + GJSON 取值 | `url` `method` `headers` `body` `fields` `refresh` |
| `chart` | 任意 JSON 接口 → 多序列面积 / 折线 / 柱状图 | `url` `method` `headers` `body` `series`:[{name,path,color}] `labelsPath` `kind` `unit` `max` `refresh` |
| `bookmarks` | 分组导航（纯前端渲染） | `links`:[{group,title,url,icon}] `columns` |
| `plugin-music` | 网易云歌单播放器（自带插件） | `playlist` `adapter`(meting/ncm) `api` `cookie` `autoBind` `level` `limit` `list` `refresh` |
| `plugin-github` | GitHub 仓库卡片 | `repo`(owner/repo) `token` `release` `refresh` |
| `plugin-lunar` | 节气 + 倒计时 | `countdowns`:[{name,date}] `refresh` |
| `plugin-qbittorrent` | 下载器状态，可暂停 / 继续 | `url` `username` `password` `limit` `showPaused` `refresh` |
| `plugin-jellyfin` | 正在播放的会话 | `url` `apiKey` `limit` `refresh` |
| `plugin-uptime` | Uptime Kuma 状态页 | `url` `slug` `onlyDown` `refresh` |
| `plugin-dnscheck` | 解析 / 证书检查 | `domains`:[{name,expect}] `port` `refresh` |
| `plugin-exchange` | 主要货币换算 | `base` `targets` `amount` `refresh` |
| `plugin-crypto` | 加密货币价格 / 24h / 市值 | `ids` `limit` `refresh` |
| `plugin-hackernews` | Hacker News 首页头条 | `limit` `minPoints` `refresh` |
| `plugin-github-user` | GitHub 用户资料 | `user` `token` `refresh` |
| `plugin-npm` | npm 包版本 / 许可证 / 体积 | `package` `refresh` |
| `plugin-rss` | RSS / Atom 订阅列表（rss2json） | `url` `limit` `refresh` |

### 导航书签的图标

`links[].icon` 有三种写法，按顺序判断：

| 写法 | 效果 |
| --- | --- |
| 留空 | 自动取站点 favicon：先请求 `https://<域名>/favicon.ico`，失败后退到 DuckDuckGo 图标服务，再失败显示首字母色块 |
| Emoji / 文字 | 直接当图标渲染，例如 `🐙`、`NAS` |
| 图片地址 | `https://…`、`//…`、`/local.png`、`data:image/…`，按 `<img>` 渲染，加载失败退回首字母 |

`url` 不写协议也能用（`github.com` 会按 `https://` 处理），favicon 就是从补全后的域名推导的。

### 音乐组件

`plugins/music.py` 是自带的播放器插件，装好后在「添加组件」里选「网易云歌单」：

```yaml
widgets:
  - id: music
    type: plugin-music
    title: 网易云歌单
    size: large
    options:
      playlist: "https://music.163.com/#/playlist?id=24381616"
      adapter: meting            # meting：公共接口免登录；ncm：自建 NeteaseCloudMusicApi
      api: "https://api.injahow.cn/meting/"
      cookie: ""                 # ncm 模式填 MUSIC_U=...，也可扫码自动填
      autoBind: true             # Cookie 存在且歌单为空时自动绑定「我喜欢的音乐」
      level: standard            # standard / higher / exhigh
      limit: 50
      list: true
      refresh: 3600
```

插件类组件的通用字段和视图协议见 [PLUGINS.md](PLUGINS.md)。

播放、切歌、进度条都在前端完成，刷新卡片不会打断正在播的曲目；没有封面的曲目显示音符占位。VIP / 版权曲目接口不给 `url`，会被过滤掉并在卡片底部提示。

配好音乐后，主内容底部会出现全局播放条（桌面端从左侧栏右侧开始，移动端贴底）。点「词」展开歌词面板，使用 Lyrica 做行级同步、滚动和点击跳转；纯音乐显示「纯音乐，请欣赏」。歌词优先取 Meting 返回的 LRC 地址，NCM 模式取 `/lyric`，当前抓取前 12 首。扫码、自建 API 和字段细节见 [MUSIC.md](MUSIC.md)。

### 界面动效

`motion` 控制切换 tab、拉起设置面板、弹窗、卡片入场的动画：

- `full`（默认）：位移 + 淡入，卡片按顺序错开 28ms；
- `subtle`：只淡入，去掉位移和缩放，弱机器更稳；
- `off`：动画和过渡全部关闭。

系统开了「减少动态效果」（`prefers-reduced-motion`）时，无论配置如何都会自动关闭位移类动画。

`system` 的曲线来自后台每 5 秒一次的采样，保留 120 个点（约 10 分钟）。历史随组件缓存一起返回，因此最多比实时值滞后一个 `refresh` 周期；服务重启后曲线从空开始重新积累。

在设置面板的 `display` 里切换视图：

- `graph`（默认）：CPU / 内存 / 磁盘 / 网络四条曲线，共享时间轴；
- `bars`：进度条，最省空间；
- `rings`：圆环仪表，适合只看当前水位。

![圆环视图](preview-rings.png)

## 自定义 API

以 GitHub 仓库信息为例：

```yaml
widgets:
  - id: golang
    type: custom
    title: golang/go
    size: medium
    options:
      url: https://api.github.com/repos/golang/go
      method: GET
      # headers: '{"Authorization":"Bearer xxx"}'
      fields:
        - {label: Stars, path: stargazers_count, unit: ⭐}
        - {label: Forks, path: forks_count, unit: 🍴}
        - {label: Issues, path: open_issues_count, unit: " "}
      refresh: 60
```

`path` 使用 [GJSON 语法](https://github.com/tidwall/gjson)，支持 `a.b.0.c`、`#.length`、`#` 取数组长度等。也可以在页面上点「添加组件 → 自定义 API」用表单配置。

## 图表 API

把任意返回数字数组的接口变成图表。以 Open-Meteo 的逐小时气温为例：

```yaml
widgets:
  - id: temp-chart
    type: chart
    title: 气温趋势
    size: medium
    options:
      url: https://api.open-meteo.com/v1/forecast?latitude=26.64&longitude=118.17&hourly=temperature_2m&forecast_days=1
      series:
        - {name: 气温, path: hourly.temperature_2m}
      labelsPath: hourly.time
      kind: area            # area | line | bar
      unit: °C
      max: 0                # 0 表示按数据自动计算 Y 轴
      refresh: 300
```

![图表组件](preview-chart.png)

`series[].path` 支持：

- 普通数字数组：`[12.3, 13.1, ...]`；
- 对象数组：`[{"value": 12.3}, ...]`；
- Prometheus range 的 `[时间戳, "值"]` 二元组；
- 整个响应就是数组时，`path` 可以留空。

多条序列会按最短长度对齐；`labelsPath` 指向时间或分类数组，前端会自动把 ISO 时间缩成 `HH:MM`，并把刻度收成首 / 中 / 尾三个。

## 界面主题

「设置 → 外观 → 界面主题」提供 6 套配色，每套都带深色和浅色两版，跟随上面的主题设置切换；切换即时预览，保存后写入 `config.yaml` 的 `skin`：

| `skin` | 名称 | 特征 |
| --- | --- | --- |
| `zcode` | 默认 | 中性灰阶，圆角较大 |
| `vercel` | 黑白 | 纯黑 / 纯白，细边框，直角感 |
| `linear` | 靛蓝 | 近黑底 + 靛蓝强调色 |
| `github` | 代码 | GitHub 深色 / 浅色底，蓝色强调 |
| `catppuccin` | 紫调 | 深紫灰底，淡紫强调 |
| `nord` | 极地 | 蓝灰底，冰蓝强调 |

主题只覆盖颜色、圆角和强调色变量，自定义 CSS 仍然优先生效；`accent` 留空时跟随所选主题的品牌色。想微调某套主题，在自定义 CSS 里针对 `html[data-skin="nord"]` 覆盖同名变量即可。

## 字体与字号

右上角「设置 → 外观」可以直接切换字体，选择后即时预览；「恢复默认字体」回到 `sans` + 14px。保存后写入 `config.yaml`：

| `font` | 效果 |
| --- | --- |
| `sans` | 系统无衬线，默认 |
| `serif` | 宋体 / 衬线，适合阅读型主页 |
| `kai` | 楷体 / 文楷，优先本机 LXGW WenKai、Kaiti SC |
| `mono` | 等宽 / 代码风，整站等宽 |
| `rounded` | 圆体，优先 SF Pro Rounded、HarmonyOS Sans、MiSans |
| `custom` | 使用 `fontCustom` 里的字体栈 |

![宋体效果](preview-font-serif.png)

```yaml
font: custom
fontCustom: "LXGW WenKai", "Noto Serif SC", serif
```

想用本机没有的字体，先在「自定义 CSS」里用 `@font-face` 引入字体文件，再把 `fontCustom` 写成同一个 `font-family` 名。数字部分仍走 `--font-mono`，保持对齐；如果连数字也要换，在自定义 CSS 里覆盖 `--font-mono`。

## 自定义 CSS

两种方式：

1. **页面内编辑**（推荐）：右上角「设置」→ 外观 → 自定义 CSS →「预览」→「保存」。内容写入 `data/custom.css`，重启不丢。
2. **改源码**：修改 `web/css/style.css` 后重新 `go build`。

主题变量（在自定义 CSS 里覆盖即可）：

```css
[data-theme="dark"] {          /* 也可以写 :root，两套主题同时生效 */
  --color-background: #161616; /* 页面底色 */
  --color-header: #202020;     /* 标题栏 / 状态栏 */
  --color-panel: #202020;      /* 结构面板 */
  --color-sidebar: #161616;    /* 左侧栏 */
  --color-card: #2b2b2b;       /* 内容卡片 */
  --color-surface: rgba(255,255,255,.05);

  --color-foreground: #f5f5f5;              /* 正文 */
  --color-foreground-subtle: rgba(212,212,212,.60);   /* 次级文案 */
  --color-foreground-subtlest: rgba(212,212,212,.30); /* 弱元数据 */

  --color-brand: #ffffff;                   /* 单色品牌 */
  --color-primary: #ffffff;
  --color-primary-foreground: #000000;

  --color-border: rgba(255,255,255,.10);
  --color-border-hover: rgba(255,255,255,.15);
}

:root {
  --radius-xl: 12px;   /* 卡片 */
  --radius-lg: 8px;    /* 控件 */
  --radius-md: 6px;    /* 嵌套控件 */
  --radius-sm: 4px;
  --font-sans: ui-sans-serif, system-ui, sans-serif; /* 页面字体，设置面板会覆盖 */
  --font-mono: ui-monospace, SFMono-Regular, monospace; /* 数字 / 时间 */
  --ui-font-size: 14px; /* 只改这一处，全站字号标度跟着缩放 */
  --accent: var(--color-brand); /* 强调色，页面设置可覆盖 */
}
```

常用示例：

```css
.card { border-radius: 8px; }          /* 卡片改小圆角 */
.card { background: #24242a; }         /* 只改卡片底色 */
[data-theme="dark"] { --color-background: #101014; }
.statusbar { display: none; }          /* 隐藏底部状态栏 */
body { font-family: "LXGW WenKai", serif; } /* 也可在设置里切换，或覆盖 --font-sans */
```

字号请改 `--ui-font-size`，不要改 `html` 根字号；圆角和间距不随字号缩放，这是 ZCode 的约束。
