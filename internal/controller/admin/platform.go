package admin

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// PlatformAdminAPI 平台规则管理 API
type PlatformAdminAPI struct {
	mgr *manager.Manager
}

// NewPlatformAdminAPI 创建平台规则管理 API
func NewPlatformAdminAPI(m *manager.Manager) *PlatformAdminAPI {
	return &PlatformAdminAPI{mgr: m}
}

// RegisterRoutes 注册路由
func (api *PlatformAdminAPI) RegisterRoutes(g *echo.Group) {
	g.GET("", api.List)
	g.POST("", api.Create)
	g.GET("/:id", api.Get)
	g.PUT("/:id", api.Update)
	g.DELETE("/:id", api.Delete)
}

// checkDB 检查数据库是否可用
func (api *PlatformAdminAPI) checkDB(c *echo.Context) error {
	if api.mgr.DB() == nil {
		return c.JSON(http.StatusServiceUnavailable, dto.Error[any](503, "数据库未初始化"))
	}
	return nil
}

// List 获取平台规则列表
func (api *PlatformAdminAPI) List(c *echo.Context) error {
	if err := api.checkDB(c); err != nil {
		return err
	}

	var req dto.PlatformListRequest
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
	db := api.mgr.DB().Model(&database.Platform{})

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 应用分页
	offset := (req.Page - 1) * req.PageSize
	db = db.Offset(offset).Limit(req.PageSize).Order("id desc")

	// 执行查询
	var platforms []database.Platform
	if err := db.Find(&platforms).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 转换响应
	items := make([]dto.PlatformItem, len(platforms))
	for i, p := range platforms {
		items[i] = api.toPlatformItem(&p)
	}

	return c.JSON(http.StatusOK, dto.PageSuccess(items, total, req.Page, req.PageSize))
}

// Get 获取单个平台规则
func (api *PlatformAdminAPI) Get(c *echo.Context) error {
	id := c.Param("id")

	var platform database.Platform
	if err := api.mgr.DB().First(&platform, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "平台规则不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	return c.JSON(http.StatusOK, dto.Success(api.toPlatformItem(&platform)))
}

// Create 创建平台规则
func (api *PlatformAdminAPI) Create(c *echo.Context) error {
	var req dto.PlatformRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 验证必填字段
	if req.Name == "" || req.Rule == "" {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "名称和规则为必填项"))
	}

	// 创建记录
	platform := database.Platform{
		Name: req.Name,
		Rule: req.Rule,
	}

	if err := api.mgr.DB().Create(&platform).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "创建失败: "+err.Error()))
	}

	return c.JSON(http.StatusCreated, dto.Success(api.toPlatformItem(&platform)))
}

// Update 更新平台规则
func (api *PlatformAdminAPI) Update(c *echo.Context) error {
	id := c.Param("id")

	var req dto.PlatformRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 查找记录
	var platform database.Platform
	if err := api.mgr.DB().First(&platform, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "平台规则不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 更新字段
	updates := map[string]any{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.Rule != "" {
		updates["rule"] = req.Rule
	}

	if err := api.mgr.DB().Model(&platform).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "更新失败"))
	}

	// 重新查询
	api.mgr.DB().First(&platform, id)

	return c.JSON(http.StatusOK, dto.Success(api.toPlatformItem(&platform)))
}

// Delete 删除平台规则
func (api *PlatformAdminAPI) Delete(c *echo.Context) error {
	id := c.Param("id")

	result := api.mgr.DB().Delete(&database.Platform{}, id)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "删除失败"))
	}
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, dto.Error[any](404, "平台规则不存在"))
	}

	return c.JSON(http.StatusOK, dto.Success[any](nil))
}

// toPlatformItem 转换为 DTO
func (api *PlatformAdminAPI) toPlatformItem(p *database.Platform) dto.PlatformItem {
	return dto.PlatformItem{
		ID:        p.ID,
		Name:      p.Name,
		Rule:      p.Rule,
		CreatedAt: p.CreatedAt,
		UpdatedAt: p.UpdatedAt,
	}
}
