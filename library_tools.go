package main

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type LibraryResult struct {
	Path     string   `json:"path"`
	Total    int      `json:"total"`
	Success  int      `json:"success"`
	Skipped  int      `json:"skipped"`
	Failed   int      `json:"failed"`
	Warnings []string `json:"warnings"`
	Errors   []string `json:"errors"`
}

type RenamePreview struct {
	OldName      string `json:"old_name"`
	NewName      string `json:"new_name"`
	Reason       string `json:"reason"`
	TargetExists bool   `json:"target_exists"`
}

var audioExtensions = map[string]bool{
	".mp3":  true,
	".flac": true,
	".wav":  true,
	".ogg":  true,
	".aac":  true,
	".m4a":  true,
	".wma":  true,
}

var (
	m3uScriptPattern   = regexp.MustCompile(`^(\d+)_\s*(.+?)「\((.*?)\)」$`)
	m3uTemplatePattern = regexp.MustCompile(`^(\d+)_\s*(.*)[\(（](.*?)[\)）](?:_[^_]*)?$`)

	dupScriptIDPattern   = regexp.MustCompile(`^(\d+_\s*)(.+?)「\((.*?)\)」$`)
	dupTemplateIDPattern = regexp.MustCompile(`^(\d+_\s*)(.*)[\(（](.*?)[\)）](_[^_]*)?$`)
	dupScriptPattern     = regexp.MustCompile(`^(.+?)「\((.*?)\)」$`)
)

func isAudioFile(name string) bool {
	return audioExtensions[strings.ToLower(filepath.Ext(name))]
}

func stemOf(name string) string {
	return strings.TrimSuffix(name, filepath.Ext(name))
}

// parseM3UEntry 解析 "ID_标题「(分P)」" 或文件名模板 "ID_标题(分P)_质量"。
func parseM3UEntry(name string) (int, string, string, bool) {
	stem := stemOf(name)
	if match := m3uScriptPattern.FindStringSubmatch(stem); match != nil {
		id, err := strconv.Atoi(match[1])
		if err != nil {
			return 0, "", "", false
		}
		return id, strings.TrimSpace(match[2]), strings.TrimSpace(match[3]), true
	}
	if match := m3uTemplatePattern.FindStringSubmatch(stem); match != nil {
		id, err := strconv.Atoi(match[1])
		if err != nil {
			return 0, "", "", false
		}
		return id, strings.TrimSpace(match[2]), strings.TrimSpace(match[3]), true
	}
	return 0, "", "", false
}

func compactText(value string) string {
	return strings.Join(strings.Fields(value), "")
}

func duplicateReason(title, subtitle string) (string, bool) {
	title = strings.TrimSpace(title)
	subtitle = strings.TrimSpace(subtitle)
	if title == "" || subtitle == "" {
		return "", false
	}
	titleCompact := compactText(title)
	subtitleCompact := compactText(subtitle)
	switch {
	case title == subtitle:
		return "标题与分集标题相同", true
	case titleCompact == subtitleCompact:
		return "标题与分集标题仅空白不同", true
	case strings.Contains(titleCompact, subtitleCompact):
		return "标题包含分集标题", true
	case strings.Contains(subtitleCompact, titleCompact):
		return "分集标题包含标题", true
	}
	return "", false
}

func duplicatePreviewFor(name string) (string, string, bool) {
	stem := stemOf(name)
	if match := dupScriptIDPattern.FindStringSubmatch(stem); match != nil {
		reason, ok := duplicateReason(match[2], match[3])
		if !ok {
			return "", "", false
		}
		return match[1] + strings.TrimSpace(match[2]) + "「()」", reason, true
	}
	if match := dupTemplateIDPattern.FindStringSubmatch(stem); match != nil {
		reason, ok := duplicateReason(match[2], match[3])
		if !ok {
			return "", "", false
		}
		return match[1] + strings.TrimSpace(match[2]) + "()" + match[4], reason, true
	}
	if match := dupScriptPattern.FindStringSubmatch(stem); match != nil {
		reason, ok := duplicateReason(match[1], match[2])
		if !ok {
			return "", "", false
		}
		return strings.TrimSpace(match[1]) + "「()」", reason, true
	}
	return "", "", false
}

