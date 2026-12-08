package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"bili-audio-downloader/bilibili"
	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

type favoriteUpdatePlan struct {
	cfg          *Config
	listPath     string
	favID        int
	favTitle     string
	playlistPath string
	existing     *Playlist
	merged       *Playlist
	diff         PlaylistDiff
	snapshot     *FavoriteSnapshot
	videoList    *VideoList
}

func findPlaylistForFavorite(cfg *Config, favID int) (*Playlist, string, error) {
	entries, err := os.ReadDir(cfg.FileConfig.DownloadPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, "", nil
		}
		return nil, "", err
	}
	suffix := "_" + strconv.Itoa(favID)
	bestPath := ""
	var bestMod time.Time
	for _, entry := range entries {
		if !entry.IsDir() || !strings.HasSuffix(entry.Name(), suffix) {
			continue
		}
		path := filepath.Join(cfg.FileConfig.DownloadPath, entry.Name(), "playlist.json")
		if !IsFileExists(path) {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		if bestPath == "" || info.ModTime().After(bestMod) {
			bestPath = path
			bestMod = info.ModTime()
		}
	}
	if bestPath == "" {
		return nil, "", nil
	}
	playlist, err := LoadPlaylist(bestPath)
	if err != nil {
		return nil, "", err
	}
	if playlist.Source.Type == "" {
		playlist.Source.Type = "bilibili_fav"
	}
	if playlist.Source.FID == 0 {
		playlist.Source.FID = favID
	}
	if strings.TrimSpace(playlist.Source.Title) == "" {
		dirName := filepath.Base(filepath.Dir(bestPath))
		playlist.Source.Title = strings.TrimSuffix(dirName, suffix)
	}
	return playlist, bestPath, nil
}

func resolveFavoriteTitle(cfg *Config, videoList *VideoList, favID int, sessdata string) (string, error) {
	if playlist, _, err := findPlaylistForFavorite(cfg, favID); err != nil {
		return "", err
	} else if playlist != nil && strings.TrimSpace(playlist.Source.Title) != "" {
		return playlist.Source.Title, nil
	}
	if videoList != nil {
		for _, video := range videoList.List {
			if video.FavID == favID && strings.TrimSpace(video.FavTitle) != "" {
				return video.FavTitle, nil
			}
		}
	}
	fav, err := bilibili.GetFavListObj(strconv.Itoa(favID), sessdata, 1, 1)
	if err != nil {
		return "", err
	}
	if title := strings.TrimSpace(fav.Data.Info.Title); title != "" {
		return title, nil
	}
	return "收藏夹", nil
}

func buildRemovedStates(
	existing *Playlist,
	current []FavoriteEntry,
	media map[string]FavoriteMediaStatus,
	check func(PlaylistEntry) RemovedState,
) map[string]RemovedState {
	removed := make(map[string]RemovedState)
	if existing == nil {
		return removed
	}

	exact := make(map[string]bool, len(current))
	parts := make(map[string]bool, len(current))
	for _, item := range current {
		exact[mediaKey(item.MediaType, item.MediaID, item.Cid)] = true
		parts[partKey(item.MediaType, item.MediaID, item.PartID)] = true
	}

	for _, entry := range existing.Entries {
		if entry.Excluded {
			continue
		}
		if exact[mediaKey(entry.MediaType, entry.MediaID, entry.Cid)] {
			continue
		}
		if parts[partKey(entry.MediaType, entry.MediaID, entry.PartID)] {
			continue
		}

		key := mediaKey(entry.MediaType, entry.MediaID, entry.Cid)
		state, ok := media[favoriteMediaKey(entry.MediaType, entry.MediaID)]
		if ok {
			switch {
			case !state.DetailOK && state.Status == "unknown":
				removed[key] = RemovedState{Unknown: true}
			default:
				removed[key] = RemovedState{Available: false}
			}
			continue
		}
		if check != nil {
			removed[key] = check(entry)
		} else {
			removed[key] = RemovedState{Unknown: true}
		}
	}
	return removed
}

