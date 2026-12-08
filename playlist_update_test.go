package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildRemovedStatesClassifiesEntries(t *testing.T) {
	existing := &Playlist{
		Entries: []PlaylistEntry{
			{Order: 1, MediaID: 1, MediaType: "video", Cid: 11, PartID: 1},
			{Order: 2, MediaID: 2, MediaType: "video", Cid: 21, PartID: 1},
			{Order: 3, MediaID: 3, MediaType: "video", Cid: 31, PartID: 1},
			{Order: 4, MediaID: 4, MediaType: "video", Cid: 41, PartID: 1},
			{Order: 5, MediaID: 5, MediaType: "video", Cid: 51, PartID: 2},
			{Order: 6, MediaID: 6, MediaType: "video", Cid: 61, PartID: 1},
			{Order: 7, MediaID: 7, MediaType: "video", Cid: 71, PartID: 1},
			{Order: 8, MediaID: 8, MediaType: "video", Cid: 81, PartID: 1, Excluded: true},
		},
	}
	current := []FavoriteEntry{
		{MediaID: 1, MediaType: "video", Cid: 11, PartID: 1},
		{MediaID: 2, MediaType: "video", Cid: 22, PartID: 1},
	}
	media := map[string]FavoriteMediaStatus{
		favoriteMediaKey("video", 3): {MediaID: 3, MediaType: "video", Present: true, DetailOK: false, Status: "unavailable"},
		favoriteMediaKey("video", 4): {MediaID: 4, MediaType: "video", Present: true, DetailOK: false, Status: "unknown"},
		favoriteMediaKey("video", 5): {MediaID: 5, MediaType: "video", Present: true, DetailOK: true, Status: "active"},
	}
	check := func(entry PlaylistEntry) RemovedState {
		switch entry.MediaID {
		case 6:
			return RemovedState{Available: true}
		default:
			return RemovedState{Unknown: true}
		}
	}

	removed := buildRemovedStates(existing, current, media, check)

	if len(removed) != 5 {
		t.Fatalf("removed = %d, want 5: %#v", len(removed), removed)
	}
	if _, ok := removed[mediaKey("video", 1, 11)]; ok {
		t.Fatal("exact match should not be removed")
	}
	if _, ok := removed[mediaKey("video", 2, 21)]; ok {
		t.Fatal("part match should not be removed")
	}
	if state := removed[mediaKey("video", 3, 31)]; state.Available || state.Unknown {
		t.Fatalf("invalid state = %+v", state)
	}
	if state := removed[mediaKey("video", 4, 41)]; !state.Unknown {
		t.Fatalf("unknown state = %+v", state)
	}
	if state := removed[mediaKey("video", 5, 51)]; state.Available || state.Unknown {
		t.Fatalf("part disappeared state = %+v", state)
	}
	if state := removed[mediaKey("video", 6, 61)]; !state.Available || state.Unknown {
		t.Fatalf("user removed state = %+v", state)
	}
	if state := removed[mediaKey("video", 7, 71)]; !state.Unknown {
		t.Fatalf("network unknown state = %+v", state)
	}
	if _, ok := removed[mediaKey("video", 8, 81)]; ok {
		t.Fatal("excluded entry should not be classified")
	}
}

