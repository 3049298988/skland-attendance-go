# legacy —— 原 TypeScript 版本源码（保留归档）

本目录完整保留了本项目的**原始 TypeScript 实现**，仅作归档与开源成果留存之用，
**不再参与构建**。当前项目已用 Go 语言重写，见仓库根目录。

## 来源与致谢

本项目的功能、接口与推送能力均源自以下开源项目，谨致谢意：

- **skland-daily-attendance**（原项目）
  https://github.com/AEtherside/skland-daily-attendance
  https://github.com/enpitsuLin/skland-daily-attendance
  作者：enpitsuLin / AEtherside
  本目录即该项目 TypeScript 源码的原样归档。

- **skland-kit**（森空岛 API 客户端，Go 版据此重写）
  https://github.com/AEtherside/skland-kit
  作者：enpitsuLin

- **statocysts**（多平台推送通知库，Go 版据此重写）
  https://github.com/octoplorer/statocysts
  作者：octoplorer / enpitsuLin

## 说明

- 本目录下的 `Dockerfile`、`docker-compose.yml`、`package.json`、`nitro.config.ts`、
  `plugins/`、`routes/`、`scripts/`、`tasks/`、`utils/`、`.github/workflows/build-docker.yml`
  等均为原 TypeScript 项目文件，原样保留。
- 若需运行原始 TypeScript 版本，请参考其原有文档（需 pnpm / Node.js 环境）。
- Go 版本在根目录，构建与使用方式见根目录 `README.md`。
