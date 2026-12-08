# BADownloaderUI 元数据与收藏夹歌单设计

- 日期：2026-12-08
- 状态：已确认，待用户审阅
- 仓库：<https://github.com/HIM049/BADownloaderUI>
- 范围：元数据写入修复、隐藏作者 UID、收藏夹歌单、音乐库工具

## 1. 背景

BADownloaderUI 已从 SyncPlayer 的 `badownloader-src` 迁出，作为独立项目继续开发，后续以接口形式接入 SyncPlayer。当前版本为 `4.9.0`，配置版本为 `2`。

现有下载流程存在以下问题：

1. B站 FLAC 流可能是 MP4 容器，按扩展名写入 Vorbis Comment 会损坏文件。
2. 跳过已存在文件时使用 `标题 + 格式` 判断，与实际文件名模板不一致，可能重复下载。
3. `os.Rename` 跨盘移动会失败。
4. 多作者列表可能重复，且没有隐藏的作者 UID / 分工信息。
5. 收藏夹下载没有独立目录，也没有可更新的 JSON / M3U 歌单。
6. 生产库中的两个 Python 脚本需要内置到应用中。

本设计覆盖上述问题，并明确收藏夹歌单的生命周期。

## 2. 目标与非目标

### 2.1 目标

- 修复 FLAC / MP4 / MP3 元数据写入问题。
- 写入 BV 号与 BVID 标签。
- 写入隐藏的 UP 主 UID、作者 UID 列表、作者分工列表。
- 统一输出路径计算，正确跳过已存在文件。
- 支持跨盘移动文件。
- 每个收藏夹使用独立目录，并生成 `playlist.json` 与 `playlist.m3u`。
- 歌单按收藏时间排序，每个分 P 独立序数。
- 用户主动触发时，一键同步收藏夹：新增、用户移除、换源、失效保留。
- 失效稿件保留序数和文件，只提醒并打标记。
- 内置 M3U 生成与重复标题清理工具。

### 2.2 非目标

- 不升级 Wails 版本。
- 不提交前端 lockfile。
- 不增加 CI 的 gofmt 检查。
- 不为 AUID 音频写入作者 UID。
- 不自动迁移或重命名生产库中的旧文件。
- 不修改 B站收藏夹本身，只读 B站接口。
- 不做后台定时同步或启动时自动同步。
- 不做 `.trash` 的自动恢复 UI。

## 3. 术语

- **收藏夹媒体**：B站收藏夹中的一个视频或音频条目。
- **分 P**：一个视频条目下的一个 `cid`，对应一个可播放音频。
- **条目**：本地歌单中的一个可播放项，等于一个分 P 或一个 AUID 音频。
- **序数**：条目在歌单中的稳定编号，写入 `order` 和文件名模板的 `{{.ID}}`。
- **换源**：同一收藏夹媒体的 BVID 变化，或同一分 P 的 CID 变化。
- **失效**：B站接口确认稿件不可访问，例如下架、删除、404。
- **未知**：网络或接口异常，无法判断稿件是否可用。

## 4. 数据模型

### 4.1 VideoInformation

在现有字段基础上增加：

```go
type VideoInformation struct {
    // 现有字段保持不变
    Bvid      string `json:"bvid"`
    Cid       int    `json:"cid"`
    Title     string `json:"title"`
    PageTitle string `json:"page_title"`
    Format    string `json:"format"`
    PartId    int    `json:"part_id"`
    IsAudio   bool   `json:"is_audio"`
    Delete    bool   `json:"delete"`
    Audio     AudioInformation
    Meta      MetaInformation

    // 收藏夹来源
    FavID     int    `json:"fav_id,omitempty"`
    FavTitle  string `json:"fav_title,omitempty"`
    FavTime   int64  `json:"fav_time,omitempty"`
    FavOrder  int    `json:"fav_order,omitempty"`
    MediaID   int    `json:"media_id,omitempty"`
    MediaType string `json:"media_type,omitempty"` // video / audio

    // 状态
    Status      string `json:"status,omitempty"` // active / unavailable / unknown / excluded
    TagsWarning string `json:"tags_warning,omitempty"`
}
```

