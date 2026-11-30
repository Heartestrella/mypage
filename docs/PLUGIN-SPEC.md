# 插件开发规范 · spec 1.0

本文是 go-homepage / mypage 的正式插件规范，适用于静态版（GitHub Pages）和 Go 版。旧的 `static/plugins/README.md`、`docs/PLUGINS.md` 是本文的补充示例，遇到冲突以本文为准。

- 规范版本：`1.0`
- 官方清单：`static/plugins/store.json`（部署后为 `https://heartestrella.github.io/mypage/plugins/store.json`）
- 适用版本：`0.9-static` 及之后的静态版；Go 版 Python 插件协议保持兼容

## 1. 两种运行时

| 运行时 | 语言 | 位置 | 安装方式 |
| --- | --- | --- | --- |
| 浏览器 JS 插件 | ES module | `static/plugins/*.js` | 官方清单一键安装；也可填 URL |
| Go Python 插件 | Python 3 | `plugins/*.py` 或 `plugins/<name>/` | 放入目录并重启服务 |

JS 插件默认在 Web Worker 中执行，失败时自动退回主线程。插件只返回结构化数据，由首页统一渲染；**插件不要操作 DOM，也不要假设自己能拿到页面元素**。

## 2. JS 插件契约

插件文件必须默认导出一个对象：

```js
export default {
  id: 'example',
  name: '示例插件',
  settings: [
    { key: 'name', label: '称呼', type: 'text', default: '世界' },
  ],
  async run(ctx) {
    return {
      view: 'kv',
      values: [{ label: '问候', value: `你好，${ctx.options.name || '世界'}` }],
      latencyMs: 0,
      updatedAt: Math.floor(Date.now() / 1000),
    };
  },
};
```

### 必填字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `id` | string | 稳定标识，建议 kebab-case；同一清单内唯一 |
| `name` | string | 展示名称 |
| `run` | function | `async run(ctx) => View`，必须返回对象 |

### 可选字段

| 字段 | 类型 | 说明 |
| --- | --- | --- |
| `settings` | array | 设置项声明，渲染进组件设置表单 |
| `settingsHtml` | string | 设置表单末尾的说明 HTML；只放可信内容 |

## 3. ctx

| 字段 / 方法 | 说明 |
| --- | --- |
| `ctx.env.worker` | 是否在 Worker 中执行 |
| `ctx.env.timezone` | IANA 时区 |
| `ctx.env.language` | 浏览器语言 |
| `ctx.env.pageUrl` | 当前页面地址 |
| `ctx.env.now` | ISO 时间字符串 |
| `ctx.options` | 组件选项；动作触发时含 `__action` / `__payload` |
| `ctx.fetchJson(url, options)` | CORS JSON 请求，默认 15 秒超时；`options.headers` 支持对象或 JSON 字符串 |
| `ctx.pickPath(obj, 'a.b.0.c')` | 点路径取值；`#` 取数组长度或对象键数 |
| `ctx.fmtBytes(n)` | 字节格式化 |
| `ctx.storageEstimate()` | `navigator.storage.estimate()` |
| `ctx.sleep(ms)` | 延时 |
| `ctx.storage.get(key, fallback)` | 读取插件存储；值按 JSON 解析 |
| `ctx.storage.set(key, value)` | 写入插件存储；单值上限 100KB |
| `ctx.storage.remove(key)` | 删除一个键 |
| `ctx.storage.keys(prefix)` | 列出插件存储键 |

插件存储由宿主页面的 `localStorage` 提供，前缀为 `mypage.plugin.`。Worker 通过消息桥访问，API 是异步的。不要存 token、Cookie 等敏感信息；同源页面脚本都能读到。

## 4. 返回视图

`run` 返回一个对象，用 `view` 指定渲染器；不写 `view` 时按字段自动推断。

| view | 必填字段 | 说明 |
| --- | --- | --- |
| `kv` | `values: [{ label, value, unit? }]` | 键值网格，适合状态、指标 |
| `chart` | `series: [{ name, values, color? }]` | 折线 / 面积 / 柱状图；可带 `labels`、`kind`、`unit`、`max` |
| `table` | `columns?`、`rows` | 表格；`rows` 支持对象数组或二维数组 |
| `list` | `items: [{ title, meta?, url?, id?, actions? }]` | 列表；`url` 只在 `http(s)` 或 `/` 开头时可点击 |
| `text` | `text` | 预格式化文本 |
| `raw` | 任意对象 | JSON 原样展示 |
| `audio` | `tracks: [{ name, artist, url, cover?, lrc?, tlrc? }]`、`list?`、`hint?` | 统一播放器；没有 `url` 的曲目会被过滤 |
| `html` | `html` | 原样插入；只允许可信插件使用 |

通用可选字段：

- `latencyMs`：执行耗时，显示在卡片底部；
- `updatedAt`：Unix 秒；缺省时前端使用当前时间；
- `hint`：空列表或错误时的说明；
- `actions`：卡片底部动作按钮；
- `warning`：附加在底部的警告文案。

### 列表项动作

```js
items: [{
  title: '任务 A',
  id: 'a1',
  actions: [{ key: 'pause', label: '暂停', kind: 'primary' }],
}]
```

`kind` 可选 `primary` / `danger`。点击后宿主会带 `ctx.options.__action = 'pause'` 和 `ctx.options.__payload = { id: 'a1' }` 重新执行 `run`。

