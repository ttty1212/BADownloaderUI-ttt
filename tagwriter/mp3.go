package tagwriter

import (
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/bogem/id3v2"
)

// WriteMP3 写入 MP3 的 ID3v2 标签。
func WriteMP3(file string, tags Tags) error {
	tag, err := id3v2.Open(file, id3v2.Options{Parse: true})
	if err != nil {
		return fmt.Errorf("打开 MP3 标签失败: %w", err)
	}
	defer tag.Close()

	if tags.Title != "" {
		tag.SetTitle(tags.Title)
	}
	if tags.Artist != "" {
		tag.SetArtist(tags.Artist)
	}
	if tags.Genre != "" {
		tag.SetGenre(tags.Genre)
	}
	if tags.Comment != "" {
		tag.AddCommentFrame(id3v2.CommentFrame{
			Encoding:    id3v2.EncodingUTF8,
			Language:    "eng",
			Description: "",
			Text:        tags.Comment,
		})
	}
	if tags.BVID != "" {
		tag.AddUserDefinedTextFrame(id3v2.UserDefinedTextFrame{
			Encoding:    id3v2.EncodingUTF8,
			Description: "BVID",
			Value:       tags.BVID,
		})
		tag.AddUserDefinedTextFrame(id3v2.UserDefinedTextFrame{
			Encoding:    id3v2.EncodingUTF8,
			Description: "BV号",
			Value:       tags.BVID,
		})
	}
	if tags.CoverPath != "" {
		cover, err := os.ReadFile(tags.CoverPath)
		if err != nil {
			return fmt.Errorf("读取封面失败: %w", err)
		}
		mime := http.DetectContentType(cover)
		if !strings.HasPrefix(mime, "image/") {
			return fmt.Errorf("封面不是有效图片: %s", tags.CoverPath)
		}
		tag.AddAttachedPicture(id3v2.PictureFrame{
			Encoding:    id3v2.EncodingUTF8,
			MimeType:    mime,
			PictureType: id3v2.PTFrontCover,
			Description: "Front cover",
			Picture:     cover,
		})
	}

	if err := tag.Save(); err != nil {
		return fmt.Errorf("保存 MP3 标签失败: %w", err)
	}
	return nil
}
