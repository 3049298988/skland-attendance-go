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

### 最简单：双击运行，跟着提示做（推荐新手）

下载对应系统的可执行文件后，**直接双击运行**（Windows 双击 `.exe`；macOS / Linux 在终端里运行 `./skland-attendance`）。

程序检测到还没配置时，会**自动进入「傻瓜式配置向导」**，全程只需要：复制 → 粘贴 → 按回车，跟着屏幕提示一步步做即可，无需看文档、无需懂任何配置：

1. **粘贴凭据**：向导会告诉你去哪个网址复制，粘贴后回车；想加多个账号就按提示继续加；
2. **选择是否隐藏角色名**：按 `y` 或直接回车；
3. **选择推送方式（可选）**：输入数字选 Bark / Server 酱 / 飞书 / Telegram，或选「不设置」；
4. 完成后自动保存配置并**立即开始签到**。下次再运行就直接签到，不用重新填。

> 想重新配置，运行 `./skland-attendance --wizard` 即可。

### 方式二：GitHub Actions（零服务器，定时自动签到）

1. **Fork 本仓库**。
2. 进入 `Settings` → `Secrets and variables` → `Actions` → `New repository secret`，添加：

   | Secret 名称 | 说明 | 必填 |
   |---|---|---|
   | `SKLAND_TOKENS` | 森空岛凭据，多个账号用逗号分隔 | ✅ |
   | `SKLAND_NOTIFICATION_URLS` | 推送 URL，多个用逗号分隔 | 可选 |
   | `SKLAND_MAX_RETRIES` | 最大重试次数，默认 3 | 可选 |
   | `SKLAND_ANONYMOUS` | 隐藏角色名，设置任意值即开启 | 可选 |

3. 进入 `Actions` 标签页启用工作流。之后每天 UTC 16:00（北京时间次日 00:00）自动签到，也可在 `attendance` 工作流中手动 `Run workflow`。

### 方式三：命令行 / 环境变量（适合进阶用户）

```bash
# 编译（需 Go 1.23+）
go build -o skland-attendance ./cmd/skland-attendance

# 方式 A：直接用环境变量运行
SKLAND_TOKENS="你的token" \
SKLAND_NOTIFICATION_URLS="bark://你的Key@api.day.app" \
./skland-attendance

# 方式 B：复制模板改 .env 后运行
cp .env.example .env   # 编辑 .env 填入配置
./skland-attendance

# 常用参数
./skland-attendance --check     # 只检查配置对不对，不签到
./skland-attendance --wizard    # 重新进入配置向导
./skland-attendance --help      # 查看全部说明
```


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
| `SKLAND_DNS` | 自定义 DNS 服务器，逗号分隔，默认 `223.5.5.5,119.29.29.29`（用于 Android/MT 管理器等无 resolv.conf 环境） | 可选 |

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

## 常见问题（FAQ）

**Q：双击没反应 / 一闪而过？**
Windows 上双击 `.exe` 会打开一个窗口跑完就关。想看到结果，请在「命令提示符 / PowerShell」里运行它，或先运行 `skland-attendance --wizard` 配置好。macOS 首次运行若提示"无法验证开发者"，右键点它选「打开」，或在「系统设置 → 隐私与安全性」里允许。

**Q：提示「登录已过期，请重新登录」？**
凭据（token）失效了，重新获取一次：登录 https://www.skland.com/ 后打开 https://web-api.skland.com/account/info/hg ，复制新的 `content`，再运行 `./skland-attendance --wizard` 重新填。

**Q：怎么加多个账号？**
向导里添加第一个账号后会问「还要添加更多账号吗」，输入 `y` 继续加即可；用环境变量则是多个 token 用英文逗号分隔。

**Q：签到结果只在屏幕显示，怎么推送到手机？**
重新运行 `./skland-attendance --wizard`，在第 3 步选择推送方式（Bark 最简单，装个 Bark App 即可）。不设置推送也能正常签到，只是结果不推手机。

**Q：会不会重复签到？**
不会。程序会记录当天已签到的账号并跳过；即使记录丢失，森空岛接口本身也会返回「今天已经签到过了」，不会重复领取。

**Q：配置文件存在哪？**
向导会把配置存到当前目录的 `.env` 文件（纯文本，可随时编辑）。签到状态存在 `.data/` 目录。

**Q：在 Android（MT 管理器 / Termux）里运行报 DNS 错误 `lookup xxx on [::1]:53: connection refused`？**
这是 Android 没有 `/etc/resolv.conf` 导致的。本程序已内置 DNS 兜底（默认用 223.5.5.5），一般无需处理；若仍失败，可通过环境变量指定你的 DNS，例如 `SKLAND_DNS=223.5.5.5 ./skland-attendance`。若使用 fakeIP 的 TUN 代理，程序解析出的 fakeIP 会被代理正常接管。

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
