package get

import (
	"fmt"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppGetSpider) HomeContent(filter bool) (*spider.Result, error) {
	// 发送 API 请求，直接返回解析后的 data 实体
	respJSON, err := apiRequest[map[string]any](this, "/getappapi.index/initV119", nil)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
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
			// 过滤掉不需要的分类（在原有基础上增加“正版QQ群”关键字过滤）
			if strings.Contains(typeName, "正版QQ群") || typeName == "伦理" || typeName == "福利" || typeName == "小影院" {
				continue
			}

			class := spider.Class{
				TypeID:   getStringValue(itemMap, "type_id"),
				TypeName: typeName,
			}
			classes = append(classes, class)

			// 解析筛选器（暂时只构建，不挂到 Result 上，与 AppQiji 实现保持一致）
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
				_ = filters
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
