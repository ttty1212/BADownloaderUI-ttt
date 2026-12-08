package main

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const playlistSchemaVersion = 1

type Playlist struct {
	SchemaVersion int             `json:"schema_version"`
	Source        PlaylistSource  `json:"source"`
	UpdatedAt     string          `json:"updated_at"`
	NextOrder     int             `json:"next_order"`
	Entries       []PlaylistEntry `json:"entries"`
}

type PlaylistSource struct {
	Type  string `json:"type"`
	FID   int    `json:"fid"`
	Title string `json:"title"`
	Mid   int    `json:"mid,omitempty"`
}

type PlaylistEntry struct {
	Order              int    `json:"order"`
	MediaID            int    `json:"media_id"`
	MediaType          string `json:"media_type"`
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
	Status             string `json:"status,omitempty"`
	SourceUpdateFailed bool   `json:"source_update_failed,omitempty"`
	Excluded           bool   `json:"excluded,omitempty"`
}

type FavoriteEntry struct {
	MediaID   int
	MediaType string
	Bvid      string
	Auid      string
	Cid       int
	PartID    int
	Title     string
	PageTitle string
	Artist    string
	FavTime   int64
	Available bool
	Status    string
}

type RemovedState struct {
	Available bool
	Unknown   bool
}

type PlaylistDiff struct {
	Exists               bool            `json:"exists"`
	Added                int             `json:"added"`
	Removed              int             `json:"removed"`
	SourceChanged        int             `json:"source_changed"`
	Invalid              int             `json:"invalid"`
	Unknown              int             `json:"unknown"`
	AddedEntries         []PlaylistEntry `json:"added_entries"`
	RemovedEntries       []PlaylistEntry `json:"removed_entries"`
	SourceChangedEntries []PlaylistEntry `json:"source_changed_entries"`
	InvalidEntries       []PlaylistEntry `json:"invalid_entries"`
	UnknownEntries       []PlaylistEntry `json:"unknown_entries"`
}

type PlaylistUpdateResult struct {
	Diff         PlaylistDiff `json:"diff"`
	Downloaded   int          `json:"downloaded"`
	Failed       int          `json:"failed"`
	PlaylistPath string       `json:"playlist_path"`
}

func favoriteDir(cfg *Config, favTitle string, favID int) string {
	title := CheckFileName(strings.TrimSpace(favTitle))
	if title == "" {
		title = "收藏夹"
	}
	return filepath.Join(cfg.FileConfig.DownloadPath, fmt.Sprintf("%s_%d", title, favID))
}

func playlistPathFor(cfg *Config, favTitle string, favID int) string {
	return filepath.Join(favoriteDir(cfg, favTitle, favID), "playlist.json")
}

func m3uPathFor(cfg *Config, favTitle string, favID int) string {
	return filepath.Join(favoriteDir(cfg, favTitle, favID), "playlist.m3u")
}

func expectedFinalFormat(cfg *Config, v *VideoInformation) string {
	if v.Format != "" {
		if v.Format == AudioType.m4a && cfg.FileConfig.ConvertFormat {
			return AudioType.mp3
		}
		return v.Format
	}
	if v.IsAudio {
		if cfg.FileConfig.ConvertFormat {
			return AudioType.mp3
		}
		return AudioType.m4a
	}
	if cfg.AudioConfig.Quality == "flac" {
		return AudioType.flac
	}
	if cfg.FileConfig.ConvertFormat {
		return AudioType.mp3
	}
	return AudioType.m4a
}

// AssignInitialOrders 按收藏时间、媒体 ID、分 P 顺序分配 1..N。
func AssignInitialOrders(entries []*VideoInformation) {
	sort.SliceStable(entries, func(i, j int) bool {
		leftTime := entries[i].FavTime
		rightTime := entries[j].FavTime
		if leftTime == 0 {
			leftTime = math.MaxInt64
		}
		if rightTime == 0 {
			rightTime = math.MaxInt64
		}
		if leftTime != rightTime {
			return leftTime < rightTime
		}
		if entries[i].MediaID != entries[j].MediaID {
			return entries[i].MediaID < entries[j].MediaID
		}
		return entries[i].PartId < entries[j].PartId
	})
	for i, entry := range entries {
		entry.FavOrder = i + 1
	}
}

