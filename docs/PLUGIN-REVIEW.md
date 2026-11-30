# 插件审核与发布流程

本文说明发布者如何提交插件、CI 检查什么、维护者怎么审核，以及 GitHub Copilot / CodeQL 在其中的位置。插件契约见 [`PLUGIN-SPEC.md`](PLUGIN-SPEC.md)，清单格式见 [`PLUGIN-STORE.md`](PLUGIN-STORE.md)。

## 结论

- 官方清单**不接受后台上传或自动上架**，发布者必须提 PR；
- 合并前必须同时通过：自动化静态检查 + 维护者人工审查；
- GitHub Copilot code review 可以当辅助评论，**不能单独放行，也不能自动 approve / merge**；
- 未审核的第三方插件不要直接放进官方清单；需要时使用独立社区清单；
- 当前 Worker **不是安全沙箱**，失败还会退回主线程，所以不能把任意远程代码当官方插件自动执行。

## 发布者流程

1. Fork 仓库；
2. 新增 `static/plugins/<id>.js`，按 `PLUGIN-SPEC.md` 导出 `run(ctx)`；
3. 在 `static/plugins/store.json` 增加条目，填写 `id` / `name` / `url` / `version` / `author` / `official: true` / `engine: "js"`；
4. 更新 `store.updated`，并同步 `docs`（如果行为或设置变化）；
5. 本地运行：

   ```bash
   node scripts/check-plugins.mjs
   node --check static/plugins/<id>.js
   ```

6. 在桌面端和移动端实际安装、打开、刷新、断网/接口失败测试；
7. 按 `.github/pull_request_template.md` 提 PR，写清外部域名和测试记录；
8. 等待 `Plugin review` CI 通过，并请求维护者审查。

## 自动检查做什么

`.github/workflows/plugin-review.yml` 在涉及插件、清单、规范或检查脚本的 PR 上运行 `scripts/check-plugins.mjs`。

它会检查：

| 检查 | 说明 |
| --- | --- |
| 清单 schema | `schema: 2`、`official: true`、`plugins` 非空、日期格式 |
| 条目字段 | `id` kebab-case 且唯一、`name`、语义化 `version`、`author`、`engine: js`、`size` 枚举 |
| URL | 本地 `./plugins/*.js` 必须存在；远程只允许 HTTPS + `cdn.jsdelivr.net` / `heartstrella.github.io` 白名单；拒绝 `raw.githubusercontent.com` |
| 文件大小 | 单个插件不超过 300KB |
| 语法 | 对每个本地插件执行 `node --check`，不执行插件代码 |
| 导出 | 必须存在 `export default` 和 `run`，源码里的 `id` 与清单一致 |
| 危险 API | 拒绝 `eval`、`new Function`、`document.`、`window.`、`localStorage`、`sessionStorage`、`indexedDB`、`XMLHttpRequest`、`require`、`process.`、`innerHTML` |
| 疑似密钥 | 私钥、GitHub Token、支付/API Key、AWS Key、真实 `MUSIC_U` Cookie |
| 外部域名 | 列出插件会访问的域名，PR 里必须说明用途；本机地址会警告 |
| 漏登记 | 本地有 JS 文件但未进清单时给出警告，方便发现漏提交 |

CI 输出中的“警告”不会自动失败，但维护者必须逐条确认。

## 人工审查清单

自动检查只能挡住明显问题，以下必须人工看：

- [ ] 插件用途和代码一致，没有隐藏行为；
- [ ] 网络请求域名、请求参数、发送的数据都合理；
- [ ] 没有把页面内容、Cookie、Token、浏览记录上传；
- [ ] 没有读取 `ctx.options` 里的敏感字段并外传；
- [ ] 没有用 `html` 视图插入脚本、iframe、表单或外部资源；
- [ ] 没有混淆、压缩到不可读、动态拼接执行；
- [ ] 设置项有安全默认值，空配置不会误发请求；
- [ ] 接口失败、超时、空数据时能降级；
- [ ] Worker 失败回退主线程后不会操作 DOM；
- [ ] 版本号、清单、文档一致；
- [ ] 桌面端和移动端实际安装、打开、刷新正常；
- [ ] 许可证和第三方代码来源清楚。

## GitHub Copilot 怎么用

可以用，但只作为辅助：

1. 在仓库设置或组织策略中启用 Copilot code review（取决于套餐）；
2. 在 PR 的 Reviewers 里请求 Copilot，或使用 GitHub 的 Copilot review 入口；
3. 让 Copilot 重点看：危险 API、网络请求、错误处理、数据外传、可读性；
4. 维护者逐条核对 Copilot 的评论，**不把 Copilot 的“通过”当成安全结论**。

Copilot 的风险：

- 可能漏掉混淆代码、供应链投毒、域名白名单绕过；
- 可能被代码注释、PR 描述或提示注入影响；
- 不能验证运行时行为，也不能替代实际安装测试；
- 不应拥有 approve / merge 权限。

更稳的组合：

- **GitHub Actions**：确定性静态检查（本仓库已加）；
- **CodeQL**：JS 数据流/危险模式扫描（可在 Security 里启用 code scanning）；
- **Dependabot / Secret Scanning**：依赖和密钥；
- **人工 review + 分支保护**：最终放行；
- **官方 / 社区两份清单**：未审核代码不混入官方。

## 合并与发布

- `main` 建议开启分支保护：至少 1 个维护者 approve，`Plugin review` 必须通过；
- 不使用 auto-merge 处理插件 PR；
- 合并后 `deploy-pages.yml` 发布 `static/` 到 `gh-pages`；
- 线上核验 `store.json`、`?v=` 资源、插件安装和卡片打开；
- 发现问题时回滚对应提交或从 `store.json` 移除条目，并发布新版本。

## 远程插件与哈希

当前官方清单以同源 `./plugins/*.js` 为主，安装器只记录 `version` 并用 `?v=` 绕缓存，**还没有 sha256 校验**。如果以后允许第三方远程插件：

- 只允许固定 commit / 版本的 jsDelivr 地址，不用 `@main`；
- 清单增加 `sha256`，服务端或前端安装前校验；
- 最好由服务端代理下载并校验，前端不直接 import 任意远程模块；
- 未审核远程插件放在独立社区清单，并明确风险提示。

## 相关文件

- `.github/workflows/plugin-review.yml`：PR 自动检查；
- `.github/pull_request_template.md`：提交模板；
- `scripts/check-plugins.mjs`：静态审查脚本；
- `docs/PLUGIN-SPEC.md`：插件契约；
- `docs/PLUGIN-STORE.md`：清单与安装状态。
