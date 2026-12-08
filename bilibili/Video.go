package bilibili

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/tidwall/gjson"
)

type Video struct {
	Bvid string `json:"bvid"`
	Meta struct {
		Title      string   `json:"title"`       // 视频标题
		Cover      string   `json:"cover"`       // 封面
		Author     string   `json:"author"`      // 作者
		LyricsPath string   `json:"lyrics_path"` // 歌词
		Desc       string   `json:"desc"`        // 视频简介
		Tags       []string `json:"tags"`        // 视频标签
	}
	Up struct {
		Mid    int         `json:"mid"`    // UP MID
		Name   string      `json:"name"`   // UP 昵称
		Avatar string      `json:"avatar"` // UP 头像
		Staff  []StaffInfo `json:"staff"`  // 合作者列表
	}
	Videos []Videos
}

// StaffInfo 合作者信息
type StaffInfo struct {
	Mid   int    `json:"mid"`   // 合作者 MID
	Name  string `json:"name"`  // 合作者昵称
	Title string `json:"title"` // 合作者分工（如"作词"、"作编曲"等）
}
type Videos struct {
	Cid  int    `json:"cid"`
	Part string `json:"part"` // 分集名称
	Meta struct {
		SongName string `json:"song_name"` // 歌名
	}
}

// 以 BVID 为单位请求视频详细信息
func (v *Video) Query(sessdata, bvid string) error {
	// 创建请求
	req, err := http.NewRequest("GET", "https://api.bilibili.com/x/web-interface/view", nil)
	if err != nil {
		return err
	}

	// 添加 Cookie 到请求头
	if sessdata != "" {
		req.Header.Add("Cookie", "SESSDATA="+sessdata)
	}

	// 设置 URL 参数
	q := req.URL.Query()
	q.Add("bvid", bvid)
	req.URL.RawQuery = q.Encode()

	// 创建 HTTP 客户端并发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return errors.New("Error: " + strconv.Itoa(resp.StatusCode))
	}

	// 将 body 转为字符串并返回
	body, _ := io.ReadAll(resp.Body)
	json := string(body)

	// 将信息写入结构体
	v.Bvid = bvid
	v.Meta.Title = gjson.Get(json, "data.title").String()                        // 视频标题
	v.Meta.Cover = gjson.Get(json, "data.pic").String()                          // 视频封面
	v.Meta.Desc = gjson.Get(json, "data.desc").String()                          // 视频简介
	v.Meta.LyricsPath = gjson.Get(json, "data.subtitle.0.subtitle_url").String() // 字幕获取（临时）
	v.Up.Mid = int(gjson.Get(json, "data.owner.mid").Int())                      // UP MID
	v.Up.Name = gjson.Get(json, "data.owner.name").String()                      // UP 昵称
	v.Up.Avatar = gjson.Get(json, "data.owner.face").String()                    // UP 头像

	// 解析合作者（staff字段仅合作视频有）
	staffs := gjson.Get(json, "data.staff")
	if staffs.IsArray() {
		staffs.ForEach(func(_, staff gjson.Result) bool {
			v.Up.Staff = append(v.Up.Staff, StaffInfo{
				Mid:   int(staff.Get("mid").Int()),
				Name:  staff.Get("name").String(),
				Title: staff.Get("title").String(),
			})
			return true
		})
	}

	// 根据分 P 数量写入对应信息
	for i := 0; i < int(gjson.Get(json, "data.videos").Int()); i++ {

		// 单个分集视频信息
		videos := Videos{
			Cid:  int(gjson.Get(json, "data.pages."+strconv.Itoa(i)+".cid").Int()),
			Part: gjson.Get(json, "data.pages."+strconv.Itoa(i)+".part").String(),
		}
		v.Videos = append(v.Videos, videos)
	}

	return nil
}

