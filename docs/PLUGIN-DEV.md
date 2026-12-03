# 插件开发指南

从零写一个插件，到它出现在卡片上、能刷新、能点按钮，最后发布进仓库。契约以 [`PLUGIN-SPEC.md`](PLUGIN-SPEC.md) 为准，本文负责“怎么落地”。

- 想先看协议速查：`PLUGIN-SPEC.md`
- 想发布进官方清单：`PLUGIN-STORE.md`、`PLUGIN-REVIEW.md`
- 本文示例都能在仓库里找到对应实现：`static/plugins/`（JS）、`plugins/`（Python）

## 1. 两条链路

插件有两种运行时，共用同一套“返回结构化数据、由首页统一渲染”的模型：

```text
浏览器 JS 插件                         Go Python 插件
static/plugins/*.js                    plugins/*.py 或 plugins/<name>/
        │                                      │
        │ import() → run(ctx)                  │ python3 脚本，stdin/stdout JSON
        ▼                                      ▼
  视图对象 {view, values, ...}          视图对象 {view, values, ...}
        │                                      │
        └──────────► 同一个渲染器 ◄────────────┘
              kv / chart / table / list / text / audio / html / raw
```

关键约束：**插件只产出数据，不碰 DOM，也不决定卡片长什么样**。布局、配色、表格、播放器都由首页的渲染器负责，插件换主题也不用改代码。

一次完整的取数过程：

1. 首页按 `refresh` 到点触发，请求 `/api/widgets/<id>`（Go 版）或直接 `run(ctx)`（静态版）；
2. Go 版先查缓存（键 = 类型 + 卡片 id + options 哈希），命中就返回，未命中才起进程；
3. 插件返回视图对象；宿主补上 `latencyMs`、`updatedAt` 后交给渲染器；
4. 用户点动作按钮，宿主带着 `__action` / `__payload` 重新执行一次，整块重绘。

## 2. 选哪种运行时

| | JS 插件 | Python 插件 |
| --- | --- | --- |
| 跑在哪 | 用户浏览器（Web Worker 优先） | 服务器进程 |
| 能访问 | 公开 CORS 接口、`localStorage` 风格的插件存储 | 任意网络、内网服务、本机文件、环境变量 |
| 不能访问 | 本机系统、无 CORS 的接口、需要密钥且不能暴露给浏览器的服务 | 用户浏览器里的状态（除非自己传） |
| 安装 | 官方清单一键装，或填 URL / 粘贴代码 | 放进 `plugins/`，重启服务 |
| 适合 | 天气、汇率、公开 API、纯前端计算 | NAS 状态、Docker、qBittorrent、RSS 代理、要 Cookie 的服务 |

判断标准很简单：**数据需不需要密钥或内网**。需要，就写 Python；纯公开数据，JS 更省事，静态版也能用。

## 3. JS 插件

### 3.1 最小可用

`static/plugins/hello.js`：

```js
export default {
  id: 'hello',
  name: 'Hello 插件',

  async run(ctx) {
    return {
      view: 'kv',
      values: [
        { label: '消息', value: '来自 JS 插件' },
        { label: '运行位置', value: ctx.env.worker ? 'Web Worker' : '页面主线程' },
        { label: '时区', value: ctx.env.timezone },
      ],
    };
  },
};
```

在静态版里添加一个 `jsplugin` 卡片，地址填 `./plugins/hello.js` 就能看到。没有构建步骤，浏览器直接 `import()`。

### 3.2 模块契约

默认导出一个对象：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `id` | 是 | kebab-case，必须与 `store.json` 条目一致 |
| `name` | 是 | 展示名称 |
| `run` | 是 | `async run(ctx) => View`，必须返回对象 |
| `settings` | 否 | 设置项声明，渲染进「编辑组件」表单 |
| `settingsHtml` | 否 | 设置表单末尾的补充 HTML，只放可信内容 |

`settings` 不是装饰：编辑卡片时宿主会**重新 import 这个模块**读取它，所以模块顶层不要做重活、不要发请求、不要依赖 DOM。设置值直接写进 `widget.options`，`run` 里通过 `ctx.options` 读。

### 3.3 ctx

