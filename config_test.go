package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUpdateConfigPreservesAccountAndEnablesPlaylistUpdate(t *testing.T) {
	dir := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	path := filepath.Join(dir, "config.json")
	body := `{
		"config_version": 2,
		"delete_cache": false,
		"Account": {
			"is_login": true,
			"use_account": true,
			"sessdata": "S",
			"bili_jct": "B",
			"dede_user_id": "1",
			"dede_user_id__ck_md5": "M",
			"sid": "s"
		}
	}`
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}

	if err := UpdateConfig(path); err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := LoadJsonFile(path, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.ConfigVersion != CONFIG_VERSION {
		t.Fatalf("config version = %d, want %d", cfg.ConfigVersion, CONFIG_VERSION)
	}
	if !cfg.Account.IsLogin || !cfg.Account.UseAccount || cfg.Account.SESSDATA != "S" || cfg.Account.Bili_jct != "B" {
		t.Fatalf("account was not preserved: %+v", cfg.Account)
	}
	if !cfg.PlaylistConfig.UpdateEnabled {
		t.Fatal("playlist update should default to enabled")
	}
}

func TestUpdateConfigKeepsDisabledPlaylistUpdate(t *testing.T) {
	dir := t.TempDir()
	oldWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(oldWD)

	path := filepath.Join(dir, "config.json")
	body := `{"config_version": 2, "playlist_config": {"update_enabled": false}}`
	if err := os.WriteFile(path, []byte(body), 0644); err != nil {
		t.Fatal(err)
	}

	if err := UpdateConfig(path); err != nil {
		t.Fatal(err)
	}
	var cfg Config
	if err := LoadJsonFile(path, &cfg); err != nil {
		t.Fatal(err)
	}
	if cfg.PlaylistConfig.UpdateEnabled {
		t.Fatal("disabled playlist update should be preserved")
	}
}