func entryFromVideo(cfg *Config, v VideoInformation) (PlaylistEntry, error) {
	mediaType := v.MediaType
	if mediaType == "" {
		if v.IsAudio {
			mediaType = "audio"
		} else {
			mediaType = "video"
		}
	}
	status := v.Status
	if status == "" {
		status = "active"
	}
	entry := PlaylistEntry{
		Order:      v.FavOrder,
		MediaID:    v.MediaID,
		MediaType:  mediaType,
		Cid:        v.Cid,
		PartID:     v.PartId,
		Title:      v.Title,
		PageTitle:  v.PageTitle,
		Artist:     v.Meta.Author,
		FavTime:    v.FavTime,
		InFavorite: status != "unavailable" && status != "excluded",
		Available:  status != "unavailable",
		Status:     status,
		Excluded:   status == "excluded",
	}
	if mediaType == "audio" {
		entry.Auid = v.Bvid
	} else {
		entry.Bvid = v.Bvid
	}

	finalFormat := expectedFinalFormat(cfg, &v)
	dest, err := RenderOutputPath(cfg, &v, 0, finalFormat)
	if err != nil {
		return PlaylistEntry{}, err
	}
	rel, err := filepath.Rel(favoriteDir(cfg, v.FavTitle, v.FavID), dest)
	if err != nil {
		return PlaylistEntry{}, err
	}
	entry.File = filepath.ToSlash(rel)
	return entry, nil
}

// BuildPlaylist 根据视频列表构建收藏夹歌单。
func BuildPlaylist(favID int, favTitle string, entries []VideoInformation, cfg *Config) (*Playlist, error) {
	playlist := &Playlist{
		SchemaVersion: playlistSchemaVersion,
		Source: PlaylistSource{
			Type:  "bilibili_fav",
			FID:   favID,
			Title: favTitle,
		},
		UpdatedAt: time.Now().Format(time.RFC3339),
		NextOrder: 1,
		Entries:   make([]PlaylistEntry, 0, len(entries)),
	}
	for _, v := range entries {
		if v.FavID != favID {
			continue
		}
		entry, err := entryFromVideo(cfg, v)
		if err != nil {
			return nil, err
		}
		playlist.Entries = append(playlist.Entries, entry)
	}
	missing := make([]int, 0)
	for i := range playlist.Entries {
		if playlist.Entries[i].Order <= 0 {
			missing = append(missing, i)
		}
	}
	sort.SliceStable(missing, func(i, j int) bool {
		left := playlist.Entries[missing[i]]
		right := playlist.Entries[missing[j]]
		if left.FavTime != right.FavTime {
			return left.FavTime < right.FavTime
		}
		if left.MediaID != right.MediaID {
			return left.MediaID < right.MediaID
		}
		return left.PartID < right.PartID
	})
	nextOrder := 1
	for _, entry := range playlist.Entries {
		if entry.Order >= nextOrder {
			nextOrder = entry.Order + 1
		}
	}
	for _, index := range missing {
		playlist.Entries[index].Order = nextOrder
		nextOrder++
	}
	sort.SliceStable(playlist.Entries, func(i, j int) bool {
		return playlist.Entries[i].Order < playlist.Entries[j].Order
	})
	for _, entry := range playlist.Entries {
		if entry.Order >= playlist.NextOrder {
			playlist.NextOrder = entry.Order + 1
		}
	}
	return playlist, nil
}

