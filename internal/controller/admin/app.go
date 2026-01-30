package admin

import (
	"net/http"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/database"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/labstack/echo/v5"
	"gorm.io/gorm"
)

// AppAdminAPI 应用源管理 API
type AppAdminAPI struct {
	mgr *manager.Manager
}

// NewAppAdminAPI 创建应用源管理 API
func NewAppAdminAPI(m *manager.Manager) *AppAdminAPI {
	return &AppAdminAPI{mgr: m}
}

// RegisterRoutes 注册路由
func (api *AppAdminAPI) RegisterRoutes(g *echo.Group) {
	g.GET("", api.List)
	g.POST("", api.Create)
	g.GET("/:id", api.Get)
	g.PUT("/:id", api.Update)
	g.DELETE("/:id", api.Delete)
}

// checkDB 检查数据库是否可用
func (api *AppAdminAPI) checkDB(c *echo.Context) error {
	if api.mgr.DB() == nil {
		return c.JSON(http.StatusServiceUnavailable, dto.Error[any](503, "数据库未初始化"))
	}
	return nil
}

// List 获取应用源列表
func (api *AppAdminAPI) List(c *echo.Context) error {
	if err := api.checkDB(c); err != nil {
		return err
	}

	var req dto.AppListRequest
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
	db := api.mgr.DB().Model(&database.App{})

	// 应用筛选条件
	if req.AppType > 0 {
		db = db.Where("app_type = ?", req.AppType)
	}

	// 获取总数
	var total int64
	if err := db.Count(&total).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 应用分页
	offset := (req.Page - 1) * req.PageSize
	db = db.Offset(offset).Limit(req.PageSize).Order("id desc")

	// 执行查询
	var apps []database.App
	if err := db.Find(&apps).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 转换响应
	items := make([]dto.AppItem, len(apps))
	for i, a := range apps {
		items[i] = api.toAppItem(&a)
	}

	return c.JSON(http.StatusOK, dto.PageSuccess(items, total, req.Page, req.PageSize))
}

// Get 获取单个应用源
func (api *AppAdminAPI) Get(c *echo.Context) error {
	id := c.Param("id")

	var app database.App
	if err := api.mgr.DB().First(&app, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "应用源不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	return c.JSON(http.StatusOK, dto.Success(api.toAppItem(&app)))
}

// Create 创建应用源
func (api *AppAdminAPI) Create(c *echo.Context) error {
	var req dto.AppRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 验证必填字段
	if req.Name == "" {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "名称为必填项"))
	}

	// 设置默认值
	if req.AppType == 0 {
		req.AppType = 1 // 默认为 Get 类型
	}

	// 创建记录
	app := database.App{
		Name:      req.Name,
		AppType:   database.AppType(req.AppType),
		Site:      req.Site,
		Url:       req.URL,
		DataKey:   req.DataKey,
		DataIv:    req.DataIv,
		Version:   req.Version,
		UserAgent: req.UserAgent,
	}

	if err := api.mgr.DB().Create(&app).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "创建失败: "+err.Error()))
	}

	return c.JSON(http.StatusCreated, dto.Success(api.toAppItem(&app)))
}

// Update 更新应用源
func (api *AppAdminAPI) Update(c *echo.Context) error {
	id := c.Param("id")

	var req dto.AppRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败"))
	}

	// 查找记录
	var app database.App
	if err := api.mgr.DB().First(&app, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return c.JSON(http.StatusNotFound, dto.Error[any](404, "应用源不存在"))
		}
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "查询失败"))
	}

	// 更新字段
	updates := map[string]any{}
	if req.Name != "" {
		updates["name"] = req.Name
	}
	if req.AppType > 0 {
		updates["app_type"] = req.AppType
	}
	if req.Site != "" {
		updates["site"] = req.Site
	}
	if req.URL != "" {
		updates["url"] = req.URL
	}
	if req.DataKey != "" {
		updates["data_key"] = req.DataKey
	}
	if req.DataIv != "" {
		updates["data_iv"] = req.DataIv
	}
	if req.Version != "" {
		updates["version"] = req.Version
	}
	if req.UserAgent != "" {
		updates["user_agent"] = req.UserAgent
	}

	if err := api.mgr.DB().Model(&app).Updates(updates).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "更新失败"))
	}

	// 清除 Spider 缓存
	api.mgr.ClearSpiderCache()

	// 重新查询
	api.mgr.DB().First(&app, id)

	return c.JSON(http.StatusOK, dto.Success(api.toAppItem(&app)))
}

// Delete 删除应用源
func (api *AppAdminAPI) Delete(c *echo.Context) error {
	id := c.Param("id")

	result := api.mgr.DB().Delete(&database.App{}, id)
	if result.Error != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "删除失败"))
	}
	if result.RowsAffected == 0 {
		return c.JSON(http.StatusNotFound, dto.Error[any](404, "应用源不存在"))
	}

	// 清除 Spider 缓存
	api.mgr.ClearSpiderCache()

	return c.JSON(http.StatusOK, dto.Success[any](nil))
}

// toAppItem 转换为 DTO
func (api *AppAdminAPI) toAppItem(a *database.App) dto.AppItem {
	return dto.AppItem{
		ID:        a.ID,
		Name:      a.Name,
		AppType:   int(a.AppType),
		Site:      a.Site,
		URL:       a.Url,
		DataKey:   a.DataKey,
		DataIv:    a.DataIv,
		Version:   a.Version,
		UserAgent: a.UserAgent,
		CreatedAt: a.CreatedAt,
		UpdatedAt: a.UpdatedAt,
	}
}
