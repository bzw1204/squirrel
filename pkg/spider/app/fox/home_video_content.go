package fox

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppFoxSpider) HomeVideoContent() (*spider.Result, error) {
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

	// 发送 API 请求
	path := "/api.php/Appfox/index"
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
	data, ok := respJSON["data"].([]any)
	if ok {
		// 遍历 data 数组，提取所有视频
		for _, item := range data {
			itemMap, ok := item.(map[string]any)
			if !ok {
				continue
			}

			// 检查是否有 banner
			if banners, ok := itemMap["banner"].([]any); ok {
				for _, banner := range banners {
					bannerMap, ok := banner.(map[string]any)
					if ok {
						vod := spider.Vod{
							VodID:      getStringValue(bannerMap, "vod_id"),
							VodName:    getStringValue(bannerMap, "vod_name"),
							VodPic:     getStringValue(bannerMap, "vod_pic"),
							VodRemarks: getStringValue(bannerMap, "vod_remarks"),
						}
						vodList = append(vodList, vod)
					}
				}
			}

			// 检查是否有 categories
			if categories, ok := itemMap["categories"].([]any); ok {
				for _, category := range categories {
					categoryMap, ok := category.(map[string]any)
					if !ok {
						continue
					}
					if videos, ok := categoryMap["videos"].([]any); ok {
						for _, video := range videos {
							videoMap, ok := video.(map[string]any)
							if ok {
								vod := spider.Vod{
									VodID:      getStringValue(videoMap, "vod_id"),
									VodName:    getStringValue(videoMap, "vod_name"),
									VodPic:     getStringValue(videoMap, "vod_pic"),
									VodRemarks: getStringValue(videoMap, "vod_remarks"),
								}
								vodList = append(vodList, vod)
							}
						}
					}
				}
			}
		}
	}

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: vodList,
	}

	return result, nil
}