func checkMediaAvailability(sessdata string, entry PlaylistEntry) RemovedState {
	if entry.MediaType == "audio" {
		auid := entry.Auid
		if auid == "" && entry.MediaID > 0 {
			auid = strconv.Itoa(entry.MediaID)
		}
		if auid == "" {
			return RemovedState{Unknown: true}
		}
		audio := new(bilibili.Audio)
		if err := audio.Query(auid); err != nil {
			if classifyFavoriteError(err) == "unavailable" {
				return RemovedState{Available: false}
			}
			return RemovedState{Unknown: true}
		}
		if strings.TrimSpace(audio.Meta.Title) == "" {
			return RemovedState{Available: false}
		}
		return RemovedState{Available: true}
	}

	if strings.TrimSpace(entry.Bvid) == "" {
		return RemovedState{Unknown: true}
	}
	video := new(bilibili.Video)
	if err := video.Query(sessdata, entry.Bvid); err != nil {
		if classifyFavoriteError(err) == "unavailable" {
			return RemovedState{Available: false}
		}
		return RemovedState{Unknown: true}
	}
	if strings.TrimSpace(video.Meta.Title) == "" || len(video.Videos) == 0 {
		return RemovedState{Available: false}
	}
	return RemovedState{Available: true}
}

func (a *App) prepareFavoriteUpdate(cfg *Config, listPath, fid string) (*favoriteUpdatePlan, error) {
	favID, err := strconv.Atoi(fid)
	if err != nil {
		return nil, fmt.Errorf("收藏夹 ID 无效: %w", err)
	}
	videoList := new(VideoList)
	if listPath != "" {
		if err := videoList.Get(listPath); err != nil && !os.IsNotExist(err) {
			return nil, err
		}
	}

	sessdata := ""
	if cfg.Account.UseAccount && cfg.Account.IsLogin {
		sessdata = cfg.Account.SESSDATA
	}

	existing, playlistPath, err := findPlaylistForFavorite(cfg, favID)
	if err != nil {
		return nil, err
	}
	favTitle, err := resolveFavoriteTitle(cfg, videoList, favID, sessdata)
	if err != nil {
		return nil, err
	}
	if playlistPath == "" {
		playlistPath = playlistPathFor(cfg, favTitle, favID)
	}
	if existing == nil {
		entries := make([]VideoInformation, 0)
		for _, video := range videoList.List {
			if video.FavID == favID {
				entries = append(entries, video)
			}
		}
		if len(entries) > 0 {
			built, err := BuildPlaylist(favID, favTitle, entries, cfg)
			if err != nil {
				return nil, err
			}
			existing = built
			playlistPath = playlistPathFor(cfg, favTitle, favID)
			applyPlaylistOrders(videoList, built, favID)
		}
	}

	snapshot, err := FetchFavoriteSnapshot(sessdata, fid)
	if err != nil {
		return nil, err
	}
	removed := buildRemovedStates(existing, snapshot.Entries, snapshot.Media, func(entry PlaylistEntry) RemovedState {
		return checkMediaAvailability(sessdata, entry)
	})
	diff, merged := MergePlaylist(existing, snapshot.Entries, removed)
	merged.Source = PlaylistSource{
		Type:  "bilibili_fav",
		FID:   favID,
		Title: favTitle,
	}

	return &favoriteUpdatePlan{
		cfg:          cfg,
		listPath:     listPath,
		favID:        favID,
		favTitle:     favTitle,
		playlistPath: playlistPath,
		existing:     existing,
		merged:       merged,
		diff:         diff,
		snapshot:     snapshot,
		videoList:    videoList,
	}, nil
}

// PreviewFavoriteUpdate 只读预览收藏夹变化，不修改任何文件。
func (a *App) PreviewFavoriteUpdate(listPath, fid string) (PlaylistDiff, error) {
	cfg := new(Config)
	if err := cfg.Get(); err != nil {
		return PlaylistDiff{}, err
	}
	favID, err := strconv.Atoi(fid)
	if err != nil {
		return PlaylistDiff{}, fmt.Errorf("收藏夹 ID 无效: %w", err)
	}
	existing, _, err := findPlaylistForFavorite(cfg, favID)
	if err != nil {
		return PlaylistDiff{}, err
	}
	if existing == nil {
		videoList := new(VideoList)
		if err := videoList.Get(listPath); err != nil && !os.IsNotExist(err) {
			return PlaylistDiff{}, err
		}
		found := false
		for _, video := range videoList.List {
			if video.FavID == favID {
				found = true
				break
			}
		}
		if !found {
			return PlaylistDiff{Exists: false}, nil
		}
	}
	plan, err := a.prepareFavoriteUpdate(cfg, listPath, fid)
	if err != nil {
		return PlaylistDiff{}, err
	}
	return plan.diff, nil
}