`FavOrder` 对收藏夹条目从 1 开始，每个分 P 独立。非收藏夹条目保持现有列表下标行为，不改变既有输出。

### 4.2 MetaInformation

```go
type MetaInformation struct {
    SongName    string   `json:"song_name"`
    Cover       string   `json:"cover"`
    Author      string   `json:"author"`
    Authors     []string `json:"authors"`
    AuthorMids  []int    `json:"author_mids,omitempty"`
    AuthorRoles []string `json:"author_roles,omitempty"`
    UpMid       int      `json:"up_mid,omitempty"`
    Desc        string   `json:"desc"`
    Tags        []string `json:"tags"`
    TagsWarning string   `json:"tags_warning,omitempty"`
    Lyrics_path string   `json:"lyrics_path"`
}
```

- `Authors` 包含 UP 主和所有合作者。
- `AuthorMids` 与 `AuthorRoles` 只包含有 MID 的作者，二者等长，并与 `Authors` 中的已知 MID 作者顺序一致。
- 无 MID 的合作者只出现在 `Authors`，不进入 UID 标签。
- `Author` 继续保存 UP 主名称，兼容旧逻辑。

### 4.3 Playlist

```go
type Playlist struct {
    SchemaVersion int             `json:"schema_version"`
    Source        PlaylistSource  `json:"source"`
    UpdatedAt     string          `json:"updated_at"`
    NextOrder     int             `json:"next_order"`
    Entries       []PlaylistEntry `json:"entries"`
}

type PlaylistSource struct {
    Type  string `json:"type"` // bilibili_fav
    FID   int    `json:"fid"`
    Title string `json:"title"`
    Mid   int    `json:"mid,omitempty"`
}

type PlaylistEntry struct {
    Order              int    `json:"order"`
    MediaID            int    `json:"media_id"`
    MediaType          string `json:"media_type"` // video / audio
    Bvid               string `json:"bvid,omitempty"`
    Auid               string `json:"auid,omitempty"`
    Cid                int    `json:"cid"`
    PartID             int    `json:"part_id"`
    Title              string `json:"title"`
    PageTitle          string `json:"page_title,omitempty"`
    Artist             string `json:"artist,omitempty"`
    FavTime            int64  `json:"fav_time"`
    File               string `json:"file"`
    InFavorite         bool   `json:"in_favorite"`
    Available          bool   `json:"available"`
    SourceUpdateFailed bool   `json:"source_update_failed,omitempty"`
    Excluded           bool   `json:"excluded,omitempty"`
}
```

- `File` 是相对歌单目录的路径，统一使用 `/`。
- `NextOrder` 单调递增，删除条目不回退。
- `Excluded` 用于记录用户在本地点单中手动删除的条目，更新时不自动加回。

### 4.4 Config

新增：

```go
type Config struct {
    // 现有字段保持不变
    PlaylistConfig PlaylistConfig `json:"playlist_config"`
}

type PlaylistConfig struct {
    UpdateEnabled bool `json:"update_enabled"`
}
```

- `CONFIG_VERSION` 从 `2` 升到 `3`。
- `UpdateEnabled` 默认 `true`。
- 旧配置缺少该字段时按 `true` 迁移。

## 5. 元数据与标签

### 5.1 作者列表构建

新增统一函数：

```go
func buildAuthors(upName string, upMid int, staff []bilibili.StaffInfo) (
    names []string,
    mids []int,
    roles []string,
)
```

规则：

1. UP 主固定第一，角色为 `UP主`。
2. 合作者按 B站 `staff` 顺序追加。
3. 跳过空名称。
4. 跳过与 UP 主相同 MID 的 staff。
5. 有 MID 的作者按 MID 去重；无 MID 的作者按名称去重。
6. `staff.Title` 去除首尾空白后为空时，角色写 `合作者`。
7. `names` 包含所有作者；`mids` / `roles` 只包含有 MID 的作者，并保持等长。
8. 多 P 视频的每个分 P 共用同一组作者信息。
9. AUID 音频没有 MID，`UpMid=0`，不写作者 UID / 分工标签。

