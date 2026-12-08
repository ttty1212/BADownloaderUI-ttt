package main

import (
	"bili-audio-downloader/bilibili"
	"fmt"
	"path"
	"strconv"
	"sync"

	wails "github.com/wailsapp/wails/v2/pkg/runtime"
)

var AudioType = struct {
	m4a  string
	mp3  string
	flac string
}{m4a: ".m4a", mp3: ".mp3", flac: ".flac"}

func (a *App) ListDownload(listPath string, opt DownloadOption) error {
	cfg := new(Config)
	err := cfg.Get()
	if err != nil {
		return err
	}

	videoList := new(VideoList)
	err = videoList.Get(listPath)
	if err != nil {
		wails.LogErrorf(a.ctx, "读取视频列表时发生错误：%s", err)
		return err
	}

	if err := ensureFavoritePlaylists(cfg, videoList); err != nil {
		wails.LogErrorf(a.ctx, "生成收藏夹歌单失败：%s", err)
	}

	sem := make(chan struct{}, cfg.DownloadConfig.DownloadThreads+1)
	var wg sync.WaitGroup
	for i, video := range videoList.List {
		wg.Add(1)
		go func(v VideoInformation, num int) {
			sem <- struct{}{}
			defer func() {
				<-sem
				wg.Done()
				wails.EventsEmit(a.ctx, "downloadFinish", v.Meta.SongName)
			}()

			if err := a.downloadOne(cfg, opt, &v, num, false); err != nil {
				wails.LogErrorf(a.ctx, "(队列%d) 下载失败：%s", num, err)
			}
		}(video, i)
	}
	wg.Wait()

	if err := ensureFavoritePlaylists(cfg, videoList); err != nil {
		wails.LogErrorf(a.ctx, "刷新收藏夹歌单失败：%s", err)
	}

	err = videoList.Save(listPath)
	if err != nil {
		return err
	}

	return nil
}

func expectedFormats(cfg *Config, v *VideoInformation) []string {
	formats := make([]string, 0, 4)
	if v.Format != "" {
		formats = append(formats, v.Format)
	}
	if v.IsAudio {
		formats = append(formats, AudioType.m4a)
		if cfg.FileConfig.ConvertFormat {
			formats = append(formats, AudioType.mp3)
		}
		return formats
	}
	if cfg.AudioConfig.Quality == "flac" {
		formats = append(formats, AudioType.flac, AudioType.m4a)
	} else {
		formats = append(formats, AudioType.m4a)
	}
	if cfg.FileConfig.ConvertFormat {
		formats = append(formats, AudioType.mp3)
	}
	return formats
}

// downloadOne 下载、转码、写标签并输出单个条目。
// force 为 true 时跳过已存在检查，用于换源覆盖。
func (a *App) downloadOne(cfg *Config, opt DownloadOption, v *VideoInformation, index int, force bool) error {
	sessdata := ""
	if cfg.Account.UseAccount && cfg.Account.IsLogin {
		sessdata = cfg.Account.SESSDATA
	}

	if !force {
		existing, ok, err := findExistingOutput(cfg, v, index, expectedFormats(cfg, v))
		if err != nil {
			return err
		}
		if ok {
			wails.LogInfof(a.ctx, "跳过已存在的文件: %s", existing)
			return nil
		}
	}

	musicPathAndName := path.Join(cfg.FileConfig.CachePath, "music", strconv.Itoa(v.Cid))
	var downloadErr error
	for attempt := 0; attempt < cfg.DownloadConfig.RetryCount; attempt++ {
		if v.IsAudio {
			audio := new(bilibili.Audio)
			audio.Auid = v.Bvid
			if err := audio.GetStream(sessdata); err != nil {
				downloadErr = err
				wails.LogErrorf(a.ctx, "(队列%d) 获取媒体流时出现错误：%s  (重试 %d )", index, err, attempt+1)
				continue
			}
			v.Format = AudioType.m4a
			if err := bilibili.StreamingDownloader(audio.Stream.StreamLink, musicPathAndName+AudioType.m4a); err != nil {
				downloadErr = err
				wails.LogErrorf(a.ctx, "(队列%d) 下载时出现错误：%s  (重试 %d )", index, err, attempt+1)
				continue
			}
			downloadErr = nil
			break
		}

		if err := v.GetStream(sessdata, cfg.AudioConfig.Quality); err != nil {
			downloadErr = err
			wails.LogErrorf(a.ctx, "(队列%d) 获取媒体流时出现错误：%s  (重试 %d )", index, err, attempt+1)
			continue
		}
		if err := bilibili.StreamingDownloader(v.Audio.Stream, musicPathAndName+v.Format); err != nil {
			downloadErr = err
			wails.LogErrorf(a.ctx, "(队列%d) 下载时出现错误：%s  (重试 %d )", index, err, attempt+1)
			continue
		}
		downloadErr = nil
		break
	}
	if downloadErr != nil {
		return fmt.Errorf("重试 %d 次后仍失败: %w", cfg.DownloadConfig.RetryCount, downloadErr)
	}
	wails.LogInfof(a.ctx, "(队列%d) 下载媒体流成功", index)

	if v.Format == AudioType.m4a && cfg.FileConfig.ConvertFormat {
		wails.LogInfof(a.ctx, "(队列%d) 转码为 MP3", index)
		if err := ConventFile(musicPathAndName+AudioType.m4a, musicPathAndName+AudioType.mp3); err != nil {
			wails.LogErrorf(a.ctx, "(队列%d) 转码文件时发生错误：%s", index, err)
		} else {
			v.Format = AudioType.mp3
			wails.LogInfof(a.ctx, "(队列%d) 转码文件成功", index)
		}
	} else {
		wails.LogInfof(a.ctx, "(队列%d) 无需转码", index)
	}

	if opt.SongCover && v.Meta.Cover != "" {
		coverPath := path.Join(cfg.FileConfig.CachePath, "cover", strconv.Itoa(v.Cid)+".jpg")
		if err := bilibili.SaveFromURL(v.Meta.Cover, coverPath); err != nil {
			wails.LogErrorf(a.ctx, "(队列%d) 保存封面时发生错误：%s", index, err)
		} else {
			wails.LogInfof(a.ctx, "(队列%d) 下载封面成功", index)
		}
	}

	if err := ChangeTag(cfg, &opt, v); err != nil {
		wails.LogErrorf(a.ctx, "(队列%d) 写入元数据时发生错误：%s", index, err)
	} else {
		wails.LogInfof(a.ctx, "(队列%d) 写入元数据成功", index)
	}

	if err := OutputFile(cfg, v, index, v.Format); err != nil {
		return fmt.Errorf("输出文件失败: %w", err)
	}
	wails.LogInfof(a.ctx, "(队列%d) 输出文件成功", index)
	return nil
}
