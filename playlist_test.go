package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestAssignInitialOrdersSortsByFavTimeAndPart(t *testing.T) {
	entries := []*VideoInformation{
		{Bvid: "BV1", FavTime: 100, MediaID: 5, PartId: 1},
		{Bvid: "BV2", FavTime: 100, MediaID: 3, PartId: 2},
		{Bvid: "BV3", FavTime: 100, MediaID: 3, PartId: 1},
		{Bvid: "BV4", FavTime: 50, MediaID: 9, PartId: 1},
	}

	AssignInitialOrders(entries)

	want := []string{"BV4", "BV3", "BV2", "BV1"}
	for i, entry := range entries {
		if entry.Bvid != want[i] {
			t.Fatalf("entry %d = %s, want %s", i, entry.Bvid, want[i])
		}
		if entry.FavOrder != i+1 {
			t.Fatalf("entry %s order = %d, want %d", entry.Bvid, entry.FavOrder, i+1)
		}
	}
}

func TestMergePlaylistKeepsOrdersAndHandlesRemoval(t *testing.T) {
	existing := &Playlist{
		SchemaVersion: playlistSchemaVersion,
		NextOrder:     7,
		Entries: []PlaylistEntry{
			{Order: 1, MediaID: 1, MediaType: "video", Cid: 11, PartID: 1, Title: "旧标题1", Available: true, Status: "active", File: "1_a.flac"},
			{Order: 2, MediaID: 2, MediaType: "video", Cid: 21, PartID: 1, Title: "旧标题2", Available: true, Status: "active", File: "2_b.flac"},
			{Order: 3, MediaID: 3, MediaType: "video", Cid: 31, PartID: 1, Title: "失效", Available: true, Status: "active", File: "3_c.flac"},
			{Order: 4, MediaID: 4, MediaType: "video", Cid: 41, PartID: 1, Title: "未知", Available: true, Status: "active", File: "4_d.flac"},
			{Order: 5, MediaID: 5, MediaType: "video", Cid: 51, PartID: 1, Title: "用户移除", Available: true, Status: "active", File: "5_e.flac"},
			{Order: 6, MediaID: 6, MediaType: "video", Cid: 61, PartID: 1, Title: "已排除", Excluded: true, Status: "excluded", File: "6_f.flac"},
		},
	}
	current := []FavoriteEntry{
		{MediaID: 1, MediaType: "video", Bvid: "BV1", Cid: 11, PartID: 1, Title: "新标题1", Available: true},
		{MediaID: 2, MediaType: "video", Bvid: "BV2", Cid: 22, PartID: 1, Title: "换源", Available: true},
		{MediaID: 7, MediaType: "video", Bvid: "BV7", Cid: 71, PartID: 1, Title: "新增", Available: true},
	}
	removed := map[string]RemovedState{
		mediaKey("video", 3, 31): {Available: false},
		mediaKey("video", 5, 51): {Available: true},
	}

	diff, merged := MergePlaylist(existing, current, removed)

	if diff.Added != 1 || diff.Removed != 1 || diff.SourceChanged != 1 || diff.Invalid != 1 || diff.Unknown != 1 {
		t.Fatalf("unexpected diff: %+v", diff)
	}
	if merged.NextOrder != 8 {
		t.Fatalf("next order = %d, want 8", merged.NextOrder)
	}
	if len(merged.Entries) != 6 {
		t.Fatalf("entries = %d, want 6", len(merged.Entries))
	}

	byOrder := make(map[int]PlaylistEntry, len(merged.Entries))
	for _, entry := range merged.Entries {
		byOrder[entry.Order] = entry
	}
	if byOrder[1].Title != "新标题1" || byOrder[1].Bvid != "BV1" {
		t.Fatalf("entry 1 = %+v", byOrder[1])
	}
	if byOrder[2].Cid != 22 || byOrder[2].Bvid != "BV2" {
		t.Fatalf("entry 2 = %+v", byOrder[2])
	}
	if byOrder[3].Status != "unavailable" || byOrder[3].InFavorite {
		t.Fatalf("entry 3 = %+v", byOrder[3])
	}
	if byOrder[4].Status != "unknown" || byOrder[4].InFavorite {
		t.Fatalf("entry 4 = %+v", byOrder[4])
	}
	if _, ok := byOrder[5]; ok {
		t.Fatalf("entry 5 should be removed: %+v", byOrder[5])
	}
	if byOrder[7].Title != "新增" || byOrder[7].File != "" {
		t.Fatalf("entry 7 = %+v", byOrder[7])
	}
	if _, ok := byOrder[6]; !ok {
		t.Fatal("excluded entry should be kept")
	}
}