// GenerateM3U 扫描目录第一层音频文件，按文件名序数生成 M3U。
func GenerateM3U(dir string) (LibraryResult, error) {
	result := LibraryResult{Path: dir}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return result, err
	}

	type item struct {
		id       int
		filename string
		title    string
		subtitle string
	}
	items := make([]item, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || !isAudioFile(entry.Name()) {
			continue
		}
		result.Total++
		id, title, subtitle, ok := parseM3UEntry(entry.Name())
		if !ok {
			result.Skipped++
			result.Warnings = append(result.Warnings, fmt.Sprintf("跳过不符合格式的文件: %s", entry.Name()))
			continue
		}
		items = append(items, item{id: id, filename: entry.Name(), title: title, subtitle: subtitle})
	}

	sort.SliceStable(items, func(i, j int) bool {
		if items[i].id != items[j].id {
			return items[i].id < items[j].id
		}
		return items[i].filename < items[j].filename
	})

	var builder strings.Builder
	builder.WriteString("#EXTM3U\n")
	builder.WriteString("#EXTENC: UTF-8\n\n")
	for _, item := range items {
		display := fmt.Sprintf("%d_%s", item.id, item.title)
		if item.subtitle != "" {
			display += " (" + item.subtitle + ")"
		}
		builder.WriteString("#EXTINF:0,")
		builder.WriteString(display)
		builder.WriteString("\n")
		builder.WriteString(item.filename)
		builder.WriteString("\n")
	}

	outputName := "playlist_" + filepath.Base(filepath.Clean(dir)) + ".m3u"
	outputPath := filepath.Join(dir, outputName)
	if err := writeFileAtomic(outputPath, []byte(builder.String()), 0644); err != nil {
		return result, err
	}
	result.Path = outputPath
	result.Success = len(items)
	return result, nil
}

// PreviewDuplicateTitles 预览标题与分集标题重复的文件。
func PreviewDuplicateTitles(dir string) ([]RenamePreview, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	previews := make([]RenamePreview, 0)
	for _, entry := range entries {
		if entry.IsDir() || !isAudioFile(entry.Name()) {
			continue
		}
		newStem, reason, ok := duplicatePreviewFor(entry.Name())
		if !ok {
			continue
		}
		newName := newStem + filepath.Ext(entry.Name())
		if newName == entry.Name() {
			continue
		}
		previews = append(previews, RenamePreview{
			OldName:      entry.Name(),
			NewName:      newName,
			Reason:       reason,
			TargetExists: IsFileExists(filepath.Join(dir, newName)),
		})
	}
	sort.SliceStable(previews, func(i, j int) bool {
		return previews[i].OldName < previews[j].OldName
	})
	return previews, nil
}

func safeLibraryName(name string) bool {
	if name == "" || name != filepath.Base(name) {
		return false
	}
	return !strings.ContainsAny(name, `/\`)
}

// ApplyDuplicateTitleFixes 执行用户确认后的重命名。
func ApplyDuplicateTitleFixes(dir string, previews []RenamePreview) (LibraryResult, error) {
	result := LibraryResult{Path: dir}
	for _, preview := range previews {
		result.Total++
		if !safeLibraryName(preview.OldName) || !safeLibraryName(preview.NewName) || preview.OldName == preview.NewName {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("文件名无效: %s -> %s", preview.OldName, preview.NewName))
			continue
		}
		source := filepath.Join(dir, preview.OldName)
		target := filepath.Join(dir, preview.NewName)
		if IsFileExists(target) {
			result.Skipped++
			result.Warnings = append(result.Warnings, fmt.Sprintf("目标已存在，跳过: %s", preview.NewName))
			continue
		}
		if !IsFileExists(source) {
			result.Skipped++
			result.Warnings = append(result.Warnings, fmt.Sprintf("源文件不存在，跳过: %s", preview.OldName))
			continue
		}
		if err := os.Rename(source, target); err != nil {
			result.Failed++
			result.Errors = append(result.Errors, fmt.Sprintf("重命名失败: %s -> %s: %v", preview.OldName, preview.NewName, err))
			continue
		}
		result.Success++
	}
	return result, nil
}
