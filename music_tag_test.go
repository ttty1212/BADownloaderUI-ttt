package main

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bogem/id3v2"
	"github.com/go-flac/flacvorbis"
	flac "github.com/go-flac/go-flac"
)

func TestChangeTagFLAC(t *testing.T) {
	ffmpeg := requireTestFFmpeg(t)
	cfg, v, cover := prepareTagTest(t, ffmpeg, AudioType.flac, "test.flac", "-c:a", "flac")

	opt := &DownloadOption{
		SongName:    true,
		SongCover:   true,
		SongAuthor:  true,
		MultiAuthor: true,
		SongDesc:    true,
		SongTags:    true,
		SongBvid:    true,
	}
	if err := ChangeTag(cfg, opt, v); err != nil {
		t.Fatalf("ChangeTag(FLAC) 失败: %v", err)
	}

	comments, commentBlocks, pictureBlocks := readTestFLAC(t, filepath.Join(cfg.FileConfig.CachePath, "music", "123.flac"))
	if commentBlocks != 1 || pictureBlocks != 1 {
		t.Fatalf("Comment/Picture 块数量 = %d/%d, want 1/1", commentBlocks, pictureBlocks)
	}
	want := map[string]string{
		"TITLE":                 "歌名",
		"ARTIST":                "UP/合作者",
		"COMMENT":               "简介",
		"GENRE":                 "tag1;tag2",
		"BVID":                  "BV1xx411c7mD",
		"BV号":                   "BV1xx411c7mD",
		"BILIBILI_UP_MID":       "100",
		"BILIBILI_AUTHOR_MIDS":  "100,200",
		"BILIBILI_AUTHOR_ROLES": "UP主,作词",
	}
	for key, value := range want {
		if comments[key] != value {
			t.Errorf("%s = %q, want %q", key, comments[key], value)
		}
	}
	if _, err := os.Stat(cover); err != nil {
		t.Fatalf("测试封面不存在: %v", err)
	}
}

func TestChangeTagMP3(t *testing.T) {
	ffmpeg := requireTestFFmpeg(t)
	cfg, v, _ := prepareTagTest(t, ffmpeg, AudioType.mp3, "test.mp3", "-c:a", "libmp3lame", "-b:a", "128k")

	opt := &DownloadOption{
		SongName:   true,
		SongCover:  true,
		SongAuthor: true,
		SongDesc:   true,
		SongTags:   true,
		SongBvid:   true,
	}
	if err := ChangeTag(cfg, opt, v); err != nil {
		t.Fatalf("ChangeTag(MP3) 失败: %v", err)
	}

	tags, err := id3v2.Open(filepath.Join(cfg.FileConfig.CachePath, "music", "123.mp3"), id3v2.Options{Parse: true})
	if err != nil {
		t.Fatalf("打开 MP3 标签失败: %v", err)
	}
	defer tags.Close()

	if tags.Title() != "歌名" {
		t.Errorf("Title = %q, want 歌名", tags.Title())
	}
	if tags.Artist() != "UP" {
		t.Errorf("Artist = %q, want UP", tags.Artist())
	}

	found := map[string]string{}
	for _, frame := range tags.GetFrames("TXXX") {
		if udtf, ok := frame.(id3v2.UserDefinedTextFrame); ok {
			found[udtf.Description] = udtf.Value
		}
	}
	if found["BVID"] != "BV1xx411c7mD" {
		t.Errorf("BVID = %q", found["BVID"])
	}
	if found["BILIBILI_UP_MID"] != "100" {
		t.Errorf("BILIBILI_UP_MID = %q", found["BILIBILI_UP_MID"])
	}
	if found["BILIBILI_AUTHOR_MIDS"] != "100,200" {
		t.Errorf("BILIBILI_AUTHOR_MIDS = %q", found["BILIBILI_AUTHOR_MIDS"])
	}

	if ffprobe, err := exec.LookPath("ffprobe"); err == nil {
		file := filepath.Join(cfg.FileConfig.CachePath, "music", "123.mp3")
		out, err := exec.Command(ffprobe, "-v", "error",
			"-show_entries", "format_tags=comment",
			"-of", "default=noprint_wrappers=1:nokey=1", file).Output()
		if err != nil {
			t.Fatalf("ffprobe 读取 MP3 注释失败: %v", err)
		}
		if !strings.Contains(string(out), "简介") {
			t.Errorf("MP3 注释 = %q", out)
		}
	}
}

