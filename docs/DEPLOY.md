# 部署

纯静态版有两种发布方式，都不需要 Go 运行环境。

## 一键部署到 Cloudflare Workers

[![Deploy to Cloudflare](https://deploy.workers.cloudflare.com/button)](https://deploy.workers.cloudflare.com/?url=https://github.com/Heartestrella/mypage)

按钮会：

1. 把仓库克隆到你自己的 GitHub 账号；
2. 读取根目录 `wrangler.toml`，创建 `go-homepage-static` Worker；
3. 用 Workers Builds 构建并发布，`./static` 作为静态资源，`worker.js` 只做 GET/HEAD 转发。

首次部署完会得到 `https://go-homepage-static.<你的子域>.workers.dev`。之后改 `static/` 推送即可自动重新部署。

要求：仓库是公开的；Cloudflare 账号已连接 GitHub。

## 部署到 GitHub Pages

GitHub 没有官方的“一键部署”按钮，Pages 必须由仓库所有者在设置里启用一次。最短路径：

1. Fork 或使用本仓库：<https://github.com/Heartestrella/mypage/fork>
2. 打开你的仓库 `Settings → Pages`：`https://github.com/<你的用户名>/mypage/settings/pages`
3. **Source** 选 **Deploy from a branch**，分支选 `gh-pages`，目录 `/ (root)`，保存。
4. 手动跑一次 workflow：<https://github.com/Heartestrella/mypage/actions/workflows/deploy-pages.yml> → **Run workflow**

之后每次推 `static/`，`Publish static site to gh-pages` 会覆盖 `gh-pages` 分支，Pages 自动更新。

站点地址：

```text
https://<你的用户名>.github.io/mypage/
```

注意用户名大小写：本仓库所有者是 `Heartestrella`，Pages 的站点主机名按账号原始大小写注册，小写 `heartstrella.github.io` 会返回 `Site not found`，能打开的是：

```text
https://Heartestrella.github.io/mypage/
```

> 必须先启用 Pages 再跑 workflow。未启用时 `deploy-pages` 类 API 会报 `Resource not accessible by integration`；本项目改用“推 `gh-pages` 分支”的方式，只依赖 `GITHUB_TOKEN`，不需要 Pages API。

## 部署到自己的 Cloudflare 账号（CLI）

```bash
npm ci
npx wrangler login
npm run deploy
```

或者配置两个仓库 Secrets 后由 Actions 自动发布：

| Secret | 说明 |
| --- | --- |
| `CLOUDFLARE_API_TOKEN` | 需要 Workers Scripts: Edit 权限 |
| `CLOUDFLARE_ACCOUNT_ID` | 账号 ID，`wrangler whoami` 可查 |

## 只用 GitHub Actions 发布

`.github/workflows/deploy-worker.yml` 在推送 `static/`、`wrangler.toml`、`worker.js` 时触发；手动入口在 Actions 页面。仓库没配 Secrets 时会打印一条 notice 并跳过，不会把 CI 弄红。

## 完整版：Releases 与镜像

静态版和自托管版是两条独立的流水线。自托管版打 tag 就出包：

```bash
git tag v0.1.0 && git push origin v0.1.0
```

| 产物 | 位置 |
| --- | --- |
| 二进制包（linux/darwin amd64+arm64、windows amd64） | Releases 页，附带 `checksums.txt` |
| 容器镜像（linux/amd64 + linux/arm64） | `ghcr.io/heartestrella/mypage:0.1.0` / `:0.1` / `:latest` |

```bash
docker run -d -p 8080:8080 -v "$PWD/data:/app/data" \
  ghcr.io/heartestrella/mypage:latest
```

只需要 `GITHUB_TOKEN`，不用额外 Secrets。若 Actions 里看到 `permissions denied`，检查仓库 `Settings → Actions → General → Workflow permissions` 是否为 Read and write。

## 本地预览

```bash
python3 -m http.server 8080 --directory static
```

或 `npm run dev`（wrangler 本地模拟 Assets）。

## 常见问题

| 现象 | 原因 |
| --- | --- |
| Pages 地址 404 | 还没在 Settings → Pages 选 `gh-pages` |
| Worker 构建失败 | 仓库私有，或根目录缺少 `wrangler.toml` |
| 卡片显示“本地示例” | 外部 API 不可用或没有 CORS，已回落到 `static/fixtures/` |
| 插件不执行 | 插件不是同源 ES module，或没有 `export default { run }` |