func TestWriteM3USortsAndMarksStatus(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "playlist.m3u")
	playlist := &Playlist{
		Entries: []PlaylistEntry{
			{Order: 2, Title: "第二首", PageTitle: "P2", File: "2_b.flac", Available: true, Status: "active"},
			{Order: 1, Title: "第一首", File: "1_a.flac", Available: true, Status: "active"},
			{Order: 3, Title: "失效曲", File: "3_c.flac", Available: false, Status: "unavailable"},
			{Order: 4, Title: "待确认曲", File: "4_d.flac", Available: false, Status: "unknown"},
			{Order: 5, Title: "排除曲", File: "5_e.flac", Excluded: true, Status: "excluded"},
		},
	}

	if err := WriteM3U(path, playlist); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)

	first := strings.Index(text, "1_第一首")
	second := strings.Index(text, "2_第二首")
	if first < 0 || second < 0 || first > second {
		t.Fatalf("unexpected order:\n%s", text)
	}
	if !strings.Contains(text, "[失效]") {
		t.Fatalf("missing invalid marker:\n%s", text)
	}
	if !strings.Contains(text, "[待确认]") {
		t.Fatalf("missing unknown marker:\n%s", text)
	}
	if strings.Contains(text, "排除曲") {
		t.Fatalf("excluded entry should not be written:\n%s", text)
	}
}

func TestBuildPlaylistAssignsMissingOrdersAndRelativeFiles(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}{{.Format}}"

	entries := []VideoInformation{
		{FavID: 9, FavTitle: "测试夹", FavTime: 200, MediaID: 2, Cid: 21, PartId: 1, Title: "第二首", Bvid: "BV2"},
		{FavID: 9, FavTitle: "测试夹", FavTime: 100, MediaID: 1, Cid: 11, PartId: 1, Title: "第一首", Bvid: "BV1"},
		{FavID: 9, FavTitle: "测试夹", FavOrder: 5, MediaID: 3, Cid: 31, PartId: 1, Title: "已有序数", Bvid: "BV3"},
	}

	playlist, err := BuildPlaylist(9, "测试夹", entries, cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(playlist.Entries) != 3 {
		t.Fatalf("entries = %d", len(playlist.Entries))
	}
	orders := make(map[string]int, len(playlist.Entries))
	for _, entry := range playlist.Entries {
		orders[entry.Title] = entry.Order
		if filepath.IsAbs(entry.File) || strings.HasPrefix(entry.File, "..") {
			t.Fatalf("file should be relative: %q", entry.File)
		}
	}
	if orders["第一首"] != 6 || orders["第二首"] != 7 || orders["已有序数"] != 5 {
		t.Fatalf("orders = %#v", orders)
	}
	if playlist.NextOrder != 8 {
		t.Fatalf("next order = %d, want 8", playlist.NextOrder)
	}
}

func TestNormalizePlaylistFillsDefaults(t *testing.T) {
	playlist := &Playlist{
		Entries: []PlaylistEntry{
			{Order: 1, Title: "音频", Auid: "au1"},
			{Order: 2, Title: "视频", Bvid: "BV1"},
		},
	}

	normalizePlaylist(playlist)

	if playlist.Entries[0].MediaType != "audio" {
		t.Fatalf("media type = %q", playlist.Entries[0].MediaType)
	}
	if playlist.Entries[1].MediaType != "video" {
		t.Fatalf("media type = %q", playlist.Entries[1].MediaType)
	}
	for _, entry := range playlist.Entries {
		if entry.Status != "active" || !entry.InFavorite || !entry.Available {
			t.Fatalf("entry = %+v", entry)
		}
	}
}
