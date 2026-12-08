package main

import (
	"bili-audio-downloader/bilibili"
	"errors"
	"strconv"
	"strings"

	"github.com/tidwall/gjson"
)

// 视频列表
type VideoList struct {
	Count int `json:"count"`
	List  []VideoInformation
}

// 视频数据结构
type VideoInformation struct {
	Bvid      string `json:"bvid"`
	Cid       int    `json:"cid"`
	Title     string `json:"title"`
	PageTitle string `json:"page_title"`
	Format    string `json:"format"`
	PartId    int    `json:"part_id"`
	IsAudio   bool   `json:"is_audio"`
	Delete    bool   `json:"delete"`
	Audio     AudioInformation
	Meta      MetaInformation

	FavID     int    `json:"fav_id,omitempty"`
	FavTitle  string `json:"fav_title,omitempty"`
	FavTime   int64  `json:"fav_time,omitempty"`
	FavOrder  int    `json:"fav_order,omitempty"`
	MediaID   int    `json:"media_id,omitempty"`
	MediaType string `json:"media_type,omitempty"`
	Status    string `json:"status,omitempty"`

	TagsWarning string `json:"tags_warning,omitempty"`
}
type AudioInformation struct {
	Quality int    `json:"quality"`
	Stream  string `json:"stream"`
}
type MetaInformation struct {
	SongName    string   `json:"song_name"`
	Cover       string   `json:"cover"`
	Author      string   `json:"author"`
	Authors     []string `json:"authors"`      // 所有合作者（含UP主）
	AuthorMids  []int    `json:"author_mids"`  // 有 MID 的作者，与 AuthorRoles 等长
	AuthorRoles []string `json:"author_roles"` // 作者分工，与 AuthorMids 等长
	UpMid       int      `json:"up_mid"`       // UP 主 MID
	Desc        string   `json:"desc"`         // 视频简介
	Tags        []string `json:"tags"`         // 视频标签
	TagsWarning string   `json:"tags_warning,omitempty"`
	Lyrics_path string   `json:"lyrics_path"`
}

// buildAuthors 构建作者名称、UID 与分工列表。
// UP 主固定第一；有 MID 的作者进入 mids/roles，无 MID 的作者只保留名称。
func buildAuthors(upName string, upMid int, staff []bilibili.StaffInfo) (names []string, mids []int, roles []string) {
	upName = strings.TrimSpace(upName)
	if upName == "" {
		upName = "未知UP主"
	}
	names = append(names, upName)
	if upMid > 0 {
		mids = append(mids, upMid)
		roles = append(roles, "UP主")
	}

	seenMids := make(map[int]bool)
	if upMid > 0 {
		seenMids[upMid] = true
	}
	seenNames := make(map[string]bool)
	seenNames[upName] = true

	for _, member := range staff {
		name := strings.TrimSpace(member.Name)
		if name == "" {
			continue
		}
		if member.Mid > 0 && seenMids[member.Mid] {
			continue
		}
		if member.Mid <= 0 && seenNames[name] {
			continue
		}

		names = append(names, name)
		if member.Mid > 0 {
			seenMids[member.Mid] = true
			role := strings.TrimSpace(member.Title)
			if role == "" {
				role = "合作者"
			}
			mids = append(mids, member.Mid)
			roles = append(roles, role)
		} else {
			seenNames[name] = true
		}
	}

	return names, mids, roles
}

// 向列表中添加一个项目
func (list *VideoList) Add(video *VideoInformation) {
	list.List = append(list.List, *video)
	list.Count++
}

