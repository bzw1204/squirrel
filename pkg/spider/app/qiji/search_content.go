package qiji

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppQijiSpider) SearchContent(keyword string, quick bool) (*spider.Result, error) {
	// 构建请求 JSON
	jsonObj := make(map[string]any)
	jsonObj["type_id"] = 0
	jsonObj["keywords"] = keyword
	jsonObj["page"] = 1

	jsonBytes, err := json.Marshal(jsonObj)
	if err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to marshal JSON: %v", err)}, err
	}
	jsonData := string(jsonBytes)

	// 发送 API 请求
	respStr, err := this.apiRequest("/qijiappapi.index/searchList", jsonData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respStr), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 解析搜索结果列表
	var vodList []spider.Vod
	searchList, ok := respJSON["search_list"].([]any)
	if ok {
		vodList, err = this.parseVodList(searchList)
		if err != nil {
			return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse vod list: %v", err)}, err
		}
	}

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: vodList,
	}

	return result, nil
}
