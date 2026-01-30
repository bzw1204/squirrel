package fox

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppFoxSpider) DetailContent(ids []string) (*spider.Result, error) {
	if len(ids) == 0 {
		return &spider.Result{Code: -1, Message: "vod_id is required"}, fmt.Errorf("vod_id is required")
	}

	vodId := ids[0]

	// 构建请求头
	headers := make(map[string]string)
	headers["User-Agent"] = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	headers["Connection"] = "Keep-Alive"
	headers["Accept-Language"] = "zh-CN,zh;q=0.8"
	headers["Cache-Control"] = "no-cache"

	// 发送 API 请求
	path := fmt.Sprintf("/api.php/Appfox/vod?ac=detail&ids=%s", vodId)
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
	list, ok := respJSON["list"].([]any)
	if !ok || len(list) == 0 {
		return &spider.Result{Code: -1, Message: "list not found or empty"}, fmt.Errorf("list not found or empty")
	}

	// 获取第一个视频
	vodObj, ok := list[0].(map[string]any)
	if !ok {
		return &spider.Result{Code: -1, Message: "vod object not found"}, fmt.Errorf("vod object not found")
	}

	// 构建 Vod 对象
	vod := spider.Vod{
		VodID:       getStringValue(vodObj, "vod_id"),
		VodName:     getStringValue(vodObj, "vod_name"),
		VodPic:      getStringValue(vodObj, "vod_pic"),
		VodRemarks:  getStringValue(vodObj, "vod_remarks"),
		VodContent:  getStringValue(vodObj, "vod_content"),
		VodActor:    getStringValue(vodObj, "vod_actor"),
		VodDirector: getStringValue(vodObj, "vod_director"),
		VodYear:     getStringValue(vodObj, "vod_year"),
		VodPlayFrom: getStringValue(vodObj, "vod_play_from"),
		VodPlayURL:  getStringValue(vodObj, "vod_play_url"),
	}

	// 构建结果
	result := &spider.Result{
		Code: 1,
		List: []spider.Vod{vod},
	}

	return result, nil
}
