package fox

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
)

func (this *AppFoxSpider) PlayerContent(flag, id string, vipFlags []string) (*spider.Result, error) {
	// 解析 id（格式：name$url@from|vodName|nid）
	parts := strings.Split(id, "@")
	if len(parts) < 2 {
		return &spider.Result{Code: -1, Message: "invalid id format"}, fmt.Errorf("invalid id format")
	}

	from := parts[0] // name$url
	playUrl := parts[1]

	// 分离 name 和 url
	urlParts := strings.SplitN(from, "$", 2)
	if len(urlParts) < 2 {
		return &spider.Result{Code: -1, Message: "invalid url format"}, fmt.Errorf("invalid url format")
	}

	// 构建弹幕 URL（需要从其他地方获取 vodName 和 nid）
	danmakuUrl := "?do=appdanmu&vodName=&vodIndex=&vodUrl="

	// 构建请求头
	headers := make(map[string]string)
	headers["User-Agent"] = "Mozilla/5.0 (iPhone; CPU iPhone OS 13_2_3 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/13.0.3 Mobile/15E148 Safari/604.1"

	// 判断是否为视频格式
	videoPattern := regexp.MustCompile(`https?://.*\.(m3u8|mp4|flv|mkv)`)
	if videoPattern.MatchString(playUrl) {
		return &spider.Result{
			Code:    1,
			Url:     playUrl,
			Danmaku: danmakuUrl,
			Header:  headers,
		}, nil
	}

	// 尝试解析 URL
	finalUrl := playUrl

	// 如果 URL 不是以 http 开头，可能需要解析
	if !strings.HasPrefix(playUrl, "http://") && !strings.HasPrefix(playUrl, "https://") {
		// 这里可以添加解析逻辑
	}

	// 构建结果
	result := &spider.Result{
		Code:    1,
		Url:     finalUrl,
		Danmaku: danmakuUrl,
		Header:  headers,
	}

	return result, nil
}
