package get

import (
	"fmt"
	"log"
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

	// 构建请求表单（按 Python 源码，详情只需要 vod_id 字段）
	formData := map[string]string{
		"vod_id": vodId,
	}

	// 添加调试日志：记录请求参数
	log.Printf("DetailContent request - formData: %+v", formData)
	// 发送 API 请求，直接返回解析后的 data 实体（map[string]any）
	detailResponse, err := apiRequest[AppGetDetailResponse](this, "/getappapi.index/vodDetail", formData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}
	// 处理播放列表
	var playFromList []string
	var playUrlList []string
	for _, playItem := range detailResponse.VodPlayList {
		playFromList = append(playFromList, playItem.PlayerInfo.Show)
		playUrlList = append(playUrlList, playItem.Urls[0].Url)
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