| 成员 | 说明 |
| --- | --- |
| `ctx.env.worker` | 是否在 Worker 中执行 |
| `ctx.env.timezone` / `language` / `pageUrl` / `now` | 浏览器环境与 ISO 时间 |
| `ctx.options` | 卡片选项，含插件自己的设置项；动作触发时多出 `__action` / `__payload` |
| `await ctx.fetchJson(url, options)` | CORS JSON 请求，默认 15 秒；`options.method` / `headers`（对象或 JSON 字符串）/ `body` / `timeout`（1–30 秒） |
| `ctx.pickPath(obj, 'a.b.0.c')` | 点路径取值；`#` 取数组长度或对象键数 |
| `ctx.fmtBytes(n)` | 字节格式化 |
| `await ctx.storageEstimate()` | `navigator.storage.estimate()` |
| `ctx.sleep(ms)` | 延时 Promise |
| `await ctx.storage.get/set/remove/keys` | 插件私有存储，见 3.5 |

`fetchJson` 只接受 JSON 响应，非 2xx、非 JSON、超时都会抛出可读错误。接口返回纯文本时要自己 `fetch`（会在 CI 里被标警告，需要在 PR 说明用途）。

### 3.4 设置项

```js
settings: [
  { key: 'repo', label: '仓库', type: 'text', placeholder: 'owner/repo', hint: '必填' },
  { key: 'token', label: 'Token', type: 'text', secret: true },
  { key: 'adapter', label: '接口', type: 'select', default: 'meting',
    options: [{ value: 'meting', label: 'Meting' }, { value: 'ncm', label: 'NCM' }] },
  { key: 'limit', label: '最多条数', type: 'number', default: 20 },
  { key: 'showMeta', label: '显示详情', type: 'switch', default: true },
  { key: 'links', label: '链接', type: 'list',
    columns: [{ key: 'title', label: '标题' }, { key: 'url', label: '地址' }] },
]
```

| type | 渲染 |
| --- | --- |
| `text` | 单行输入，`secret: true` 变密码框 |
| `number` | 数字输入 |
| `textarea` | 多行文本；对象会被格式化成 JSON |
| `select` | 下拉，需 `options: [{value,label}]` |
| `switch` | 复选框，值为布尔 |
| `list` | 行编辑器，需 `columns: [{key,label,placeholder?}]` |

每条至少给 `key`、`label`，强烈建议给 `default`。`run` 里不要假设某项一定存在，统一按缺省值处理：

```js
const limit = Math.max(1, Math.min(200, Number(ctx.options.limit) || 20));
```

`secret` 只是输入框遮罩，**不是加密**：值仍明文存在配置里，静态版还在 `localStorage`。不要内置任何密钥，让用户自己填。

### 3.5 存储与动作

插件存储由宿主提供，前缀 `mypage.plugin.`，值为 JSON，单值上限 100 KB。Worker 里通过消息桥访问，所以是异步的；主线程里也保持 `await` 写法，代码两边通用。

```js
async run(ctx) {
  const count = (await ctx.storage.get('count', 0)) + 1;
  await ctx.storage.set('count', count);
  return {
    view: 'kv',
    values: [{ label: '刷新次数', value: count }],
    actions: [
      { key: 'reset', label: '清零', kind: 'danger' },
    ],
  };
}
```

动作不是独立接口，宿主会带着 `__action` 重新跑整个 `run`：

```js
async run(ctx) {
  if (ctx.options.__action === 'reset') await ctx.storage.set('count', 0);
  // ...正常取数
}
```

所以动作必须**幂等**、状态自己持久化；抛错会以 toast 显示，卡片保持原样。

列表项也能各自带动作，`__payload` 会收到 `{ id }`：

```js
items: [{ title: '任务 A', id: 'a1', meta: '42%', actions: [{ key: 'pause', label: '暂停' }] }]
```

`kind` 可选 `primary` / `danger`，只影响按钮配色。列表项有 `actions` 时不再渲染成链接。

### 3.6 视图

| view | 形状 | 说明 |
| --- | --- | --- |
| `kv` | `values: [{ label, value, unit? }]` | 键值网格；不写 `values` 时会退化展示标量字段 |
| `chart` | `series: [{ name, values, color? }]`、`labels?`、`kind?`、`unit?`、`max?`、`min?` | `kind` 为 `area`（默认）/ `line` / `bar`；`color` 只认 `#rrggbb`，否则用主题色 |
| `table` | `columns?: [{ key, label }]`、`rows` | `rows` 可以是对象数组或二维数组；最多 200 行 |
| `list` | `items: [{ title, meta?, url?, id?, actions? }]` | 最多 100 条；`url` 只允许 `http(s)://` 或 `/` 开头 |
| `text` | `text` | 预格式化文本，等宽显示 |
| `audio` | `tracks: [{ name, artist, url, cover?, lrc?, tlrc? }]`、`list?`、`hint?` | 播放器；无 `url` 的曲目被过滤 |
| `html` | `html` | 原样插入，只给自己的可信插件用 |
| `raw` | 任意对象 | JSON 原样展示，调试用 |

