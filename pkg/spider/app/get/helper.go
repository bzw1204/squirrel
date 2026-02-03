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

// apiResponseWrapper API 外层响应结构（code/msg/data）
type apiResponseWrapper struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
	Data string `json:"data"`
}

// apiRequest 发送 API 请求（AppGet 风格），将响应 body 的 data 字段解密并反序列化为类型 T 后返回。
// path: API 路径（不含 /api.php 前缀）
// formData: 表单数据，按 application/x-www-form-urlencoded 发送
// 泛型 T: 业务 data 的解析实体类型，如 map[string]any 或自定义 struct，直接返回该类型实例
// 注：Go 方法不能带类型参数，故使用包级泛型函数并传入 receiver
func apiRequest[T any](s *AppGetSpider, path string, data url.Values) (T, error) {
	var zero T
	ext := s.BaseAppSpider.GetExt()
	fullTypeUrl := func() string {
		if ext.GetType == "2" {
			return "/qijiappapi.index"
		}
		return "/getappapi.index"
	}()
	fullUrl := fmt.Sprintf("%s/api.php%s%s", ext.Url, fullTypeUrl, path)

	if s.api == nil {
		return zero, fmt.Errorf("resty client is not initialized")
	}

	timestamp := utils.GetCurrentTimestamp()
	s.api.SetHeader("app-api-verify-time", timestamp)

	resp, err := s.api.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded").
		SetFormDataFromValues(data).
		Post(fullUrl)
	if err != nil {
		return zero, fmt.Errorf("failed to send request: %w", err)
	}

	bodyBytes := []byte(resp.String())
	var wrapper apiResponseWrapper
	if err := json.Unmarshal(bodyBytes, &wrapper); err != nil {
		return zero, fmt.Errorf("failed to parse response JSON: %w", err)
	}

	dataStr := wrapper.Data
	if ext.DataKey != "" && ext.DataIv != "" {
		decrypted, err := utils.AESDecrypt(dataStr, ext.DataKey)
		if err != nil {
			return zero, fmt.Errorf("failed to decrypt data: %w", err)
		}
		dataStr = decrypted
	}

	var result T
	if err := json.Unmarshal([]byte(dataStr), &result); err != nil {
		return zero, fmt.Errorf("failed to parse data JSON: %w", err)
	}
	return result, nil
}

// parseVodList 解析视频列表
func (this *AppGetSpider) parseVodList(jsonArray []any) ([]spider.Vod, error) {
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
func (this *AppGetSpider) vodParse(data string) (string, error) {
	ext := this.BaseAppSpider.GetExt()

	// 获取时间戳
	timestamp := utils.GetCurrentTimestamp()

	// 计算签名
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
	if ext.Token != "" {
		headers["app-user-token"] = ext.Token
	}
	headers["app-ui-mode"] = "light"
	headers["app-user-device-id"] = ext.DeviceId
	headers["app-api-verify-time"] = timestamp
	headers["app-api-verify-sign"] = signBase64

	// 与 Python 一致：get_type 为 "2" 时使用 qijiappapi
	vodParsePath := "/api.php/getappapi.index/vodParse"
	if ext.GetType == "2" {
		vodParsePath = "/api.php/qijiappapi.index/vodParse"
	}
	respBody, err := utils.PostFormURLEncoded(ext.Url, vodParsePath, data, headers)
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
func getOrDefault(m map[string]string, key, def string) string {
	if v, ok := m[key]; ok {
		return v
	}
	return def
}

func getString(m map[string]any, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

// parseJSONMap 安全解析 JSON 字符串为 map[string]string
func parseJSONMap(s string) map[string]string {
	m := map[string]string{}
	if s == "" {
		return m
	}
	_ = json.Unmarshal([]byte(s), &m)
	return m
}
