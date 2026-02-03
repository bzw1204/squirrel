package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/pkg/cache"
	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/tidwall/gjson"
	"gorm.io/gorm"
	"resty.dev/v3"
)

// ParseResult 解析结果
type ParseResult struct {
	URL      string `json:"url"`
	From     string `json:"from"`
	Platform string `json:"platform"`
}

// WorkerPool Worker池
type WorkerPool struct {
	workers   int
	taskQueue chan func()
	wg        sync.WaitGroup
	ctx       context.Context
	cancel    context.CancelFunc
}

func NewWorkerPool(ctx context.Context, workers int) *WorkerPool {
	ctx, cancel := context.WithCancel(ctx)
	pool := &WorkerPool{
		workers:   workers,
		taskQueue: make(chan func(), workers*2),
		ctx:       ctx,
		cancel:    cancel,
	}

	// 启动workers
	for i := 0; i < workers; i++ {
		pool.wg.Add(1)
		go pool.worker()
	}

	return pool
}

func (p *WorkerPool) worker() {
	defer p.wg.Done()
	for {
		select {
		case task := <-p.taskQueue:
			task()
		case <-p.ctx.Done():
			return
		}
	}
}

func (p *WorkerPool) Submit(task func()) error {
	select {
	case p.taskQueue <- task:
		return nil
	case <-p.ctx.Done():
		return p.ctx.Err()
	}
}

func (p *WorkerPool) Shutdown() {
	p.cancel()
	p.wg.Wait()
	close(p.taskQueue)
}

// ParserScheduler 解析器调度器
type ParserScheduler struct {
	db         *gorm.DB
	cache      cache.Cache
	client     *resty.Client
	workerPool *WorkerPool
}

// NewParserScheduler 创建解析器调度器
func NewParserScheduler(db *gorm.DB, c cache.Cache) *ParserScheduler {
	client := resty.New()
	client.SetTimeout(10 * time.Second)
	client.SetHeader("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36")

	return &ParserScheduler{
		db:     db,
		cache:  c,
		client: client,
	}
}

// Parse 解析视频地址（串行模式）
func (s *ParserScheduler) Parse(ctx context.Context, videoURL string, platform string, timeout int, maxRetry int) (*ParseResult, error) {
	if s.db == nil {
		return nil, errors.New("数据库未初始化")
	}

	// 1. 自动识别平台
	if platform == "" {
		platform = s.detectPlatform(ctx, videoURL)
	}

	// 2. 获取可用解析器列表
	parsers, err := s.getAvailableParsers(ctx, platform)
	if err != nil {
		return nil, fmt.Errorf("获取解析器失败: %w", err)
	}

	if len(parsers) == 0 {
		return nil, errors.New("没有可用的解析器")
	}

	// 3. 设置超时
	if timeout <= 0 {
		timeout = 10
	}
	timeoutDuration := time.Duration(timeout) * time.Second

	// 4. 尝试解析（轮询模式）
	var lastErr error
	for retry := 0; retry < maxRetry; retry++ {
		for _, parser := range parsers {
			result, err := s.tryParse(ctx, &parser, videoURL, timeoutDuration)
			if err == nil && result != nil && result.URL != "" {
				// 更新成功统计
				go s.updateStats(parser.Name, true)
				return result, nil
			}

			lastErr = err
			// 更新失败统计
			go s.updateStats(parser.Name, false)
		}
	}

	if lastErr != nil {
		return nil, fmt.Errorf("所有解析器均失败: %w", lastErr)
	}
	return nil, errors.New("解析失败，未获取到有效地址")
}

