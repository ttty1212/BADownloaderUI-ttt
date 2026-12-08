package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderOutputPathUsesFavOrderAndFinalFormat(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}{{.Format}}"
	v := &VideoInformation{
		Title:    "歌",
		FavID:    123,
		FavTitle: "日系",
		FavOrder: 7,
	}

	got, err := RenderOutputPath(cfg, v, 0, AudioType.mp3)
	if err != nil {
		t.Fatal(err)
	}
	wantDir := filepath.Join(cfg.FileConfig.DownloadPath, "日系_123")
	if filepath.Dir(got) != wantDir {
		t.Fatalf("dir = %q, want %q", filepath.Dir(got), wantDir)
	}
	if filepath.Base(got) != "7_歌.mp3" {
		t.Fatalf("base = %q", filepath.Base(got))
	}
}

func TestRenderOutputPathRejectsEscape(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "../{{.Title}}{{.Format}}"
	v := &VideoInformation{Title: "歌"}

	if _, err := RenderOutputPath(cfg, v, 0, AudioType.mp3); err == nil {
		t.Fatal("expected path escape error")
	}
}

func TestFindExistingOutputChecksCandidates(t *testing.T) {
	cfg := &Config{}
	cfg.FileConfig.DownloadPath = t.TempDir()
	cfg.FileConfig.FileNameTemplate = "{{.ID}}_{{.Title}}{{.Format}}"
	v := &VideoInformation{Title: "歌"}

	dest, err := RenderOutputPath(cfg, v, 0, AudioType.m4a)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dest, []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	got, ok, err := findExistingOutput(cfg, v, 0, []string{AudioType.flac, AudioType.m4a})
	if err != nil {
		t.Fatal(err)
	}
	if !ok || got != dest {
		t.Fatalf("got = %q, ok = %v, want %q", got, ok, dest)
	}
}

func TestMoveFileFallsBackToCopy(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src.flac")
	dst := filepath.Join(dir, "dst.flac")
	if err := os.WriteFile(src, []byte("audio"), 0644); err != nil {
		t.Fatal(err)
	}

	oldRename := renameFile
	renameFile = func(string, string) error { return errors.New("cross-device") }
	defer func() { renameFile = oldRename }()

	if err := moveFile(src, dst); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(dst)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.EqualFold(string(data), "audio") {
		t.Fatalf("dst = %q", data)
	}
	if _, err := os.Stat(src); !os.IsNotExist(err) {
		t.Fatalf("source still exists: %v", err)
	}
}