## 5. 设置项

`settings` 的字段类型与内置组件一致：

| type | 说明 |
| --- | --- |
| `text` | 单行文本 |
| `number` | 数字；可带 `min` / `max` |
| `textarea` | 多行文本 |
| `select` | 下拉；`options: [{ value, label }]` |
| `switch` | 布尔开关 |
| `list` | 列表编辑 |

每条声明至少包含 `key` 和 `label`，可带 `default`、`placeholder`、`hint`。插件应给每个选项提供合理的默认值，不能假定宿主一定写入了某项。

## 6. 动作

返回 `actions` 即可获得按钮：

```js
return {
  view: 'kv',
  values: [{ label: '状态', value: running ? '运行中' : '已暂停' }],
  actions: [
    { key: running ? 'pause' : 'start', label: running ? '暂停' : '开始' },
    { key: 'reset', label: '重置', kind: 'danger' },
  ],
};
```

动作不是独立接口：宿主重新执行整个 `run`，因此插件需要自己持久化状态（通常用 `ctx.storage`），并保证重复执行是幂等的。

## 7. 超时、错误与降级

- 默认超时 8 秒，组件选项可设 1–30 秒；
- Worker 失败会自动在主线程重试一次；两次都失败才显示错误；
- 抛出的错误信息会显示在卡片里，不要抛包含密钥的长文本；
- 网络请求必须设置合理超时并处理非 2xx / 非 JSON；
- 列表建议不超过 100 条，表格建议不超过 200 行；超出会被渲染器截断。

## 8. 官方清单与安装

官方清单根节点：

```json
{
  "schema": 2,
  "specVersion": "1.0",
  "official": true,
  "name": "mypage 官方插件列表",
  "homepage": "https://github.com/Heartstrella/mypage",
  "spec": "https://github.com/Heartstrella/mypage/blob/main/docs/PLUGIN-SPEC.md",
  "updated": "2026-11-30",
  "plugins": []
}
```

条目字段：

| 字段 | 必填 | 说明 |
| --- | --- | --- |
| `id` | 是 | 稳定 ID；用于展示和去重建议 |
| `name` | 是 | 名称 |
| `url` | 是 | ES module 地址；相对路径按页面解析 |
| `description` | 否 | 目录说明 |
| `icon` | 否 | 一个字符或 Emoji |
| `size` | 否 | `small` / `medium` / `large` / `full` |
| `version` | 是 | 语义化版本，例如 `1.0.0` |
| `author` | 否 | 作者 |
| `official` | 否 | 官方条目为 `true` |
| `engine` | 否 | JS 插件固定 `js` |
| `options` | 否 | 安装时的默认选项 |

安装规则：

1. 前端按 `pluginUrl` 去掉查询串后与条目的 `url` 比对，识别已安装卡片；
2. 安装时写入 `pluginVersion`，并给 `pluginUrl` 追加 `?v=<version>` 绕过模块缓存；
3. 已安装且版本低于清单时显示「更新」，更新会原地替换已安装卡片的 URL 和 `pluginVersion`，不新增重复卡片；
4. 已安装且版本相同显示「再添加」；可「移除」该插件的全部卡片；
5. 官方清单只收录经过检查的本地/可信远程模块。远程模块必须是 `application/javascript` 且允许 CORS；`raw.githubusercontent.com` 返回 `text/plain`，不能直接 `import()`。

## 9. 版本与兼容

- 使用语义化版本：修复 `1.0.1`，兼容新增 `1.1.0`，破坏性变更 `2.0.0`；
- 新增可选字段 / 新视图属于 minor；删除字段、改变字段含义属于 major；
- 清单里的 `version` 必须与插件实际行为一致；更新插件时同时更新清单；
- 旧卡片没有 `pluginVersion` 时不会被自动更新，用户点「更新」或重新安装即可。

## 10. 官方审查清单

发布、CI 和人工审核流程见 [`PLUGIN-REVIEW.md`](PLUGIN-REVIEW.md)。自动化检查命令：`node scripts/check-plugins.mjs`。

- [ ] `node --check` 通过，ES module 可被浏览器 `import()`；
- [ ] `id` / `name` / `run` 齐全，设置项有默认值；
- [ ] 不操作 DOM、不读取页面私有状态、不写 Cookie；
- [ ] 网络请求有超时和错误处理，不把密钥写进代码；
- [ ] 列表/表格有数量上限，长文本会截断；
- [ ] 动作可重复执行，状态持久化可恢复；
- [ ] 已在静态版实际打开卡片验证（Worker + 主线程回退）；
- [ ] 更新 `store.json` 的 `version` / `updated`，并更新相关文档。

## 11. 本地验证

```bash
node --check static/plugins/example.js
python3 -m py_compile plugins/example.py
cd static && python3 -m http.server 8974
# 打开 http://127.0.0.1:8974/ ，在「设置 → 插件」安装并打开卡片
```

Go 版：

```bash
go test ./...
go run . -plugins ./plugins
```

## 12. 变更记录

| 版本 | 日期 | 变更 |
| --- | --- | --- |
| 1.0 | 2026-11-30 | 首版：统一 JS / Python 插件契约、官方清单 schema 2、安装/更新/移除、插件存储、审查清单 |
