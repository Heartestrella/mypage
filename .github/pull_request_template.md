## 变更类型

- [ ] 新增官方插件
- [ ] 更新官方插件 / 版本
- [ ] 插件机制或前端修复
- [ ] 文档

## 插件信息（插件 PR 填写）

- 插件 ID：
- 插件名称：
- 版本：
- 作者 / 维护者：
- 用途：
- 外部请求域名：
- 是否需要登录 / 密钥：

## 自检

- [ ] `node scripts/check-plugins.mjs` 通过
- [ ] 已在桌面端实际安装并打开卡片
- [ ] 已在移动端实际安装并打开卡片
- [ ] 已测试 Worker 失败时回退主线程
- [ ] 已测试接口失败 / 超时 / 空数据
- [ ] 没有提交 Cookie、Token、私钥或真实用户数据
- [ ] 没有使用 `eval`、`new Function`、DOM 操作、`localStorage` 或混淆代码
- [ ] 新增外部域名都已在上方列出，并说明用途
- [ ] `store.json` 的 `version`、`updated` 已更新
- [ ] 阅读并遵守 `docs/PLUGIN-SPEC.md`

## 测试记录

- 测试地址 / 截图：
- 已知限制：

## 审核提示

- 建议在 PR 的 Reviewers 中请求 **GitHub Copilot code review** 作为辅助；
  Copilot 的结论不能替代维护者人工审查，也不会自动 approve / merge。
- 维护者必须人工确认网络域名、数据外传、`html` 视图、密钥和供应链风险。
- 官方清单只接受 `official: true` 且经过审查的条目；未审核插件请放独立社区清单。
