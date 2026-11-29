# Python 插件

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
| `fields` | 配置字段，和内置组件的表单字段相同 |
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