func updateDownloadOption() DownloadOption {
	return DownloadOption{
		SongName:    true,
		SongCover:   true,
		SongAuthor:  true,
		MultiAuthor: true,
		SongDesc:    true,
		SongTags:    true,
		SongBvid:    true,
	}
}

func songNameForVideo(video *bilibili.Video, part bilibili.Videos, multiPart bool) string {
	title := video.Meta.Title
	if multiPart {
		title = part.Part
	}
	songName, err := ExtractTitle(title)
	if err != nil {
		songName = CheckFileName(title)
	}
	return songName
}

func videoInfoFromPlaylistEntry(cfg *Config, sessdata string, entry PlaylistEntry, favID int, favTitle string) (*VideoInformation, error) {
	if entry.MediaType == "audio" {
		auid := entry.Auid
		if auid == "" {
			auid = strconv.Itoa(entry.MediaID)
		}
		audio := new(bilibili.Audio)
		if err := audio.Query(auid); err != nil {
			return nil, err
		}
		if strings.TrimSpace(audio.Meta.Title) == "" {
			return nil, errors.New("音频已失效或不存在")
		}
		video := &VideoInformation{
			Bvid:      auid,
			Cid:       entry.MediaID,
			Title:     CheckFileName(audio.Meta.Title),
			PageTitle: CheckFileName(audio.Meta.Title),
			Format:    AudioType.m4a,
			PartId:    1,
			IsAudio:   true,
			FavID:     favID,
			FavTitle:  favTitle,
			FavTime:   entry.FavTime,
			FavOrder:  entry.Order,
			MediaID:   entry.MediaID,
			MediaType: "audio",
			Status:    "active",
		}
		video.Meta.Cover = audio.Meta.Cover
		video.Meta.Author = audio.Up.Author
		video.Meta.SongName = audio.Meta.Title
		video.Meta.Lyrics_path = audio.Meta.Lyric
		if audio.Up.Author != "" {
			video.Meta.Authors = []string{audio.Up.Author}
		}
		return video, nil
	}

	video := new(bilibili.Video)
	if err := video.Query(sessdata, entry.Bvid); err != nil {
		return nil, err
	}
	if strings.TrimSpace(video.Meta.Title) == "" || len(video.Videos) == 0 {
		return nil, errors.New("视频已失效或不存在")
	}

	partIndex := entry.PartID - 1
	if partIndex < 0 || partIndex >= len(video.Videos) {
		partIndex = -1
		for i, part := range video.Videos {
			if part.Cid == entry.Cid {
				partIndex = i
				break
			}
		}
	}
	if partIndex < 0 {
		return nil, errors.New("视频分 P 不存在")
	}
	part := video.Videos[partIndex]

	result := &VideoInformation{
		Bvid:      video.Bvid,
		Cid:       part.Cid,
		Title:     CheckFileName(video.Meta.Title),
		PageTitle: CheckFileName(part.Part),
		Format:    AudioType.m4a,
		PartId:    partIndex + 1,
		FavID:     favID,
		FavTitle:  favTitle,
		FavTime:   entry.FavTime,
		FavOrder:  entry.Order,
		MediaID:   entry.MediaID,
		MediaType: "video",
		Status:    "active",
	}
	result.Meta.Cover = video.Meta.Cover
	result.Meta.Author = video.Up.Name
	result.Meta.Desc = video.Meta.Desc
	result.Meta.Authors, result.Meta.AuthorMids, result.Meta.AuthorRoles = buildAuthors(
		video.Up.Name, video.Up.Mid, video.Up.Staff,
	)
	result.Meta.UpMid = video.Up.Mid
	result.Meta.SongName = songNameForVideo(video, part, len(video.Videos) > 1)
	tags, tagErr := bilibili.GetVideoTags(video.Bvid, sessdata)
	if tagErr == nil {
		result.Meta.Tags = tags
	} else {
		result.TagsWarning = tagErr.Error()
		result.Meta.TagsWarning = tagErr.Error()
	}
	return result, nil
}

func (playlist *Playlist) entryByOrder(order int) *PlaylistEntry {
	for i := range playlist.Entries {
		if playlist.Entries[i].Order == order {
			return &playlist.Entries[i]
		}
	}
	return nil
}

