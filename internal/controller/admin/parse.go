package admin

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/internal/service"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// ParseAdminAPI 解析器管理 API
type ParseAdminAPI struct {
	mgr           *manager.Manager
	healthChecker *service.HealthChecker
}

// NewParseAdminAPI 创建解析器管理 API
func NewParseAdminAPI(m *manager.Manager) *ParseAdminAPI {
	return &ParseAdminAPI{
		mgr:           m,
		healthChecker: service.NewHealthChecker(m.DB()),
	}
}

// RegisterRoutes 注册路由
func (api *ParseAdminAPI) RegisterRoutes(g *echo.Group) {
	g.GET("", api.List)
	g.POST("", api.Create)
	g.GET("/:id", api.Get)
	g.PUT("/:id", api.Update)
	g.DELETE("/:id", api.Delete)
	g.POST("/import", api.Import)
	g.GET("/export", api.Export)
	g.POST("/:id/check", api.Check)
	g.POST("/batch-check", api.BatchCheck)
}

// checkDB 检查数据库是否可用
func (api *ParseAdminAPI) checkDB(c *echo.Context) error {
	if api.mgr.DB() == nil {
		return c.JSON(http.StatusServiceUnavailable, dto.Error[any](503, "数据库未初始化"))
	}
	return nil
}

// List 获取解析器列表
func (api *ParseAdminAPI) List(c *echo.Context) error {
	if err := api.checkDB(c); err != nil {
		return err
	}

	var req dto.ParseListRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 设置默认分页
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	// 构建查询
	db := api.mgr.DB().Model(&database.Parse{})

	// 应用筛选条件
	if req.Platform != "" {
		db = db.Where("platform = ?", req.Platform)
	}
	if req.Type > 0 {
		db = db.Where("type = ?", req.Type)
	}
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 应用排序
	orderBy := req.OrderBy
	if orderBy == "" {
		orderBy = "weight"
	}
	order := req.Order
	if order == "" {
		order = "desc"
	}
	db = db.Order(orderBy + " " + order)

	// 应用分页
	offset := (req.Page - 1) * req.PageSize
	db = db.Offset(offset).Limit(req.PageSize)

	// 执行查询
	var parsers []database.Parse
	if err := db.Find(&parsers).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 转换响应
	items := make([]dto.ParseItem, len(parsers))
	for i, p := range parsers {
		items[i] = api.toParseItem(&p)
	}

	return c.JSON(http.StatusOK, dto.PageSuccess(items, total, req.Page, req.PageSize))
}

// Get 获取单个解析器
func (api *ParseAdminAPI) Get(c *echo.Context) error {
	id := c.Param("id")

	var parser database.Parse
	if err := api.mgr.DB().First(&parser, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "解析器不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	return c.JSON(http.StatusOK, dto.Success(api.toParseItem(&parser)))
}

// Create 创建解析器
func (api *ParseAdminAPI) Create(c *echo.Context) error {
	var req dto.ParseAdminRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 验证必填字段
	if req.Name == "" || req.URL == "" {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "名称和URL为必填项"))
	}

	// 设置默认值
	if req.Weight == 0 {
		req.Weight = 1
	}
	if req.Status == 0 {
		req.Status = 1
	}
	if req.SuccessPath == "" {
		req.SuccessPath = "$.code"
	}
	if req.SuccessValue == "" {
		req.SuccessValue = "0"
	}
	if req.URLPath == "" {
		req.URLPath = "$.url"
	}

	// 创建记录
	parser := database.Parse{
		Name:         req.Name,
		URL:          req.URL,
		Type:         req.Type,
		Platform:     req.Platform,
		Weight:       req.Weight,
		Tags:         req.Tags,
		Status:       req.Status,
		Headers:      req.Headers,
		SuccessPath:  req.SuccessPath,
		SuccessValue: req.SuccessValue,
		URLPath:      req.URLPath,
	}

	if err := api.mgr.DB().Create(&parser).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "创建失败: "+err.Error()))
	}

	return c.JSON(http.StatusCreated, dto.Success(api.toParseItem(&parser)))
}

// Update 更新解析器
func (api *ParseAdminAPI) Update(c *echo.Context) error {
	id := c.Param("id")

	var req dto.ParseAdminRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 查找记录
	var parser database.Parse
	if err := api.mgr.DB().First(&parser, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "解析器不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 更新字段
	updates := map[string]any{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.URL != "" {
		updates["url"] = req.URL
	}
	if req.Type > 0 {
		updates["type"] = req.Type
	}
	if req.Platform != "" {
		updates["platform"] = req.Platform
	}
	if req.Weight > 0 {
		updates["weight"] = req.Weight
	}
	if req.Tags != "" {
		updates["tags"] = req.Tags
	}
	updates["status"] = req.Status
	if req.Headers != "" {
		updates["headers"] = req.Headers
	}
	if req.SuccessPath != "" {
		updates["success_path"] = req.SuccessPath
	}
	if req.SuccessValue != "" {
		updates["success_value"] = req.SuccessValue
	}
	if req.URLPath != "" {
		updates["url_path"] = req.URLPath
	}

	if err := api.mgr.DB().Model(&parser).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "更新失败"))
	}

	// 重新查询
	api.mgr.DB().First(&parser, id)

	return c.JSON(http.StatusOK, dto.Success(api.toParseItem(&parser)))
}