func TestMoveToTrashMovesAndAvoidsCollision(t *testing.T) {
	dir := t.TempDir()
	favDir := filepath.Join(dir, "夹_9")
	if err := os.MkdirAll(favDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(favDir, "1_a.flac"), []byte("a"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := moveToTrash(favDir, "1_a.flac"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(favDir, "1_a.flac")); !os.IsNotExist(err) {
		t.Fatalf("source still exists: %v", err)
	}
	if _, err := os.Stat(filepath.Join(favDir, ".trash", "1_a.flac")); err != nil {
		t.Fatalf("trash file missing: %v", err)
	}

	if err := os.WriteFile(filepath.Join(favDir, "1_a.flac"), []byte("b"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := moveToTrash(favDir, "1_a.flac"); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(favDir, ".trash", "1_a (1).flac")); err != nil {
		t.Fatalf("collision file missing: %v", err)
	}
}

func TestMergeVideoListIntoPlaylistPreservesOrders(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}{{.Format}}"

	playlist := &Playlist{
		SchemaVersion: playlistSchemaVersion,
		NextOrder:     6,
		Source:        PlaylistSource{Type: "bilibili_fav", FID: 9, Title: "夹"},
		Entries: []PlaylistEntry{
			{Order: 5, MediaID: 1, MediaType: "video", Cid: 11, PartID: 1, Title: "旧", File: "5_旧.flac"},
		},
	}
	list := &VideoList{List: []VideoInformation{
		{FavID: 9, FavTitle: "夹", MediaID: 1, MediaType: "video", Bvid: "BV1", Cid: 11, PartId: 1, Title: "新标题", Format: AudioType.flac},
		{FavID: 9, FavTitle: "夹", MediaID: 2, MediaType: "video", Bvid: "BV2", Cid: 21, PartId: 1, Title: "新增", Format: AudioType.flac},
	}}
	list.Count = len(list.List)

	if err := mergeVideoListIntoPlaylist(cfg, playlist, list, []int{0, 1}, 9, "夹"); err != nil {
		t.Fatal(err)
	}

	if list.List[0].FavOrder != 5 {
		t.Fatalf("existing order = %d, want 5", list.List[0].FavOrder)
	}
	if list.List[1].FavOrder != 6 {
		t.Fatalf("new order = %d, want 6", list.List[1].FavOrder)
	}
	if playlist.NextOrder != 7 {
		t.Fatalf("next order = %d, want 7", playlist.NextOrder)
	}
	if len(playlist.Entries) != 2 {
		t.Fatalf("entries = %d", len(playlist.Entries))
	}
	if playlist.Entries[0].Title != "新标题" {
		t.Fatalf("existing entry not refreshed: %+v", playlist.Entries[0])
	}
	if playlist.Entries[1].Order != 6 || playlist.Entries[1].File == "" {
		t.Fatalf("new entry = %+v", playlist.Entries[1])
	}
}

func TestEnsureFavoritePlaylistsCreatesJSONAndM3U(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}{{.Format}}"

	list := &VideoList{List: []VideoInformation{
		{FavID: 9, FavTitle: "夹", FavOrder: 1, MediaID: 1, MediaType: "video", Bvid: "BV1", Cid: 11, PartId: 1, Title: "第一首", Format: AudioType.flac},
		{FavID: 9, FavTitle: "夹", FavOrder: 2, MediaID: 1, MediaType: "video", Bvid: "BV1", Cid: 12, PartId: 2, Title: "第一首", PageTitle: "P2", Format: AudioType.flac},
	}}
	list.Count = len(list.List)

	if err := ensureFavoritePlaylists(cfg, list); err != nil {
		t.Fatal(err)
	}

	favDir := filepath.Join(cfg.FileConfig.DownloadPath, "夹_9")
	playlistPath := filepath.Join(favDir, "playlist.json")
	m3uPath := filepath.Join(favDir, "playlist.m3u")
	if _, err := os.Stat(playlistPath); err != nil {
		t.Fatalf("playlist missing: %v", err)
	}
	if _, err := os.Stat(m3uPath); err != nil {
		t.Fatalf("m3u missing: %v", err)
	}
	playlist, err := LoadPlaylist(playlistPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(playlist.Entries) != 2 {
		t.Fatalf("entries = %d", len(playlist.Entries))
	}
	if playlist.Entries[0].Order != 1 || playlist.Entries[1].Order != 2 {
		t.Fatalf("orders = %d, %d", playlist.Entries[0].Order, playlist.Entries[1].Order)
	}
	m3u, err := os.ReadFile(m3uPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(m3u), "1_第一首.flac") || !strings.Contains(string(m3u), "2_第一首.flac") {
		t.Fatalf("m3u content:\n%s", m3u)
	}
}
