# 森空岛每日签到（Go 版）

使用 **Go 语言**实现的森空岛（明日方舟 / 终末地）自动签到工具，编译为**单个静态可执行文件**，无需 Node.js、无需启动本地服务，傻瓜式运行。

本项目是对 [skland-daily-attendance](https://github.com/AEtherside/skland-daily-attendance)（TypeScript 版）的完整重写，功能对齐，并彻底解决了原版 GitHub Action 运行不稳定的问题。原始 TypeScript 源码完整保留在 [`legacy/`](./legacy) 目录。

## 为什么用 Go 重写

原 TypeScript 版本通过 `nitro dev` 启动本地 HTTP 服务再轮询触发任务，在 GitHub Actions 中经常出现：

- 私有仓库 / 冷启动时等待 `localhost:3000` **超时**；
- 依赖打包（statocysts / ofetch）的模块导出错误导致 **worker 崩溃**；
- 即使签到成功，进程最后也总是 `ELIFECYCLE exit code 129/1`，**Action 显示失败**。

Go 版直接编译为单文件二进制，跑完即退，**退出码干净**（成功 0 / 失败 1），彻底规避以上问题。

## 功能特点

- 🌟 支持多账号管理（逗号分隔）
- 🎮 支持《明日方舟》与《终末地》（终末地按角色独立签到）
- 🔁 签到失败自动重试
- 🔔 支持多种推送渠道（见下）
- 💾 本地文件持久化签到状态，避免当天重复签到
- 🚀 单文件可执行，跨平台（Linux / macOS / Windows，amd64 / arm64）
- 🤖 提供 GitHub Actions 定时签到与多平台编译发布工作流

## 快速开始

### 方式一：GitHub Actions（推荐，零服务器）

1. **Fork 本仓库**。
2. 进入 `Settings` → `Secrets and variables` → `Actions` → `New repository secret`，添加：

   | Secret 名称 | 说明 | 必填 |
   |---|---|---|
   | `SKLAND_TOKENS` | 森空岛凭据，多个账号用逗号分隔 | ✅ |
   | `SKLAND_NOTIFICATION_URLS` | 推送 URL，多个用逗号分隔 | 可选 |
   | `SKLAND_MAX_RETRIES` | 最大重试次数，默认 3 | 可选 |
   | `SKLAND_ANONYMOUS` | 隐藏角色名，设置任意值即开启 | 可选 |

3. 进入 `Actions` 标签页启用工作流。之后每天 UTC 16:00（北京时间次日 00:00）自动签到，也可在 `attendance` 工作流中手动 `Run workflow`。

### 方式二：本地运行

```bash
# 编译（需 Go 1.23+）
go build -o skland-attendance ./cmd/skland-attendance

# 运行
SKLAND_TOKENS="你的token" \
SKLAND_NOTIFICATION_URLS="bark://你的设备key@api.day.app" \
./skland-attendance
```

### 方式三：使用预编译二进制

在 [Releases](https://github.com/3049298988/skland-attendance-go/releases) 页面下载对应平台的可执行文件，设置环境变量后直接运行。

## 配置说明

全部通过环境变量配置（傻瓜模式）：

| 环境变量 | 说明 | 必填 |
|---|---|---|
| `SKLAND_TOKENS` | 森空岛凭据，多个用逗号分隔 | ✅ |
| `SKLAND_NOTIFICATION_URLS` | 推送 URL，多个用逗号分隔 | 可选 |
| `SKLAND_MAX_RETRIES` | 单角色签到失败最大重试次数，默认 3 | 可选 |
| `SKLAND_ANONYMOUS` | 隐藏角色名，设置任意值即开启 | 可选 |
| `SKLAND_DATA_DIR` | 签到状态持久化目录，默认 `.data` | 可选 |
| `DISABLE_KV` | 设置任意值即禁用持久化 | 可选 |

### 1. 获取森空岛凭据

登录 [森空岛网页版](https://www.skland.com/) 后打开 https://web-api.skland.com/account/info/hg ，复制 `content` 字段的值；或登录 [鹰角网络通行证](https://user.hypergryph.com/login) 后打开 https://web-api.hypergryph.com/account/info/hg 复制 `content` 字段。将凭据填入 `SKLAND_TOKENS`，多个用逗号分隔。

> 也可直接粘贴整个 JSON 响应，程序会自动提取 `data.content`。

### 2. 配置推送（可选）

支持以下 URL 协议（对齐 [statocysts](https://github.com/octoplorer/statocysts)）：

| 协议 | 示例 |
|---|---|
| Bark | `bark://设备Key@api.day.app` |
| Server 酱 | `serverchan://turbo/client` 或 `serverchan://UID@v3/client` |
| 飞书 / Lark | `lark://token@webhook?domain=feishu` |
| Telegram | `telegram://botToken@bot/chatId` |
| Slack | `slack://tokenA@webhook/...` |
| Discord | `discord://webhookId@webhook/token` |
| QQ 机器人 | `qqbot://appId@user/openid`（密码为 client secret） |
| 通用 JSON | `json://你的地址`（`? 头部名=值` 设请求头，`?:字段=值` 设 body 字段） |

多个推送 URL 用逗号分隔。

## 项目结构

```
cmd/skland-attendance/   程序入口
internal/config/         环境变量配置
internal/skland/         森空岛 API 客户端（设备指纹 / 签名 / 签到 / 编排）
internal/notify/         多平台推送（bark / serverchan / lark / telegram / slack / discord / qqbot / json）
internal/store/          本地文件签到状态持久化
legacy/                  原 TypeScript 版本源码（归档）
.github/workflows/       build.yml（多平台编译发布） / schedule.yml（定时签到）
```

## 免责声明

- 本项目仅用于学习和研究目的。
- 请勿频繁调用 API，以免影响账号安全。
- 使用本项目产生的任何后果由使用者自行承担。

## 致谢与来源

- 原项目：[skland-daily-attendance](https://github.com/AEtherside/skland-daily-attendance)（enpitsuLin / AEtherside）
- API 客户端：[skland-kit](https://github.com/AEtherside/skland-kit)
- 推送库：[statocysts](https://github.com/octoplorer/statocysts)

## License

[MIT](./LICENSE)