### 5.2 隐藏 UID / 分工标签

扁平标签：

```text
BILIBILI_UP_MID=12345
BILIBILI_AUTHOR_MIDS=12345,67890
BILIBILI_AUTHOR_ROLES=UP主,作词
```

容器映射：

| 容器 | 写入方式 |
|---|---|
| 原生 FLAC | Vorbis Comment |
| MP3 | ID3v2 TXXX |
| MP4 / M4A | `go-mp4tag` 的 `Custom` |

已知限制：`go-mp4tag` 会把自定义标签的值转成大写。数字和中文不受影响，英文角色会变成大写；SyncPlayer 侧做大小写归一化。该限制接受，不为它更换标签库。

### 5.3 BV 号与 BVID

- 原生 FLAC 同时写 `BVID` 与 `BV号`。
- MP3 同时写 TXXX `BVID` 与 `BV号`。
- MP4 把 `BV号: BV...` 和 `BVID: BV...` 追加到注释，避免 `go-mp4tag` 把 BV 号转成大写。
- AUID 音频不写 BV 号。
- BV 号大小写敏感，任何路径都不得调用 `.upper()` 或类似转换。

### 5.4 容器识别与 FLAC 修复

`tagwriter.WriteAuto` 继续按文件头识别：

- `fLaC` → 原生 FLAC。
- 第 4–8 字节为 `ftyp` → MP4 容器，包括 B站 FLAC-in-MP4。
- `ID3` 或 `0xFF 0xEx` → MP3。

FLAC 写入要求：

- 重建且只保留一个 Vorbis Comment 块。
- 保留未被管理的已有字段。
- 指定新封面时替换旧封面。
- 使用临时文件 + 原子替换，避免写入中断损坏文件。

### 5.5 手动编辑器

列表编辑页的元数据编辑面板增加：

- 曲名
- 作者列表（每行一个）
- 简介
- 标签（每行一个）
- BV 号（仅视频显示）

规则：

- 修改作者列表后，清空 `AuthorMids`、`AuthorRoles`、`UpMid`，并提示“手动修改作者后，隐藏 UID / 分工标签将不再写入”。
- AUID 音频隐藏 BV 号输入框，写入标签时也忽略 BV 号。
- 保存后写回视频列表 JSON。

### 5.6 标签接口失败

`bilibili.GetVideoTags` 失败时：

- 不阻止添加到列表。
- 在 `VideoInformation.TagsWarning` 写入错误摘要。
- 列表编辑页显示警告标记。
- 下载时仍写入其他元数据。

## 6. 下载输出

### 6.1 统一路径计算

新增：

```go
func RenderOutputPath(cfg *Config, v *VideoInformation, index int, finalFormat string) (string, error)
```

职责：

- 组装 `FileName`。
- 收藏夹条目 `ID = v.FavOrder`；非收藏夹条目沿用现有 0 基列表下标。
- `Format` 使用最终格式，M4A 转 MP3 时使用 `.mp3`。
- 执行文件名模板。
- 拼接输出目录。
- 创建目标父目录。
- 校验结果仍在输出目录内，拒绝模板中的 `..` 逃逸。

以下位置必须复用同一函数：

- 跳过已存在判断。
- 输出文件。
- 歌单中的 `file` 字段。

### 6.2 跳过已存在文件

- 下载前先计算最终路径。
- 文件存在则跳过下载，但仍保留在歌单中。
- 换源条目强制重新下载，不受跳过规则影响。

### 6.3 跨盘移动

新增 `moveFile(src, dst)`：

1. 先尝试 `os.Rename`。
2. 失败时创建目标目录，复制文件内容与权限。
3. 复制完成后删除源文件。
4. 复制失败时删除未完成的目标文件。

### 6.4 收藏夹独立目录

收藏夹来源的条目输出到：

```text
<download_path>/<收藏夹名>_<fid>/
```

规则：

