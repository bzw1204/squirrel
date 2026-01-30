package fox

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppFoxSpider) CategoryContent(tid string, page int, filter bool, ext spider.SpiderExt) (*spider.Result, error) {
	extConfig := this.BaseAppSpider.GetExt()
	if extConfig.Url == "" {
		return &spider.Result{Code: -1, Message: "url is required"}, fmt.Errorf("url is required")
	}

	// 构建请求头
	headers := make(map[string]string)
	headers["User-Agent"] = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	headers["Connection"] = "Keep-Alive"
	headers["Accept-Language"] = "zh-CN,zh;q=0.8"
	headers["Cache-Control"] = "no-cache"

	// 构建筛选条件
	filterMap := buildFilterMap(ext)

	// 构建查询参数
	queryParams := map[string]string{
		"type_id": tid,
		"page":    fmt.Sprintf("%d", page),
		"class":   filterMap["class"],
		"area":    filterMap["area"],
		"lang":    filterMap["lang"],
		"year":    filterMap["year"],
		"sort":    filterMap["sort"],
	}

	// 构建 URL
	queryString := buildQueryString(queryParams)
	path := fmt.Sprintf("/api.php/Appfox/vodList?%s", queryString)

	// 发送 API 请求
	respBody, err := this.getRequest(path, headers)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respBody), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 获取视频列表
	var vodList []spider.Vod
	data, ok := respJSON["data"].(map[string]any)
	if ok {
		recommendList, ok := data["recommend_list"].([]any)
		if ok {
			vodList, err = this.parseVodList(recommendList)
			if err != nil {
				return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse vod list: %v", err)}, err
			}
		}
	} else {
		// 尝试直接从 list 字段获取
		list, ok := respJSON["list"].([]any)
		if ok {
			vodList, err = this.parseVodList(list)
			if err != nil {
				return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse vod list: %v", err)}, err
			}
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
