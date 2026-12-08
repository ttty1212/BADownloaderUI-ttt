package main

import (
	"encoding/json"
	"errors"
	"testing"

	"bili-audio-downloader/bilibili"
)

func TestFavListParsesFavTime(t *testing.T) {
	body := `{"code":0,"data":{"info":{"media_count":1,"title":"测试夹"},"medias":[{"id":1001,"type":2,"bvid":"BV1","fav_time":1767225600}]}}`
	var obj bilibili.FavList
	if err := json.Unmarshal([]byte(body), &obj); err != nil {
		t.Fatal(err)
	}
	if len(obj.Data.Medias) != 1 {
		t.Fatalf("medias = %d", len(obj.Data.Medias))
	}
	media := obj.Data.Medias[0]
	if media.Id != 1001 || media.FavTime != 1767225600 || media.Bvid != "BV1" {
		t.Fatalf("media = %+v", media)
	}
}

func TestFavoriteEntriesFromVideoAssignsPartIDs(t *testing.T) {
	video := &bilibili.Video{
		Bvid: "BV1",
		Videos: []bilibili.Videos{
			{Cid: 11, Part: "P1"},
			{Cid: 22, Part: "P2"},
		},
	}
	video.Meta.Title = "标题"
	video.Up.Name = "UP"

	entries := favoriteEntriesFromVideo(1001, 1767225600, video)

	if len(entries) != 2 {
		t.Fatalf("entries = %d", len(entries))
	}
	for i, entry := range entries {
		if entry.PartID != i+1 {
			t.Fatalf("entry %d part = %d", i, entry.PartID)
		}
		if entry.MediaID != 1001 || entry.MediaType != "video" || entry.Bvid != "BV1" {
			t.Fatalf("entry %d = %+v", i, entry)
		}
		if entry.FavTime != 1767225600 || entry.Status != "active" || !entry.Available {
			t.Fatalf("entry %d = %+v", i, entry)
		}
	}
	if entries[0].Cid != 11 || entries[1].Cid != 22 {
		t.Fatalf("cids = %d, %d", entries[0].Cid, entries[1].Cid)
	}
}

func TestClassifyFavoriteError(t *testing.T) {
	if got := classifyFavoriteError(errors.New("Error: 404")); got != "unavailable" {
		t.Fatalf("404 status = %q", got)
	}
	if got := classifyFavoriteError(errors.New("dial tcp: timeout")); got != "unknown" {
		t.Fatalf("timeout status = %q", got)
	}
}
