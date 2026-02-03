package get

import (
	"fmt"
	"net/url"
	"strconv"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppGetSpider) SearchContent(keyword string, quick bool) (*spider.Result, error) {
	// 按 Python 源码，搜索使用表单字段传参
	body := url.Values{
		"type_id":  {"0"},
		"keywords": {keyword},
		"page":     {strconv.Itoa(1)},
	}

	// TODO: 如果后续支持验证码搜索，这里可以根据 quick / 其它参数补充 code/vkey 等字段

	// 发送 API 请求，直接返回解析后的 data 实体
	respJSON, err := apiRequest[map[string]any](this, "/searchList", body)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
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

// SearchContentWithPage 带分页的搜索，复用搜索逻辑并传入 page
func (this *AppGetSpider) SearchContentWithPage(keyword string, quick bool, page int) (*spider.Result, error) {
	body := url.Values{
		"type_id":  {"0"},
		"keywords": {keyword},
		"page":     {strconv.Itoa(page)},
	}
	respJSON, err := apiRequest[map[string]any](this, "/searchList", body)
	if err != nil {
		return &spider.Result{Code: -1, Message: err.Error()}, err
	}
	var vodList []spider.Vod
	searchList, ok := respJSON["search_list"].([]any)
	if ok {
		vodList, err = this.parseVodList(searchList)
		if err != nil {
			return &spider.Result{Code: -1, Message: fmt.Sprintf("failed to parse vod list: %v", err)}, err
		}
	}
	return &spider.Result{Code: 1, List: vodList}, nil
}