// 向列表中添加一个视频
func (VideoList *VideoList) AddVideo(sessdata, bvid string, downloadCompilation bool) error {
	// 查询视频信息
	video := new(bilibili.Video)
	err := video.Query(sessdata, bvid)
	if err != nil {
		return err
	}

	// 获取视频标签
	tags, tagErr := bilibili.GetVideoTags(bvid, sessdata)
	if tagErr == nil {
		video.Meta.Tags = tags
	}

	// 处理分集数量
	var total int = 1
	if downloadCompilation {
		total = len(video.Videos)
	}

	// 保存信息
	for i := 0; i < total; i++ {
		var list VideoInformation
		list.Bvid = video.Bvid
		list.Cid = video.Videos[i].Cid
		list.PartId = i + 1
		list.Title = CheckFileName(video.Meta.Title)
		list.PageTitle = CheckFileName(video.Videos[i].Part)
		list.Format = AudioType.m4a
		// 元数据
		list.Meta.Cover = video.Meta.Cover
		list.Meta.Author = video.Up.Name
		list.Meta.Desc = video.Meta.Desc
		list.Meta.Tags = video.Meta.Tags
		list.Meta.Authors, list.Meta.AuthorMids, list.Meta.AuthorRoles = buildAuthors(
			video.Up.Name, video.Up.Mid, video.Up.Staff,
		)
		list.Meta.UpMid = video.Up.Mid
		if tagErr != nil {
			list.TagsWarning = tagErr.Error()
			list.Meta.TagsWarning = tagErr.Error()
		}
		list.Delete = false

		list.IsAudio = false

		// 处理音频标题（单 P 视频）
		var SongName string
		if total <= 1 {
			// 单集使用视频标题
			SongName, err = ExtractTitle(list.Title)
			if err != nil {
				SongName = list.Title
			}
		} else {
			// 多集视频使用分集标题
			SongName, err = ExtractTitle(list.PageTitle)
			if err != nil {
				SongName = list.PageTitle
			}
		}
		list.Meta.SongName = SongName
		VideoList.Add(&list)
	}
	return nil
}

// 向列表中添加一个音频项目
func (VideoList *VideoList) AddAudio(sessdata, auid string) error {
	// 查询视频信息
	audio := new(bilibili.Audio)
	err := audio.Query(auid)
	if err != nil {
		return err
	}

	aucid, err := strconv.Atoi(auid)
	if err != nil {
		return err
	}

	// 保存信息
	var list VideoInformation
	list.Bvid = auid
	list.Cid = aucid
	list.Title = CheckFileName(audio.Meta.Title)
	list.PageTitle = CheckFileName(audio.Meta.Title)
	list.Format = AudioType.m4a
	// 元数据
	list.Meta.Cover = audio.Meta.Cover
	list.Meta.Author = audio.Up.Author
	list.Meta.Lyrics_path = audio.Meta.Lyric
	list.Meta.SongName = audio.Meta.Title
	if audio.Up.Author != "" {
		list.Meta.Authors = []string{audio.Up.Author}
	}

	list.IsAudio = true
	list.Delete = false

	VideoList.Add(&list)
	return nil
}

// 向列表中添加一个收藏夹
func (VideoList *VideoList) AddCollection(sessdata, favlistId string, count int, downloadCompilation bool) error {
	// 请求收藏夹基础数据，初始化循环
	favlist, err := bilibili.GetFavListObj(favlistId, sessdata, 1, 1)
	if err != nil {
		return err
	}
	favID, err := strconv.Atoi(favlistId)
	if err != nil {
		return err
	}
	favTitle := favlist.Data.Info.Title
	start := len(VideoList.List)
	// 计算下载页数
	var pageCount int
	if count == 0 {
		// 如果下载数量为 0 （全部下载）
		count = favlist.Data.Info.Media_count
		pageCount = count / 20
	} else {
		// 计算下载页数
		pageCount = count / 20
	}
	// 非完整页面
	if count%20 != 0 {
		pageCount++
	}

	// 主循环
	for i := 0; i < pageCount; i++ {
		// 获取当前分页信息
		favlist, err := bilibili.GetFavListObj(favlistId, sessdata, 20, i+1)
		if err != nil {
			return err
		}
		if favTitle == "" {
			favTitle = favlist.Data.Info.Title
		}

		// 遍历分页
		for j := 0; j < len(favlist.Data.Medias); j++ {
			media := favlist.Data.Medias[j]
			mediaStart := len(VideoList.List)

			if media.Type == 2 {
				// 添加视频到列表
				err := VideoList.AddVideo(sessdata, media.Bvid, downloadCompilation)
				if err != nil {
					continue
				}
				for k := mediaStart; k < len(VideoList.List); k++ {
					item := &VideoList.List[k]
					item.FavID = favID
					item.FavTitle = favTitle
					item.FavTime = media.FavTime
					item.MediaID = media.Id
					item.MediaType = "video"
					item.Status = "active"
				}
			} else if media.Type == 12 {
				// 添加收藏夹中的音频
				err := VideoList.AddAudio(sessdata, strconv.Itoa(media.Id))
				if err != nil {
					continue
				}
				item := &VideoList.List[mediaStart]
				item.FavID = favID
				item.FavTitle = favTitle
				item.FavTime = media.FavTime
				item.MediaID = media.Id
				item.MediaType = "audio"
				item.Status = "active"
				if item.PartId == 0 {
					item.PartId = 1
				}
			} else {
				continue
			}
		}
	}

	added := make([]*VideoInformation, 0, len(VideoList.List)-start)
	for i := start; i < len(VideoList.List); i++ {
		added = append(added, &VideoList.List[i])
	}
	AssignInitialOrders(added)

	return nil
}

