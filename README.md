# go-homepage

一个用 Go 编写的个人主页 / 导航 Dashboard。**单二进制部署、前端零构建**，内置时钟、搜索、导航书签，并可接入天气、系统指标、Docker、RSS、公网 IP、站点监控、任意 JSON API 等数据源；支持在网页里可视化增删组件、拖拽排序、调整主题与**自定义 CSS**。

界面按 [ZCode](https://github.com/zai-org/ZCode) 的设计系统重做：中性灰底色、单色品牌、12/8/6px 圆角层级、`text-ui` 字号标度、靠边框和背景对比分层，不用渐变和发光阴影。

![预览](docs/preview.png)

## 特性

- **单文件部署**：前端资源通过 `embed` 打进二进制，`go build` 完直接运行。
- **开箱即用**：首次启动自动生成 `config.yaml`，内置 6 个示例组件。
- **组件化**：天气（Open-Meteo，免 Key）、本机 CPU/内存/磁盘（进度条 / 曲线 / 圆环三种视图，含最近 10 分钟曲线）、Docker 容器、RSS/Atom、公网 IP、站点监控、自定义 API、图表 API、导航书签。
- **Python 插件**：把 `.py` 丢进 `plugins/` 就能扩展组件，支持键值、图表、表格、列表、文本五种视图；插件自带配置字段，Go 负责调度与缓存。
- **可视化编辑**：右上角「设置」进入面板，可添加 / 编辑 / 删除组件、拖拽排序、切换尺寸，改动实时预览。
- **外观自定义**：深色 / 浅色 / 跟随系统、强调色、每行列数、字体（无衬线 / 宋体 / 楷体 / 等宽 / 圆体 / 自定义）与基础字号，以及完整的自定义 CSS 编辑器（实时预览 + 持久化）。
- **ZCode 风格布局**：标题栏 + 左侧导航 + 主区卡片 + 底部状态栏，两种主题都是中性灰 + 单色品牌，信息密度高、键盘可用。
- **后端缓存**：组件结果按 `refresh` 秒缓存，并发请求用 singleflight 合并，避免打爆上游。
- **零外部依赖**：只依赖 Go 标准库 + `gopsutil` / `gjson` / `yaml.v3` / `singleflight`。

## 快速开始

```bash
# 需要 Go 1.23+
go build -o go-homepage .

./go-homepage -addr :8080 -config config.yaml -data ./data -plugins ./plugins
```

浏览器打开 <http://localhost:8080>。

命令行参数：

| 参数 | 默认值 | 说明 |
| --- | --- | --- |
| `-addr` | `:8080` | HTTP 监听地址 |
| `-config` | `config.yaml` | 配置文件路径（不存在时自动生成） |
| `-data` | `./data` | 数据目录，存放 `custom.css` 等 |
| `-plugins` | `./plugins` | Python 插件目录，不存在则跳过 |
| `-python` | `python3` | Python 解释器路径 |
| `-v` | `false` | 输出调试日志 |

## 界面

同一套 ZCode token 下的深色 / 浅色主题，以及设置面板：

![浅色主题](docs/preview-light.png)

「本机状态」组件支持三种视图，在设置面板的 `display` 里切换：

- `graph`（默认）：CPU / 内存 / 磁盘 / 网络四条曲线，共享时间轴，保留最近 10 分钟；
- `bars`：进度条，最省空间；
- `rings`：圆环仪表，适合只关心当前水位。

![圆环视图](docs/preview-rings.png)

![设置面板](docs/preview-editor.png)

## 目录结构

```
go-homepage/
├── main.go                  # 入口：参数解析、启动 HTTP 服务、优雅退出
├── config.yaml              # 配置（首次运行自动生成）
├── internal/
│   ├── config/config.go     # 配置结构、默认值、校验、原子写入
│   ├── server/server.go     # HTTP 路由、静态资源、自定义 CSS、日志
│   └── widgets/             # 组件实现 + 注册表 + 缓存
│       ├── base.go          # Registry / Preset / 选项工具 / HTTP 工具
│       ├── weather.go  system.go  docker.go  rss.go
│       ├── ipinfo.go  httpcheck.go  custom.go  bookmarks.go
│       └── *_test.go
└── web/                     # 前端（embed 进二进制）
    ├── index.html
    ├── css/style.css
    └── js/app.js
```

## 配置

### 全局

```yaml
title: 我的主页            # 页面标题
subtitle: 欢迎回来         # 副标题
theme: auto               # auto | dark | light
accent: ""                # 强调色，留空跟随主题品牌色（深色白 / 浅色黑）
font: sans                # sans | serif | kai | mono | rounded | custom
fontCustom: ""            # font 为 custom 时生效，填 font-family 栈
fontSize: 14              # 基础字号 12~18，全站字号标度跟着缩放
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
    options: {}            # 组件参数，见下表
```

> 页面上保存设置会用默认格式重写 `config.yaml`，手写注释会丢失。想保留注释请手动改文件后重启。

### 组件与参数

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

> `system` 的曲线来自后台每 5 秒一次的采样，保留 120 个点（约 10 分钟）。历史随组件缓存一起返回，因此最多比实时值滞后一个 `refresh` 周期；服务重启后曲线从空开始重新积累。

### 自定义 API 示例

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

### 图表 API 示例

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

![图表组件](docs/preview-chart.png)

`series[].path` 支持：

- 普通数字数组：`[12.3, 13.1, ...]`；
- 对象数组：`[{"value": 12.3}, ...]`；
- Prometheus range 的 `[时间戳, "值"]` 二元组；
- 整个响应就是数组时，`path` 可以留空。

多条序列会按最短长度对齐；`labelsPath` 指向时间或分类数组，前端会自动把 ISO 时间缩成 `HH:MM`，并把刻度收成首 / 中 / 尾三个。

### Python 插件

插件放在 `plugins/` 下，启动时自动扫描。单文件和目录两种写法都支持：

```
plugins/
├── hello.py            # 单文件：元信息写在首行注释
├── disk.py
└── myplugin/
    ├── plugin.json     # 可选；不写就全用脚本里的 PLUGIN_META
    └── main.py
```

单文件插件示例：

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

Go 会把下面的 JSON 从 stdin 传给插件：

```json
{"version":1,"plugin":"hello","options":{"name":"世界"}}
```

插件把 JSON 打到 stdout 即可。`view` 支持：

| view | 输出形状 |
| --- | --- |
| `kv` | `{"values":[{"label","value","unit"}]}` |
| `chart` | 与图表组件相同：`series:[{name,values}]`、`kind`、`labels`、`unit`、`max` |
| `table` | `columns:[{key,label}]`、`rows:[{key:value}]` 或二维数组 |
| `list` | `items:[{title,meta,url}]` |
| `text` | `{"text":"多行文本"}` |
| `raw` | 其他 JSON 原样展示 |

元信息字段：`name`（类型会变成 `plugin-<name>`）、`title`、`description`、`size`（small/medium/large/full）、`refresh`、`entry`（目录插件入口，默认 `main.py`）、`fields`（和内置组件相同的表单字段）、`defaultOptions`。也可以写成 `plugin.json`。

![Python 插件](docs/preview-plugins.png)

限制与安全：

- 单次执行超时 20 秒，stdout 上限 4MB；非 0 退出码会把 stderr 摘要显示在卡片错误里；
- 结果按 `refresh` 走组件缓存，不会每次刷新都起进程；
- 插件以服务进程的用户身份执行，**没有沙箱**，只放可信脚本；公网部署前先加认证；
- 改脚本内容即时生效；新增插件 / 改元信息后重启服务或容器；
- Docker 镜像已装 `python3`，`docker-compose.yml` 默认把 `./plugins` 只读挂进容器。

### 字体与字号

右上角「设置 → 外观」可以直接切换字体，选择后即时预览，下方的「永和九年」字样会跟着变；「恢复默认字体」一键回到 `sans` + 14px。保存后写入 `config.yaml`：

| `font` | 效果 |
| --- | --- |
| `sans` | 系统无衬线，默认 |
| `serif` | 宋体 / 衬线，适合阅读型主页 |
| `kai` | 楷体 / 文楷，优先本机 LXGW WenKai、Kaiti SC |
| `mono` | 等宽 / 代码风，整站等宽 |
| `rounded` | 圆体，优先 SF Pro Rounded、HarmonyOS Sans、MiSans |
| `custom` | 使用 `fontCustom` 里的字体栈 |

![宋体效果](docs/preview-font-serif.png)

自定义字体示例：

```yaml
font: custom
fontCustom: "LXGW WenKai", "Noto Serif SC", serif
```

想用本机没有的字体，先在「自定义 CSS」里用 `@font-face` 引入字体文件，再把 `fontCustom` 写成同一个 `font-family` 名。数字部分仍走 `--font-mono`，保持对齐；如果连数字也要换，在自定义 CSS 里覆盖 `--font-mono`。

### 自定义 CSS

两种方式：

1. **页面内编辑**（推荐）：右上角「设置」→ 外观 → 自定义 CSS → 「预览」→「保存」。内容写入 `data/custom.css`，重启不丢。
2. **改源码**：直接修改 `web/css/style.css` 后重新 `go build`。

主题变量（全部来自 ZCode 设计系统，在自定义 CSS 里覆盖即可）：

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

> 字号请改 `--ui-font-size`，不要改 `html` 的根字号；圆角和间距不随字号缩放，这是 ZCode 的约束。
> 本仓库配套的前端 Skill 在 `~/.doubao/agent_mode/workspace/.skills/zcode-ui-design/`（`SKILL.md` + `references/tailwind-tokens.md`），后续改 UI 可直接复用其中的 token 表与规则清单。

## HTTP API

| 方法 | 路径 | 说明 |
| --- | --- | --- |
| GET | `/api/health` | 健康检查 |
| GET | `/api/config` | 读取配置 |
| PUT | `/api/config` | 保存配置（整体覆盖） |
| GET | `/api/presets` | 组件元信息（前端表单据此生成） |
| GET | `/api/widgets/{id}` | 拉取组件数据，`?refresh=1` 跳过缓存 |
| POST | `/api/preview` | 临时预览某个组件配置，不入缓存 |
| GET / PUT | `/api/custom.css` | 读取 / 保存自定义 CSS |

`/api/widgets/{id}` 返回：

```json
{ "ok": true, "data": { "...": "组件相关" }, "at": 1795851979 }
```

失败时 `ok: false` 并带 `error` 字段，前端直接在卡片里展示错误。

## 部署

### systemd

```ini
# /etc/systemd/system/go-homepage.service
[Unit]
Description=go-homepage
After=network.target

[Service]
ExecStart=/opt/go-homepage/go-homepage -addr :8080 -config /opt/go-homepage/config.yaml -data /opt/go-homepage/data
Restart=always
RestartSec=3
User=www-data

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl enable --now go-homepage
```

### Docker

```bash
touch config.yaml          # 先建好文件，避免被挂载成目录
docker compose up -d --build
```

访问 <http://localhost:8080>。需要 Docker 组件时，取消 `docker-compose.yml` 里 socket 那行注释，并把 `data` 目录权限交给容器内的 `app` 用户（uid 10001）。

### Nginx 反向代理

```nginx
location / {
    proxy_pass http://127.0.0.1:8080;
    proxy_set_header Host $host;
    proxy_set_header X-Real-IP $remote_addr;
    proxy_http_version 1.1;
}
```

## 说明

- **默认无鉴权**，请部署在内网或通过反向代理加 Basic Auth / SSO。公网暴露前务必加认证。
- 天气使用 Open-Meteo（免费、无需 Key）；公网 IP 依次尝试 ipapi.co → ipwho.is → ip-api.com。
- 组件请求默认 25 秒超时，失败会在卡片里显示错误并按 `refresh` 周期重试。
- 服务端不持久化组件数据，重启后首次加载会重新拉取。

## Roadmap

- [ ] 可选的访问令牌 / Basic Auth
- [x] 图表 API 组件（面积 / 折线 / 柱状，多序列）
- [x] 配置导入 / 导出 JSON
- [ ] iframe / 网页快照组件
- [ ] 配置热重载（监听文件变化）
- [ ] 组件市场
- [ ] PWA 与移动端手势

## License

MIT
