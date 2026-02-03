package get

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

type PlayResponse struct {
	Json RealPlayInfo `json:"json"`
}
type RealPlayInfo struct {
	Code        int    `json:"code"`
	Url         string `json:"url"`
	Ua          string `json:"ua"`
	Ip          string `json:"ip"`
	Type        string `json:"type"`
	MetaReferer string `json:"metareferer"`
}

func (this *AppGetSpider) PlayerContent(flag, id string, vipFlags []string) (*spider.Result, error) {
	infoStr, err := utils.Base64Decode(id)
	ext := this.BaseAppSpider.GetExt()
	if err != nil {
		return nil, fmt.Errorf("播放ID解码失败: %w", err)
	}

	var info map[string]any
	if err := json.Unmarshal([]byte(infoStr), &info); err != nil {
		return nil, err
	}

	vurl := getString(info, "url")
	if this.isVideoURL(vurl) {
		return &spider.Result{
			Parse:  0,
			Url:    vurl,
			Header: getString(info, "user_agent"),
		}, nil
	}

	// 复杂解析逻辑
	parseURL := getString(info, "parse_api_url")
	if strings.Contains(parseURL, "url=") {
		// 直接调用解析接口
		ua := getString(info, "user_agent")
		if ua == "" {
			ua = "okhttp/3.14.9"
		}
		resp, err := this.api.R().
			SetHeader("User-Agent", ua).
			Get(parseURL)
		if err != nil {
			goto fallback
		}
		var result map[string]any
		json.Unmarshal([]byte(resp.String()), &result)
		url := getString(result, "url")
		if url == "" {
			if dataMap, _ := result["data"].(map[string]any); dataMap != nil {
				url = getString(dataMap, "url")
			}
		}
		return &spider.Result{
			Parse:  0,
			Url:    url,
			Header: ua,
		}, nil
	} else {
		encryptedURL, err := utils.AESEncrypt(vurl, ext.DataKey)
		if err != nil {
			// 处理错误
			return nil, fmt.Errorf("AES 加密失败: %w", err)
		}
		// 走 /vodParse 接口
		body := url.Values{
			"parse_api": {getString(info, "parse")},
			"url":       {encryptedURL},
			"token":     {getString(info, "token")},
		}
		data, err := apiRequest[PlayResponse](this, "/vodParse", body)
		if err != nil || data.Json.Code == 0 {
			goto fallback
		}
		jsonStr := data.Json.Url
		if jsonStr == "" {
			goto fallback
		}
		var result map[string]any
		if err := json.Unmarshal([]byte(jsonStr), &result); err != nil {
			goto fallback
		}
		playURL := getString(result, "url")
		if playURL == "" {
			goto fallback
		}
		return &spider.Result{
			Parse:  0,
			Url:    playURL,
			Header: getString(info, "user_agent"),
		}, nil
	}

fallback:
	return &spider.Result{
		Parse: 1,
		Url:   vurl,
	}, nil
}

// isVideoURL 判断是否为直链
func (s *AppGetSpider) isVideoURL(u string) bool {
	videoExts := []string{".mp4", ".avi", ".mov", ".mkv", ".flv", ".wmv", ".webm", ".mpeg", ".mpg", ".3gp", ".m4v", ".m3u8", ".ts"}
	u = strings.ToLower(u)
	for _, ext := range videoExts {
		if strings.Contains(u, ext) && strings.HasPrefix(u, "http") {
			return true
		}
	}
	return false
}
