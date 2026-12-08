# BADownloaderUI 元数据与收藏夹歌单实施计划

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 修复元数据写入，增加隐藏作者 UID，落地每个收藏夹独立的 JSON / M3U 歌单与一键更新流程，并内置音乐库工具。

**Architecture:** 在现有 `main` 包内增加纯函数模块：作者构建、输出路径、歌单序数与合并、音乐库工具；下载流程复用统一的 `RenderOutputPath` 和单条下载函数。收藏夹更新通过 `PreviewFavoriteUpdate` / `SyncFavorite` 暴露给 Wails 前端。

**Tech Stack:** Go 1.21、Wails v2.8.2、Vue 3、Varlet、`go-flac`、`bogem/id3v2`、`go-mp4tag`、`gjson`。

**Spec:** `docs/superpowers/specs/2026-12-08-badownloaderui-metadata-playlists-design.md`

## Global Constraints

- 所有命令在 PowerShell 中执行，命令分隔用 `;`，不要用 `&&` / `||`。
- 用户界面与文档使用简体中文；代码标识符保持现有英文风格。
- 不升级 Wails；不提交前端 lockfile；不增加 CI gofmt 检查。
- BV 号大小写敏感，禁止 `.upper()` 或类似转换。
- 自动化测试只使用 `t.TempDir()`，不得写入 `G:\Music\bedbili`。
- 修改 Go 文件后运行 `gofmt -w`；提交信息使用 Conventional Commits。
- 不自动迁移、不自动重命名旧文件。
- 所有收藏夹更新只读 B站接口，不修改 B站收藏夹。

---

## File Structure

| 文件 | 职责 |
|---|---|
| `video_list.go` | 视频列表字段、作者构建、收藏夹添加 |
| `music_tag.go` | 标签映射、输出路径、文件名模板 |
| `download.go` | 单条下载、并发队列、跳过与移动 |
| `file_ops.go` | `moveFile`、原子写、`.trash` 移动 |
| `playlist.go` | 歌单类型、序数、JSON/M3U、合并纯函数 |
| `playlist_update.go` | 收藏夹快照、预览、同步、源更换 |
| `library_tools.go` | 生成 M3U、重复标题预览/执行 |
| `config.go` | `PlaylistConfig`、配置版本迁移 |
| `actions.go` | Wails 绑定：预览、同步、音乐库工具 |
| `tagwriter/container.go` | 隐藏 UID/分工标签映射 |
| `tagwriter/mp3.go` | TXXX 隐藏标签 |
| `frontend/src/components/setting_page.vue` | 歌单更新开关 |
| `frontend/src/components/collect_download/add_videos.vue` | 一键更新弹窗 |
| `frontend/src/components/collect_download/videolist_editor.vue` | 元数据编辑、状态徽标、更新按钮 |
| `frontend/src/components/library_tools.vue` | 音乐库工具页 |

---

### Task 1: 数据模型与作者构建

**Files:**
- Modify: `video_list.go`
- Test: `video_list_test.go`（新建）

**Interfaces:**
- Produces:
  - `VideoInformation` 新字段：`FavID`、`FavTitle`、`FavTime`、`FavOrder`、`MediaID`、`MediaType`、`Status`、`TagsWarning`
  - `MetaInformation` 新字段：`AuthorMids`、`AuthorRoles`、`UpMid`、`TagsWarning`
  - `buildAuthors(upName string, upMid int, staff []bilibili.StaffInfo) (names []string, mids []int, roles []string)`

- [ ] **Step 1: 写失败测试**

```go
func TestBuildAuthorsDeduplicatesAndKeepsUpFirst(t *testing.T) {
    names, mids, roles := buildAuthors("UP", 100, []bilibili.StaffInfo{
        {Mid: 100, Name: "UP", Title: "UP主"},
        {Mid: 200, Name: "作词人", Title: "作词"},
        {Mid: 200, Name: "作词人重复", Title: "作词"},
        {Mid: 0, Name: "无MID合作者", Title: "混音"},
    })
    wantNames := []string{"UP", "作词人", "无MID合作者"}
    wantMids := []int{100, 200}
    wantRoles := []string{"UP主", "作词"}
    // 使用 reflect.DeepEqual 比较
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestBuildAuthors -count=1 ./...`
Expected: FAIL，`buildAuthors` 未定义。