- 收藏夹名使用 `CheckFileName` 清理 Windows 非法字符。
- 标题为空时使用 `收藏夹`。
- 已存在匹配 `*_<fid>` 且包含 `playlist.json` 的目录时复用，避免收藏夹改名后创建新目录。
- 非收藏夹来源继续输出到 `download_path` 根目录。
- 旧文件不自动迁移、不自动改名。

### 6.5 下载结束生成歌单

`ListDownload` 在 `wg.Wait()` 之后：

1. 按 `FavID` 分组。
2. 每组生成 `playlist.json` 与 `playlist.m3u`。
3. 使用原子写入。
4. 歌单写入失败不回滚已下载文件，记录日志并向界面发送错误事件。

## 7. 收藏夹歌单生命周期

### 7.1 目录与文件

每个收藏夹目录固定包含：

```text
playlist.json
playlist.m3u
```

`playlist.json` 是应用的状态源；`playlist.m3u` 是播放器用的扁平列表。

### 7.2 JSON 示例

```json
{
  "schema_version": 1,
  "source": {
    "type": "bilibili_fav",
    "fid": 123456,
    "title": "日系"
  },
  "updated_at": "2026-12-08T12:00:00+08:00",
  "next_order": 8,
  "entries": [
    {
      "order": 1,
      "media_id": 1001,
      "media_type": "video",
      "bvid": "BV1xx411c7mD",
      "cid": 111,
      "part_id": 1,
      "title": "夜明け",
      "page_title": "P1",
      "artist": "UP",
      "fav_time": 1767225600,
      "file": "001_ 夜明け「(P1)」.flac",
      "in_favorite": true,
      "available": true
    }
  ]
}
```

### 7.3 M3U 格式

```text
#EXTM3U
#EXTENC: UTF-8

#EXTINF:0,1_夜明け (P1)
001_ 夜明け「(P1)」.flac
#EXTINF:0,2_夜明け (P2) [失效]
002_ 夜明け「(P2)」.flac
```

规则：

- 按 `order` 升序输出。
- 使用相对路径，统一 `/`。
- `available=false` 的条目标题追加 ` [失效]`，文件路径保留。
- `unknown` 的条目标题追加 ` [待确认]`。
- `excluded` 的条目不写入 M3U。

### 7.4 序数规则

1. 一个条目 = 一个分 P 或一个 AUID 音频。
2. 每个分 P 独立序数，不共用。
3. 首次导入按 `(fav_time, media_id, part_id)` 升序编号，从 1 开始。
4. 同一收藏夹媒体的多个分 P 共享 `fav_time`，按分 P 顺序连续编号。
5. 更新时已有条目保留 `order`。
6. 新条目使用 `next_order`，然后递增。
7. 删除条目留下空号，不重排。
8. 失效条目保留 `order`。
9. `next_order` 只增不减；加载时取 `max(next_order, max(order)+1)`。
10. 只对实际加入列表的分 P 编号；未加入的分 P 不占号。

示例：

```text
1  BV1A-P1
2  BV1A-P2
3  BV1B-P1
4  BV1C-P1
5  BV1C-P2
next_order = 6
```

BV1C 新增 P3：

```text
6  BV1C-P3
next_order = 7
```

BV1B 被用户移除：

```text
1, 2, 4, 5, 6
next_order = 7
```

空号 `3` 保留，后续新条目从 `7` 开始。

### 7.5 首次导入

`AddCollection` 需要：

1. 在 `FavList.Data.Medias` 增加 `FavTime int64`，解析 `fav_time`。
2. 为每个媒体记录 `MediaID`（视频为 avid，音频为 auid）和 `MediaType`。
3. 按请求页数拉取收藏夹；`count=0` 时拉取全部。
4. 对实际加入的条目，按 `(fav_time, media_id, part_id)` 升序分配 `FavOrder`。
5. `fav_time` 为 0 时排在已知时间之后，并保持接口顺序。
6. 每个收藏夹的序数独立，从 1 开始。

部分下载的取舍：

- 只对本次实际加入的条目编号。
- 如果用户以后补下更旧的歌，补下的条目会取新的 `next_order`，排在末尾。
- 如需严格按 `fav_time` 重排，使用单独的“重排序号”工具，不在本设计范围内。

