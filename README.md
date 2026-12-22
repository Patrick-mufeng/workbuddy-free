<div align="center">

# workbuddy-free

**WorkBuddy / CodeBuddy 账号池管理控制台 · OpenAI 兼容反代网关**

自托管的一体化账号池管理与 API 反代：扫码纳管、自动签到与保活、多密钥分发、IP / 模型白名单、用量统计与调用日志，内置账号池网关与可视化面板。

![Next.js](https://img.shields.io/badge/Next.js-15-000000?logo=nextdotjs&logoColor=white)
![FastAPI](https://img.shields.io/badge/FastAPI-0.115+-009688?logo=fastapi&logoColor=white)
![Python](https://img.shields.io/badge/Python-3.11+-3776AB?logo=python&logoColor=white)
![Go](https://img.shields.io/badge/Go-1.26+-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-22c55e)

[English](README.en.md) · **简体中文**

仓库：[github.com/Patrick-mufeng/workbuddy-free](https://github.com/Patrick-mufeng/workbuddy-free)

</div>

---

## 这是什么

`workbuddy-free` 把腾讯 WorkBuddy / CodeBuddy 账号池包装成可管理、可观测的 OpenAI 兼容网关：

- **管理端**（FastAPI + Next.js）：账号纳管、任务调度、密钥分发、用量统计、日志与审计、系统设置
- **账号池网关**（Go）：多账号轮询、并发控制、令牌刷新、限流熔断与上游协议适配
- **对外接口**：`/v1`、`/v2` 的 OpenAI 兼容接口，以及 Responses / Anthropic Messages 兼容层

默认端口：

- 管理端与对外网关：`7864`
- 内置上游账号池网关：`7863`（仅本机访问）

数据默认保存在项目目录内：

- `data/manager.db` —— 用户、密钥、请求日志、用量统计与设置
- `upstream/auths/` —— 账号授权文件
- `upstream/config.json` —— 上游网关配置
- `.env` —— 管理端监听地址、端口、路径与运行参数

## 功能亮点

### 账号管理

- **扫码纳管** —— 浏览器完成微信 / QQ 授权，凭证自动落盘并热加载进池
- **有效期与积分** —— 令牌有效期、积分余额、快过期积分与逐包明细
- **账号分组** —— 多个账号池分组，各自独立的列表、任务与密钥
- **自动任务** —— 每日签到、猫猫旅行、活跃上报、令牌保活、补偿与奖励领取
- **任务记录** —— 签到、旅行、活跃与保活结果按账号分页可查

### 反代网关（对外 `/v1`）

- **OpenAI 兼容** —— Chat Completions（流式 / 非流式）与模型列表
- **多协议兼容** —— Responses API 与 Anthropic Messages API（含 `count_tokens`）
- **多密钥分发** —— 每把密钥独立设置版本、有效期、额度、IP 白名单与模型白名单
- **模型映射** —— 模型别名映射、上游模型目录与能力展示
- **多上游** —— 配置多个账号池接入点，密钥可按分组路由

### 可观测与安全

- **请求日志** —— 密钥、IP、模型、状态码、首字延迟、Token 与扣费全量记录
- **用量统计** —— 按天 / 按小时、按账号 / 模型 / 密钥聚合
- **轨迹抓包** —— 可选开启，回放每次调用的上下文与改写差异（默认关闭）
- **账号保护** —— 令牌刷新 429 保护性暂停、账号风控预警、冷却与熔断状态
- **安全控制** —— 入站 IP 白 / 黑名单、登录会话与 API Token 分离、审计日志

### 界面与体验

- **workbuddy-free 设计语言** —— 灰底白卡、墨绿主色、系统字体与桌面级布局
- **多语言与主题** —— 简体中文 / 繁体中文 / English / 日本語 / 한국어，亮 / 暗 / 跟随系统
- **快捷操作** —— 全局命令面板（`Ctrl/⌘ + K`）、快速添加账号、响应式窄屏导航

## 快速开始

### 免安装运行（Windows 原生）

项目目录中已准备好运行时与构建产物时（`upstream\wb2api.exe`、`web\out\`、`.runtime\python` 或 `.venv`），可直接以服务方式运行，无需安装：

```powershell
cd C:\path\to\workbuddy-free
powershell -ExecutionPolicy Bypass -File windows\prepare.ps1
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 start
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 status
powershell -ExecutionPolicy Bypass -File windows\service-tools.ps1 stop
```

也可以前台启动（关闭窗口即停止）：运行 `windows\start.cmd`。

启动后浏览器打开 `http://127.0.0.1:7864/`（或 `http://<本机局域网IP>:7864/`）。首次启动会生成管理员账号 `admin` 与随机初始密码，保存在 `data\initial-admin-password.txt`，并在日志中打印一次。

### Windows 安装器

如果目录中还没有构建产物，或希望使用带托盘控制窗口的桌面版，可构建单文件安装器：

```powershell
powershell -ExecutionPolicy Bypass -File windows\launcher\build.ps1
```

产物位于 `windows\launcher\dist\WorkBuddyManagerSetup.exe`（附带 `.sha256`）。安装包内置 Python 运行时、上游网关与前端页面，目标机无需额外安装依赖；支持图形安装、开机自启（当前用户启动项）与卸载。安装器未做 Authenticode 签名，Windows SmartScreen 可能提示确认。

### 从源码构建

需要 Python 3.11+、Node.js 22+ 与 Go 1.26+。上游源码放在 `upstream/` 时，可按下面的步骤构建前端与上游网关：

```bash
python -m venv .venv
.venv/Scripts/python -m pip install -r server/requirements.txt
cd web && npm ci && npm run build:export && cd ..
cd upstream && go build -ldflags "-s -w" -trimpath -o wb2api.exe ./cmd/server && cd ..
powershell -ExecutionPolicy Bypass -File windows/prepare.ps1
```

Linux / Docker 部署、反向代理与 HTTPS、本地开发等细节见[部署指南](deploy/README.md)与[开发与架构](docs/development.md)。

## 接口说明

| 方法 | 路径 | 鉴权 | 说明 |
|---|---|---|---|
| `POST` | `/v1/chat/completions` | 网关密钥 | OpenAI 兼容对话（流式 / 非流式） |
| `POST` | `/v2/chat/completions` | 网关密钥 | 同上（v2 路径） |
| `POST` | `/v1/responses` `/responses` | 网关密钥 | OpenAI Responses API 兼容（流式 / 非流式） |
| `POST` | `/v1/messages` | 网关密钥 | Anthropic Messages API 兼容（Claude Code 等） |
| `POST` | `/v1/messages/count_tokens` | 网关密钥 | 按字符数粗估输入 token |
| `GET` | `/v1/models` | 网关密钥 | 模型列表 |
| `GET` | `/v1/usage` | 网关密钥 | 密钥自查：已用 / 剩余额度、有效期与模型范围 |
| `GET` | `/api/usage/token/` | 网关密钥 | 余额协议：当前密钥的剩余额度 |
| `GET` | `/api/status` | 无 | 余额协议公开元数据（单位声明） |
| `GET` | `/api/upstream/status` | 会话 | 上游运行状态 |
| `GET` | `/healthz` | 无 | 存活探测（含上游连通性） |
| `GET` | `/api/me` | 会话 | 当前登录用户 |
| `POST` | `/api/login` `/api/logout` | 无 | 登录 / 登出 |
| `GET` | `/api/accounts` | 会话 | 账号列表 |
| `GET` | `/api/accounts/credits-snapshot` | 会话 / 只读令牌 | 已登记积分的只读快照 |
| `POST` | `/api/auth/start` `/api/auth/poll` | 管理员 | 扫码授权流程 |
| `POST` | `/api/accounts/{file}/checkin` `/test` `/refresh` | 管理员 | 签到 / 测活 / 刷新 |
| `DELETE` | `/api/accounts/{file}` | 管理员 | 删除账号 |
| `GET/POST/PATCH/DELETE` | `/api/keys[/{id}]` | 会话 / 管理员 | 密钥管理（发给下游调模型） |
| `GET/POST/PATCH/DELETE` | `/api/upstreams[/{id}]` | 会话（管理员） | 多上游接入点（账号池分组） |
| `GET/POST/PATCH/DELETE` | `/api/tokens[/{id}]` | 会话（管理员） | 管理面 API Token |
| `GET` | `/api/logs` `/api/stats/*` | 会话 | 日志与用量 |
| `GET/POST/DELETE` | `/api/security/*` | 会话 / 管理员 | IP 规则与审计 |
| `GET/POST` | `/api/settings/*` | 会话 / 管理员 | 上游配置、模型映射 |
| `GET/POST` | `/api/settings/pg-sync*` | 会话（管理员） | PostgreSQL 异地备份 |

管理端接口细节可在服务启动后访问 `/docs` 查看（Swagger UI）。

## 账号风控与协议适配

- **账号级稳定设备头** —— `X-Machine-ID` / `X-Session-ID` 按账号固定派生，覆盖对话、计费与刷新路径
- **客户端形态对齐** —— 统一桌面端 User-Agent、语言、身份头与请求头族，降低多账号关联风控
- **刷新单飞** —— 同一账号并发刷新合并为一次，避免 refresh token 重复使用导致整条会话被吊销
- **按需保活** —— 仅在令牌临近过期或长期未轮换时刷新，减少无效轮换与 429
- **429 保护暂停** —— 刷新限流时暂停该账号并自动跳过任务，连续触发后升级为人工复核
- **账号错峰** —— 签到 / 旅行 / 活跃 / 保活支持任务随机延后与账号间隔
- **账号级出口线路** —— 支持账号绑定代理线路（需上游配置 `proxies`，见[账号出口线路](docs/account-proxy-routes.md)）

## 安全说明

- 密钥仅存哈希，明文只在创建时展示；管理员可再次查看并记入审计
- 登录使用 PBKDF2 校验与签名 Cookie 会话，支持按 IP / 用户名失败锁定
- 入站 IP 白 / 黑名单（CIDR）与每把密钥的 IP / 模型白名单
- 删除账号、清空日志、吊销会话等危险操作均需二次确认并写入审计日志
- 请求体 / 响应体默认不留存，仅记录元数据；轨迹抓包需显式开启并按保留期清理

完整威胁模型与加固建议见[安全说明](docs/security-notes.md)与[安全审计报告](docs/SECURITY-AUDIT.md)。

## 项目结构

- `server/` —— FastAPI 后端（账号、密钥、网关代理、日志、统计、设置、安全）
- `web/` —— Next.js 15 前端源码（构建产物输出到 `web/out/`）
- `upstream/` —— 账号池网关源码与原生启停脚本（`wb2api.exe` 由构建脚本或手动编译生成）
- `windows/` —— Windows 原生启动、服务管理与安装器构建脚本
- `deploy/` —— systemd / Docker / Windows 原生部署脚本与说明
- `docs/` —— 使用指南、功能、架构、安全等文档
- `data/`、`upstream/auths/`、`upstream/config.json`、`.env` —— 运行期数据与配置（不纳入版本库）

## 已知限制

- 不支持图片生成：仅桥接对话、Responses 与 Messages 接口，不提供 `/v1/images/generations`
- 默认不保存请求体 / 响应体内容；需要排查时手动开启轨迹抓包
- Windows 原生模式下，管理端内置的「更新上游」不可用，请手动更新代码并重新构建
- 账号出口线路需要在 `upstream/config.json` 配置 `proxies` 并在账号文件顶层填写 `proxy`
- 管理端依赖 Python 3.11+；安装器已内置运行时，免安装模式需自备运行时或 `.runtime/python`

## 更多文档

- [使用指南](docs/usage.md) —— 账号、密钥与下游接入
- [功能一览（完整版）](docs/features.md) —— 每条功能的细节
- [界面预览（全部）](docs/screenshots.md) —— 全部界面截图
- [开发与架构](docs/development.md) —— 本地开发、架构与目录结构
- [安全说明](docs/security-notes.md) —— 威胁模型与加固
- [安全审计报告](docs/SECURITY-AUDIT.md) —— 安全审计记录
- [部署指南](deploy/README.md) —— 反向代理、HTTPS、Windows 原生与更新
- [发布签名与校验](docs/release-signing.md) —— 发布包校验链
- [账号出口线路](docs/account-proxy-routes.md) —— 每个账号走不同代理出口
- [API 令牌](docs/api-tokens.md) —— 只读令牌与作用域
- [调用抓包](docs/api-traffic-tap.md) —— 回放每一次调用的完整上下文
- [Web 搜索透传](docs/web-search-passthrough.md) —— `/v1/tools/search` 的用法
- [页面监控](docs/watchdog.md) —— 上游网页变化检测与通知
- [QQ 机器人通知](docs/qq-bot.md) —— AstrBot 对接与控制边界

## 更新日志与反馈

- 更新日志：[CHANGELOG.md](CHANGELOG.md)
- 问题反馈：[GitHub Issues](https://github.com/Patrick-mufeng/workbuddy-free/issues)
- 仓库地址：[github.com/Patrick-mufeng/workbuddy-free](https://github.com/Patrick-mufeng/workbuddy-free)

> 反馈时请附上版本号与错误日志，并先移除其中的密钥、Token、账号 UID 等敏感信息。

## 使用边界与免责声明

**本项目仅用于管理本人及亲属自愿授权的账号，不为批量运营或商业牟利设计。**

允许的用途：

- 管理你本人或亲属明确授权给你的 WorkBuddy / CodeBuddy 账号；
- 在自己的设备或内网中学习、研究和自用。

禁止的用途：

- 批量注册、代注册、接码，以及买卖、出租或交易账号；
- 盗号、撞库、绕过实名认证、风控、区域限制或其他平台安全机制；
- 将本项目或其派生服务用于对外收费、转售、引流或其他盈利性用途；
- 任何违反腾讯服务条款、当地法律法规或侵犯他人权益的用途。

使用者应自行确认账号授权与使用方式合法合规。因滥用、误用或违反上述边界导致的封号、数据丢失、服务中断或法律责任，由使用者自行承担；项目作者与贡献者不对使用者的行为负责，也不提供任何形式的担保。

本项目与腾讯、CodeBuddy 官方无隶属或合作关系；相关商标归其权利人所有。项目按 [MIT](LICENSE) 许可「按现状」提供。

## License

[MIT](LICENSE)
