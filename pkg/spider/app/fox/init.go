package fox

import (
	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app"
)

type AppFoxSpider struct {
	app.BaseAppSpider
}

// Init 初始化爬虫
func (this *AppFoxSpider) Init(ext spider.SpiderExt) error {
	// 调用基类的 Init 方法
	return this.BaseAppSpider.Init(ext)
}