### 7.6 更新入口与开关

设置页新增“启用歌单更新”，默认开启。

添加收藏夹时：

1. 查询收藏夹信息。
2. 在 `download_path` 下按 `fid` 查找已有 `playlist.json`。
3. 没有已有歌单：正常添加，下载时生成歌单。
4. 有已有歌单且开关开启：弹出“更新已有歌单”窗口，显示差异摘要。
5. 有已有歌单且开关关闭：提示“更新功能已关闭”，不重复追加。

差异摘要：

```text
新增 N 首
用户移除 M 首
换源 K 首
失效 J 首（保留）
未知 U 首（保留）
```

窗口操作：

- `一键更新`：执行同步。
- `取消`：不做任何修改。

开关开启时，列表编辑页额外提供“更新收藏夹歌单”按钮，作为已有列表的便捷入口；仍然只在用户点击时执行。

### 7.7 更新算法

输入：

- 当前视频列表。
- 已有 `playlist.json`。
- B站收藏夹当前媒体与分 P。
- 当前登录 Cookie（可选）。

步骤：

1. 建立已有条目索引：
   - `(media_type, media_id, cid)`
   - `(media_type, media_id, part_id)`
2. 拉取收藏夹全部分页。
3. 对每个收藏夹媒体获取分 P 信息。
4. 按以下顺序匹配：
   - 精确 `(media_id, cid)`：已有条目，更新元数据，保留 `order`。
   - 同 `(media_id, part_id)` 但 `cid` 不同：换源，保留 `order`，重新下载。
   - 同 `media_id` 但新 `part_id`：新增分 P，取 `next_order`。
   - 新 `media_id`：新增媒体，所有分 P 依次取 `next_order`。
5. 处理未匹配的已有条目：
   - 媒体仍在收藏夹但详情或分 P 获取失败、分 P 消失：按失效或换源处理，保留条目，`available=false`，`in_favorite=true`。
   - 媒体不在收藏夹：
     - 视频仍可访问：用户主动移除，删除条目，文件移到 `.trash`。
     - 视频不可访问：失效，保留条目，`available=false`，`in_favorite=false`。
     - 网络失败：未知，保留条目，`status=unknown`，不删除。
   - 用户在本地点单手动删除的条目：设置 `excluded=true`，更新时不自动加回；用户恢复时清除该标记。
6. 新增条目加入视频列表并立即下载。
7. 换源条目重新下载并覆盖。
8. 删除条目从视频列表和歌单移除。
9. 更新 `next_order`、`updated_at`。
10. 原子重写 `playlist.json` 与 `playlist.m3u`。

安全规则：

- 只有确认视频仍可访问、且不在收藏夹时，才执行删除。
- 无法确认时一律保留。
- 失效和未知条目不改变 `order`，不删除文件。

### 7.8 用户移除与 `.trash`

用户主动从 B站收藏夹移除、且视频仍可访问：

1. 从 `VideoList.List` 删除。
2. 从 `playlist.json` 删除。
3. 从 `playlist.m3u` 删除。
4. 文件移动到 `<收藏夹目录>/.trash/`。
5. `.trash` 中的文件不写入 M3U。
6. 文件名冲突时追加 ` (1)`、` (2)`。
7. `next_order` 不回退。

重新添加同一首歌时按新条目处理，取新 `order`；`.trash` 中的旧文件可手动恢复。

### 7.9 换源

判定：

- 同一 `media_id` 的 BVID 变化。
- 同一分 P 的 CID 变化。

处理：

1. 保留 `order`。
2. 重新获取音频流、转码、写标签。
3. 新文件输出成功后，更新 `file`。
4. 如果新文件名与旧文件名不同，旧文件移到 `.trash`。
5. 下载或标签写入失败时保留旧文件，设置 `source_update_failed=true`，提醒用户。

### 7.10 失效与未知

失效：

- `available=false`
- 保留 `order`、`file`、标题、作者。
- 列表和 M3U 显示 `[失效]`。
- 不删除文件。

未知：