- [ ] **Step 3: 实现字段与函数**

在 `video_list.go` 增加字段，并按以下规则实现：

1. UP 主固定第一，角色 `UP主`。
2. 跳过空名称、重复 MID、与 UP 主同 MID 的 staff。
3. 有 MID 的作者进入 `mids/roles`；无 MID 的只进入 `names`。
4. 空分工写 `合作者`。

- [ ] **Step 4: 运行测试**

Run: `go test -run TestBuildAuthors -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w video_list.go video_list_test.go
git add video_list.go video_list_test.go
git commit -m "feat: add author metadata model"
```

---

### Task 2: 标签写入隐藏 UID / 分工

**Files:**
- Modify: `tagwriter/container.go`
- Modify: `tagwriter/mp3.go`
- Modify: `music_tag.go`
- Test: `music_tag_test.go`

**Interfaces:**
- Consumes: `MetaInformation.AuthorMids`、`AuthorRoles`、`UpMid`
- Produces: `tagwriter.Tags` 新字段 `UpMid int`、`AuthorMids string`、`AuthorRoles string`

- [ ] **Step 1: 写失败测试**

在 `TestChangeTagFLAC` 中增加断言：

```go
want["BILIBILI_UP_MID"] = "100"
want["BILIBILI_AUTHOR_MIDS"] = "100,200"
want["BILIBILI_AUTHOR_ROLES"] = "UP主,作词"
```

在 `TestChangeTagMP3` 中读取 TXXX：

```go
if found["BILIBILI_AUTHOR_MIDS"] != "100,200" {
    t.Errorf("author mids = %q", found["BILIBILI_AUTHOR_MIDS"])
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run "TestChangeTag(FLAC|MP3)$" -count=1 ./...`
Expected: FAIL，标签缺失。

- [ ] **Step 3: 实现映射**

`music_tag.go`：

```go
writeTags.UpMid = v.Meta.UpMid
if len(v.Meta.AuthorMids) > 0 {
    writeTags.AuthorMids = joinInts(v.Meta.AuthorMids, ",")
    writeTags.AuthorRoles = strings.Join(v.Meta.AuthorRoles, ",")
}
```

`tagwriter/container.go`：

```go
if tags.UpMid > 0 {
    fields["BILIBILI_UP_MID"] = strconv.Itoa(tags.UpMid)
}
if tags.AuthorMids != "" {
    fields["BILIBILI_AUTHOR_MIDS"] = tags.AuthorMids
}
if tags.AuthorRoles != "" {
    fields["BILIBILI_AUTHOR_ROLES"] = tags.AuthorRoles
}
```

MP3 使用 `AddUserDefinedTextFrame`，MP4 使用 `Custom`。

- [ ] **Step 4: 运行测试**

Run: `go test -run "TestChangeTag" -count=1 ./...`
Expected: PASS；没有 ffmpeg 时相关测试按现有逻辑跳过。

- [ ] **Step 5: 提交**

```powershell
gofmt -w music_tag.go tagwriter
git add music_tag.go tagwriter
git commit -m "feat: write hidden author metadata"
```

---

### Task 3: 统一输出路径、跳过与跨盘移动

**Files:**
- Modify: `music_tag.go`
- Modify: `download.go`
- Create: `file_ops.go`
- Test: `file_ops_test.go`、`music_tag_test.go`

**Interfaces:**
- Produces:
  - `RenderOutputPath(cfg *Config, v *VideoInformation, index int, finalFormat string) (string, error)`
  - `moveFile(src, dst string) error`

- [ ] **Step 1: 写失败测试**

```go
func TestRenderOutputPathUsesFinalFormat(t *testing.T) {
    cfg := &Config{}
    cfg.FileConfig.DownloadPath = t.TempDir()
    cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}.{{.Format}}"
    v := &VideoInformation{Title: "歌", FavOrder: 7}
    got, err := RenderOutputPath(cfg, v, 0, AudioType.mp3)
    // want 以 007_歌.mp3 结尾
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestRenderOutputPath -count=1 ./...`
Expected: FAIL，函数未定义。

