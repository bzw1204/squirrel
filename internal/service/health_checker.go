package service

import (
	"context"
	"fmt"
	"time"

	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/pkg/logger"
	"gorm.io/gorm"
)

// CheckResult 健康检查结果
type CheckResult struct {
	ID           string    `json:"id"`
	Name         string    `json:"name"`
	Success      bool      `json:"success"`
	ResponseTime int64     `json:"response_time"` // 响应时间（毫秒）
	Error        string    `json:"error,omitempty"`
	CheckedAt    time.Time `json:"checked_at"`
}

// HealthChecker 健康检查服务
type HealthChecker struct {
	db        *gorm.DB
	scheduler *ParserScheduler
}

// NewHealthChecker 创建健康检查服务
func NewHealthChecker(db *gorm.DB) *HealthChecker {
	return &HealthChecker{
		db:        db,
		scheduler: NewParserScheduler(db, nil),
	}
}

// CheckByID 检查单个解析器
func (h *HealthChecker) CheckByID(ctx context.Context, id string, testURL string) (*CheckResult, error) {
	if h.db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	// 查询解析器
	var parser database.Parse
	if err := h.db.First(&parser, id).Error; err != nil {
		return nil, fmt.Errorf("解析器不存在: %w", err)
	}

	return h.checkParser(ctx, &parser, testURL)
}

// BatchCheck 批量检查解析器
func (h *HealthChecker) BatchCheck(ctx context.Context, platform string, testURL string) ([]CheckResult, error) {
	if h.db == nil {
		return nil, fmt.Errorf("数据库未初始化")
	}

	// 查询解析器列表
	var parsers []database.Parse
	query := h.db.WithContext(ctx)

	if platform != "" {
		query = query.Where("platform = ?", platform)
	}

	if err := query.Find(&parsers).Error; err != nil {
		return nil, fmt.Errorf("查询解析器失败: %w", err)
	}

	// 批量检查
	results := make([]CheckResult, len(parsers))
	for i, parser := range parsers {
		result, err := h.checkParser(ctx, &parser, testURL)
		if err != nil {
			results[i] = CheckResult{
				Name:      parser.Name,
				Success:   false,
				Error:     err.Error(),
				CheckedAt: time.Now(),
			}
		} else {
			results[i] = *result
		}
	}

	return results, nil
}

// checkParser 检查单个解析器
func (h *HealthChecker) checkParser(ctx context.Context, parser *database.Parse, testURL string) (*CheckResult, error) {
	// 如果没有提供测试 URL，使用默认的
	if testURL == "" {
		testURL = h.getDefaultTestURL(parser.Platform)
	}

	if testURL == "" {
		return nil, fmt.Errorf("未提供测试 URL")
	}

	// 记录开始时间
	startTime := time.Now()

	// 尝试解析
	result, err := h.scheduler.tryParse(ctx, parser, testURL, 10*time.Second)

	// 计算响应时间
	responseTime := time.Since(startTime).Milliseconds()

	// 更新检查时间
	now := time.Now()
	updates := map[string]any{
		"last_check_time": now,
	}

	checkResult := &CheckResult{
		Name:         parser.Name,
		ResponseTime: responseTime,
		CheckedAt:    now,
	}

	if err != nil || result == nil || result.URL == "" {
		checkResult.Success = false
		if err != nil {
			checkResult.Error = err.Error()
		} else {
			checkResult.Error = "未获取到有效地址"
		}
		updates["fail_count"] = gorm.Expr("fail_count + 1")

		// 检查是否需要自动禁用
		h.checkAutoDisable(parser)
	} else {
		checkResult.Success = true
		updates["success_count"] = gorm.Expr("success_count + 1")
	}

	// 更新数据库
	if err := h.db.Model(parser).Updates(updates).Error; err != nil {
		logger.Error("更新解析器状态失败", logger.String("parser", parser.Name), logger.Err(err))
	}

	return checkResult, nil
}

// checkAutoDisable 检查是否需要自动禁用解析器
// 规则：连续失败超过阈值则自动禁用
func (h *HealthChecker) checkAutoDisable(parser *database.Parse) {
	if h.db == nil {
		return
	}

	// 重新查询获取最新数据
	var p database.Parse
	if err := h.db.First(&p, parser.ID).Error; err != nil {
		return
	}

	// 计算连续失败率（简化：用总失败率判断）
	total := p.SuccessCount + p.FailCount
	if total > 0 {
		failRate := float64(p.FailCount) / float64(total)

		// 如果失败率超过 90% 且总调用次数超过 10 次，则禁用
		if failRate > 0.9 && total >= 10 {
			logger.Warn("自动禁用解析器", logger.String("parser", p.Name), logger.Float64("fail_rate", failRate))

			h.db.Model(&p).Update("status", 0)
		}
	}
}

// getDefaultTestURL 获取默认测试 URL
func (h *HealthChecker) getDefaultTestURL(platform string) string {
	testURLs := map[string]string{
		"iqiyi":    "https://www.iqiyi.com/v_19rr1b2emo.html",
		"youku":    "https://v.youku.com/v_show/id_XNTg0NDcxNjI4.html",
		"qq":       "https://v.qq.com/x/cover/mzc00200qc4jh6i.html",
		"mgtv":     "https://www.mgtv.com/b/336727/12345678.html",
		"bilibili": "https://www.bilibili.com/video/BV1xx411c7mu",
	}

	if url, ok := testURLs[platform]; ok {
		return url
	}

	// 返回默认测试 URL
	return testURLs["iqiyi"]
}

// StartScheduledCheck 启动定时健康检查
func (h *HealthChecker) StartScheduledCheck(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("停止定时健康检查")
			return
		case <-ticker.C:
			logger.Info("开始定时健康检查")

			// 获取所有启用的解析器
			var parsers []database.Parse
			if err := h.db.Where("status = ?", 1).Find(&parsers).Error; err != nil {
				logger.Error("获取解析器列表失败", logger.Err(err))
				continue
			}

			// 检查每个解析器
			for _, parser := range parsers {
				result, err := h.checkParser(ctx, &parser, "")
				if err != nil {
					logger.Error("健康检查失败", logger.String("parser", parser.Name), logger.Err(err))
				} else if !result.Success {
					logger.Warn("解析器检查失败", logger.String("parser", parser.Name), logger.String("error", result.Error))
				} else {
					logger.Debug("解析器检查成功", logger.String("parser", parser.Name), logger.Int64("response_time", result.ResponseTime))
				}

				// 添加间隔，避免请求过快
				time.Sleep(time.Second)
			}

			logger.Info("定时健康检查完成", logger.Int("count", len(parsers)))
		}
	}
}