func (playlist *Playlist) removeByOrder(order int) {
	result := playlist.Entries[:0]
	for _, entry := range playlist.Entries {
		if entry.Order != order {
			result = append(result, entry)
		}
	}
	playlist.Entries = result
}

func (playlist *Playlist) markSourceUpdateFailed(order int) {
	if entry := playlist.entryByOrder(order); entry != nil {
		entry.SourceUpdateFailed = true
	}
}

func (playlist *Playlist) refreshEntryFromVideo(cfg *Config, order int, video *VideoInformation) error {
	entry := playlist.entryByOrder(order)
	if entry == nil {
		return fmt.Errorf("歌单中找不到序数 %d", order)
	}
	updated, err := entryFromVideo(cfg, *video)
	if err != nil {
		return err
	}
	updated.Order = order
	*entry = updated
	return nil
}

func videoMatchesPlaylistEntry(video VideoInformation, entry PlaylistEntry) bool {
	if video.MediaID > 0 && entry.MediaID > 0 {
		if video.MediaID != entry.MediaID || video.MediaType != entry.MediaType {
			return false
		}
		if entry.PartID > 0 && video.PartId != entry.PartID {
			return false
		}
		return true
	}
	return video.Bvid == entry.Bvid && video.Cid == entry.Cid
}

func (list *VideoList) removeFavoriteEntry(entry PlaylistEntry) bool {
	result := list.List[:0]
	removed := false
	for _, video := range list.List {
		if videoMatchesPlaylistEntry(video, entry) {
			removed = true
			continue
		}
		result = append(result, video)
	}
	list.List = result
	list.Count = len(result)
	return removed
}

func (list *VideoList) replaceFavoriteEntry(entry PlaylistEntry, video VideoInformation) {
	for i := range list.List {
		if videoMatchesPlaylistEntry(list.List[i], entry) {
			list.List[i] = video
			return
		}
	}
	list.Add(&video)
}

func (list *VideoList) setFavoriteStatus(entry PlaylistEntry) {
	for i := range list.List {
		if videoMatchesPlaylistEntry(list.List[i], entry) {
			list.List[i].Status = entry.Status
			return
		}
	}
}

func (list *VideoList) upsertVideo(video VideoInformation) {
	for i := range list.List {
		if videoMatchesPlaylistEntry(list.List[i], PlaylistEntry{
			MediaID:   video.MediaID,
			MediaType: video.MediaType,
			PartID:    video.PartId,
			Bvid:      video.Bvid,
			Cid:       video.Cid,
		}) {
			list.List[i] = video
			return
		}
	}
	list.Add(&video)
}

func moveToTrash(favoriteDir, relativeFile string) error {
	if strings.TrimSpace(relativeFile) == "" {
		return nil
	}
	root, err := filepath.Abs(favoriteDir)
	if err != nil {
		return err
	}
	source, err := filepath.Abs(filepath.Join(root, filepath.FromSlash(relativeFile)))
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(root, source)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return fmt.Errorf("拒绝移动收藏夹目录之外的文件: %s", relativeFile)
	}
	if !IsFileExists(source) {
		return nil
	}
	trashDir := filepath.Join(root, ".trash")
	if err := os.MkdirAll(trashDir, 0755); err != nil {
		return err
	}
	base := filepath.Base(source)
	dest := filepath.Join(trashDir, base)
	ext := filepath.Ext(base)
	name := strings.TrimSuffix(base, ext)
	for i := 1; IsFileExists(dest); i++ {
		dest = filepath.Join(trashDir, fmt.Sprintf("%s (%d)%s", name, i, ext))
	}
	return moveFile(source, dest)
}

