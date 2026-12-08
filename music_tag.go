package main

import (
	"bytes"
	"html/template"
	"os"
	"path"
	"strconv"
	"strings"

	"bili-audio-downloader/tagwriter"
)

// 修改 TAG
func ChangeTag(cfg *Config, opt *DownloadOption, v *VideoInformation) error {

	// 准备参数
	file := cfg.FileConfig.CachePath + "/music/" + strconv.Itoa(v.Cid) + v.Format
	songCover := cfg.FileConfig.CachePath + "/cover/" + strconv.Itoa(v.Cid) + ".jpg"
	songName := v.Meta.SongName
	songAuthor := v.Meta.Author
	songComment := ""
	if opt.SongDesc {
		songComment = v.Meta.Desc
	}
	songGenre := ""
	if opt.SongTags && len(v.Meta.Tags) > 0 {
		songGenre = strings.Join(v.Meta.Tags, ";")
	}
	bvid := ""
	if opt.SongBvid && !v.IsAudio {
		bvid = v.Bvid
	}

	// 使用容器感知写入器：
	// B站 FLAC 流实际可能是 MP4 容器 + FLAC 音频，不能只按扩展名判断。
	writeTags := tagwriter.Tags{
		Comment: songComment,
		Genre:   songGenre,
		BVID:    bvid,
	}
	writeTags.UpMid = v.Meta.UpMid
	if len(v.Meta.AuthorMids) > 0 {
		writeTags.AuthorMids = joinInts(v.Meta.AuthorMids, ",")
		writeTags.AuthorRoles = strings.Join(v.Meta.AuthorRoles, ",")
	}
	if opt.SongName && songName != "" {
		writeTags.Title = songName
	}
	if opt.MultiAuthor && len(v.Meta.Authors) > 0 {
		writeTags.Artist = strings.Join(v.Meta.Authors, "/")
	} else if opt.SongAuthor && songAuthor != "" {
		writeTags.Artist = songAuthor
	}
	if opt.SongCover && IsFileExists(songCover) {
		writeTags.CoverPath = songCover
	}
	return tagwriter.WriteAuto(file, writeTags)
}

func joinInts(values []int, sep string) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, sep)
}

type FileName struct {
	Title    string
	Subtitle string
	Quality  string
	ID       int
	Bvid     string
	Format   string
}

// 输出文件
func OutputFile(cfg *Config, v *VideoInformation, fileName FileName) error {
	// 处理模板和生成文件名
	tmpl, err := template.New("filename").Parse(cfg.FileConfig.FileNameTemplate)
	if err != nil {
		return err
	}

	var output bytes.Buffer
	err = tmpl.Execute(&output, fileName)
	if err != nil {
		return err
	}

	// 添加路径
	sourcePath := path.Join(cfg.FileConfig.CachePath, "music", strconv.Itoa(v.Cid)+v.Format)
	destPath := path.Join(cfg.FileConfig.DownloadPath, output.String())

	// 重命名歌曲文件并移动位置
	err = os.Rename(sourcePath, destPath)
	if err != nil {
		return err
	}
	return nil
}

// 修改 TAG（单音频）
func SingleChangeTag(cfg *Config, opt *DownloadOption, auid, songName, songAuthor string) error {

	// 准备参数
	file := cfg.FileConfig.CachePath + "/single/music/" + auid + AudioType.m4a
	songCover := cfg.FileConfig.CachePath + "/single/cover/" + auid + ".jpg"

	writeTags := tagwriter.Tags{}
	if opt.SongName {
		writeTags.Title = songName
	}
	if opt.SongAuthor {
		writeTags.Artist = songAuthor
	}
	if opt.SongCover && IsFileExists(songCover) {
		writeTags.CoverPath = songCover
	}
	return tagwriter.WriteAuto(file, writeTags)
}

// 输出文件
func SingleOutputFile(cfg *Config, uuid, Title string) error {

	sourcePath := path.Join(cfg.FileConfig.CachePath, "single/music", uuid+AudioType.m4a)
	destPath := path.Join(cfg.FileConfig.DownloadPath, Title+AudioType.mp3)

	// 重命名歌曲文件并移动位置
	err := os.Rename(sourcePath, destPath)
	if err != nil {
		return err
	}
	return nil
}
