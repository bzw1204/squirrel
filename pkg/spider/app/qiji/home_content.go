package qiji

import (
	"encoding/json"
	"fmt"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppQijiSpider) HomeContent(filter bool) (*spider.Result, error) {
	// 构建请求 JSON（空对象）
	jsonData := "{}"

	// 发送 API 请求
	respStr, err := this.apiRequest("/qijiappapi.index/initV120", jsonData)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}

	// 解析响应
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respStr), &respJSON); err != nil {
		return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse response: %v", err)}, err
	}

	// 解析分类列表
	var classes []spider.Class
	typeList, ok := respJSON["type_list"].([]any)
	if ok {
		for _, item := range typeList {
			itemMap, ok := item.(map[string]any)
			if !ok {
				continue
			}

			typeName := getStringValue(itemMap, "type_name")
			// 过滤掉不需要的分类
			if typeName == "伦理" || typeName == "福利" || typeName == "小影院" {
				continue
			}

			class := spider.Class{
				TypeID:   getStringValue(itemMap, "type_id"),
				TypeName: typeName,
			}
			classes = append(classes, class)

			// 解析筛选器
			filterTypeList, ok := itemMap["filter_type_list"].([]any)
			if ok && filter {
				var filters []spider.Filter
				for _, filterItem := range filterTypeList {
					filterMap, ok := filterItem.(map[string]any)
					if !ok {
						continue
					}

					filterName := getStringValue(filterMap, "name")
					if filterName == "class" || filterName == "area" || filterName == "lang" || filterName == "year" || filterName == "sort" {
						list, ok := filterMap["list"].([]any)
						if ok {
							filters = append(filters, createFilterItem(filterName, list))
						}
					}
				}

				// 将筛选器添加到结果中（需要扩展 Result 结构）
				// 这里先简化处理
			}
		}
	}

	// 解析推荐列表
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
		Code:  1,
		Class: classes,
		List:  vodList,
	}

	return result, nil
}