- [ ] **Step 3: 实现**

`RenderOutputPath`：

- 收藏夹条目 `ID = FavOrder`；其他来源 `ID = index`。
- 使用最终格式。
- `filepath.Clean` 后检查 `filepath.Rel(outputRoot, dest)` 不以 `..` 开头。
- `os.MkdirAll(filepath.Dir(dest), 0755)`。

`download.go`：

- 下载前调用 `RenderOutputPath` 判断 `IsFileExists`。
- `OutputFile` 改用同一函数。
- 新增 `force bool` 参数或 `v.Status == "source_changed"` 时跳过判断。

`file_ops.go`：

```go
func moveFile(src, dst string) error {
    if err := os.Rename(src, dst); err == nil {
        return nil
    }
    // copy + chmod + remove src
}
```

- [ ] **Step 4: 运行测试**

Run: `go test -run "TestRenderOutputPath|TestMoveFile" -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w music_tag.go download.go file_ops.go
git add music_tag.go download.go file_ops.go
git commit -m "fix: unify output path and support cross-volume moves"
```

---

### Task 4: 歌单核心类型与序数

**Files:**
- Create: `playlist.go`
- Test: `playlist_test.go`

**Interfaces:**
- Produces:
  - `Playlist`、`PlaylistEntry`、`PlaylistSource`
  - `AssignInitialOrders(entries []*VideoInformation)`
  - `BuildPlaylist(favID int, favTitle string, entries []VideoInformation, cfg *Config) (*Playlist, error)`
  - `LoadPlaylist(path string) (*Playlist, error)`
  - `SavePlaylist(path string, p *Playlist) error`
  - `WriteM3U(path string, p *Playlist) error`
  - `MergePlaylist(existing *Playlist, current []FavoriteEntry) (PlaylistDiff, *Playlist)`

- [ ] **Step 1: 写失败测试**

覆盖：

