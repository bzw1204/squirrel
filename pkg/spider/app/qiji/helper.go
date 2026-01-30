package qiji

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

// apiRequest 发送 API 请求（AppQi 风格）
// path: API 路径
// jsonData: JSON 数据字符串
// 返回解密后的响应字符串
func (this *AppQijiSpider) apiRequest(path, jsonData string) (string, error) {
	ext := this.BaseAppSpider.GetExt()

	// 获取时间戳
	timestamp := utils.GetCurrentTimestamp()

	// 构建请求头
	headers := make(map[string]string)
	if ext.Ua != "" {
		headers["User-Agent"] = ext.Ua
	} else {
		headers["User-Agent"] = "okhttp/3.14.9"
	}
	headers["Content-Type"] = "application/x-www-form-urlencoded"
	headers["app-user-device-id"] = ext.DeviceId
	headers["app-version-code"] = ext.Version
	headers["app-api-verify-time"] = timestamp
	headers["app-ui-mode"] = "light"

	// 发送 POST 请求
	respBody, err := utils.PostFormURLEncoded(ext.Url, "/api.php"+path, jsonData, headers)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}

	// 解析响应 JSON
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respBody), &respJSON); err != nil {
		return "", fmt.Errorf("failed to parse response JSON: %w", err)
	}

	// 获取 data 字段
	dataValue, ok := respJSON["data"]
	if !ok {
		return "", fmt.Errorf("data field not found in response")
	}

	dataStr, ok := dataValue.(string)
	if !ok {
		return "", fmt.Errorf("data field is not a string")
	}

	// 解密 data（使用 AES）
	if ext.DataKey != "" && ext.DataIv != "" {
		decrypted, err := utils.AESDecrypt(dataStr, ext.DataKey)
		if err != nil {
			return "", fmt.Errorf("failed to decrypt data: %w", err)
		}
		return decrypted, nil
	}

	return dataStr, nil
}

// parseVodList 解析视频列表
func (this *AppQijiSpider) parseVodList(jsonArray []any) ([]spider.Vod, error) {
	var vodList []spider.Vod

	for _, item := range jsonArray {
		itemMap, ok := item.(map[string]any)
		if !ok {
			continue
		}

		vod := spider.Vod{
			VodID:      getStringValue(itemMap, "vod_id"),
			VodName:    getStringValue(itemMap, "vod_name"),
			VodPic:     getStringValue(itemMap, "vod_pic"),
			VodRemarks: getStringValue(itemMap, "vod_remarks"),
		}

		vodList = append(vodList, vod)
	}

	return vodList, nil
}

// getStringValue 从 map 中获取字符串值
func getStringValue(m map[string]any, key string) string {
	value, ok := m[key]
	if !ok {
		return ""
	}
	if str, ok := value.(string); ok {
		return str
	}
	return fmt.Sprintf("%v", value)
}

// createFilterItem 创建筛选项
func createFilterItem(key string, items []any) spider.Filter {
	filter := spider.Filter{
		Key:   key,
		Value: []spider.SortOption{},
	}

	// 如果 key 是 "sort"，改为 "by"
	if key == "sort" {
		filter.Key = "by"
	}

	// 设置名称
	switch key {
	case "class":
		filter.Name = "类型"
	case "lang":
		filter.Name = "语言"
	case "area":
		filter.Name = "地区"
	case "year":
		filter.Name = "年份"
	case "sort":
		filter.Name = "排序"
	}

	// 添加选项
	for _, item := range items {
		itemStr := fmt.Sprintf("%v", item)
		if len(itemStr) > 1 {
			filter.Value = append(filter.Value, spider.SortOption{
				N: itemStr,
				V: itemStr,
			})
		}
	}

	return filter
}

// vodParse 解析视频播放地址
func (this *AppQijiSpider) vodParse(data string) (string, error) {
	ext := this.BaseAppSpider.GetExt()

	// 获取时间戳
	timestamp := utils.GetCurrentTimestamp()

	// 计算签名（使用 AES 加密 timestamp + dataKey + dataIv）
	signData := timestamp + ext.DataKey + ext.DataIv
	signEncrypted, err := utils.AESEncrypt(signData, ext.DataKey)
	if err != nil {
		return "", fmt.Errorf("failed to encrypt sign: %w", err)
	}
	signBase64 := base64.StdEncoding.EncodeToString([]byte(signEncrypted))

	// 构建请求头
	headers := make(map[string]string)
	if ext.Ua != "" {
		headers["User-Agent"] = ext.Ua
	}
	headers["Connection"] = "Keep-Alive"
	headers["Content-Type"] = "application/x-www-form-urlencoded"
	headers["app-version-code"] = ext.Version
	headers["app-ui-mode"] = "light"
	headers["app-user-device-id"] = ext.DeviceId
	headers["app-api-verify-time"] = timestamp
	headers["app-api-verify-sign"] = signBase64

	// 发送 POST 请求
	respBody, err := utils.PostFormURLEncoded(ext.Url, "/api.php/qijiappapi.index/vodParse", data, headers)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}

	// 解析响应 JSON
	var respJSON map[string]any
	if err := json.Unmarshal([]byte(respBody), &respJSON); err != nil {
		return "", fmt.Errorf("failed to parse response JSON: %w", err)
	}

	// 获取 data 字段并解密
	dataValue, ok := respJSON["data"]
	if !ok {
		return "", fmt.Errorf("data field not found in response")
	}

	dataStr, ok := dataValue.(string)
	if !ok {
		return "", fmt.Errorf("data field is not a string")
	}

	// 解密 data
	if ext.DataKey != "" && ext.DataIv != "" {
		decrypted, err := utils.AESDecrypt(dataStr, ext.DataKey)
		if err != nil {
			return "", fmt.Errorf("failed to decrypt data: %w", err)
		}

		// 解析解密后的 JSON
		var decryptedJSON map[string]any
		if err := json.Unmarshal([]byte(decrypted), &decryptedJSON); err != nil {
			return "", fmt.Errorf("failed to parse decrypted JSON: %w", err)
		}

		// 获取 json.url
		jsonValue, ok := decryptedJSON["json"]
		if !ok {
			return "", fmt.Errorf("json field not found")
		}

		jsonObj, ok := jsonValue.(map[string]any)
		if !ok {
			return "", fmt.Errorf("json field is not an object")
		}

		urlValue, ok := jsonObj["url"]
		if !ok {
			return "", fmt.Errorf("url field not found")
		}

		urlStr, ok := urlValue.(string)
		if !ok {
			return "", fmt.Errorf("url field is not a string")
		}

		return urlStr, nil
	}

	return "", fmt.Errorf("decryption keys not configured")
}

// isVideoFormat 判断是否为视频格式 URL
func isVideoFormat(urlStr string) bool {
	urlStr = strings.ToLower(urlStr)
	return strings.Contains(urlStr, ".m3u8") || strings.Contains(urlStr, ".mp4") || strings.Contains(urlStr, ".mkv")
}