不写 `view` 时按 `values` → `series` → `rows` → `items` → `tracks` → `html` → `text` 的顺序猜。猜不准就显式写。

通用附加字段：

- `latencyMs`：执行耗时，显示在卡片底部；
- `updatedAt`：Unix 秒，缺省用当前时间；
- `hint`：空数据或失败时的说明，比空卡片友好；
- `warning`：底部附加警告；
- `actions`：卡片底部动作条。

图表的一个实际例子见 `static/plugins/sine.js`（本地生成曲线，演示 `chart` + `labels`）；音频见 `static/plugins/music.js`（歌单 → 可播地址，`lrc` / `tlrc` 既可以是 LRC 文本，也可以是允许 CORS 的 URL，播放器会按需拉取）。

### 3.7 执行环境与限制

- 默认在 `static/js/plugin-worker.js` 的 Worker 中执行；Worker 不可用或执行失败会**自动在主线程重试一次**，两次都失败才显示错误。
- 超时由卡片选项 `timeout` 控制，默认 8 秒，范围 1–30 秒；超时会终止 Worker。
- Worker 里没有 DOM，也拿不到 `window` / `document` / 原生 `localStorage`，这是有意的：**Worker 不是安全边界**，它只是防止插件卡住页面。
- 同一模块会被浏览器缓存，所以官方安装时给 `pluginUrl` 追加 `?v=<version>`，发布新版本必须改版本号。
- 单文件建议不超过 300 KB；官方审查脚本会检查这一条。
- 也可以把代码直接粘贴到卡片的「脚本内容」里（`pluginCode`），优先于地址；适合临时调试，不进入官方清单。

### 3.8 本地调试

```bash
cd static && python3 -m http.server 8974
# 打开 http://127.0.0.1:8974/
# 组件 → 添加 → JS 插件，地址填 ./plugins/你的插件.js
```

- 浏览器控制台里可以手动跑一遍：`const m = await import('/plugins/sine.js'); await m.default.run({options:{},env:{},fetchJson, ...})`；
- 改文件后刷新页面即可，不需要重新构建；
- 只改 `settings` 时，重新打开「编辑组件」就会重新读取模块；
- 语法检查：`node --check static/plugins/你的插件.js`。

## 4. Python 插件

### 4.1 目录与加载

启动时扫描 `-plugins` 目录（默认 `./plugins`），两种写法等价：

```text
plugins/
├── hello.py                 # 单文件，元信息写在首行注释
└── myplugin/
    ├── plugin.json          # 可选；缺省时读脚本首部的 PLUGIN_META
    └── main.py              # 默认入口；没有 main.py 时回退 plugin.py
```

加载规则（`internal/widgets/plugin.go`）：

- 跳过以 `.` 或 `_` 开头的文件和目录；
- 只认 `.py` 单文件和含 `main.py` / `plugin.py` 的目录；
- `plugin.json` 的 `entry` 只能是插件目录内的 `.py` 文件名，不能带路径；
- `name` 统一转小写，非 `[a-z0-9-]` 替换成 `-`，注册类型为 `plugin-<name>`，重名会报错；
- 改脚本内容即时生效；**新增插件或改元信息需要重启**。

### 4.2 元信息

单文件写在脚本开头：

```python
#!/usr/bin/env python3
# PLUGIN_META: {"name":"hello","title":"Python 插件示例","description":"读取参数并问候","size":"small","refresh":60,"fields":[{"key":"name","label":"称呼","type":"text","default":"世界"}]}
```

目录插件可以写 `plugin.json`，字段相同：

| 字段 | 说明 |
| --- | --- |
| `name` | 插件名，决定组件类型 `plugin-<name>` |
| `title` | 默认卡片标题，也用于「添加组件」列表 |
| `description` | 面板说明 |
| `size` | `small` / `medium` / `large` / `full`，默认 `medium` |
| `refresh` | 默认刷新秒数，夹到 5–86400，缺省 60 |
| `entry` | 目录插件入口，默认 `main.py` |
| `fields` | 配置字段，最多 24 个；`key` 只允许 `[A-Za-z0-9_-]`，非法类型降级为 `text` |
| `defaultOptions` | 默认参数，覆盖字段默认值 |
| `settingsHtml` | 设置表单末尾的补充 HTML |