// SyncFavorite 执行收藏夹一键更新。
func (a *App) SyncFavorite(listPath, fid string) (PlaylistUpdateResult, error) {
	cfg := new(Config)
	if err := cfg.Get(); err != nil {
		return PlaylistUpdateResult{}, err
	}
	plan, err := a.prepareFavoriteUpdate(cfg, listPath, fid)
	if err != nil {
		return PlaylistUpdateResult{}, err
	}
	result := PlaylistUpdateResult{Diff: plan.diff, PlaylistPath: plan.playlistPath}
	if err := os.MkdirAll(filepath.Dir(plan.playlistPath), 0755); err != nil {
		return result, err
	}

	sessdata := ""
	if cfg.Account.UseAccount && cfg.Account.IsLogin {
		sessdata = cfg.Account.SESSDATA
	}
	favoriteRoot := filepath.Dir(plan.playlistPath)
	opt := updateDownloadOption()

	for _, entry := range plan.diff.RemovedEntries {
		if err := moveToTrash(favoriteRoot, entry.File); err != nil {
			wails.LogErrorf(a.ctx, "移动已移除歌曲到 .trash 失败：%s", err)
		}
		plan.videoList.removeFavoriteEntry(entry)
	}

	for _, entry := range plan.diff.AddedEntries {
		video, err := videoInfoFromPlaylistEntry(cfg, sessdata, entry, plan.favID, plan.favTitle)
		if err != nil {
			wails.LogErrorf(a.ctx, "获取新增条目信息失败：%s", err)
			plan.merged.removeByOrder(entry.Order)
			result.Failed++
			continue
		}
		if err := a.downloadOne(cfg, opt, video, 0, false); err != nil {
			wails.LogErrorf(a.ctx, "下载新增条目失败：%s", err)
			result.Failed++
		} else {
			result.Downloaded++
		}
		if err := plan.merged.refreshEntryFromVideo(cfg, entry.Order, video); err != nil {
			wails.LogErrorf(a.ctx, "更新歌单条目失败：%s", err)
		}
		plan.videoList.upsertVideo(*video)
	}

	for _, entry := range plan.diff.SourceChangedEntries {
		video, err := videoInfoFromPlaylistEntry(cfg, sessdata, entry, plan.favID, plan.favTitle)
		if err != nil {
			wails.LogErrorf(a.ctx, "获取换源条目信息失败：%s", err)
			plan.merged.markSourceUpdateFailed(entry.Order)
			result.Failed++
			continue
		}
		if err := a.downloadOne(cfg, opt, video, 0, true); err != nil {
			wails.LogErrorf(a.ctx, "换源下载失败：%s", err)
			plan.merged.markSourceUpdateFailed(entry.Order)
			result.Failed++
			continue
		}
		result.Downloaded++
		if err := plan.merged.refreshEntryFromVideo(cfg, entry.Order, video); err != nil {
			wails.LogErrorf(a.ctx, "更新换源条目失败：%s", err)
		} else if entry.File != "" {
			refreshed := plan.merged.entryByOrder(entry.Order)
			if refreshed != nil && refreshed.File != entry.File {
				if err := moveToTrash(favoriteRoot, entry.File); err != nil {
					wails.LogErrorf(a.ctx, "移动旧换源文件到 .trash 失败：%s", err)
				}
			}
		}
		plan.videoList.replaceFavoriteEntry(entry, *video)
	}

	for _, entry := range plan.diff.InvalidEntries {
		plan.videoList.setFavoriteStatus(entry)
	}
	for _, entry := range plan.diff.UnknownEntries {
		plan.videoList.setFavoriteStatus(entry)
	}

	if plan.listPath != "" {
		if err := plan.videoList.Save(plan.listPath); err != nil {
			return result, err
		}
	}
	if err := SavePlaylist(plan.playlistPath, plan.merged); err != nil {
		return result, err
	}
	m3uPath := filepath.Join(filepath.Dir(plan.playlistPath), "playlist.m3u")
	if err := WriteM3U(m3uPath, plan.merged); err != nil {
		return result, err
	}
	return result, nil
}

