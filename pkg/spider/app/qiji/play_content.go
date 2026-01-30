package qiji

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

func (this *AppQijiSpider) PlayerContent(flag, id string, vipFlags []string) (*spider.Result, error) {
	// 解析 id（格式：name$url|vodName|nid 或 name$parse_api=...&url=...&token=...|vodName|nid）
	parts := strings.Split(id, "|")
	if len(parts) < 3 {
		return &spider.Result{Code: -1, Message: "invalid id format"}, fmt.Errorf("invalid id format")
	}

	urlPart := parts[0] // name$url 或 name$parse_api=...
	vodName := parts[1]
	nid := parts[2]

	// 分离 name 和 url
	urlParts := strings.SplitN(urlPart, "$", 2)
	if len(urlParts) < 2 {
		return &spider.Result{Code: -1, Message: "invalid url format"}, fmt.Errorf("invalid url format")
	}

	playUrl := urlParts[1]

	// 构建弹幕 URL
	danmakuUrl := fmt.Sprintf("?do=appdanmu&vodName=%s&vodIndex=%s&vodUrl=", url.QueryEscape(vodName), url.QueryEscape(nid))

	ext := this.BaseAppSpider.GetExt()

	// 构建请求头
	headers := make(map[string]string)
	if ext.Ua != "" {
		headers["User-Agent"] = ext.Ua
	} else {
		headers["User-Agent"] = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/117.0.0.0 Safari/537.36"
	}

	// 处理不同的 URL 格式
	finalUrl := playUrl

	// 1. 如果是 HTTP URL 且包含 ?url= 或 ?key=
	if matched, _ := regexp.MatchString(`^https?://.*`, playUrl); matched {
		if strings.Contains(playUrl, "?url=") || strings.Contains(playUrl, "?key=") {
			// 尝试获取真实 URL
			respBody, err := utils.GetRequest(playUrl, headers)
			if err == nil {
				// 尝试解析 JSON 响应
				var jsonResp map[string]any
				if err := json.Unmarshal([]byte(respBody), &jsonResp); err == nil {
					if urlVal, ok := jsonResp["url"].(string); ok {
						finalUrl = urlVal
					} else {
						// 尝试正则匹配
						re := regexp.MustCompile(`"url"\s*:\s*"([^"]+)"`)
						matches := re.FindStringSubmatch(respBody)
						if len(matches) > 1 {
							finalUrl = matches[1]
						}
					}
				}
			}
		}
	}

	// 2. 如果是视频格式 URL（m3u8, mp4, mkv）
	if isVideoFormat(finalUrl) {
		return &spider.Result{
			Code:    1,
			Url:     finalUrl,
			Danmaku: danmakuUrl,
			Header:  headers,
		}, nil
	}

	// 3. 如果包含 ?url= 或 ?key= 或 html
	if strings.Contains(finalUrl, "?url=") || strings.Contains(finalUrl, "?key=") || strings.Contains(finalUrl, "html") {
		// 尝试 AES 解码
		decodedUrl := this.eduAesDecode(finalUrl)

		// 匹配 parse_api=...&token
		re := regexp.MustCompile(`(parse_api=)(.*?)(?=&token)(&token)`)
		matches := re.FindStringSubmatch(decodedUrl)
		if len(matches) > 2 {
			parseApiUrl := matches[2]

			// 请求解析 API
			respBody, err := utils.GetRequest(parseApiUrl, nil)
			if err == nil {
				var jsonResp map[string]any
				if err := json.Unmarshal([]byte(respBody), &jsonResp); err == nil {
					if data, ok := jsonResp["data"].(map[string]any); ok {
						if urlVal, ok := data["url"].(string); ok && urlVal != "" {
							return &spider.Result{
								Code:    1,
								Url:     urlVal,
								Danmaku: danmakuUrl,
								Header:  headers,
							}, nil
						}
					}
				}
			}
		}
	}

	// 4. 使用 vodParse 解析
	parsedUrl, err := this.vodParse(this.edu(playUrl))
	if err == nil && parsedUrl != "" {
		return &spider.Result{
			Code:    1,
			Url:     parsedUrl,
			Danmaku: danmakuUrl,
			Header:  headers,
		}, nil
	}

	// 5. 如果解析失败，尝试直接使用 URL
	return &spider.Result{
		Code:    1,
		Url:     finalUrl,
		Danmaku: danmakuUrl,
		Header:  headers,
	}, nil
}

// edu URL 编码处理（简化实现）
func (this *AppQijiSpider) edu(str string) string {
	// 匹配 url=...&token 模式并 URL 编码
	re := regexp.MustCompile(`(url=)(.*?)(?=&token)(&token)`)
	return re.ReplaceAllStringFunc(str, func(match string) string {
		parts := regexp.MustCompile(`(url=)(.*?)(?=&token)(&token)`).FindStringSubmatch(match)
		if len(parts) >= 4 {
			encodedUrl := url.QueryEscape(parts[2])
			return parts[1] + encodedUrl + parts[3]
		}
		return match
	})
}

// eduAesDecode AES 解码处理
func (this *AppQijiSpider) eduAesDecode(str string) string {
	ext := this.BaseAppSpider.GetExt()
	// 匹配 &url=...&token 模式并 AES 解码
	re := regexp.MustCompile(`(&url=)(.*?)(?=&token)(&token)`)
	return re.ReplaceAllStringFunc(str, func(match string) string {
		parts := regexp.MustCompile(`(&url=)(.*?)(?=&token)(&token)`).FindStringSubmatch(match)
		if len(parts) >= 4 && ext.DataKey != "" && ext.DataIv != "" {
			// 尝试 Base64 解码
			decoded, err := base64.StdEncoding.DecodeString(parts[2])
			if err == nil {
				// 尝试 AES 解密
				decrypted, err := utils.AESDecrypt(string(decoded), ext.DataKey)
				if err == nil {
					return parts[1] + decrypted + parts[3]
				}
			}
		}
		return match
	})
}
