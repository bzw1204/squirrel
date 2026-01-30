package fox

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppFoxSpider) HomeContent(filter bool) (*spider.Result, error) {
	ext := this.BaseAppSpider.GetExt()
	if ext.Url == "" {
		return &spider.Result{Code: -1, Message: "url is required"}, fmt.Errorf("url is required")
	}

	// 构建请求头
	headers := make(map[string]string)
	headers["User-Agent"] = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36"
	headers["Connection"] = "Keep-Alive"
	headers["Accept-Language"] = "zh-CN,zh;q=0.8"
	headers["Cache-Control"] = "no-cache"

	// 发送 API 请求
	path := "/api.php/Appfox/init"
	respBody, err := this.getRequest(path, headers)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respBody), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 获取 data.type_list
	data, ok := respJSON["data"].(map[string]any)
	if !ok {
		return &spider.Result{Code: -1, Message: "data field not found"}, fmt.Errorf("data field not found")
	}

	typeList, ok := data["type_list"].([]any)
	if !ok {
		return &spider.Result{Code: -1, Message: "type_list not found"}, fmt.Errorf("type_list not found")
	}

	// 解析分类列表
	var classes []spider.Class
	filtersMap := make(map[string][]spider.Filter)

	for _, item := range typeList {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}

		typeName := getStringValue(itemMap, "type_name")
		// 过滤掉不需要的分类
		if typeName == "全部" || typeName == "QQ" || typeName == "juo.one" || strings.Contains(typeName, "企鹅群") {
			continue
		}

		class := spider.Class{
			TypeID:   getStringValue(itemMap, "type_id"),
			TypeName: typeName,
		}
		classes = append(classes, class)

		// 解析筛选器
		if filter {
			filterTypeList, ok := itemMap["filter_type_list"].([]any)
			if ok {
				var filters []spider.Filter
				for _, filterItem := range filterTypeList {
					filterMap, ok := filterItem.(map[string]any)
					if !ok {
						continue
					}

					filterName := getStringValue(filterMap, "name")
					list, ok := filterMap["list"].([]any)
					if ok && len(list) > 0 {
						filters = append(filters, createFilterItem(filterName, list))
					}
				}
				if len(filters) > 0 {
					typeId := getStringValue(itemMap, "type_id")
					filtersMap[typeId] = filters
				}
			}
		}
	}

	// 构建结果
	result := &spider.Result{
		Code:   1,
		Class:  classes,
		Filters: filtersMap,
	}

	return result, nil
}
