package utils

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// PostMultipartForm 发送 multipart/form-data POST 请求
// baseUrl: 基础 URL
// path: 路径
// formData: 表单数据
// headers: 请求头
// 返回响应体字符串和错误
func PostMultipartForm(baseUrl, path string, formData map[string]string, headers map[string]string) (string, error) {
	// 构建完整 URL
	fullUrl := baseUrl + path

	// 创建 multipart writer
	var buf bytes.Buffer
	writer := multipart.NewWriter(&buf)

	// 添加表单字段
	for key, value := range formData {
		if err := writer.WriteField(key, value); err != nil {
			return "", fmt.Errorf("failed to write field %s: %w", key, err)
		}
	}

	// 关闭 writer
	if err := writer.Close(); err != nil {
		return "", fmt.Errorf("failed to close multipart writer: %w", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", fullUrl, &buf)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置 Content-Type
	req.Header.Set("Content-Type", writer.FormDataContentType())

	// 设置其他请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 检查状态码
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	return string(body), nil
}

// PostFormURLEncoded 发送 application/x-www-form-urlencoded POST 请求
// baseUrl: 基础 URL
// path: 路径
// formData: 表单数据（字符串形式，如 JSON）
// headers: 请求头
// 返回响应体字符串和错误
// 注意：根据 Java 代码 RequestBody.create(MediaType.parse("application/x-www-form-urlencoded"), str)
// JSON 字符串应该直接作为请求体发送，而不是作为表单字段
func PostFormURLEncoded(baseUrl, path string, formData string, headers map[string]string) (string, error) {
	// 构建完整 URL
	fullUrl := baseUrl + path

	// 直接发送 JSON 字符串作为请求体（与 Java 代码一致）
	// 创建请求
	req, err := http.NewRequest("POST", fullUrl, strings.NewReader(formData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置 Content-Type
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	// 设置其他请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	return string(body), nil
}

// GetRequest 发送 GET 请求
// fullUrl: 完整 URL（可能包含查询参数）
// headers: 请求头
// 返回响应体字符串和错误
func GetRequest(fullUrl string, headers map[string]string) (string, error) {
	// 创建请求
	req, err := http.NewRequest("GET", fullUrl, nil)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	return string(body), nil
}

// PostJSON 发送 application/json POST 请求
// baseUrl: 基础 URL
// path: 路径
// jsonData: JSON 数据（可以是 map 或结构体）
// headers: 请求头
// 返回响应体字符串和错误
func PostJSON(baseUrl, path string, jsonData any, headers map[string]string) (string, error) {
	// 构建完整 URL
	fullUrl := baseUrl + path

	// 将数据转换为 JSON
	jsonBytes, err := json.Marshal(jsonData)
	if err != nil {
		return "", fmt.Errorf("failed to marshal JSON: %w", err)
	}

	// 创建请求
	req, err := http.NewRequest("POST", fullUrl, bytes.NewReader(jsonBytes))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置 Content-Type
	req.Header.Set("Content-Type", "application/json; charset=utf-8")

	// 设置其他请求头
	for key, value := range headers {
		req.Header.Set(key, value)
	}

	// 发送请求
	client := &http.Client{
		Timeout: 30 * time.Second,
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response body: %w", err)
	}

	return string(body), nil
}

// BuildQueryString 构建查询字符串
// params: 参数 map
// 返回查询字符串（不包含 ?）
func BuildQueryString(params map[string]string) string {
	values := url.Values{}
	for key, value := range params {
		values.Add(key, value)
	}
	return values.Encode()
}

// GetCurrentTimestamp 获取当前时间戳（秒）
func GetCurrentTimestamp() string {
	return fmt.Sprintf("%d", time.Now().Unix())
}
