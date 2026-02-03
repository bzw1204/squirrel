package app

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
)

type AppSpiderExt struct {
	Url      string `json:"url,omitempty"`
	Site     string `json:"site,omitempty"`
	DataKey  string `json:"dataKey,omitempty"`
	DataIv   string `json:"dataIv,omitempty"`
	DeviceId string `json:"deviceId,omitempty"`
	Version  string `json:"version,omitempty"`
	Ua       string `json:"ua,omitempty"`
	Token    string `json:"token,omitempty"`
	// GetType 与 Python 一致：为 "2" 时使用 qijiappapi + vodDetail2，否则 getappapi + vodDetail
	GetType string `json:"get_type,omitempty"`
}
type BaseAppSpider struct {
	ext AppSpiderExt
}

// GetExt 获取扩展配置
func (this *BaseAppSpider) GetExt() AppSpiderExt {
	return this.ext
}

// isUrlValid 验证 URL 是否有效
func isUrlValid(urlStr string) bool {
	if urlStr == "" {
		return false
	}
	// 去除首尾空格
	urlStr = strings.TrimSpace(urlStr)
	if urlStr == "" {
		return false
	}
	// 使用 net/url 包验证 URL 格式
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	// 检查是否有有效的 scheme 和 host
	return parsedURL.Scheme != "" && parsedURL.Host != ""
}

// parseSiteUrl 从 site 字段获取并解析 URL
// 支持两种格式：
// 1. JSON 格式：{"url": "..."}
// 2. 纯文本格式：直接是 URL 字符串（可能是多行）
func parseSiteUrl(site string) (string, error) {
	if site == "" {
		return "", fmt.Errorf("site is empty")
	}

	// 请求 site 获取数据
	response, err := http.Get(site)
	if err != nil {
		return "", fmt.Errorf("failed to request site: %w", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	// 首先尝试解析为 JSON 格式
	var result map[string]any
	err = json.Unmarshal(body, &result)
	if err == nil {
		// JSON 解析成功，提取 url 字段
		urlValue, ok := result["url"]
		if !ok {
			return "", fmt.Errorf("url field not found in JSON response")
		}

		urlStr, ok := urlValue.(string)
		if !ok {
			return "", fmt.Errorf("url field is not a string")
		}

		return urlStr, nil
	}

	// JSON 解析失败，尝试作为纯文本处理
	// 去除首尾空白字符
	textContent := strings.TrimSpace(string(body))
	if textContent == "" {
		return "", fmt.Errorf("site returned empty content")
	}

	// 返回纯文本内容（可能是多行 URL）
	return textContent, nil
}

func (this *BaseAppSpider) Init(ext spider.SpiderExt) error {
	// 将ext转换为AppSpiderExt
	var appSpiderExt AppSpiderExt
	err := json.Unmarshal([]byte(ext), &appSpiderExt)
	if err != nil {
		return err
	}

	// 首先检查 url 字段是否为空
	if appSpiderExt.Url == "" {
		// 如果 url 为空，则从 site 字段获取
		if appSpiderExt.Site != "" {
			siteUrl, err := parseSiteUrl(appSpiderExt.Site)
			if err != nil {
				log.Printf("AppGet: Failed to parse site URL: %v", err)
				return fmt.Errorf("both url and site are invalid: %w", err)
			}

			// 如果获取到的 URL 不为空，处理可能的多行 URL
			if siteUrl != "" {
				// 按换行符分割
				urlLines := strings.Split(siteUrl, "\n")

				// 遍历找到第一个有效的 URL
				for _, line := range urlLines {
					trimmedUrl := strings.TrimSpace(line)
					if trimmedUrl != "" && isUrlValid(trimmedUrl) {
						log.Printf("AppGet: Using valid URL: %s", trimmedUrl)
						appSpiderExt.Url = trimmedUrl
						break
					}
				}

				// 如果遍历完所有行都没有找到有效 URL
				if appSpiderExt.Url == "" {
					log.Printf("AppGet: Both url and site are invalid!")
					return fmt.Errorf("both url and site are invalid: no valid URL found")
				}
			} else {
				log.Printf("AppGet: Both url and site are invalid!")
				return fmt.Errorf("both url and site are invalid: site returned empty url")
			}
		} else {
			log.Printf("AppGet: Both url and site are invalid!")
			return fmt.Errorf("both url and site are invalid: url is empty and site is empty")
		}
	}

	// 保存配置到结构体中，以便后续使用
	this.ext = appSpiderExt

	return nil
}

// 以下为 Spider 接口的默认桩实现，子类可按需覆盖

// Action 默认无自定义操作
func (this *BaseAppSpider) Action(action string) string {
	return ""
}

// LocalProxy 默认不代理
func (this *BaseAppSpider) LocalProxy(params map[string]any) ([]*spider.Result, error) {
	return nil, nil
}

// LiveContent 默认不支持直播
func (this *BaseAppSpider) LiveContent(url string) (*spider.Result, error) {
	return nil, nil
}

// ManualVideoCheck 默认不需要手动检查
func (this *BaseAppSpider) ManualVideoCheck() (bool, error) {
	return false, nil
}

// IsVideoFormat 默认不判断，返回 false
func (this *BaseAppSpider) IsVideoFormat(url string) (bool, error) {
	return false, nil
}

// Destroy 默认无资源需要释放
func (this *BaseAppSpider) Destroy() {}