func mergeVideoListIntoPlaylist(cfg *Config, playlist *Playlist, list *VideoList, indices []int, favID int, favTitle string) error {
	byMedia := make(map[string]int, len(playlist.Entries))
	byPart := make(map[string]int, len(playlist.Entries))
	for i, entry := range playlist.Entries {
		byMedia[mediaKey(entry.MediaType, entry.MediaID, entry.Cid)] = i
		byPart[partKey(entry.MediaType, entry.MediaID, entry.PartID)] = i
	}
	nextOrder := playlist.NextOrder
	if nextOrder <= 0 {
		nextOrder = 1
	}
	for _, index := range indices {
		video := &list.List[index]
		if video.FavID != favID {
			continue
		}
		mediaType := video.MediaType
		if mediaType == "" {
			if video.IsAudio {
				mediaType = "audio"
			} else {
				mediaType = "video"
			}
			video.MediaType = mediaType
		}

		entryIndex := -1
		if idx, ok := byMedia[mediaKey(mediaType, video.MediaID, video.Cid)]; ok {
			entryIndex = idx
		} else if idx, ok := byPart[partKey(mediaType, video.MediaID, video.PartId)]; ok {
			entryIndex = idx
		}

		if entryIndex >= 0 {
			video.FavOrder = playlist.Entries[entryIndex].Order
			updated, err := entryFromVideo(cfg, *video)
			if err != nil {
				return err
			}
			updated.Order = playlist.Entries[entryIndex].Order
			playlist.Entries[entryIndex] = updated
			continue
		}

		video.FavOrder = nextOrder
		updated, err := entryFromVideo(cfg, *video)
		if err != nil {
			return err
		}
		playlist.Entries = append(playlist.Entries, updated)
		byMedia[mediaKey(updated.MediaType, updated.MediaID, updated.Cid)] = len(playlist.Entries) - 1
		byPart[partKey(updated.MediaType, updated.MediaID, updated.PartID)] = len(playlist.Entries) - 1
		nextOrder++
	}
	playlist.NextOrder = nextOrder
	playlist.UpdatedAt = timeNow()
	normalizePlaylist(playlist)
	return nil
}

func applyPlaylistOrders(list *VideoList, playlist *Playlist, favID int) {
	byMedia := make(map[string]int, len(playlist.Entries))
	byPart := make(map[string]int, len(playlist.Entries))
	for _, entry := range playlist.Entries {
		byMedia[mediaKey(entry.MediaType, entry.MediaID, entry.Cid)] = entry.Order
		byPart[partKey(entry.MediaType, entry.MediaID, entry.PartID)] = entry.Order
	}
	for i := range list.List {
		video := &list.List[i]
		if video.FavID != favID {
			continue
		}
		mediaType := video.MediaType
		if mediaType == "" {
			if video.IsAudio {
				mediaType = "audio"
			} else {
				mediaType = "video"
			}
		}
		if order, ok := byMedia[mediaKey(mediaType, video.MediaID, video.Cid)]; ok {
			video.FavOrder = order
			continue
		}
		if order, ok := byPart[partKey(mediaType, video.MediaID, video.PartId)]; ok {
			video.FavOrder = order
		}
	}
}

func timeNow() string {
	return time.Now().Format(time.RFC3339)
}

// ensureFavoritePlaylists 在下载前后生成或刷新收藏夹 JSON / M3U 歌单。
func ensureFavoritePlaylists(cfg *Config, list *VideoList) error {
	groups := make(map[int][]int)
	for i, video := range list.List {
		if video.FavID > 0 {
			groups[video.FavID] = append(groups[video.FavID], i)
		}
	}
	if len(groups) == 0 {
		return nil
	}
	favIDs := make([]int, 0, len(groups))
	for favID := range groups {
		favIDs = append(favIDs, favID)
	}
	sort.Ints(favIDs)

	for _, favID := range favIDs {
		indices := groups[favID]
		favTitle := strings.TrimSpace(list.List[indices[0]].FavTitle)
		if favTitle == "" {
			favTitle = "收藏夹"
		}
		playlist, playlistPath, err := findPlaylistForFavorite(cfg, favID)
		if err != nil {
			return err
		}
		if playlist == nil {
			entries := make([]VideoInformation, 0, len(indices))
			for _, index := range indices {
				entries = append(entries, list.List[index])
			}
			playlist, err = BuildPlaylist(favID, favTitle, entries, cfg)
			if err != nil {
				return err
			}
			playlistPath = playlistPathFor(cfg, favTitle, favID)
		} else {
			playlist.Source.Type = "bilibili_fav"
			playlist.Source.FID = favID
			if strings.TrimSpace(playlist.Source.Title) != "" {
				favTitle = playlist.Source.Title
			} else {
				playlist.Source.Title = favTitle
			}
			if err := mergeVideoListIntoPlaylist(cfg, playlist, list, indices, favID, favTitle); err != nil {
				return err
			}
		}
		applyPlaylistOrders(list, playlist, favID)
		if err := SavePlaylist(playlistPath, playlist); err != nil {
			return err
		}
		m3uPath := filepath.Join(filepath.Dir(playlistPath), "playlist.m3u")
		if err := WriteM3U(m3uPath, playlist); err != nil {
			return err
		}
	}
	return nil
}
