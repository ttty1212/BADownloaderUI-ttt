package tagwriter

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/bogem/id3v2"
	"github.com/go-flac/flacvorbis"
	flac "github.com/go-flac/go-flac"
)

const testBVID = "BV1xx411c7mD"

func TestWriteFLACFieldsAndCover(t *testing.T) {
	ffmpeg := requireFFmpeg(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "test.flac")
	cover := filepath.Join(dir, "cover.jpg")

	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.2",
		"-c:a", "flac", file)
	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=red:s=32x32:d=1",
		"-frames:v", "1", cover)

	fields := map[string]string{
		"TITLE":   "测试标题",
		"ARTIST":  "测试作者",
		"COMMENT": "这是简介",
		"GENRE":   "标签1;标签2",
		"BVID":    testBVID,
		"BV号":     testBVID,
	}
	if err := WriteFLAC(file, fields, cover); err != nil {
		t.Fatalf("WriteFLAC 失败: %v", err)
	}

	comments, commentBlocks, pictureBlocks := readFLAC(t, file)
	if commentBlocks != 1 {
		t.Fatalf("Vorbis Comment 块数量 = %d, want 1", commentBlocks)
	}
	if pictureBlocks != 1 {
		t.Fatalf("Picture 块数量 = %d, want 1", pictureBlocks)
	}
	for key, want := range fields {
		if got := comments[strings.ToUpper(key)]; got != want {
			t.Errorf("%s = %q, want %q", key, got, want)
		}
	}

	// 再次写入时不应产生重复的 Comment 块，并应保留未更新的字段与封面。
	if err := WriteFLAC(file, map[string]string{"TITLE": "新标题"}, ""); err != nil {
		t.Fatalf("第二次 WriteFLAC 失败: %v", err)
	}
	comments, commentBlocks, pictureBlocks = readFLAC(t, file)
	if commentBlocks != 1 {
		t.Fatalf("第二次写入后 Comment 块数量 = %d, want 1", commentBlocks)
	}
	if pictureBlocks != 1 {
		t.Fatalf("第二次写入后 Picture 块数量 = %d, want 1", pictureBlocks)
	}
	if comments["TITLE"] != "新标题" {
		t.Errorf("TITLE = %q, want 新标题", comments["TITLE"])
	}
	if comments["ARTIST"] != "测试作者" || comments["BVID"] != testBVID || comments["BV号"] != testBVID {
		t.Errorf("未更新的字段丢失: %#v", comments)
	}

	if ffprobe, err := exec.LookPath("ffprobe"); err == nil {
		out, err := exec.Command(ffprobe, "-v", "error",
			"-show_entries", "format_tags", "-of", "default=noprint_wrappers=1", file).Output()
		if err != nil {
			t.Fatalf("ffprobe 读取 FLAC 标签失败: %v", err)
		}
		for _, want := range []string{"TAG:BVID=" + testBVID, "TAG:BV号=" + testBVID} {
			if !strings.Contains(string(out), want) {
				t.Errorf("ffprobe 标签缺少 %q: %s", want, out)
			}
		}
	}

	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-i", file, "-f", "null", "-")
}

func TestWriteMP3Tags(t *testing.T) {
	ffmpeg := requireFFmpeg(t)
	file := filepath.Join(t.TempDir(), "test.mp3")
	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.2",
		"-c:a", "libmp3lame", "-b:a", "128k", file)

	if err := WriteMP3(file, Tags{BVID: testBVID}); err != nil {
		t.Fatalf("WriteMP3 失败: %v", err)
	}

	tags, err := id3v2.Open(file, id3v2.Options{Parse: true})
	if err != nil {
		t.Fatalf("打开 MP3 标签失败: %v", err)
	}
	defer tags.Close()

	got := map[string]string{}
	for _, frame := range tags.GetFrames("TXXX") {
		if udtf, ok := frame.(id3v2.UserDefinedTextFrame); ok {
			got[udtf.Description] = udtf.Value
		}
	}
	if got["BVID"] != testBVID {
		t.Errorf("BVID = %q, want %q", got["BVID"], testBVID)
	}
	if got["BV号"] != testBVID {
		t.Errorf("BV号 = %q, want %q", got["BV号"], testBVID)
	}
}