`fields` 与 JS 的 `settings` 同构：`text` / `number` / `textarea` / `select` / `switch` / `list`，`secret: true` 渲染成密码框，`list` 需要 `columns`。没有 `refresh` 字段时，服务端会自动补一个「刷新间隔（秒）」。

### 4.3 请求与响应协议

Go 以子进程方式执行脚本，工作目录是插件所在目录，stdin 一行 JSON，stdout 一行 JSON：

```json
{"version":1,"plugin":"hello","options":{"name":"世界","refresh":60}}
```

```python
import json, sys

payload = json.load(sys.stdin)
options = payload.get("options") or {}
print(json.dumps({
    "view": "kv",
    "values": [{"label": "问候", "value": f"你好，{options.get('name', '世界')}！"}],
}, ensure_ascii=False))
```

要点：

- `ensure_ascii=False`，否则中文会变成 `\uXXXX`（能显示，但不利于调试）；
- 只往 stdout 打 JSON；日志、进度、异常摘要走 stderr；
- 进程环境里有 `HOMEPAGE_PLUGIN=<name>`、`PYTHONIOENCODING=utf-8`、`PYTHONUNBUFFERED=1`；
- 非 0 退出码、空输出、非法 JSON 都会变成卡片上的错误，取 stderr 前 300 个字符作为提示；
- 插件自己的依赖要自己保证能 import（镜像里只有标准库；额外依赖写进自己的部署流程）。

限制：

| 项 | 值 |
| --- | --- |
| 单次执行超时 | 20 秒 |
| stdout 上限 | 4 MB，超出即失败 |
| stderr 保留 | 4 KB，展示前 300 字符 |
| 并发 | 同一卡片并发刷新由 singleflight 合并成一次 |

### 4.4 动作

和 JS 一样，动作就是带参数再跑一次，只是参数在 `options` 里：

```json
{"version":1,"plugin":"qbittorrent","options":{"url":"...","__action":"pause","__payload":{"id":"hash0"}}}
```

```python
action = str(opt.get("__action") or "")
payload = opt.get("__payload") or {}
if action == "pause" and payload.get("id"):
    client.pause(payload["id"])
# 动作执行完继续走正常取数，返回完整视图
```

动作请求**不走缓存**，并且要求重复执行安全（暂停两次不能报错）。完整实现见 `plugins/qbittorrent.py`。

### 4.5 调试

```bash
echo '{"version":1,"plugin":"hello","options":{"name":"测试"}}' | python3 plugins/hello.py
python3 -m py_compile plugins/hello.py
go run . -plugins ./plugins -v      # -v 打开调试日志，插件加载失败会打 warn
```

常见问题：中文乱码（漏了 `ensure_ascii=False` 或改了 `PYTHONIOENCODING`）、输出多了调试 `print` 导致 JSON 解析失败、脚本路径写死相对路径（工作目录是插件目录，用 `__file__` 更稳）。

## 5. 缓存与刷新

Go 版：

- 缓存键 = 类型 + 卡片 id + options 的哈希，改设置会自然失效；
- TTL 取 `options.refresh`，没写就用元信息里的 `refresh`，最小 5 秒；
- 命中缓存直接返回；并发未命中由 singleflight 合并；后台每 5 分钟清理过期条目；
- `?refresh=1` 强制绕过缓存（卡片右上角刷新按钮）；
- 动作和设置面板预览不走缓存。

静态版：

- 没有服务端缓存，每次到点都真的执行 `run`；
- 周期取 `options.refresh`，夹到 5–3600 秒，加最多 1.2 秒抖动；
- 标签页隐藏时暂停，60 秒后再检查；
- 同一插件在多张卡片上会各跑一次，重活请自己用 `ctx.storage` 做短时缓存。

## 6. 安全模型

- **Python 没有沙箱**：以服务进程用户身份执行，能读环境变量、能访问内网、能读写插件目录。只放自己写的脚本；公网部署先加认证。
- **JS Worker 不是沙箱**：同源脚本能读同一个 `localStorage`，能发任意 CORS 请求。官方清单因此只收可信来源，CI 会禁止 `eval`、`document`、`window`、`localStorage`、`XMLHttpRequest`、`innerHTML` 等写法。
- **`html` 视图原样插入**，等于给插件完全控制卡片的能力，只给自己的插件用；官方审查会重点看这一条。
- 不要把 Token、Cookie、私钥写进代码；CI 会扫描常见密钥格式。用户填的密钥存在配置或浏览器里，`secret` 字段只做遮罩。
- 远程 JS 插件必须是 HTTPS、`application/javascript` 且允许 CORS；官方清单只放行同源、`cdn.jsdelivr.net`、`heartstrella.github.io`，`raw.githubusercontent.com` 返回 `text/plain`，不能直接 `import()`。

