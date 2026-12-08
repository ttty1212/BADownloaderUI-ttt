package tagwriter

import (
	"encoding/binary"
	"fmt"
	"os"
)

const (
	mp4CoverJPEG = 13
	mp4CoverPNG  = 14
)

// patchMP4CoverType 修正 go-mp4tag 写入的 covr/data atom 数据类型。
// go-mp4tag 统一写成 binary(0)，ffmpeg 等工具会报 “Unknown cover type”。
func patchMP4CoverType(file string, coverType uint32) error {
	data, err := os.ReadFile(file)
	if err != nil {
		return err
	}
	path := []string{"moov", "udta", "meta", "ilst", "covr", "data"}
	if !patchBoxPath(data, 0, len(data), path, coverType) {
		return fmt.Errorf("未找到 MP4 封面 atom")
	}
	mode := os.FileMode(0644)
	if info, err := os.Stat(file); err == nil {
		mode = info.Mode()
	}
	return os.WriteFile(file, data, mode)
}

func patchBoxPath(data []byte, start, end int, path []string, coverType uint32) bool {
	if len(path) == 0 || start >= end {
		return false
	}
	target := path[0]
	for pos := start; pos+8 <= end; {
		size := int(binary.BigEndian.Uint32(data[pos : pos+4]))
		boxType := string(data[pos+4 : pos+8])
		header := 8

		if size == 1 {
			if pos+16 > end {
				return false
			}
			size = int(binary.BigEndian.Uint64(data[pos+8 : pos+16]))
			header = 16
		} else if size == 0 {
			size = end - pos
		}
		if size < header || pos+size > end {
			return false
		}

		if boxType == target {
			if len(path) == 1 {
				if pos+header+4 > pos+size {
					return false
				}
				binary.BigEndian.PutUint32(data[pos+header:pos+header+4], coverType)
				return true
			}

			childStart := pos + header
			if boxType == "meta" {
				childStart += 4
			}
			if patchBoxPath(data, childStart, pos+size, path[1:], coverType) {
				return true
			}
		}
		pos += size
	}
	return false
}