// 向列表中添加一个视频合集
func (VideoList *VideoList) AddCompilation(sessdata string, mid, sid, count int, downloadCompilation bool) error {
	// 请求收藏夹基础数据，初始化循环
	favlist, err := bilibili.GetCompliationObj(mid, sid, 1, 1)
	if err != nil {
		return err
	}
	// 计算下载页数
	var pageCount int
	if count == 0 {
		// 如果下载数量为 0 （全部下载）
		count = favlist.Data.Meta.Total
		pageCount = count / 20
	} else {
		// 计算下载页数
		pageCount = count / 20
	}
	// 非完整页面
	if count%20 != 0 {
		pageCount++
	}

	// 主循环
	for i := 0; i < pageCount; i++ {
		// 获取当前分页信息
		favlist, err := bilibili.GetCompliationObj(mid, sid, 20, i+1)
		if err != nil {
			return err
		}
		// 遍历分页
		for j := 0; j < len(favlist.Data.Archives); j++ {
			// 添加视频到列表
			err := VideoList.AddVideo(sessdata, favlist.Data.Archives[j].Bvid, downloadCompilation)
			if err != nil {
				continue
			}
		}
	}

	return nil
}

// 向列表中添加个人主页视频
func (VideoList *VideoList) AddProfileVideo(sessdata string, mid, count int, downloadCompilation bool) error {
	respJson, err := bilibili.GetProfileVideo(strconv.Itoa(mid), "1", "1", sessdata)
	if err != nil {
		return err
	}

	// 计算下载页数
	var pageCount int
	if count == 0 {
		// 如果下载数量为 0 （全部下载）
		count = int(gjson.Get(respJson, "data.page.count").Int())
		pageCount = count / 20
	} else {
		// 计算下载页数
		pageCount = count / 20
	}
	// 非完整页面
	if count%20 != 0 {
		pageCount++
	}

	// 主循环
	for i := 0; i < pageCount; i++ {
		pageSize := 20

		// 处理非完整尾页
		if i+1 == pageCount && count%20 != 0 {
			pageSize = count % 20
		}

		// 获取当前分页信息
		respJson, err := bilibili.GetProfileVideo(strconv.Itoa(mid), strconv.Itoa(i+1), "20", sessdata)
		if err != nil {
			return err
		}
		// 遍历分页
		for j := 0; j < pageSize; j++ {
			// 添加视频到列表
			err := VideoList.AddVideo(sessdata, gjson.Get(respJson, "data.list.vlist."+strconv.Itoa(j)+".bvid").String(), downloadCompilation)
			if err != nil {
				continue
			}
		}
	}

	return nil
}

// 读取视频列表
func (VideoList *VideoList) Get(path ...string) error {
	cfg := new(Config)
	err := cfg.Get()
	if err != nil {
		return err
	}

	// 指定路径
	filePath := cfg.FileConfig.VideoListPath
	if len(path) > 0 {
		filePath = path[0]
	}

	err = LoadJsonFile(filePath, VideoList)
	if err != nil {
		return err
	}
	return err
}