// ParseConcurrent 并发解析（使用Worker Pool）
func (s *ParserScheduler) ParseConcurrent(ctx context.Context, videoURL string, platform string, timeout int, concurrency int) (*ParseResult, error) {
	// 获取可用解析器列表
	parsers, err := s.getAvailableParsers(ctx, platform)
	if err != nil {
		return nil, fmt.Errorf("获取解析器失败: %w", err)
	}

	if len(parsers) == 0 {
		return nil, errors.New("没有可用的解析器")
	}

	// 限制并发数
	if concurrency <= 0 || concurrency > len(parsers) {
		concurrency = len(parsers)
	}

	// 设置超时
	if timeout <= 0 {
		timeout = 10
	}
	timeoutDuration := time.Duration(timeout) * time.Second

	// 创建带取消的上下文
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	// 创建Worker Pool
	pool := NewWorkerPool(ctx, concurrency)
	defer pool.Shutdown()

	// 结果通道
	resultCh := make(chan *ParseResult, 1)

	// 提交任务到Worker Pool
	for _, parser := range parsers {
		p := parser
		if err := pool.Submit(func() {
			result, err := s.tryParse(ctx, &p, videoURL, timeoutDuration)
			if err == nil && result != nil && result.URL != "" {
				select {
				case resultCh <- result:
					go s.updateStats(p.Name, true)
					cancel()
				default:
				}
			} else {
				go s.updateStats(p.Name, false)
			}
		}); err != nil {
			return nil, err
		}
	}

	// 获取结果
	select {
	case result := <-resultCh:
		if result != nil {
			return result, nil
		}
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	return nil, errors.New("解析失败，未获取到有效地址")
}

// getAvailableParsers 获取可用的解析器列表
func (s *ParserScheduler) getAvailableParsers(ctx context.Context, platform string) ([]database.Parse, error) {
	var parsers []database.Parse

	query := s.db.WithContext(ctx).
		Model(&database.Parse{}).
		Where("status = ?", 1).
		Order("weight DESC")

	// 如果指定了平台，优先匹配该平台
	if platform != "" {
		query = query.Where("platform = ? OR platform = ''", platform)
	}

	if err := query.Find(&parsers).Error; err != nil {
		return nil, err
	}

	return parsers, nil
}

// tryParse 尝试使用指定解析器解析
func (s *ParserScheduler) tryParse(ctx context.Context, parser *database.Parse, videoURL string, timeout time.Duration) (*ParseResult, error) {
	// 构建请求 URL
	requestURL := s.buildRequestURL(parser.URL, videoURL)

	// 创建请求
	req := s.client.R().SetContext(ctx)

	// 设置自定义请求头
	if parser.Headers != "" {
		var headers map[string]string
		if err := json.Unmarshal([]byte(parser.Headers), &headers); err == nil {
			for k, v := range headers {
				req.SetHeader(k, v)
			}
		}
	}

	// 发送请求
	resp, err := req.Get(requestURL)
	if err != nil {
		return nil, fmt.Errorf("请求失败: %w", err)
	}

	if resp.StatusCode() != http.StatusOK {
		return nil, fmt.Errorf("HTTP 状态码: %d", resp.StatusCode())
	}

	// 根据类型处理响应
	switch parser.Type {
	case 1: // JSON 接口
		return s.parseJSONResponse(parser, resp.String())
	case 2: // Web 解析
		return s.parseWebResponse(parser, resp.String())
	case 3: // Cloud 服务
		return s.parseCloudResponse(parser, resp.String())
	default:
		return s.parseJSONResponse(parser, resp.String())
	}
}

// parseJSONResponse 解析 JSON 响应
func (s *ParserScheduler) parseJSONResponse(parser *database.Parse, body string) (*ParseResult, error) {
	// 验证 JSON 格式
	if !gjson.Valid(body) {
		return nil, errors.New("无效的 JSON 格式")
	}

	// 使用 SuccessPath 判断是否成功
	if parser.SuccessPath != "" {
		// 转换 JSONPath 格式为 gjson 格式 ($.data.code -> data.code)
		path := convertJSONPath(parser.SuccessPath)
		result := gjson.Get(body, path)

		if !result.Exists() {
			return nil, errors.New("未找到成功标识")
		}

		// 比较成功值
		successValue := result.String()
		if successValue != parser.SuccessValue {
			return nil, fmt.Errorf("解析失败，返回值: %s", successValue)
		}
	}

	// 使用 URLPath 提取播放地址
	urlPath := parser.URLPath
	if urlPath == "" {
		urlPath = "url"
	} else {
		urlPath = convertJSONPath(urlPath)
	}

	result := gjson.Get(body, urlPath)
	if !result.Exists() {
		return nil, errors.New("未找到播放地址")
	}

	playURL := result.String()
	if playURL == "" {
		return nil, errors.New("播放地址为空")
	}

	return &ParseResult{
		URL:      playURL,
		From:     parser.Name,
		Platform: parser.Platform,
	}, nil
}

// parseWebResponse 解析 Web 响应
func (s *ParserScheduler) parseWebResponse(parser *database.Parse, body string) (*ParseResult, error) {
	// 尝试从 HTML 中提取视频地址
	patterns := []string{
		`"url"\s*:\s*"([^"]+\.m3u8[^"]*)"`,
		`"url"\s*:\s*"([^"]+\.mp4[^"]*)"`,
		`src\s*=\s*["']([^"']+\.m3u8[^"']*)["']`,
		`src\s*=\s*["']([^"']+\.mp4[^"']*)["']`,
		`video\.src\s*=\s*["']([^"']+)["']`,
	}

	for _, pattern := range patterns {
		re := regexp.MustCompile(pattern)
		matches := re.FindStringSubmatch(body)
		if len(matches) > 1 {
			playURL := matches[1]
			// 处理转义
			playURL = strings.ReplaceAll(playURL, `\/`, `/`)

			return &ParseResult{
				URL:      playURL,
				From:     parser.Name,
				Platform: parser.Platform,
			}, nil
		}
	}

	return nil, errors.New("未从网页中提取到视频地址")
}

// parseCloudResponse 解析 Cloud 响应
func (s *ParserScheduler) parseCloudResponse(parser *database.Parse, body string) (*ParseResult, error) {
	// Cloud 服务通常返回 JSON 格式
	return s.parseJSONResponse(parser, body)
}

// buildRequestURL 构建请求 URL
func (s *ParserScheduler) buildRequestURL(baseURL string, videoURL string) string {
	// 替换模板变量
	result := strings.ReplaceAll(baseURL, "{url}", videoURL)
	result = strings.ReplaceAll(result, "{video_url}", videoURL)

	// 如果 URL 不包含变量，则拼接到末尾
	if result == baseURL {
		if strings.Contains(baseURL, "?") {
			result = baseURL + "&url=" + videoURL
		} else {
			result = baseURL + "?url=" + videoURL
		}
	}

	return result
}

// detectPlatform 自动检测视频平台
func (s *ParserScheduler) detectPlatform(ctx context.Context, videoURL string) string {
	// 从数据库获取平台规则
	var platforms []database.Platform
	if s.db != nil {
		if err := s.db.WithContext(ctx).Find(&platforms).Error; err != nil {
			logger.Error("获取平台规则失败", logger.Err(err))
		}
	}

	// 匹配规则
	for _, p := range platforms {
		if p.Rule != "" {
			re, err := regexp.Compile(p.Rule)
			if err != nil {
				continue
			}
			if re.MatchString(videoURL) {
				return p.Name
			}
		}
	}

	// 内置规则
	builtinRules := map[string]string{
		"iqiyi":    `iqiyi\.com`,
		"youku":    `youku\.com`,
		"qq":       `v\.qq\.com`,
		"mgtv":     `mgtv\.com`,
		"bilibili": `bilibili\.com`,
		"sohu":     `sohu\.com`,
		"pptv":     `pptv\.com`,
		"le":       `le\.com`,
	}

	for name, pattern := range builtinRules {
		re := regexp.MustCompile(pattern)
		if re.MatchString(videoURL) {
			return name
		}
	}

	return ""
}

// updateStats 更新解析器统计
func (s *ParserScheduler) updateStats(parserName string, success bool) {
	if s.db == nil {
		return
	}

	now := time.Now()
	updates := map[string]any{
		"last_used": now,
	}

	if success {
		updates["success_count"] = gorm.Expr("success_count + 1")
	} else {
		updates["fail_count"] = gorm.Expr("fail_count + 1")
	}

	if err := s.db.Model(&database.Parse{}).
		Where("name = ?", parserName).
		Updates(updates).Error; err != nil {
		logger.Error("更新解析器统计失败", logger.String("parser", parserName), logger.Err(err))
	}
}

// convertJSONPath 将 JSONPath 格式转换为 gjson 格式
func convertJSONPath(path string) string {
	// 移除开头的 $.
	if strings.HasPrefix(path, "$.") {
		path = path[2:]
	} else if strings.HasPrefix(path, "$") {
		path = path[1:]
	}
	return path
}