- `status=unknown`
- 保留全部字段。
- 列表和 M3U 显示 `[待确认]`。
- 下次用户主动更新时重新判断。

### 7.11 失败处理

- 收藏夹分页失败：中止更新，不改动歌单。
- 单个媒体详情失败：按未知处理，不删除。
- 新增下载失败：条目保留，文件路径保留，下次下载重试。
- 换源失败：保留旧文件，标记 `source_update_failed`。
- 歌单写入失败：下载结果不回滚，提示错误；下次下载或更新重写。

## 8. 音乐库工具

新增独立页面“音乐库工具”，入口放在主页。所有工具先预览，用户确认后执行。

### 8.1 生成 M3U

输入：目录路径。

规则：

1. 只扫描第一层文件。
2. 扩展名：`.mp3`、`.flac`、`.wav`、`.ogg`、`.aac`、`.m4a`、`.wma`。
3. 文件名格式：`^(\d+)_\s*(.+?)「\((.*?)\)」$`。
4. 按数字 ID 升序，ID 相同按文件名排序。
5. 输出 `playlist_<目录名>.m3u`。
6. 格式：

```text
#EXTM3U
#EXTENC: UTF-8

#EXTINF:0,<ID>_<标题> (<分集标题>)
<文件名>
```

7. 不符合格式的文件跳过并计入警告。
8. 原子写入，UTF-8。

### 8.2 清理重复标题

输入：目录路径。

识别：

1. 标准格式：`^(\d+_\s*)(.+?)「\((.*?)\)」$`。
2. 无序号格式：`^(.+?)「\((.*?)\)」$`。
3. 标题与分集标题完全相同。
4. 去除所有空白后相同。
5. 标题包含分集标题，或分集标题包含标题。

预览结果：

```text
旧文件名
新文件名
原因
目标是否已存在
```

执行：

1. 目标已存在时跳过。
2. 使用 `os.Rename`。
3. 失败时记录错误，不中断其他文件。
4. 不自动执行，必须用户确认。

### 8.3 UI

- 目录选择使用 Wails 的目录选择对话框。
- 生成 M3U：显示将写入的文件名和条目数量。
- 清理重复标题：显示预览表，确认后执行。
- 结果以成功 / 跳过 / 失败分组显示。

## 9. UI 变更

### 9.1 设置页

- 新增“启用歌单更新”开关。
- 放在“文件与路径”或独立“歌单”分组。

### 9.2 添加收藏夹

- 检测已有歌单。
- 开关开启时显示更新差异窗口。
- 开关关闭时提示，不重复追加。

### 9.3 列表编辑页

- 显示收藏夹来源和 `order`。
- 显示状态徽标：`新增`、`换源`、`失效`、`待确认`、`换源失败`、`已排除`。
- 元数据编辑面板增加作者列表、简介、标签、BV 号。
- 增加“更新收藏夹歌单”按钮。

### 9.4 音乐库工具页

- 生成 M3U。
- 清理重复标题。
- 预览、确认、结果展示。

## 10. 错误处理

- 所有用户可见错误使用中文摘要，详细错误写入日志。
- 不把 SESSDATA、Bili_jct、cookie 写入日志或歌单。
- 歌单路径使用相对路径，避免泄露用户绝对路径。
- 模板路径逃逸时拒绝输出并提示。
- 网络失败不触发删除。

## 11. 测试

### 11.1 单元测试

- `buildAuthors`：
  - UP 主第一。
  - 重复 MID 去重。
  - 重复 UP 主跳过。
  - 空分工写 `合作者`。
  - 无 MID 合作者只保留名称。
- `RenderOutputPath`：
  - 模板变量。
  - M4A 转 MP3 后的最终路径。
  - 收藏夹 `FavOrder`。
  - 跳过已存在文件。
  - 拒绝 `..` 逃逸。
- `moveFile`：
  - 同盘重命名。
  - 模拟重命名失败后的复制 + 删除。
- 歌单序数：
  - 首次导入按 `fav_time` 升序。
  - 每个分 P 独立序数。
  - 新增分 P 取 `next_order`。
  - 删除留空号。
  - 失效保留序数。
  - `next_order` 只增不减。