// 保存视频列表
func (VideoList *VideoList) Save(path ...string) error {
	cfg := new(Config)
	err := cfg.Get()
	if err != nil {
		return err
	}

	// 指定路径
	filePath := cfg.FileConfig.VideoListPath
	if len(path) > 0 {
		filePath = path[0]
	}

	err = SaveJsonFile(filePath, VideoList)
	if err != nil {
		return err
	}
	return nil
}

// 获取视频流
// TODO：请求前检查数据
func (v *VideoInformation) GetStream(sessdata string, quality string) error {
	// 请求信息
	json, err := bilibili.GetVideoStream(v.Bvid, strconv.Itoa(v.Cid), sessdata)
	if err != nil {
		return err
	}
	// 错误检查
	if CheckObj(int(gjson.Get(json, "code").Int())) {
		return errors.New(gjson.Get(json, "message").String())
	}

	// 检查非会员可用的音频质量
	has192k := gjson.Get(json, "data.dash.audio.#(id==30280)").Exists() // 192K 非会员最高质量
	has132k := gjson.Get(json, "data.dash.audio.#(id==30232)").Exists() // 132K 中等质量
	has64k := gjson.Get(json, "data.dash.audio.#(id==30216)").Exists()  // 64K 最低质量
	hasFlac := gjson.Get(json, "data.dash.flac.audio").String() != ""   // FLAC 需要大会员

	// 根据配置选择音质（非会员优化版）
	switch quality {
	case "flac":
		if hasFlac {
			v.Audio.Quality = int(gjson.Get(json, "data.dash.audio.id").Int())
			v.Audio.Stream = gjson.Get(json, "data.dash.flac.audio.base_url").String()
			v.Format = AudioType.flac
			return nil
		}
		// 如果没有 FLAC，回退到非会员最高质量 192K
		fallthrough
	case "high":
		// 优先选择 192K
		if has192k {
			v.Audio.Quality = 30280
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30280).base_url").String()
			v.Format = AudioType.m4a
			return nil
		} else if has132k {
			// 其次选择 132K
			v.Audio.Quality = 30232
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30232).base_url").String()
			v.Format = AudioType.m4a
			return nil
		}
		// 否则使用第一个可用的音频流
		v.Audio.Quality = int(gjson.Get(json, "data.dash.audio.0.id").Int())
		v.Audio.Stream = gjson.Get(json, "data.dash.audio.0.base_url").String()
		v.Format = AudioType.m4a
	case "normal":
		// 标准质量：优先选择 132K
		if has132k {
			v.Audio.Quality = 30232
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30232).base_url").String()
			v.Format = AudioType.m4a
			return nil
		} else if has64k {
			// 其次选择 64K
			v.Audio.Quality = 30216
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30216).base_url").String()
			v.Format = AudioType.m4a
			return nil
		}
		// 否则使用第一个可用的音频流
		v.Audio.Quality = int(gjson.Get(json, "data.dash.audio.0.id").Int())
		v.Audio.Stream = gjson.Get(json, "data.dash.audio.0.base_url").String()
		v.Format = AudioType.m4a
	default: // "auto" 或其他未识别值
		// 自动模式：选择最高可用质量
		if has192k {
			v.Audio.Quality = 30280
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30280).base_url").String()
			v.Format = AudioType.m4a
			return nil
		} else if has132k {
			v.Audio.Quality = 30232
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30232).base_url").String()
			v.Format = AudioType.m4a
			return nil
		} else if has64k {
			v.Audio.Quality = 30216
			v.Audio.Stream = gjson.Get(json, "data.dash.audio.#(id==30216).base_url").String()
			v.Format = AudioType.m4a
			return nil
		}
		// 否则使用第一个可用的音频流
		v.Audio.Quality = int(gjson.Get(json, "data.dash.audio.0.id").Int())
		v.Audio.Stream = gjson.Get(json, "data.dash.audio.0.base_url").String()
		v.Format = AudioType.m4a
	}

	return nil
}

func (videoList *VideoList) Tidy() {
	if len(videoList.List) == 0 {
		return
	}

	result := videoList.List[:0]
	for _, video := range videoList.List {
		if !video.Delete {
			result = append(result, video)
		}
	}
	videoList.List = result
	videoList.Count = len(result)
}
