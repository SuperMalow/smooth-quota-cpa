# Smooth Quota CPA — CLIProxyAPI 平滑周限调度插件

面向 [`router-for-me/CLIProxyAPI`](https://github.com/router-for-me/CLIProxyAPI)（v8）插件系统的 Codex 7 天周限平滑防风控插件（参考 [`smooth-quota`](https://github.com/SuperMalow/smooth-quota) 设计）。将每个 Codex 账号独立的 7 天周限平滑分配到各 24 小时槽中，达标后在调度层实时软屏蔽并在下一 24h 槽（或周周期重置）自动零延迟恢复；内置独立单页管理界面支持**热改平滑策略**、**手动强制开启（每次追加 +1 天平滑额度）**、**单账号剔除管控**与**手动按需上游刷新**。

## 核心设计

- **调度层软屏蔽（零改盘）**：挂载 `scheduler`（`scheduler_across_priorities: true`），对达标 Codex 凭证通过 `Handled: false` + `ExcludeCandidates` 过滤，**绝不改写任何物理 Auth JSON 文件**；支持 `runtime_only` 内存凭证、与 CPA 内置调度器（`round-robin` / `fill-first` / `weighted-round-robin`）无损串联，卸载或重启零残留。
- **严格平滑护栏**：当某请求的所有可用 Codex 候选均达本槽阈值时，全部排除而不兜底放行，直到跨入下一 24h 槽或管理员手动追加 `+1 天平滑额度`。
- **被动观测为主 + 手动按需刷新**：
  - 挂载 `usage_plugin`（`usage.handle`），异步从每笔完成请求的 `UsageRecord.ResponseHeaders` 提取 `x-codex-secondary-*` 7 天周限信号，平时零额外上游请求。
  - 仅在管理页手动点击单账号「刷新」按钮时，通过 `host.auth.get` + `host.http.do`（自动走 CPA 宿主代理）请求 Codex 上游 usage 接口刷新快照。
- **按账号独立 24h 槽天然错峰**：按每个账号自身的 `reset_at` 倒推 7 个连续 24 小时槽，不扎堆零点批量启停。
- **4 种平滑模式（按宿主机本地时区匹配星期几）**：
  - `5d`（工作日模式）：前 5 槽平摊周限，周末权重 `0.3`，允许提前用完。
  - `6d`（平衡模式，默认）：工作日 `1.0` / 周末 `0.5`，前 6 槽平滑，第 7 槽收尾。
  - `7d`（均衡模式）：7 天等权均匀平摊。
  - `custom`（自定义模式）：自由配置周一至周日权重（`0` 表示休眠日）与目标天数 `1–7`，支持在管理页拖拽 7 天曲线调权。
- **独立持久化与安全管理页**：
  - 状态以原子写入（临时文件 + `rename`）保存在本地 JSON 文件中（默认位于 CPA `auths` 目录的**父目录**或 `~/.cli-proxy-api/smooth-quota-cpa-state.json`，绝不落入 `auths/` 目录）。
  - 挂载 `management_api`：单页 UI 注册在 `/v0/resource/plugins/smooth-quota-cpa/ui`（CPA Management Center 菜单项「平滑周限调度」），所有读写接口挂载在受 CPA `MANAGEMENT_KEY` 保护的 `/v0/management/smooth-quota/*`。

## 安装与配置

### 1. 获取预编译插件（Linux `amd64` / `arm64`）

从 [GitHub Releases](https://github.com/SuperMalow/smooth-quota-cpa/releases) 下载对应架构的压缩包：
- `smooth-quota-cpa_<version>_linux_amd64.zip`
- `smooth-quota-cpa_<version>_linux_arm64.zip`

解压出 `smooth-quota-cpa.so` 放入 CLIProxyAPI 的 `plugins.dir` 目录（例如 `plugins/smooth-quota-cpa.so`）。

> 本仓库 Release 产物与 `checksums.txt` 完全符合 CPA `pluginstore` 规范，也可参考 [registry.entry.example.json](registry.entry.example.json) 接入自定义插件源或官方商店。

### 2. 在 CPA `config.yaml` 中启用

```yaml
plugins:
  enabled: true
  dir: "plugins"
  configs:
    smooth-quota-cpa:
      enabled: true
      priority: 10
      # 以下均为可选默认值，亦可在管理页热修改（写入本地状态文件覆盖默认值）
      pacing_enabled: true
      mode: "6d"                       # 5d | 6d | 7d | custom
      weekly_cap_percent: 95           # 10 - 100
      daily_hard_cap_percent: 25       # 1 - 100
      custom_target_days: 7            # 1 - 7（仅 custom 模式生效）
      custom_weights: [1.0, 1.0, 1.0, 1.0, 1.0, 0.5, 0.5]
      # state_file: "/var/lib/cliproxyapi/smooth-quota-cpa-state.json"
      # usage_endpoint: "https://chatgpt.com/backend-api/wham/usage"
```

### 3. 访问管理页

启用插件后，在 CPA Management Center 侧边栏点击 **「平滑周限调度」**，或直接打开：

```text
http://<your-cpa-host>:8317/v0/resource/plugins/smooth-quota-cpa/ui
```

首次访问时输入 CPA 的 `remote-management.secret-key`（仅保存在当前浏览器 `localStorage`）即可管理全部 Codex 凭证。

## 管理 API 列表

所有管理接口均受 CPA `Authorization: Bearer <MANAGEMENT_KEY>` / `X-Management-Key` 保护：

- `GET /v0/management/smooth-quota/overview`：获取全部 Codex 凭证状态、槽位预算与当前生效策略
- `POST /v0/management/smooth-quota/config`：保存策略热覆盖或重置回 `config.yaml` 默认值
- `POST /v0/management/smooth-quota/reconcile`：立即执行一次全量对账重算
- `POST /v0/management/smooth-quota/accounts/force-enable`：单账号解除软暂停并追加 `+1 天平滑额度`
- `POST /v0/management/smooth-quota/accounts/exclude`：单账号剔除/恢复平滑管控
- `POST /v0/management/smooth-quota/accounts/refresh-quota`：单账号手动按需刷新 Codex 上游周限快照
- `POST /v0/management/smooth-quota/accounts/restore-all`：一键解除全部软暂停并可选关闭自动管控

## 本地测试与打包

```bash
# 静态检查与全量单测（含竞态检测）
go vet ./...
go test -race -v ./...

# 打包为 CPA Plugin Store 格式 .zip + checksums.txt（Linux 需本机或对应架构环境）
GOOS=linux GOARCH=amd64 bash scripts/package.sh 0.1.0
```

## 自动发布

推送 `v*` 标签后，[release.yml](.github/workflows/release.yml) 会自动编译 Linux `amd64`（`GOAMD64=v1`）与 `arm64`（`GOARM64=v8.0`）动态库、打包 `.zip` 并生成 `checksums.txt` 发布至 GitHub Release：

```bash
git tag v0.1.0
git push origin v0.1.0
```