- 歌单合并：
  - 新增。
  - 用户移除。
  - 换源。
  - 失效。
  - 未知。
  - 分 P 消失。
- M3U：
  - 排序。
  - 相对路径。
  - 失效标记。
  - 排除条目不写入。
- 标签写入：
  - 原生 FLAC。
  - FLAC-in-MP4。
  - MP3。
  - 隐藏 UID / 分工。
  - BVID / BV号。
  - AUID 不写 BV。
- 音乐库工具：
  - M3U 生成。
  - 重复标题预览。
  - 目标已存在跳过。

### 11.2 集成测试

- 使用 fixture JSON 测试 `fav_time` 解析和序数分配，不请求真实 B站。
- 使用 `t.TempDir()` 构造收藏夹目录，测试歌单生成与更新。
- 使用临时目录测试 `.trash` 移动。
- 使用临时目录测试音乐库工具。

### 11.3 手动验收

1. 添加一个多 P 收藏夹，确认每个分 P 独立序数。
2. 下载后检查目录、`playlist.json`、`playlist.m3u`。
3. 模拟新增分 P、用户移除、换源、失效，确认更新行为。
4. 关闭更新开关，确认更新入口不可用且不重复追加。
5. 用 ffprobe 检查 FLAC / MP3 / MP4 标签。
6. 跨盘输出到另一个盘，确认文件移动成功。
7. 运行音乐库工具，确认预览与执行结果。

### 11.4 生产目录约束

`G:\Music\bedbili` 对 Codex 和自动化测试只读。所有自动化测试必须使用 `t.TempDir()`，不得写入该目录。应用本身在用户主动选择该目录时可以写入，但这不属于自动化测试范围。

## 12. 兼容性与迁移

- 旧 `VideoList` JSON 缺少新字段时按零值加载，不影响旧列表。
- 旧 `config.json` 通过 `CONFIG_VERSION=3` 迁移，`UpdateEnabled` 默认 `true`。
- 旧下载文件不自动重命名、不自动移动。
- 收藏夹目录按 `fid` 复用，收藏夹改名不会创建新目录。
- 删除 `SingleChangeTag`、`SingleOutputFile` 和 `Cache/single` 初始化；确认无调用后删除。
- 新增 Wails 方法后重新生成 `frontend/wailsjs` 绑定。
- 不升级 Wails，不修改前端依赖锁文件。

## 13. 验收清单

- [ ] 原生 FLAC 与 FLAC-in-MP4 标签可读，文件未损坏。
- [ ] MP3 标签与注释正确。
- [ ] 多作者去重，UP 主第一。
- [ ] 隐藏 UID / 分工标签写入正确。
- [ ] BVID / BV号 写入正确，AUID 不写 BV。
- [ ] 跳过已存在文件使用最终路径。
- [ ] 跨盘移动成功。
- [ ] 收藏夹独立目录与两份歌单生成。
- [ ] 每个分 P 独立序数，删除留空号。
- [ ] 更新窗口显示差异，新增 / 移除 / 换源 / 失效处理正确。
- [ ] 失效条目保留序数和文件。
- [ ] 用户移除文件进入 `.trash`。
- [ ] 更新开关关闭时不重复追加。
- [ ] 音乐库工具预览与执行正确。
- [ ] `go build ./...`、`go vet ./...`、`go test -count=1 ./...`、`npm run build`、`wails build` 通过。
- [ ] 自动化测试未写入 `G:\Music\bedbili`。

## 14. 已确认决策

1. 多 P 视频的每个分 P 独立序数，不共用。
2. 序数按收藏时间升序，越旧越小，越新越大。
3. 更新只由用户主动触发，不做后台轮询。
4. 用户主动移除的歌曲移到 `.trash`，不永久删除。
5. 非用户操作导致的失效保留条目、序数和文件，只提醒并标记。
6. 更新开关默认开启，关闭后不显示更新入口。
7. 更新时新增歌曲立即下载，换源重新下载，用户移除从歌单删除。
8. 不自动迁移旧文件，不自动重命名旧文件。
