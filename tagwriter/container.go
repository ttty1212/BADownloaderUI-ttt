package tagwriter

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"

	mp4tag "github.com/Sorrow446/go-mp4tag"
)

// Tags 描述需要写入音频文件的元数据。
// 空字段表示不修改文件中已有的对应字段。
type Tags struct {
	Title       string
	Artist      string
	Comment     string
	Genre       string
	BVID        string
	CoverPath   string
	UpMid       int
	AuthorMids  string
	AuthorRoles string
}

// WriteAuto 根据文件头自动选择标签写入方式：
//   - 以 fLaC 开头：原生 FLAC，写入 Vorbis Comment；
//   - 第 4-8 字节为 ftyp：MP4 容器（含 B站 FLAC-in-MP4 流），写入 MP4 标签。
func WriteAuto(file string, tags Tags) error {
	container, err := detectContainer(file)
	if err != nil {
		return err
	}

	switch container {
	case "flac":
		fields := make(map[string]string)
		if tags.Title != "" {
			fields["TITLE"] = tags.Title
		}
		if tags.Artist != "" {
			fields["ARTIST"] = tags.Artist
		}
		if tags.Comment != "" {
			fields["COMMENT"] = tags.Comment
		}
		if tags.Genre != "" {
			fields["GENRE"] = tags.Genre
		}
		if tags.BVID != "" {
			fields["BVID"] = tags.BVID
			fields["BV号"] = tags.BVID
		}
		if tags.UpMid > 0 {
			fields["BILIBILI_UP_MID"] = strconv.Itoa(tags.UpMid)
		}
		if tags.AuthorMids != "" {
			fields["BILIBILI_AUTHOR_MIDS"] = tags.AuthorMids
		}
		if tags.AuthorRoles != "" {
			fields["BILIBILI_AUTHOR_ROLES"] = tags.AuthorRoles
		}
		return WriteFLAC(file, fields, tags.CoverPath)
	case "mp4":
		return WriteMP4(file, tags)
	case "mp3":
		return WriteMP3(file, tags)
	default:
		return fmt.Errorf("不支持的音频容器: %s", file)
	}
}

func detectContainer(file string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()

	head := make([]byte, 12)
	n, err := io.ReadFull(f, head)
	if err != nil && err != io.ErrUnexpectedEOF {
		return "", err
	}
	head = head[:n]

	if len(head) >= 4 && string(head[:4]) == "fLaC" {
		return "flac", nil
	}
	if len(head) >= 8 && string(head[4:8]) == "ftyp" {
		return "mp4", nil
	}
	if len(head) >= 3 && string(head[:3]) == "ID3" {
		return "mp3", nil
	}
	if len(head) >= 2 && head[0] == 0xFF && head[1]&0xE0 == 0xE0 {
		return "mp3", nil
	}
	return "", nil
}

// WriteMP4 写入 MP4/M4A 标签。BVID 大小写敏感，因此不放入会被
// go-mp4tag 强制大写的 Custom 字段，而是追加到注释中。
func WriteMP4(file string, tags Tags) error {
	comment := tags.Comment
	if tags.BVID != "" {
		for _, label := range []string{"BV号", "BVID"} {
			line := label + ": " + tags.BVID
			if comment == "" {
				comment = line
			} else if !strings.Contains(comment, line) {
				comment += "\n" + line
			}
		}
	}

	mp4Tags := &mp4tag.Tags{
		Title:   tags.Title,
		Artist:  tags.Artist,
		Comment: comment,
		Genre:   tags.Genre,
	}
	custom := make(map[string]string)
	if tags.UpMid > 0 {
		custom["BILIBILI_UP_MID"] = strconv.Itoa(tags.UpMid)
	}
	if tags.AuthorMids != "" {
		custom["BILIBILI_AUTHOR_MIDS"] = tags.AuthorMids
	}
	if tags.AuthorRoles != "" {
		custom["BILIBILI_AUTHOR_ROLES"] = tags.AuthorRoles
	}
	if len(custom) > 0 {
		mp4Tags.Custom = custom
	}

	coverType := uint32(0)
	if tags.CoverPath != "" {
		cover, err := os.ReadFile(tags.CoverPath)
		if err != nil {
			return fmt.Errorf("读取封面失败: %w", err)
		}
		switch http.DetectContentType(cover) {
		case "image/jpeg":
			coverType = mp4CoverJPEG
		case "image/png":
			coverType = mp4CoverPNG
		default:
			return fmt.Errorf("不支持的封面格式: %s", tags.CoverPath)
		}
		mp4Tags.Cover = cover
	}

	if err := mp4tag.Write(file, mp4Tags); err != nil {
		return fmt.Errorf("写入 MP4 标签失败: %w", err)
	}
	if coverType != 0 {
		if err := patchMP4CoverType(file, coverType); err != nil {
			return fmt.Errorf("修正 MP4 封面类型失败: %w", err)
		}
	}
	return nil
}
