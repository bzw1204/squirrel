package get

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
)

type AppGetDetailResponse struct {
	Vod         spider.Vod    `json:"vod"`
	Comment     []any         `json:"comment"`
	SameList    []spider.Vod  `json:"same_list"`
	VodPlayList []VodPlayItem `json:"vod_play_list"`
}
type VodPlayItem struct {
	PlayerInfo PlayerInfo `json:"player_info"`
	UrlCount   int        `json:"url_count"`
	Urls       []UrlItem  `json:"urls"`
}
type PlayerInfo struct {
	Show             string `json:"show"`
	Parse            string `json:"parse"`
	ParseType        string `json:"parse_type"`
	PlayerKernelType string `json:"player_kernel_type"`
	UserAgent        string `json:"user_agent"`
	Headers          any    `json:"headers"`
	LinkFeatures     any    `json:"link_features"`
	PlayerParseType  string `json:"player_parse_type"`
}
type UrlItem struct {
	Name        string `json:"name"`
	Url         string `json:"url"`
	Form        string `json:"form"`
	ParseApiUrl string `json:"parse_api_url"`
	Token       string `json:"token"`
	Nid         int64  `json:"nid"`
	VodName     string `json:"vod_name"`
}

func (this *AppGetSpider) DetailContent(ids []string) (*spider.Result, error) {
	if len(ids) == 0 {
		return &spider.Result{Code: -1, Message: "vod_id is required"}, fmt.Errorf("vod_id is required")
	}

	vodId := ids[0]

	// 与 Python 一致：get_type 为 "2" 时 depath=vodDetail2、path=qijiappapi，否则 depath=vodDetail、path=getappapi
	ext := this.BaseAppSpider.GetExt()
	detailPath := "/vodDetail"
	if ext.GetType == "2" {
		detailPath = "/vodDetail2"
	}
	body := url.Values{
		"vod_id": {vodId},
	}
	detailResponse, err := apiRequest[AppGetDetailResponse](this, detailPath, body)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}
	// 处理播放列表（与 Python detailContent 一致：it.update(nit) 后每集为 name$base64(json.dumps(it))，同源内用 # 连接，源间用 $$$ 连接）
	var playFromList []string
	var playUrlList []string
	for _, playItem := range detailResponse.VodPlayList {
		playFromList = append(playFromList, playItem.PlayerInfo.Show)
		var parts []string
		for _, urlItem := range playItem.Urls {
			// 与 Python 一致：合并 urlItem 与 player_info 的 vid/user_agent/parse，整对象做 JSON 再 Base64，供 PlayerContent 解析
			it := map[string]any{
				"name":          urlItem.Name,
				"url":           urlItem.Url,
				"form":          urlItem.Form,
				"parse_api_url": urlItem.ParseApiUrl,
				"token":         urlItem.Token,
				"nid":           urlItem.Nid,
				"vod_name":      urlItem.VodName,
				"vid":           vodId,
				"user_agent":    playItem.PlayerInfo.UserAgent,
				"parse":         playItem.PlayerInfo.Parse,
			}
			jsonBytes, err := json.Marshal(it)
			if err != nil {
				continue
			}
			parts = append(parts, urlItem.Name+"$"+base64.StdEncoding.EncodeToString(jsonBytes))
		}
		playUrlList = append(playUrlList, strings.Join(parts, "#"))
	}

	detailResponse.Vod.VodPlayFrom = strings.Join(playFromList, "$$$")
	detailResponse.Vod.VodPlayURL = strings.Join(playUrlList, "$$$")

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: []spider.Vod{detailResponse.Vod},
	}

	return result, nil
}