- 首次导入按 `(fav_time, media_id, part_id)` 升序。
- 每个分 P 独立 `order`。
- 新增分 P 取 `next_order`。
- 删除留空号。
- 失效保留 `order`。
- `next_order` 只增不减。

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestAssignInitialOrders -count=1 ./...`
Expected: FAIL。

- [ ] **Step 3: 实现**

`AssignInitialOrders` 使用 `sort.SliceStable`：

```go
sort.SliceStable(entries, func(i, j int) bool {
    if entries[i].FavTime != entries[j].FavTime {
        return entries[i].FavTime < entries[j].FavTime
    }
    if entries[i].MediaID != entries[j].MediaID {
        return entries[i].MediaID < entries[j].MediaID
    }
    return entries[i].PartId < entries[j].PartId
})
for i, entry := range entries {
    entry.FavOrder = i + 1
}
```

`BuildPlaylist` 生成 `next_order = max(order)+1`。

`WriteM3U` 按 `order` 升序，失效/未知追加 `[失效]`/`[待确认]`，排除条目不写。

- [ ] **Step 4: 运行测试**

Run: `go test -run "TestPlaylist|TestAssignInitialOrders|TestWriteM3U" -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w playlist.go playlist_test.go
git add playlist.go playlist_test.go
git commit -m "feat: add playlist model and stable ordering"
```

---

### Task 5: 收藏夹快照与 fav_time

**Files:**
- Modify: `bilibili/collect.go`
- Modify: `video_list.go`
- Create: `favorite_snapshot.go`
- Test: `favorite_snapshot_test.go`

**Interfaces:**
- Produces:
  - `bilibili.FavList.Data.Medias[].FavTime int64`
  - `bilibili.FavList.Data.Medias[].MediaID int`
  - `FavoriteEntry`（媒体 + 分 P + fav_time）
  - `FetchFavoriteSnapshot(sessdata string, fid string) ([]FavoriteEntry, error)`

- [ ] **Step 1: 写失败测试**

用 fixture JSON 测试 `fav_time` 解析：

```go
func TestFavListParsesFavTime(t *testing.T) {
    body := `{"code":0,"data":{"medias":[{"id":1001,"bvid":"BV1","fav_time":1767225600}]}}`
    var obj bilibili.FavList
    if err := json.Unmarshal([]byte(body), &obj); err != nil { t.Fatal(err) }
    if obj.Data.Medias[0].FavTime != 1767225600 { t.Fatal("fav_time") }
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestFavListParsesFavTime -count=1 ./...`
Expected: FAIL，字段不存在。

- [ ] **Step 3: 实现**

- `FavList` media 增加 `FavTime int64`。
- `AddCollection` 为条目写入 `FavID`、`FavTitle`、`FavTime`、`MediaID`、`MediaType`。
- `AddCollection` 完成后对新增条目调用 `AssignInitialOrders`。
- `FetchFavoriteSnapshot` 分页拉取，并对每个视频调用 `Video.Query` 获取分 P。

- [ ] **Step 4: 运行测试**

Run: `go test -run TestFavListParsesFavTime -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w bilibili/collect.go video_list.go favorite_snapshot.go
git add bilibili/collect.go video_list.go favorite_snapshot.go favorite_snapshot_test.go
git commit -m "feat: parse favorite time and build snapshots"
```

---

### Task 6: 收藏夹一键更新

**Files:**
- Create: `playlist_update.go`
- Modify: `download.go`
- Test: `playlist_update_test.go`

**Interfaces:**
- Produces:
  - `PreviewFavoriteUpdate(listPath, fid string) (PlaylistDiff, error)`
  - `SyncFavorite(listPath, fid string) (PlaylistUpdateResult, error)`
  - `downloadOne(cfg *Config, opt DownloadOption, v *VideoInformation, index int, force bool) error`

- [ ] **Step 1: 写失败测试**

用纯函数 `diffFavorite(existing, current, availability)` 测试：

- 新增。
- 用户移除。
- 换源。
- 失效保留。
- 未知保留。
- 分 P 消失。

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestDiffFavorite -count=1 ./...`
Expected: FAIL。

- [ ] **Step 3: 实现**

- 抽出 `downloadOne`，`ListDownload` 循环调用。
- `SyncFavorite`：
  - 加载列表和歌单。
  - 拉取快照。
  - 合并。
  - 新增条目下载。
  - 换源条目强制下载。
  - 用户移除条目移入 `.trash`。
  - 失效/未知保留。
  - 重写歌单。

- [ ] **Step 4: 运行测试**

Run: `go test -run "TestDiffFavorite|TestSyncFavorite" -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w playlist_update.go download.go
git add playlist_update.go download.go playlist_update_test.go
git commit -m "feat: sync favorite playlists with safe removal"
```

---

### Task 7: 配置、Wails 接口与音乐库工具

**Files:**
- Modify: `config.go`
- Modify: `actions.go`
- Modify: `app.go`
- Create: `library_tools.go`
- Test: `library_tools_test.go`

**Interfaces:**
- Produces:
  - `PlaylistConfig.UpdateEnabled`
  - `PreviewFavoriteUpdate`、`SyncFavorite`
  - `GenerateM3U(dir string) (LibraryResult, error)`
  - `PreviewDuplicateTitles(dir string) ([]RenamePreview, error)`
  - `ApplyDuplicateTitleFixes(dir string, previews []RenamePreview) (LibraryResult, error)`

- [ ] **Step 1: 写失败测试**

音乐库工具测试：

```go
func TestGenerateM3USortsByID(t *testing.T) {
    dir := t.TempDir()
    // 创建 002_ B「()」.flac、001_ A「()」.flac
    // 调用 GenerateM3U，断言第一首是 001
}
```

- [ ] **Step 2: 运行测试确认失败**

Run: `go test -run TestGenerateM3U -count=1 ./...`
Expected: FAIL。

- [ ] **Step 3: 实现**

- `CONFIG_VERSION=3`，旧配置迁移时 `UpdateEnabled=true`。
- `app.go` 删除 `Cache/single` 初始化。
- `music_tag.go` 删除 `SingleChangeTag`、`SingleOutputFile`。
- `library_tools.go` 实现两个工具，先预览后执行。
- `actions.go` 暴露 Wails 方法。

- [ ] **Step 4: 运行测试**

Run: `go test -run "TestGenerateM3U|TestPreviewDuplicate" -count=1 ./...`
Expected: PASS。

- [ ] **Step 5: 提交**

```powershell
gofmt -w config.go actions.go app.go library_tools.go music_tag.go
git add config.go actions.go app.go library_tools.go music_tag.go library_tools_test.go
git commit -m "feat: add playlist config and library tools"
```

---

### Task 8: 前端交互

**Files:**
- Modify: `frontend/src/components/setting_page.vue`
- Modify: `frontend/src/components/collect_download/add_videos.vue`
- Modify: `frontend/src/components/collect_download/videolist_editor.vue`
- Create: `frontend/src/components/library_tools.vue`
- Modify: `frontend/src/components/main_page.vue`

- [ ] **Step 1: 设置页开关**

在“文件与路径”分组增加“启用歌单更新”开关，绑定 `config.playlist_config.update_enabled`。

- [ ] **Step 2: 添加收藏夹更新弹窗**

在 `add_videos.vue` 中：

- 查询收藏夹后调用 `PreviewFavoriteUpdate`。
- `exists=false`：正常添加。
- `exists=true` 且开关开启：显示差异摘要，确认后调用 `SyncFavorite`。
- 开关关闭：提示，不重复追加。

- [ ] **Step 3: 列表编辑页**

- 显示 `fav_title`、`fav_order`、状态徽标。
- 元数据面板增加作者列表、简介、标签、BV 号。
- 修改作者时清空隐藏 UID 并提示。
- 增加“更新收藏夹歌单”按钮。

- [ ] **Step 4: 音乐库工具页**

新增页面：

- 目录选择。
- 生成 M3U。
- 重复标题预览/执行。
- 结果展示。

在 `main_page.vue` 增加入口。

- [ ] **Step 5: 构建**

Run: `cd frontend; npm run build`
Expected: PASS。

- [ ] **Step 6: 提交**

```powershell
git add frontend/src/components/setting_page.vue frontend/src/components/collect_download/add_videos.vue frontend/src/components/collect_download/videolist_editor.vue frontend/src/components/library_tools.vue frontend/src/components/main_page.vue
git commit -m "feat: add playlist update and library tool UI"
```

---

### Task 9: 全量验证与推送准备

**Files:**
- Modify: `frontend/wailsjs/`（由 Wails 生成）
- Test: 全部

- [ ] **Step 1: 生成 Wails 绑定**

Run: `wails generate module`
Expected: `frontend/wailsjs/go/main/App.js`、`App.d.ts`、`models.ts` 更新。

- [ ] **Step 2: 格式化与检查**

Run:

```powershell
gofmt -w .
go build ./...
go vet ./...
go test -count=1 ./...
cd frontend; npm run build
cd ..; wails build
```

Expected: 全部通过；前端 chunk 警告可忽略。

- [ ] **Step 3: 提交**

```powershell
git add .
git commit -m "chore: regenerate bindings and verify build"
```

- [ ] **Step 4: 推送**

```powershell
git push fork main:migrated-4.9.0
```

如果认证失败，按 `docs/superpowers/specs/2026-12-08-badownloaderui-metadata-playlists-design.md` 的推送说明处理；不要用 `--force` 覆盖远端 `main`。

---

## Self-Review

- Spec 覆盖：元数据修复、隐藏 UID、BVID、输出路径、跨盘移动、歌单序数、一键更新、`.trash`、失效保留、音乐库工具均有对应任务。
- 占位符：无 TBD/TODO。
- 类型一致性：`FavOrder`、`NextOrder`、`PlaylistEntry`、`FavoriteEntry` 在各任务中保持一致。
- 风险点：`downloadOne` 抽取会触及并发下载；先完成路径与单条下载，再接入同步。