func TestChangeTagFLACInMP4(t *testing.T) {
	ffmpeg := requireTestFFmpeg(t)
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("未找到 ffprobe")
	}

	// B站 FLAC 流实际是 MP4 容器 + FLAC 音频。
	cfg, v, _ := prepareTagTest(t, ffmpeg, AudioType.flac, "test.flac", "-c:a", "flac", "-f", "mp4")
	opt := &DownloadOption{
		SongName:    true,
		SongCover:   true,
		SongAuthor:  true,
		MultiAuthor: true,
		SongDesc:    true,
		SongTags:    true,
		SongBvid:    true,
	}
	if err := ChangeTag(cfg, opt, v); err != nil {
		t.Fatalf("ChangeTag(MP4/FLAC) 失败: %v", err)
	}

	file := filepath.Join(cfg.FileConfig.CachePath, "music", "123.flac")
	out, err := exec.Command(ffprobe, "-v", "error",
		"-show_entries", "format_tags", "-of", "json", file).Output()
	if err != nil {
		t.Fatalf("ffprobe 读取标签失败: %v", err)
	}
	var probe struct {
		Format struct {
			Tags map[string]string `json:"tags"`
		} `json:"format"`
	}
	if err := json.Unmarshal(out, &probe); err != nil {
		t.Fatalf("解析 ffprobe 输出失败: %v", err)
	}
	tags := make(map[string]string, len(probe.Format.Tags))
	for key, value := range probe.Format.Tags {
		tags[strings.ToLower(key)] = value
	}
	if tags["title"] != "歌名" || tags["artist"] != "UP/合作者" {
		t.Errorf("标题/作者写入错误: %#v", tags)
	}
	if tags["genre"] != "tag1;tag2" {
		t.Errorf("genre = %q", tags["genre"])
	}
	if !strings.Contains(tags["comment"], "简介") ||
		!strings.Contains(tags["comment"], "BV号: BV1xx411c7mD") ||
		!strings.Contains(tags["comment"], "BVID: BV1xx411c7mD") {
		t.Errorf("comment = %q", tags["comment"])
	}
	foundHidden := false
	for key, value := range tags {
		if strings.Contains(strings.ToLower(key), "bilibili") || value == "100,200" {
			foundHidden = true
			break
		}
	}
	if !foundHidden {
		t.Errorf("未找到隐藏 UID 标签: %#v", tags)
	}
}

func prepareTagTest(t *testing.T, ffmpeg, format, name string, audioArgs ...string) (*Config, *VideoInformation, string) {
	t.Helper()
	dir := t.TempDir()
	musicDir := filepath.Join(dir, "music")
	coverDir := filepath.Join(dir, "cover")
	if err := os.MkdirAll(musicDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(coverDir, 0755); err != nil {
		t.Fatal(err)
	}

	args := []string{"-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.2"}
	args = append(args, audioArgs...)
	args = append(args, filepath.Join(musicDir, "123"+format))
	runTestCommand(t, ffmpeg, args...)

	cover := filepath.Join(coverDir, "123.jpg")
	runTestCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=red:s=32x32:d=1",
		"-frames:v", "1", cover)

	cfg := &Config{}
	cfg.FileConfig.CachePath = dir

	v := &VideoInformation{
		Bvid:   "BV1xx411c7mD",
		Cid:    123,
		Format: format,
	}
	v.Meta.SongName = "歌名"
	v.Meta.Author = "UP"
	v.Meta.Authors = []string{"UP", "合作者"}
	v.Meta.UpMid = 100
	v.Meta.AuthorMids = []int{100, 200}
	v.Meta.AuthorRoles = []string{"UP主", "作词"}
	v.Meta.Desc = "简介"
	v.Meta.Tags = []string{"tag1", "tag2"}

	return cfg, v, cover
}

func requireTestFFmpeg(t *testing.T) string {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("未找到 ffmpeg")
	}
	return ffmpeg
}

func runTestCommand(t *testing.T, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s 执行失败: %v\n%s", name, err, out)
	}
}

func readTestFLAC(t *testing.T, file string) (map[string]string, int, int) {
	t.Helper()
	f, err := flac.ParseFile(file)
	if err != nil {
		t.Fatalf("解析 FLAC 失败: %v", err)
	}
	comments := map[string]string{}
	commentBlocks := 0
	pictureBlocks := 0
	for _, block := range f.Meta {
		switch block.Type {
		case flac.VorbisComment:
			commentBlocks++
			if commentBlocks > 1 {
				continue
			}
			cmts, err := flacvorbis.ParseFromMetaDataBlock(*block)
			if err != nil {
				t.Fatalf("解析 Vorbis Comment 失败: %v", err)
			}
			for _, comment := range cmts.Comments {
				parts := strings.SplitN(comment, "=", 2)
				if len(parts) == 2 {
					comments[strings.ToUpper(parts[0])] = parts[1]
				}
			}
		case flac.Picture:
			pictureBlocks++
		}
	}
	return comments, commentBlocks, pictureBlocks
}