func LoadPlaylist(path string) (*Playlist, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var playlist Playlist
	if err := json.Unmarshal(data, &playlist); err != nil {
		return nil, err
	}
	if playlist.SchemaVersion == 0 {
		playlist.SchemaVersion = playlistSchemaVersion
	}
	normalizePlaylist(&playlist)
	return &playlist, nil
}

func normalizePlaylist(playlist *Playlist) {
	for i := range playlist.Entries {
		entry := &playlist.Entries[i]
		if entry.MediaType == "" {
			if entry.Auid != "" {
				entry.MediaType = "audio"
			} else {
				entry.MediaType = "video"
			}
		}
		if entry.Status == "" {
			if entry.Excluded {
				entry.Status = "excluded"
			} else {
				entry.Status = "active"
			}
		}
		if entry.Status == "active" {
			entry.InFavorite = true
			entry.Available = true
		} else {
			entry.InFavorite = false
		}
	}
	sort.SliceStable(playlist.Entries, func(i, j int) bool {
		return playlist.Entries[i].Order < playlist.Entries[j].Order
	})
	maxOrder := 0
	for _, entry := range playlist.Entries {
		if entry.Order > maxOrder {
			maxOrder = entry.Order
		}
	}
	if playlist.NextOrder <= maxOrder {
		playlist.NextOrder = maxOrder + 1
	}
	if playlist.NextOrder <= 0 {
		playlist.NextOrder = 1
	}
}

func SavePlaylist(path string, playlist *Playlist) error {
	normalizePlaylist(playlist)
	data, err := json.MarshalIndent(playlist, "", "    ")
	if err != nil {
		return err
	}
	return writeFileAtomic(path, data, 0644)
}

func WriteM3U(path string, playlist *Playlist) error {
	entries := append([]PlaylistEntry(nil), playlist.Entries...)
	sort.SliceStable(entries, func(i, j int) bool {
		return entries[i].Order < entries[j].Order
	})

	var builder strings.Builder
	builder.WriteString("#EXTM3U\n")
	builder.WriteString("#EXTENC: UTF-8\n\n")
	for _, entry := range entries {
		if entry.Excluded {
			continue
		}
		display := fmt.Sprintf("%d_%s", entry.Order, entry.Title)
		if entry.PageTitle != "" {
			display += " (" + entry.PageTitle + ")"
		}
		switch {
		case entry.Status == "unknown":
			display += " [待确认]"
		case !entry.Available:
			display += " [失效]"
		}
		builder.WriteString("#EXTINF:0,")
		builder.WriteString(display)
		builder.WriteString("\n")
		builder.WriteString(filepath.ToSlash(entry.File))
		builder.WriteString("\n")
	}
	return writeFileAtomic(path, []byte(builder.String()), 0644)
}

func mediaKey(mediaType string, mediaID, cid int) string {
	return fmt.Sprintf("%s:%d:%d", mediaType, mediaID, cid)
}

func partKey(mediaType string, mediaID, partID int) string {
	return fmt.Sprintf("%s:%d:%d", mediaType, mediaID, partID)
}

