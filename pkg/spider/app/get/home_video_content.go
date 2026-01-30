package get

import (
	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppGetSpider) HomeVideoContent() (*spider.Result, error) {
	// AppGet 没有单独的 homeVideoContent 实现
	// 返回空结果
	return &spider.Result{
		Code: 1,
		List: []spider.Vod{},
	}, nil
}
