package get

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppGetSpider) CategoryContent(tid string, page int, filter bool, ext spider.SpiderExt) (*spider.Result, error) {
	// 按 Python 源码，分类请求使用表单字段传参
	formData := map[string]string{
		"type_id": tid,
		"page":    strconv.Itoa(page),
	}

	// 解析扩展参数（筛选条件）
	if ext != "" {
		var extMap map[string]string
		if err := json.Unmarshal([]byte(ext), &extMap); err == nil {
			if class, ok := extMap["class"]; ok && class != "" {
				formData["class"] = class
			}
			if lang, ok := extMap["lang"]; ok && lang != "" {
				formData["lang"] = lang
			}
			if area, ok := extMap["area"]; ok && area != "" {
				formData["area"] = area
			}
			if year, ok := extMap["year"]; ok && year != "" {
				formData["year"] = year
			}
			if by, ok := extMap["by"]; ok && by != "" {
				formData["sort"] = by
			}
		}
	}

	// 发送 API 请求（page 仍保留在查询参数中以兼容现有后端），直接返回解析后的 data 实体
	path := fmt.Sprintf("/getappapi.index/typeFilterVodList?page=%d", page)
	respJSON, err := apiRequest[map[string]any](this, path, formData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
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