// 请求视频详细信息
// https://github.com/SocialSisterYi/bilibili-API-collect/blob/master/docs/video/info.md
// TODO：重新添加字幕信息
func GetVideoPageInformation(bvid, sessdata string) (string, error) {
	// 创建请求
	req, err := http.NewRequest("GET", "https://api.bilibili.com/x/web-interface/view", nil)
	if err != nil {
		return "", err
	}

	// 添加 Cookie 到请求头
	if sessdata != "" {
		req.Header.Add("Cookie", "SESSDATA="+sessdata)
	}

	// 设置 URL 参数
	q := req.URL.Query()
	q.Add("bvid", bvid)
	req.URL.RawQuery = q.Encode()

	// 创建 HTTP 客户端并发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("Error: " + strconv.Itoa(resp.StatusCode))
	}

	// 将 body 转为字符串并返回
	body, _ := io.ReadAll(resp.Body)
	bodyString := string(body)
	return bodyString, nil
}

// 获取视频标签
// GET https://api.bilibili.com/x/tag/archive/tags?bvid={bvid}
func GetVideoTags(bvid, sessdata string) ([]string, error) {
	// 创建请求
	req, err := http.NewRequest("GET", "https://api.bilibili.com/x/tag/archive/tags", nil)
	if err != nil {
		return nil, err
	}

	// 设置 URL 参数
	q := req.URL.Query()
	q.Add("bvid", bvid)
	req.URL.RawQuery = q.Encode()

	// 添加 Cookie 到请求头
	if sessdata != "" {
		req.Header.Add("Cookie", "SESSDATA="+sessdata)
	}

	// 创建 HTTP 客户端并发送请求
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New("Error: " + strconv.Itoa(resp.StatusCode))
	}

	// 解析标签列表
	body, _ := io.ReadAll(resp.Body)
	jsonStr := string(body)

	var tags []string
	gjson.Get(jsonStr, "data").ForEach(func(_, tag gjson.Result) bool {
		tagName := tag.Get("tag_name").String()
		if tagName != "" {
			tags = append(tags, tagName)
		}
		return true
	})

	return tags, nil
}

// 获取视频流
// https://github.com/SocialSisterYi/bilibili-API-collect/blob/master/docs/video/videostream_url.md#%E8%8E%B7%E5%8F%96%E8%A7%86%E9%A2%91%E6%B5%81%E5%9C%B0%E5%9D%80_web%E7%AB%AF
func GetVideoStream(bvid, cid, sessdata string) (string, error) {
	// 创建请求
	request, err := http.NewRequest("GET", "https://api.bilibili.com/x/player/wbi/playurl", nil)
	if err != nil {
		return "", err
	}

	// 设置 URL 参数
	q := request.URL.Query()
	q.Add("bvid", bvid)
	q.Add("cid", cid)
	q.Add("fnval", "16") // 16表示仅获取DASH格式，非会员友好配置
	request.URL.RawQuery = q.Encode()

	signedUrl, err := WbiSignURLParams(request.URL.String())
	if err != nil {
		return "", errors.New("Wbi Sign Error: " + err.Error())
	}

	signedRequest, err := http.NewRequest("GET", signedUrl, nil)
	if err != nil {
		return "", errors.New("New Signed Request Error: " + err.Error())
	}

	signedRequest.Header.Set("referer", "https://www.bilibili.com")
	signedRequest.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:90.0) Gecko/20100101 Firefox/90.0")

	// 添加 Cookie 到请求头
	if sessdata != "" {
		signedRequest.Header.Add("Cookie", "SESSDATA="+sessdata)
	}

	// 创建 HTTP 客户端并发送请求
	client := &http.Client{}
	resp, err := client.Do(signedRequest)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	// 检查响应状态
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("Error: " + strconv.Itoa(resp.StatusCode))
	}

	// 将 body 转为字符串并返回
	body, _ := io.ReadAll(resp.Body)
	bodyString := string(body)
	return bodyString, nil
}
