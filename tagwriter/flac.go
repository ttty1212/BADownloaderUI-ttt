package tagwriter

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-flac/flacpicture"
	"github.com/go-flac/flacvorbis"
	flac "github.com/go-flac/go-flac"
)

// WriteFLAC 写入 FLAC 的 Vorbis Comment 与封面。
//
// fields 的键为 Vorbis Comment 字段名（大小写不敏感），值为字段内容；
// 仅写入非空字段。未在 fields 中出现的已有字段会原样保留。
// coverPath 非空时会替换文件中的封面图片。
func WriteFLAC(file string, fields map[string]string, coverPath string) error {
	f, err := flac.ParseFile(file)
	if err != nil {
		return fmt.Errorf("解析 FLAC 失败: %w", err)
	}

	existing := firstVorbisComment(f.Meta)

	managed := make(map[string]bool, len(fields))
	for key := range fields {
		managed[strings.ToUpper(key)] = true
	}

	cmts := flacvorbis.New()
	if existing != nil && existing.Vendor != "" {
		cmts.Vendor = existing.Vendor
	}
	if existing != nil {
		for _, comment := range existing.Comments {
			parts := strings.SplitN(comment, "=", 2)
			if len(parts) != 2 {
				continue
			}
			if managed[strings.ToUpper(parts[0])] {
				continue
			}
			cmts.Comments = append(cmts.Comments, comment)
		}
	}
	for key, value := range fields {
		if value == "" {
			continue
		}
		cmts.Comments = append(cmts.Comments, strings.ToUpper(key)+"="+value)
	}

	meta := make([]*flac.MetaDataBlock, 0, len(f.Meta)+2)
	for _, block := range f.Meta {
		switch block.Type {
		case flac.VorbisComment:
			// 统一重建，确保文件中只有一个 Vorbis Comment 块。
			continue
		case flac.Picture:
			// 指定新封面时替换旧封面，否则保留原封面。
			if coverPath != "" {
				continue
			}
		}
		meta = append(meta, block)
	}

	commentBlock := cmts.Marshal()
	meta = append(meta, &commentBlock)

	if coverPath != "" {
		pictureBlock, err := newPictureBlock(coverPath)
		if err != nil {
			return err
		}
		meta = append(meta, pictureBlock)
	}

	f.Meta = meta
	if err := saveAtomic(file, f.Marshal()); err != nil {
		return fmt.Errorf("保存 FLAC 失败: %w", err)
	}
	return nil
}

func firstVorbisComment(meta []*flac.MetaDataBlock) *flacvorbis.MetaDataBlockVorbisComment {
	for _, block := range meta {
		if block.Type == flac.VorbisComment {
			comments, err := flacvorbis.ParseFromMetaDataBlock(*block)
			if err == nil {
				return comments
			}
		}
	}
	return nil
}

func newPictureBlock(coverPath string) (*flac.MetaDataBlock, error) {
	data, err := os.ReadFile(coverPath)
	if err != nil {
		return nil, fmt.Errorf("读取封面失败: %w", err)
	}
	mime := http.DetectContentType(data)
	if !strings.HasPrefix(mime, "image/") {
		return nil, fmt.Errorf("封面不是有效图片: %s", coverPath)
	}
	picture, err := flacpicture.NewFromImageData(flacpicture.PictureTypeFrontCover, "Front cover", data, mime)
	if err != nil {
		return nil, fmt.Errorf("解析封面失败: %w", err)
	}
	block := picture.Marshal()
	return &block, nil
}

func saveAtomic(file string, data []byte) error {
	dir := filepath.Dir(file)
	tmp, err := os.CreateTemp(dir, ".badl-tag-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if info, err := os.Stat(file); err == nil {
		_ = os.Chmod(tmpName, info.Mode())
	}
	return os.Rename(tmpName, file)
}
