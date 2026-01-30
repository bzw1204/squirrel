package qiji

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

func (this *AppQijiSpider) DetailContent(ids []string) (*spider.Result, error) {
	if len(ids) == 0 {
		return &spider.Result{Code: -1, Message: "vod_id is required"}, fmt.Errorf("vod_id is required")
	}

	vodId := ids[0]

	// 构建请求 JSON
	jsonObj := make(map[string]any)
	jsonObj["vod_id"] = vodId

	jsonBytes, err := json.Marshal(jsonObj)
	if err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to marshal JSON: %v", err)}, err
	}
	jsonData := string(jsonBytes)

	// 发送 API 请求
	respStr, err := this.apiRequest("/qijiappapi.index/vodDetail", jsonData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respStr), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 获取 vod 对象
	vodObj, ok := respJSON["vod"].(map[string]any)
	if !ok {
		return &spider.Result{Code: -1, Message: "vod object not found"}, fmt.Errorf("vod object not found")
	}

	// 构建 Vod 对象
	vod := spider.Vod{
		VodID:       vodId,
		VodName:     getStringValue(vodObj, "vod_name"),
		VodPic:      getStringValue(vodObj, "vod_pic"),
		VodRemarks:  getStringValue(vodObj, "vod_remarks"),
		VodContent:  getStringValue(vodObj, "vod_content"),
		VodActor:    getStringValue(vodObj, "vod_actor"),
		VodDirector: getStringValue(vodObj, "vod_director"),
		VodYear:     getStringValue(vodObj, "vod_year"),
	}

	// 处理播放列表
	vodPlayList, ok := vodObj["vod_play_list"].([]any)
	if !ok {
		return &spider.Result{Code: -1, Message: "vod_play_list not found"}, fmt.Errorf("vod_play_list not found")
	}

	var playFromList []string
	var playUrlList []string

	ext := this.BaseAppSpider.GetExt()

	for _, playItem := range vodPlayList {
		playMap, ok := playItem.(map[string]any)
		if !ok {
			continue
		}

		// 获取 player_info
		playerInfo, ok := playMap["player_info"].(map[string]any)
		if !ok {
			continue
		}

		show := getStringValue(playerInfo, "show")
		parse := getStringValue(playerInfo, "parse")

		// 获取 urls
		urls, ok := playMap["urls"].([]any)
		if !ok {
			continue
		}

		var urlParts []string
		for _, urlItem := range urls {
			urlMap, ok := urlItem.(map[string]any)
			if !ok {
				continue
			}

			name := getStringValue(urlMap, "name")
			url := getStringValue(urlMap, "url")
			parseApiUrl := getStringValue(urlMap, "parse_api_url")
			token := getStringValue(urlMap, "token")
			nid := getStringValue(urlMap, "nid")
			vodName := getStringValue(vodObj, "vod_name")

			var urlPart string
			// 如果 parse_api_url 是 HTTP URL，直接使用
			if strings.HasPrefix(parseApiUrl, "http://") || strings.HasPrefix(parseApiUrl, "https://") {
				urlPart = fmt.Sprintf("%s$%s|%s|%s", name, parseApiUrl, vodName, nid)
			} else {
				// 否则使用 AES 加密的 URL
				encryptedUrl, err := utils.AESEncrypt(url, ext.DataKey)
				if err != nil {
					continue
				}
				urlPart = fmt.Sprintf("%s$parse_api=%s&url=%s&token=%s|%s|%s", name, parse, base64.StdEncoding.EncodeToString([]byte(encryptedUrl)), token, vodName, nid)
			}

			urlParts = append(urlParts, urlPart)
		}

		if len(urlParts) > 0 {
			playFromList = append(playFromList, show)
			playUrlList = append(playUrlList, strings.Join(urlParts, "#"))
		}
	}

	vod.VodPlayFrom = strings.Join(playFromList, "$$$")
	vod.VodPlayURL = strings.Join(playUrlList, "$$$")

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: []spider.Vod{vod},
	}

	return result, nil
}