// MergePlaylist 合并当前收藏夹快照与已有歌单。
// removed 记录已不在收藏夹的条目状态；无法确认时应传 Unknown=true。
func MergePlaylist(existing *Playlist, current []FavoriteEntry, removed map[string]RemovedState) (PlaylistDiff, *Playlist) {
	diff := PlaylistDiff{Exists: existing != nil}
	if existing == nil {
		existing = &Playlist{
			SchemaVersion: playlistSchemaVersion,
			NextOrder:     1,
		}
	}
	playlist := *existing
	playlist.Entries = append([]PlaylistEntry(nil), existing.Entries...)
	normalizePlaylist(&playlist)

	byMedia := make(map[string]int, len(playlist.Entries))
	byPart := make(map[string]int, len(playlist.Entries))
	for i, entry := range playlist.Entries {
		byMedia[mediaKey(entry.MediaType, entry.MediaID, entry.Cid)] = i
		byPart[partKey(entry.MediaType, entry.MediaID, entry.PartID)] = i
	}

	matched := make([]bool, len(playlist.Entries))
	nextOrder := playlist.NextOrder
	if nextOrder <= 0 {
		nextOrder = 1
	}

	for _, item := range current {
		exactKey := mediaKey(item.MediaType, item.MediaID, item.Cid)
		partKeyValue := partKey(item.MediaType, item.MediaID, item.PartID)
		if idx, ok := byMedia[exactKey]; ok {
			matched[idx] = true
			playlist.Entries[idx] = updateEntryFromFavorite(playlist.Entries[idx], item)
			continue
		}
		if idx, ok := byPart[partKeyValue]; ok {
			matched[idx] = true
			playlist.Entries[idx] = updateEntryFromFavorite(playlist.Entries[idx], item)
			playlist.Entries[idx].SourceUpdateFailed = false
			diff.SourceChanged++
			diff.SourceChangedEntries = append(diff.SourceChangedEntries, playlist.Entries[idx])
			continue
		}

		entry := newEntryFromFavorite(item, nextOrder)
		nextOrder++
		playlist.Entries = append(playlist.Entries, entry)
		matched = append(matched, true)
		diff.Added++
		diff.AddedEntries = append(diff.AddedEntries, entry)
	}

	kept := make([]PlaylistEntry, 0, len(playlist.Entries))
	for i, entry := range playlist.Entries {
		if matched[i] {
			kept = append(kept, entry)
			continue
		}
		if entry.Excluded {
			kept = append(kept, entry)
			continue
		}
		state, ok := removed[mediaKey(entry.MediaType, entry.MediaID, entry.Cid)]
		if !ok {
			state = RemovedState{Unknown: true}
		}
		switch {
		case state.Unknown:
			entry.Status = "unknown"
			entry.InFavorite = false
			diff.Unknown++
			diff.UnknownEntries = append(diff.UnknownEntries, entry)
			kept = append(kept, entry)
		case state.Available:
			diff.Removed++
			diff.RemovedEntries = append(diff.RemovedEntries, entry)
		default:
			entry.Status = "unavailable"
			entry.InFavorite = false
			entry.Available = false
			diff.Invalid++
			diff.InvalidEntries = append(diff.InvalidEntries, entry)
			kept = append(kept, entry)
		}
	}

	playlist.Entries = kept
	playlist.NextOrder = nextOrder
	normalizePlaylist(&playlist)
	playlist.UpdatedAt = time.Now().Format(time.RFC3339)
	return diff, &playlist
}

func updateEntryFromFavorite(entry PlaylistEntry, item FavoriteEntry) PlaylistEntry {
	entry.Title = item.Title
	entry.PageTitle = item.PageTitle
	entry.Artist = item.Artist
	entry.FavTime = item.FavTime
	entry.Cid = item.Cid
	entry.PartID = item.PartID
	if item.MediaType == "audio" {
		entry.Auid = item.Auid
	} else {
		entry.Bvid = item.Bvid
	}
	entry.InFavorite = true
	entry.Available = item.Available
	entry.Status = item.Status
	if entry.Status == "" {
		entry.Status = "active"
	}
	return entry
}

func newEntryFromFavorite(item FavoriteEntry, order int) PlaylistEntry {
	entry := PlaylistEntry{
		Order:      order,
		MediaID:    item.MediaID,
		MediaType:  item.MediaType,
		Cid:        item.Cid,
		PartID:     item.PartID,
		Title:      item.Title,
		PageTitle:  item.PageTitle,
		Artist:     item.Artist,
		FavTime:    item.FavTime,
		InFavorite: true,
		Available:  item.Available,
		Status:     item.Status,
	}
	if entry.Status == "" {
		entry.Status = "active"
	}
	if item.MediaType == "audio" {
		entry.Auid = item.Auid
	} else {
		entry.Bvid = item.Bvid
	}
	return entry
}
