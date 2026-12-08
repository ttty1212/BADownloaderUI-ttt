package main

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
	"path"
	"path/filepath"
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

func outputRootFor(cfg *Config, v *VideoInformation) string {
	root := cfg.FileConfig.DownloadPath
	if v.FavID > 0 {
		title := CheckFileName(strings.TrimSpace(v.FavTitle))
		if title == "" {
			title = "收藏夹"
		}
		root = filepath.Join(root, fmt.Sprintf("%s_%d", title, v.FavID))
	}
	return root
}

// RenderOutputPath 按文件名模板计算最终输出路径。
// 收藏夹条目使用 FavOrder，其他来源沿用列表下标；finalFormat 必须是最终扩展名。
func RenderOutputPath(cfg *Config, v *VideoInformation, index int, finalFormat string) (string, error) {
	if finalFormat == "" {
		finalFormat = v.Format
	}
	tmpl, err := template.New("filename").Parse(cfg.FileConfig.FileNameTemplate)
	if err != nil {
		return "", err
	}

	fileName := FileName{
		Title:    v.Title,
		Subtitle: v.PageTitle,
		Quality:  "hires",
		ID:       index,
		Format:   finalFormat,
	}
	if v.FavOrder > 0 {
		fileName.ID = v.FavOrder
	}
	if !v.IsAudio {
		fileName.Bvid = v.Bvid
	}
	if finalFormat != AudioType.flac {
		fileName.Quality = "normal"
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, fileName); err != nil {
		return "", err
	}

	root, err := filepath.Abs(outputRootFor(cfg, v))
	if err != nil {
		return "", err
	}
	dest, err := filepath.Abs(filepath.Join(root, output.String()))
	if err != nil {
		return "", err
	}
	rel, err := filepath.Rel(root, dest)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) || filepath.IsAbs(rel) {
		return "", fmt.Errorf("输出路径超出下载目录: %s", output.String())
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return "", err
	}
	return dest, nil
}

// findExistingOutput 按候选最终格式检查是否已有输出文件。
func findExistingOutput(cfg *Config, v *VideoInformation, index int, formats []string) (string, bool, error) {
	seen := make(map[string]bool, len(formats))
	for _, format := range formats {
		if format == "" || seen[format] {
			continue
		}
		seen[format] = true
		dest, err := RenderOutputPath(cfg, v, index, format)
		if err != nil {
			return "", false, err
		}
		if IsFileExists(dest) {
			return dest, true, nil
		}
	}
	return "", false, nil
}

// 输出文件
func OutputFile(cfg *Config, v *VideoInformation, index int, finalFormat string) error {
	destPath, err := RenderOutputPath(cfg, v, index, finalFormat)
	if err != nil {
		return err
	}
	sourcePath := path.Join(cfg.FileConfig.CachePath, "music", strconv.Itoa(v.Cid)+v.Format)
	return moveFile(sourcePath, destPath)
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
