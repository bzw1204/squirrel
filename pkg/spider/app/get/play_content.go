package get

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

func (this *AppGetSpider) PlayerContent(flag, id string, vipFlags []string) (*spider.Result, error) {

	// 2. Base64 解码得到 JSON
	rawJSON, err := base64.StdEncoding.DecodeString(id)
	if err != nil {
		return &spider.Result{Code: -1, Message: "invalid id encoding"}, fmt.Errorf("invalid id encoding: %w", err)
	}

	// 3. 解析 JSON => ids，与 Python 的 ids = json.loads(self.d64(id)) 等价
	var ids map[string]any
	if err := json.Unmarshal(rawJSON, &ids); err != nil {
		return &spider.Result{Code: -1, Message: "invalid id json"}, fmt.Errorf("invalid id json: %w", err)
	}

	ext := this.BaseAppSpider.GetExt()

	// 工具函数：从 ids 中读取字符串，等价于 Python 的 ids.get('field', '')
	getStr := func(key string) string {
		if v, ok := ids[key]; ok && v != nil {
			if s, ok := v.(string); ok {
				return s
			}
			return fmt.Sprintf("%v", v)
		}
		return ""
	}

	rawURL := getStr("url")
	parseAPIURL := getStr("parse_api_url")
	token := getStr("token")

	// 4. 构建 UA：优先使用 urlItem 中的 user_agent，其次扩展配置 UA，最后兜底 okhttp/3.14.9
	ua := getStr("user_agent")
	if ua == "" {
		if ext.Ua != "" {
			ua = ext.Ua
		} else {
			ua = "okhttp/3.14.9"
		}
	}
	headers := map[string]string{"User-Agent": ua}

	playURL := ""
	parseFlag := 0

	// 5. 如果本身就是视频直链，直接返回（等价于 Python 的 is_video_url）
	lowerURL := strings.ToLower(rawURL)
	isVideoURL := rawURL != "" &&
		strings.HasPrefix(lowerURL, "http") &&
		(strings.Contains(lowerURL, ".m3u8") ||
			strings.Contains(lowerURL, ".mp4") ||
			strings.Contains(lowerURL, ".mkv") ||
			strings.Contains(lowerURL, ".ts") ||
			strings.Contains(lowerURL, ".avi") ||
			strings.Contains(lowerURL, ".mov") ||
			strings.Contains(lowerURL, ".flv") ||
			strings.Contains(lowerURL, ".wmv") ||
			strings.Contains(lowerURL, ".webm") ||
			strings.Contains(lowerURL, ".mpeg") ||
			strings.Contains(lowerURL, ".mpg") ||
			strings.Contains(lowerURL, ".3gp") ||
			strings.Contains(lowerURL, ".m4v"))

	if isVideoURL {
		playURL = rawURL
	} else {
		// 6. 按 Python 逻辑尝试通过解析接口获取真实地址
		// 出错时统一回退到 parse_api_url 或原始 url
		func() {
			// 6.1 如果 parse_api_url 中直接带有 url=，按 JSON 接口解析
			if strings.Contains(parseAPIURL, "url=") {
				respBody, err := utils.GetRequest(parseAPIURL, headers)
				if err != nil {
					return
				}

				var respJSON map[string]any
				if err := json.Unmarshal([]byte(respBody), &respJSON); err != nil {
					return
				}

				// data.get('url') or data['data'].get('url')
				if u, ok := respJSON["url"].(string); ok && u != "" {
					playURL = u
					return
				}

				if dataVal, ok := respJSON["data"].(map[string]any); ok {
					if u, ok := dataVal["url"].(string); ok && u != "" {
						playURL = u
						return
					}
				}
				return
			}

			// 6.2 否则，构造 /vodParse 表单并走 AES 加密解析
			// body = {"parse_api": ids.get('parse') or ids['parse_api_url'].replace(ids['url'], ''), "url": quote(self.aes(ids['url'], True)), "token": ids.get('token')}
			parseVal := getStr("parse")
			if parseVal == "" && parseAPIURL != "" && rawURL != "" {
				parseVal = strings.Replace(parseAPIURL, rawURL, "", 1)
			}

			if rawURL == "" || parseVal == "" {
				// 关键字段缺失时，直接返回，由外层 fallback 兜底
				return
			}

			// AES 加密 url，返回 Base64，与 Python 的 self.aes(url, True) 一致
			encryptedURL, err := utils.AESEncrypt(rawURL, ext.DataKey)
			if err != nil {
				return
			}

			form := map[string]string{
				"parse_api": parseVal,
				"url":       url.QueryEscape(encryptedURL),
			}
			if token != "" {
				form["token"] = token
			}

			// 通过 vodParse 发送请求并解析 data/json/url，行为对齐 Python getdata + json.loads(b['json'])['url']
			formStr := utils.BuildQueryString(form)
			parsedURL, err := this.vodParse(formStr)
			if err != nil || parsedURL == "" {
				return
			}
			playURL = parsedURL
		}()
	}

	// 7. 如果前面的解析均失败，按 Python 逻辑兜底为 parse_api_url 或 url，并设置 parse=1
	if playURL == "" {
		playURL = parseAPIURL
		if playURL == "" {
			playURL = rawURL
		}
		if playURL == "" {
			return &spider.Result{Code: -1, Message: "empty play url"}, fmt.Errorf("empty play url")
		}
		parseFlag = 1
	}

	// 8. 返回结果。Python 还对图片直链做了 Mproxy 代理处理，这里暂未实现代理，仅返回直链和 Header。
	return &spider.Result{
		Code:   1,
		Url:    playURL,
		Parse:  parseFlag,
		Header: headers,
	}, nil
}