func TestWriteMP4Tags(t *testing.T) {
	ffmpeg := requireFFmpeg(t)
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("未找到 ffprobe")
	}

	file := filepath.Join(t.TempDir(), "test.m4a")
	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.2",
		"-c:a", "aac", "-b:a", "128k", file)

	if err := WriteMP4(file, Tags{Comment: "这是简介", BVID: testBVID}); err != nil {
		t.Fatalf("WriteMP4 失败: %v", err)
	}

	out, err := exec.Command(ffprobe, "-v", "error",
		"-show_entries", "format_tags=comment",
		"-of", "default=noprint_wrappers=1:nokey=1", file).Output()
	if err != nil {
		t.Fatalf("ffprobe 失败: %v", err)
	}
	comment := string(out)
	if !strings.Contains(comment, "BV号: "+testBVID) || !strings.Contains(comment, "BVID: "+testBVID) {
		t.Errorf("注释中缺少 BV 号/BVID: %q", comment)
	}
}

func TestWriteAutoMP4FLAC(t *testing.T) {
	ffmpeg := requireFFmpeg(t)
	ffprobe, err := exec.LookPath("ffprobe")
	if err != nil {
		t.Skip("未找到 ffprobe")
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "bili-flac.flac")
	cover := filepath.Join(dir, "cover.jpg")

	// B站 FLAC 流实际是 MP4 容器 + FLAC 音频，扩展名却是 .flac。
	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "sine=frequency=440:duration=0.2",
		"-c:a", "flac", "-f", "mp4", file)
	runCommand(t, ffmpeg, "-hide_banner", "-loglevel", "error", "-y",
		"-f", "lavfi", "-i", "color=c=blue:s=32x32:d=1",
		"-frames:v", "1", cover)

	tags := Tags{
		Title:     "标题",
		Artist:    "作者",
		Comment:   "简介",
		Genre:     "标签",
		BVID:      testBVID,
		CoverPath: cover,
	}
	if err := WriteAuto(file, tags); err != nil {
		t.Fatalf("WriteAuto 失败: %v", err)
	}

	out, err := exec.Command(ffprobe, "-v", "error",
		"-show_entries", "format_tags", "-of", "json", file).Output()
	if err != nil {
		t.Fatalf("ffprobe 读取标签失败: %v", err)
	}
	for _, want := range []string{"标题", "作者", "简介", "标签", "BV号: " + testBVID, "BVID: " + testBVID} {
		if !strings.Contains(string(out), want) {
			t.Errorf("MP4/FLAC 标签缺少 %q: %s", want, out)
		}
	}

	streams, err := exec.Command(ffprobe, "-v", "error",
		"-show_entries", "stream=codec_name", "-of", "csv=p=0", file).Output()
	if err != nil {
		t.Fatalf("ffprobe 读取流失败: %v", err)
	}
	if !strings.Contains(string(streams), "flac") {
		t.Errorf("音频编码被破坏，未找到 flac 流: %s", streams)
	}
	if !strings.Contains(string(streams), "mjpeg") {
		t.Errorf("未写入封面流: %s", streams)
	}
}

func requireFFmpeg(t *testing.T) string {
	t.Helper()
	ffmpeg, err := exec.LookPath("ffmpeg")
	if err != nil {
		t.Skip("未找到 ffmpeg")
	}
	return ffmpeg
}

func runCommand(t *testing.T, name string, args ...string) {
	t.Helper()
	cmd := exec.Command(name, args...)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("%s 执行失败: %v\n%s", name, err, out)
	}
}

func readFLAC(t *testing.T, file string) (map[string]string, int, int) {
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
	if _, err := os.Stat(file); err != nil {
		t.Fatalf("文件不存在: %v", err)
	}
	return comments, commentBlocks, pictureBlocks
}
