package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateM3USortsByID(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"002_ B「(P2)」.flac",
		"001_ A「(P1)」.flac",
		"010_ C(分P)_normal.mp3",
		"bad.flac",
		"notes.txt",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	result, err := GenerateM3U(dir)
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 4 || result.Success != 3 || result.Skipped != 1 {
		t.Fatalf("result = %+v", result)
	}
	data, err := os.ReadFile(result.Path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	first := strings.Index(text, "1_A")
	second := strings.Index(text, "2_B")
	third := strings.Index(text, "10_C")
	if first < 0 || second < 0 || third < 0 || !(first < second && second < third) {
		t.Fatalf("unexpected order:\n%s", text)
	}
	if !strings.Contains(text, "#EXTINF:0,10_C (分P)") {
		t.Fatalf("template entry missing:\n%s", text)
	}
	if !strings.Contains(text, "001_ A「(P1)」.flac") {
		t.Fatalf("filename missing:\n%s", text)
	}
}

func TestParseM3UTemplateWithParenthesesInTitle(t *testing.T) {
	id, title, subtitle, ok := parseM3UEntry("001_ 标题(新)(P1)_normal.flac")
	if !ok {
		t.Fatal("expected match")
	}
	if id != 1 || title != "标题(新)" || subtitle != "P1" {
		t.Fatalf("id=%d title=%q subtitle=%q", id, title, subtitle)
	}
}

func TestPreviewDuplicateTitles(t *testing.T) {
	dir := t.TempDir()
	files := []string{
		"001_ 视频标题「(视频标题)」.flac",
		"002_ 标题(P1)_normal.flac",
		"003_ 完整标题(完整标题)_normal.flac",
		"004_ 标题(其他)_normal.flac",
	}
	for _, name := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("x"), 0644); err != nil {
			t.Fatal(err)
		}
	}

	previews, err := PreviewDuplicateTitles(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(previews) != 2 {
		t.Fatalf("previews = %d: %+v", len(previews), previews)
	}
	got := previews[0]
	if got.OldName != "001_ 视频标题「(视频标题)」.flac" {
		t.Fatalf("old = %q", got.OldName)
	}
	if got.NewName != "001_ 视频标题「()」.flac" {
		t.Fatalf("new = %q", got.NewName)
	}
	if got.TargetExists {
		t.Fatal("target should not exist")
	}
	if previews[1].NewName != "003_ 完整标题()_normal.flac" {
		t.Fatalf("second new name = %q", previews[1].NewName)
	}
}

func TestDuplicatePreviewForTemplate(t *testing.T) {
	newStem, reason, ok := duplicatePreviewFor("002_ 标题(标题)_normal.flac")
	if !ok {
		t.Fatal("expected duplicate")
	}
	if newStem != "002_ 标题()_normal" {
		t.Fatalf("new stem = %q", newStem)
	}
	if reason == "" {
		t.Fatal("reason should not be empty")
	}
}

func TestApplyDuplicateTitleFixes(t *testing.T) {
	dir := t.TempDir()
	oldName := "001_ A(A).flac"
	newName := "001_ A().flac"
	if err := os.WriteFile(filepath.Join(dir, oldName), []byte("x"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, newName), []byte("y"), 0644); err != nil {
		t.Fatal(err)
	}

	result, err := ApplyDuplicateTitleFixes(dir, []RenamePreview{
		{OldName: oldName, NewName: newName},
		{OldName: "../escape.flac", NewName: "escape.flac"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Total != 2 || result.Skipped != 1 || result.Failed != 1 {
		t.Fatalf("result = %+v", result)
	}
	if _, err := os.Stat(filepath.Join(dir, oldName)); err != nil {
		t.Fatalf("source should remain: %v", err)
	}
}
