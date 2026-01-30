package qiji

import (
	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppQijiSpider) HomeVideoContent() (*spider.Result, error) {
	// AppQi 没有单独的 homeVideoContent 实现
	// 返回空结果
	return &spider.Result{
		Code: 1,
		List: []spider.Vod{},
	}, nil
}
