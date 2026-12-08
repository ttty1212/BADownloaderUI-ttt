package main

import (
	"reflect"
	"testing"

	"bili-audio-downloader/bilibili"
)

func TestBuildAuthorsDeduplicatesAndKeepsUpFirst(t *testing.T) {
	names, mids, roles := buildAuthors("UP", 100, []bilibili.StaffInfo{
		{Mid: 100, Name: "UP", Title: "UP主"},
		{Mid: 200, Name: "作词人", Title: "作词"},
		{Mid: 200, Name: "作词人重复", Title: "作词"},
		{Mid: 0, Name: "无MID合作者", Title: "混音"},
	})

	wantNames := []string{"UP", "作词人", "无MID合作者"}
	wantMids := []int{100, 200}
	wantRoles := []string{"UP主", "作词"}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("names = %#v, want %#v", names, wantNames)
	}
	if !reflect.DeepEqual(mids, wantMids) {
		t.Fatalf("mids = %#v, want %#v", mids, wantMids)
	}
	if !reflect.DeepEqual(roles, wantRoles) {
		t.Fatalf("roles = %#v, want %#v", roles, wantRoles)
	}
}

func TestBuildAuthorsEmptyRoleAndNoMid(t *testing.T) {
	names, mids, roles := buildAuthors("UP", 100, []bilibili.StaffInfo{
		{Mid: 200, Name: "编曲", Title: "  "},
		{Mid: 0, Name: "无MID", Title: "混音"},
	})

	wantNames := []string{"UP", "编曲", "无MID"}
	wantMids := []int{100, 200}
	wantRoles := []string{"UP主", "合作者"}
	if !reflect.DeepEqual(names, wantNames) {
		t.Fatalf("names = %#v, want %#v", names, wantNames)
	}
	if !reflect.DeepEqual(mids, wantMids) {
		t.Fatalf("mids = %#v, want %#v", mids, wantMids)
	}
	if !reflect.DeepEqual(roles, wantRoles) {
		t.Fatalf("roles = %#v, want %#v", roles, wantRoles)
	}
}
