package fox

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

// getRequest 发送 GET 请求
func (this *AppFoxSpider) getRequest(path string, headers map[string]string) (string, error) {
	ext := this.BaseAppSpider.GetExt()
	fullUrl := ext.Url + path
	return utils.GetRequest(fullUrl, headers)
}

// parseVodList 解析视频列表
func (this *AppFoxSpider) parseVodList(jsonArray []any) ([]spider.Vod, error) {
	var vodList []spider.Vod

	for _, item := range jsonArray {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}

		vod := spider.Vod{
			VodID:      getStringValue(itemMap, "vod_id"),
			VodName:    getStringValue(itemMap, "vod_name"),
			VodPic:     getStringValue(itemMap, "vod_pic"),
			VodRemarks: getStringValue(itemMap, "vod_remarks"),
		}

		vodList = append(vodList, vod)
	}

	return vodList, nil
}

// getStringValue 从 map 中获取字符串值
func getStringValue(m map[string]any, key string) string {
	value, ok := m[key]
	if !ok {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprintf("%v", value)
}

// createFilterItem 创建筛选项
func createFilterItem(key string, items []any) spider.Filter {
	filter := spider.Filter{
		Key:   key,
		Value: []spider.SortOption{},
	}

	// 如果 key 是 "sort"，改为 "by"
	if key == "sort" {
		filter.Key = "by"
	}

	// 设置名称
	nameMap := map[string]string{
		"class": "类型",
		"area":  "地区",
		"lang":  "语言",
		"year":  "年份",
		"sort":  "排序",
	}
	if name, ok := nameMap[key]; ok {
		filter.Name = name
	} else {
		filter.Name = key
	}

	// 添加选项
	for _, item := range items {
		itemStr := fmt.Sprintf("%v", item)
		if len(itemStr) > 0 {
			filter.Value = append(filter.Value, spider.SortOption{
				N: itemStr,
				V: itemStr,
			})
		}
	}

	return filter
}

// buildFilterMap 构建筛选条件 map
func buildFilterMap(ext spider.SpiderExt) map[string]string {
	filterMap := make(map[string]string)

	// 解析扩展参数
	if ext != "" {
		var extMap map[string]string
		if err := json.Unmarshal([]byte(ext), &extMap); err == nil {
			filterMap["area"] = getFilterValue(extMap, "area", "全部")
			filterMap["year"] = getFilterValue(extMap, "year", "全部")
			filterMap["lang"] = getFilterValue(extMap, "lang", "全部")
			filterMap["class"] = getFilterValue(extMap, "class", "全部")
			filterMap["sort"] = getFilterValue(extMap, "sort", "全部")
		}
	}

	// 设置默认值
	if filterMap["area"] == "" {
		filterMap["area"] = "全部"
	}
	if filterMap["year"] == "" {
		filterMap["year"] = "全部"
	}
	if filterMap["lang"] == "" {
		filterMap["lang"] = "全部"
	}
	if filterMap["class"] == "" {
		filterMap["class"] = "全部"
	}
	if filterMap["sort"] == "" {
		filterMap["sort"] = "全部"
	}

	return filterMap
}

// getFilterValue 获取筛选值
func getFilterValue(m map[string]string, key, defaultValue string) string {
	if val, ok := m[key]; ok && val != "" {
		return val
	}
	return defaultValue
}

// buildQueryString 构建查询字符串
func buildQueryString(params map[string]string) string {
	var parts []string
	for key, value := range params {
		if value != "" && value != "全部" {
			parts = append(parts, fmt.Sprintf("%s=%s", key, value))
		}
	}
	return strings.Join(parts, "&")
}
