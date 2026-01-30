package qiji

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppQijiSpider) CategoryContent(tid string, page int, filter bool, ext spider.SpiderExt) (*spider.Result, error) {
	// 构建请求 JSON
	jsonObj := make(map[string]any)
	jsonObj["type_id"] = tid
	jsonObj["page"] = fmt.Sprintf("%d", page)

	// 解析扩展参数（筛选条件）
	if ext != "" {
		var extMap map[string]string
		if err := json.Unmarshal([]byte(ext), &extMap); err == nil {
			// 添加筛选条件
			if class, ok := extMap["class"]; ok && class != "" {
				jsonObj["class"] = class
			}
			if lang, ok := extMap["lang"]; ok && lang != "" {
				jsonObj["lang"] = lang
			}
			if area, ok := extMap["area"]; ok && area != "" {
				jsonObj["area"] = area
			}
			if year, ok := extMap["year"]; ok && year != "" {
				jsonObj["year"] = year
			}
			if by, ok := extMap["by"]; ok && by != "" {
				jsonObj["sort"] = by
			}
		}
	}

	// 转换为 JSON 字符串
	jsonBytes, err := json.Marshal(jsonObj)
	if err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to marshal JSON: %v", err)}, err
	}
	jsonData := string(jsonBytes)

	// 发送 API 请求
	path := fmt.Sprintf("/qijiappapi.index/typeFilterVodList?page=%d", page)
	respStr, err := this.apiRequest(path, jsonData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respStr), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 解析视频列表
	var vodList []spider.Vod
	recommendList, ok := respJSON["recommend_list"].([]any)
	if ok {
		vodList, err = this.parseVodList(recommendList)
		if err != nil {
			return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse vod list: %v", err)}, err
		}
	}

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: vodList,
		Page: page,
	}

	return result, nil
}