// Delete 删除解析器
func (api *ParseAdminAPI) Delete(c *echo.Context) error {
	id := c.Param("id")

	result := api.mgr.DB().Delete(&database.Parse{}, id)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "删除失败"))
	}
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, dto.Error[any](404, "解析器不存在"))
	}

	return c.JSON(http.StatusOK, dto.Success[any](nil))
}

// Import 批量导入解析器
func (api *ParseAdminAPI) Import(c *echo.Context) error {
	var req dto.ParseImportRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	if len(req.Parsers) == 0 {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "导入数据为空"))
	}

	// 批量创建
	parsers := make([]database.Parse, len(req.Parsers))
	for i, p := range req.Parsers {
		parsers[i] = database.Parse{
			Name:         p.Name,
			URL:          p.URL,
			Type:         p.Type,
			Platform:     p.Platform,
			Weight:       p.Weight,
			Tags:         p.Tags,
			Status:       p.Status,
			Headers:      p.Headers,
			SuccessPath:  p.SuccessPath,
			SuccessValue: p.SuccessValue,
			URLPath:      p.URLPath,
		}

		// 设置默认值
		if parsers[i].Weight == 0 {
			parsers[i].Weight = 1
		}
		if parsers[i].Status == 0 {
			parsers[i].Status = 1
		}
		if parsers[i].SuccessPath == "" {
			parsers[i].SuccessPath = "$.code"
		}
		if parsers[i].SuccessValue == "" {
			parsers[i].SuccessValue = "0"
		}
		if parsers[i].URLPath == "" {
			parsers[i].URLPath = "$.url"
		}
	}

	if err := api.mgr.DB().Create(&parsers).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "导入失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, dto.Success(map[string]int{"imported": len(parsers)}))
}

// Export 导出解析器配置
func (api *ParseAdminAPI) Export(c *echo.Context) error {
	var parsers []database.Parse
	if err := api.mgr.DB().Find(&parsers).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 转换为导出格式
	items := make([]dto.ParseAdminRequest, len(parsers))
	for i, p := range parsers {
		items[i] = dto.ParseAdminRequest{
			Name:         p.Name,
			URL:          p.URL,
			Type:         p.Type,
			Platform:     p.Platform,
			Weight:       p.Weight,
			Tags:         p.Tags,
			Status:       p.Status,
			Headers:      p.Headers,
			SuccessPath:  p.SuccessPath,
			SuccessValue: p.SuccessValue,
			URLPath:      p.URLPath,
		}
	}

	return c.JSON(http.StatusOK, dto.Success(items))
}

// Check 健康检查单个解析器
func (api *ParseAdminAPI) Check(c *echo.Context) error {
	id := c.Param("id")

	var req dto.ParseCheckRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	result, err := api.healthChecker.CheckByID(c.Request().Context(), id, req.TestURL)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "检查失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, dto.Success(result))
}

// BatchCheck 批量健康检查
func (api *ParseAdminAPI) BatchCheck(c *echo.Context) error {
	var req dto.ParseBatchCheckRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	results, err := api.healthChecker.BatchCheck(c.Request().Context(), req.Platform, req.TestURL)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "检查失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, dto.Success(results))
}

// toParseItem 转换为 DTO
func (api *ParseAdminAPI) toParseItem(p *database.Parse) dto.ParseItem {
	item := dto.ParseItem{
		ID:            p.ID,
		Name:          p.Name,
		URL:           p.URL,
		Type:          p.Type,
		Platform:      p.Platform,
		Weight:        p.Weight,
		Tags:          p.Tags,
		Status:        p.Status,
		Headers:       p.Headers,
		SuccessPath:   p.SuccessPath,
		SuccessValue:  p.SuccessValue,
		URLPath:       p.URLPath,
		LastCheckTime: p.LastCheckTime,
		LastUsed:      p.LastUsed,
		SuccessCount:  p.SuccessCount,
		FailCount:     p.FailCount,
		CreatedAt:     p.CreatedAt,
		UpdatedAt:     p.UpdatedAt,
	}

	// 计算成功率
	total := p.SuccessCount + p.FailCount
	if total > 0 {
		item.SuccessRate = float64(p.SuccessCount) / float64(total) * 100
	}

	return item
}
