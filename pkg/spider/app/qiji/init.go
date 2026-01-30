package qiji

import (
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app"
)

type AppQijiSpider struct {
	app.BaseAppSpider
}

// Init 初始化爬虫
func (this *AppQijiSpider) Init(ext spider.SpiderExt) error {
	// 调用基类的 Init 方法
	if err := this.BaseAppSpider.Init(ext); err != nil {
		return err
	}

	// AppQi 的 init 逻辑已经在 BaseAppSpider 中实现
	// 这里可以添加额外的初始化逻辑
	extConfig := this.BaseAppSpider.GetExt()

	// 验证必要的配置字段
	if extConfig.Url == "" {
		return fmt.Errorf("url is required")
	}

	// 如果 URL 不以 http 开头，尝试验证
	if !strings.HasPrefix(extConfig.Url, "http://") && !strings.HasPrefix(extConfig.Url, "https://") {
		// 尝试通过 HTTP 请求获取真实 URL
		resp, err := http.Get(extConfig.Url)
		if err == nil {
			resp.Body.Close()
			// 如果请求成功，说明 URL 有效
		}
	}

	return nil
}

// isUrlValid 验证 URL 是否有效（通过 HTTP HEAD 请求）
func isUrlValid(urlStr string) bool {
	if urlStr == "" {
		return false
	}
	urlStr = strings.TrimSpace(urlStr)
	if urlStr == "" {
		return false
	}

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	req, err := http.NewRequest("HEAD", urlStr, nil)
	if err != nil {
		return false
	}
	req.Header.Set("User-Agent", "Mozilla/5.0")

	resp, err := client.Do(req)
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	// 检查状态码：200, 301, 302 都认为是有效的
	statusCode := resp.StatusCode
	return statusCode == http.StatusOK || statusCode == http.StatusMovedPermanently || statusCode == http.StatusFound
}