## 7. 发布

### 7.1 JS 插件进官方清单

1. 把文件放到 `static/plugins/<id>.js`，确认 `export default` 且 `id` 与文件名一致；
2. 在 `static/plugins/store.json` 的 `plugins` 里加一条：

```json
{
  "id": "example",
  "name": "示例插件",
  "description": "一句话说明它做什么",
  "icon": "◇",
  "size": "medium",
  "url": "./plugins/example.js",
  "version": "1.0.0",
  "author": "你的名字",
  "official": true,
  "engine": "js",
  "options": { "refresh": 300 }
}
```

3. 更新清单顶部的 `updated`（`YYYY-MM-DD`）；
4. 跑检查：

```bash
node scripts/check-plugins.mjs
node --check static/plugins/example.js
```

5. 本地起静态服务实际打开一次卡片，确认 Worker 和主线程都能跑；
6. 提交并推送 `main`，`deploy-pages` 会自动重建 Pages，清单地址是 `./plugins/store.json`。

版本规则：修 bug 升 patch，加可选字段升 minor，改字段含义或删字段升 major。清单里的 `version` 必须和实际行为一致；安装时 URL 会带 `?v=<version>`，不改版本用户拿不到新代码。

第三方插件不要改官方清单，另建一份自己的 `store.json` 托管即可；`official: false` 会显示「第三方」徽章。

### 7.2 Python 插件

1. 放到 `plugins/`（单文件或目录），或挂载到容器；
2. 重启服务，日志里出现「Python 插件已加载」；
3. 在「添加组件」里选对应 `plugin-<name>`，或在 `config.yaml` 手写：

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

Python 插件不进 `store.json`，也不参与静态版。`docker-compose.yml` 默认把 `./plugins` 只读挂进容器，改脚本即时生效。

## 8. 排查表

| 现象 | 常见原因 |
| --- | --- |
| 卡片显示「未知组件类型」 | Go 版插件没加载成功（看启动日志）、`name` 非法或重名、静态版用了 `plugin-*` 类型 |
| 卡片一直转圈后报超时 | 插件里同步阻塞太久；JS 调大 `timeout`，Python 检查网络请求是否设了超时 |
| 「插件输出不是合法 JSON」 | stdout 混入 `print` 调试、BOM、多行 JSON 之外的文本 |
| 「插件执行失败: ...」 | Python 抛异常或非 0 退出，后半段是 stderr 摘要 |
| 空卡片 | 返回了 `{}` 或空 `values` / `items`；补 `hint` 说明原因 |
| 列表不显示链接 | `url` 不是 `http(s)://` 或 `/` 开头 |
| 改了 JS 没生效 | 浏览器模块缓存；给 URL 加 `?v=新版本`，或清缓存 |
| 设置面板没有插件设置 | 编辑时模块 import 失败（地址错、语法错），面板会给出提示 |
| 官方清单里不显示 | `store.json` 的 `url` 路径不对、`schema` 不是 2、CI 检查未通过 |

## 9. 参考实现

| 插件 | 演示了什么 |
| --- | --- |
| `static/plugins/hello.js` | 最小 `kv`、`ctx.env` |
| `static/plugins/sine.js` | `chart`、`labels`、本地计算 |
| `static/plugins/github.js` | `settings`、`secret`、`fetchJson` + 自定义头、错误降级 |
| `static/plugins/lunar.js` | 纯前端算法、`kv` + `list` 组合 |
| `static/plugins/pomodoro.js` | `storage` 持久化 + 动作 |
| `static/plugins/music.js` | 多设置项、`audio` 视图、歌词、扫码登录用的 `settingsHtml` |
| `plugins/hello.py` | 最小 Python 插件、`PLUGIN_META`、字段默认值 |
| `plugins/qbittorrent.py` | `list` + 单项动作 + 全局动作、外部 API 会话 |
| `plugins/disk.py` | 本机系统信息，`kv` 的典型用法 |
| `plugins/music.py` | 服务端抓歌单，绕开 CORS，返回 `audio` |

## 10. 命令速查

```bash
# JS
node --check static/plugins/foo.js
node scripts/check-plugins.mjs
cd static && python3 -m http.server 8974

# Python
python3 -m py_compile plugins/foo.py
echo '{"version":1,"plugin":"foo","options":{}}' | python3 plugins/foo.py
go run . -plugins ./plugins -v

# 整体
go test ./...
```
