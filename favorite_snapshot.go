package main

import (
	"fmt"
	"strconv"
	"strings"

	"bili-audio-downloader/bilibili"
)

// FavoriteMediaStatus 记录收藏夹中一个媒体的详情获取结果。
type FavoriteMediaStatus struct {
	MediaID   int
	MediaType string
	Bvid      string
	Auid      string
	Title     string
	FavTime   int64
	Present   bool
	DetailOK  bool
	Available bool
	Status    string
}

// FavoriteSnapshot 是收藏夹当前状态的快照。
type FavoriteSnapshot struct {
	Entries []FavoriteEntry
	Media   map[string]FavoriteMediaStatus
}

func favoriteMediaKey(mediaType string, mediaID int) string {
	return fmt.Sprintf("%s:%d", mediaType, mediaID)
}

func favoriteEntriesFromVideo(mediaID int, favTime int64, video *bilibili.Video) []FavoriteEntry {
	entries := make([]FavoriteEntry, 0, len(video.Videos))
	for i, part := range video.Videos {
		entries = append(entries, FavoriteEntry{
			MediaID:   mediaID,
			MediaType: "video",
			Bvid:      video.Bvid,
			Cid:       part.Cid,
			PartID:    i + 1,
			Title:     CheckFileName(video.Meta.Title),
			PageTitle: CheckFileName(part.Part),
			Artist:    video.Up.Name,
			FavTime:   favTime,
			Available: true,
			Status:    "active",
		})
	}
	return entries
}

func favoriteEntryFromAudio(mediaID int, favTime int64, audio *bilibili.Audio) FavoriteEntry {
	return FavoriteEntry{
		MediaID:   mediaID,
		MediaType: "audio",
		Auid:      audio.Auid,
		Cid:       mediaID,
		PartID:    1,
		Title:     CheckFileName(audio.Meta.Title),
		PageTitle: CheckFileName(audio.Meta.Title),
		Artist:    audio.Up.Author,
		FavTime:   favTime,
		Available: true,
		Status:    "active",
	}
}

// classifyFavoriteError 区分确定失效与网络/接口异常。
func classifyFavoriteError(err error) string {
	if err == nil {
		return "active"
	}
	message := strings.ToLower(err.Error())
	for _, token := range []string{"404", "-404", "not found", "不存在", "已失效", "稿件不可见"} {
		if strings.Contains(message, token) {
			return "unavailable"
		}
	}
	return "unknown"
}

// FetchFavoriteSnapshot 分页拉取收藏夹，并获取每个媒体的分 P 信息。
func FetchFavoriteSnapshot(sessdata, fid string) (*FavoriteSnapshot, error) {
	snapshot := &FavoriteSnapshot{Media: make(map[string]FavoriteMediaStatus)}

	first, err := bilibili.GetFavListObj(fid, sessdata, 20, 1)
	if err != nil {
		return nil, err
	}
	total := first.Data.Info.Media_count
	seen := 0

	for page := 1; ; page++ {
		list := first
		if page > 1 {
			list, err = bilibili.GetFavListObj(fid, sessdata, 20, page)
			if err != nil {
				return nil, err
			}
		}
		if len(list.Data.Medias) == 0 {
			break
		}
		for _, media := range list.Data.Medias {
			seen++
			switch media.Type {
			case 2:
				state := FavoriteMediaStatus{
					MediaID:   media.Id,
					MediaType: "video",
					Bvid:      media.Bvid,
					Title:     media.Title,
					FavTime:   media.FavTime,
					Present:   true,
				}
				video := new(bilibili.Video)
				if err := video.Query(sessdata, media.Bvid); err != nil {
					state.Status = classifyFavoriteError(err)
				} else if strings.TrimSpace(video.Meta.Title) == "" || len(video.Videos) == 0 {
					state.Status = "unavailable"
				} else {
					state.DetailOK = true
					state.Available = true
					state.Status = "active"
					snapshot.Entries = append(snapshot.Entries, favoriteEntriesFromVideo(media.Id, media.FavTime, video)...)
				}
				snapshot.Media[favoriteMediaKey("video", media.Id)] = state
			case 12:
				state := FavoriteMediaStatus{
					MediaID:   media.Id,
					MediaType: "audio",
					Auid:      strconv.Itoa(media.Id),
					Title:     media.Title,
					FavTime:   media.FavTime,
					Present:   true,
				}
				audio := new(bilibili.Audio)
				if err := audio.Query(state.Auid); err != nil {
					state.Status = classifyFavoriteError(err)
				} else if strings.TrimSpace(audio.Meta.Title) == "" {
					state.Status = "unavailable"
				} else {
					state.DetailOK = true
					state.Available = true
					state.Status = "active"
					snapshot.Entries = append(snapshot.Entries, favoriteEntryFromAudio(media.Id, media.FavTime, audio))
				}
				snapshot.Media[favoriteMediaKey("audio", media.Id)] = state
			}
		}
		if total > 0 && seen >= total {
			break
		}
	}

	return snapshot, nil
}
