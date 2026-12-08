# AGENTS.md — BADownloaderUI

> 本文件面向接手本仓库的 AI 与开发者。项目已从 SyncPlayer 迁出，作为独立项目继续开发；后续以接口形式接入 SyncPlayer，不再以源码子目录方式耦合。

## 项目定位

BADownloaderUI 是基于 Go + Wails v2 + Vue 3 的 B站音频下载桌面程序：输入收藏夹 / BV 号 / 合集 / 个人空间，批量下载音频流，写入元数据后输出本地音乐文件。

- 当前版本：`APP_VERSION = "4.9.0"`，`CONFIG_VERSION = 3`
- 目标平台：Windows（Wails 桌面端）
- 上游项目：<https://github.com/HIM049/BADownloaderUI>（MIT License）
- 迁移来源：SyncPlayer `badownloader-src/BADownloaderUI-4.9.0`，迁移前最后提交 `370106f`
- 独立仓库初始提交：`5f6c3fe`（`chore: 初始化 BADownloaderUI 独立仓库`）

## 快速命令

```powershell
# 开发模式（前端热更新 + Go 后端）
wails dev

# 生产构建（先构建前端，再打包 exe）
wails build

# 只跑后端检查
go build ./...
go vet ./...
go test -count=1 ./...

# 只构建前端（会生成 go:embed 需要的 frontend/dist）
cd frontend
npm install
npm run build

# 一键检查（推荐）
.\scripts\check.ps1
.\scripts\check.ps1 -Full   # 额外执行 wails build
```

前置条件：Go 1.21+、Node.js + npm、Wails CLI v2、ffmpeg（可选，M4A→MP3）。

## 目录地图

| 路径 | 职责 |
|---|---|
| `main.go` | Wails 入口、窗口配置、`//go:embed frontend/dist`、版本常量 |
| `app.go` | `App` 生命周期、启动/关闭、更新检查、`DownloadOption` |
| `config.go` | `./config.json` 配置读写、版本迁移、账号 cookie 字段 |
| `download.go` | 并发下载队列、重试、转码、封面下载、元数据写入、输出 |
| `music_tag.go` | 下载选项到标签字段的映射、文件名模板 |
| `playlist.go` | 收藏夹歌单模型、稳定序数、`playlist.json` / `playlist.m3u` 写入 |
| `playlist_update.go` | 收藏夹差异计算与一键更新：新增 / 用户移除 / 换源 / 失效标记 |
| `favorite_snapshot.go` | 收藏夹快照抓取（含收藏时间与分 P 信息） |
| `library_tools.go` | 音乐库工具：按序数生成 M3U、重复标题清理（先预览后执行） |
| `tagwriter/` | 容器感知标签写入：原生 FLAC / MP4（含 FLAC-in-MP4）/ MP3 |
| `bilibili/` | B站 API：音频/视频、登录、收藏夹、合集、个人空间、WBI 签名 |
| `video_list.go` | 视频列表与元数据模型、JSON 读写 |
| `services/` | 日志、版本更新检查 |
| `frontend/` | Vue 3 + Varlet UI + Vite |

## 开发约定

- 跟随现有 Go 包结构与命名；不改无关代码，不做全库格式化。
- Go 代码使用 `gofmt`；目前 `video_list.go` 尚未格式化，改动该文件时顺手格式化，不要单独提交全库格式化。
- 前端使用 Vue 3 SFC + Varlet 组件；不引入新的 UI 框架或状态库。
- 新增依赖前先说明用途、替代方案、体积与维护成本；优先复用现有库。
- 修改标签写入逻辑时补 `tagwriter/` 或 `music_tag_test.go` 的测试；测试必须能在 Windows 上运行。
- 提交信息使用 Conventional Commits 风格（`feat:` / `fix:` / `chore:` / `docs:`），一次提交只做一件事。
- 不提交 `config.json`、`build/bin/`、`*.log`、`frontend/node_modules/`、`frontend/dist/`；这些已在 `.gitignore` 中。
- 不把 SESSDATA、Bili_jct、cookie、用户路径等敏感信息写入源码、日志或文档。

## 已知陷阱

- **B站 FLAC 可能是 MP4 容器**：B站返回的 FLAC 流常为「MP4 容器 + FLAC 音频」，不能按扩展名判断。必须用 `tagwriter.WriteAuto` 按文件头识别（`fLaC` / `ftyp` / `ID3`）。
- **BV 号大小写敏感**：B站 API 对大小写敏感，禁止 `.upper()` 或类似转换。原生 FLAC 写 `BVID` + `BV号`；MP4 写入注释行；MP3 写 TXXX。
- **`frontend/dist` 是 `go:embed` 的输入**：全新克隆后直接 `go build` 会失败，先执行 `npm run build` 或 `wails build`。
- **Wails 版本**：`go.mod` 当前为 v2.8.2，CLI 为 v2.11.0，构建会提示版本不一致。升级 Wails 需单独任务，升级后跑完整 `wails build` 并检查 `frontend/wailsjs/` 绑定变化。
- **配置含真实 cookie**：`./config.json` 和 `build/bin/config.json` 可能含真实账号信息，只用于本地运行，不提交、不粘贴到 issue/日志。
- **前端依赖未锁定**：`frontend/package-lock.json` 被 `.gitignore` 忽略，CI 使用 `npm install` 解析最新兼容版本；如果构建因依赖升级失败，先固定版本或提交 lockfile（需单独决策）。
- **PowerShell**：命令分隔用 `;`，不要用 `&&` / `||`。
- **Vite 包体积警告**：`npm run build` 可能出现 chunk > 500KB 警告，不影响构建；不要为此引入大改。

## 与 SyncPlayer 的边界

- 本仓库是独立项目：SyncPlayer 不直接 import 本仓库 Go/Vue 源码，本仓库也不依赖 SyncPlayer 的 Python 模块。
- 当前最简集成：把下载输出目录指向 `sync-server --root` 的音乐库，由 sync-server 索引播放。
- 后续接口化优先级：
  1. **CLI + JSON**：无界面下载命令，输出任务/结果 JSON。
  2. **本地 HTTP API**：`127.0.0.1` 任务提交/进度/结果接口。
  3. **共享输出契约**：下载目录结构、文件名模板、元数据字段（Title/Artist/Comment/Genre/BVID）。
- 任何接口变更都要在 README 或独立接口文档中记录版本与兼容性；不要静默改变输出格式。

## 验证清单

交付前至少执行：

```powershell
.\scripts\check.ps1
```

涉及界面/下载流程时，再执行 `wails dev` 手动验证关键路径（收藏夹 → 列表 → 下载 → 输出文件标签）。无法执行的验证要在交付说明中写明原因。
