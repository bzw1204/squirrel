package api

import (
	"encoding/base64"
	"net/http"
	"strings"

	"github.com/bzw1204/squirrel/internal/controller/dto"
	"github.com/bzw1204/squirrel/internal/manager"
	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/labstack/echo/v5"
)

// VodAPI VOD 模块 API 处理器
type VodAPI struct {
	mgr *manager.Manager
}

// NewVodAPI 创建 VOD API 处理器
func NewVodAPI(m *manager.Manager) *VodAPI {
	return &VodAPI{mgr: m}
}

// RegisterRoutes 注册路由
func (api *VodAPI) RegisterRoutes(g *echo.Group) {
	// T4 标准接口 - 统一入口
	g.GET("/:module", api.Handle)
	g.POST("/:module", api.Handle)
}

// Handle VOD 模块统一处理入口
// 根据参数分发到不同的处理逻辑
func (api *VodAPI) Handle(c *echo.Context) error {
	module := c.Param("module")
	if module == "" {
		module = "app"
	}

	// 绑定请求参数（Quick/Refresh/Filter/Pg 为 string，兼容客户端传 "true"/省略）
	var req dto.VodRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, dto.Error[any](400, "参数解析失败: "+err.Error()))
	}

	// 获取扩展配置
	ext := req.Extend
	if ext == "" {
		ext = "{}"
	}

	// 获取 Spider 实例
	s, err := api.mgr.GetSpiderByExt(module, ext)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "获取爬虫实例失败: "+err.Error()))
	}

	// 根据参数分发处理
	switch {
	case req.Play != "":
		return api.handlePlay(c, s, &req)
	case req.AC != "" && req.T != "":
		return api.handleCategory(c, s, &req)
	case req.AC != "" && req.IDs != "":
		return api.handleDetail(c, s, &req)
	case req.AC != "" && req.Action != "":
		return api.handleAction(c, s, &req)
	case req.WD != "":
		return api.handleSearch(c, s, &req)
	case req.RefreshInt() != 0:
		return api.handleRefresh(c, s, &req)
	default:
		return api.handleHome(c, s, &req)
	}
}

// handleHome 处理首页请求
func (api *VodAPI) handleHome(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	filter := req.FilterInt() == 1

	// 获取首页内容（分类 + 筛选条件）
	homeResult, err := s.HomeContent(filter)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "获取首页内容失败: "+err.Error()))
	}

	// 获取首页视频列表
	videoResult, err := s.HomeVideoContent()
	if err != nil {
		// 首页视频获取失败不影响整体，只记录日志
		videoResult = &spider.Result{List: []spider.Vod{}}
	}

	// 合并结果
	response := api.buildVodResponse(homeResult)
	if videoResult != nil && len(videoResult.List) > 0 {
		response.List = api.convertVodList(videoResult.List)
	}

	return c.JSON(http.StatusOK, response)
}

// handleCategory 处理分类请求
func (api *VodAPI) handleCategory(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	filter := req.FilterInt() == 1

	// 解析筛选扩展参数
	ext := req.Ext
	if ext != "" {
		// Base64 解码
		if decoded, err := base64.StdEncoding.DecodeString(ext); err == nil {
			ext = string(decoded)
		}
	}

	result, err := s.CategoryContent(req.T, req.PgInt(), filter, spider.SpiderExt(ext))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "获取分类内容失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, api.buildVodResponse(result))
}

// handleDetail 处理详情请求
func (api *VodAPI) handleDetail(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	// 解析 IDs（逗号分隔）
	ids := strings.Split(req.IDs, ",")

	result, err := s.DetailContent(ids)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "获取详情失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, api.buildVodResponse(result))
}

// handleSearch 处理搜索请求
func (api *VodAPI) handleSearch(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	quick := req.QuickInt() == 1

	var result *spider.Result
	var err error

	if req.PgInt() > 1 {
		result, err = s.SearchContentWithPage(req.WD, quick, req.PgInt())
	} else {
		result, err = s.SearchContent(req.WD, quick)
	}

	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "搜索失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, api.buildVodResponse(result))
}

// handlePlay 处理播放请求
func (api *VodAPI) handlePlay(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	result, err := s.PlayerContent(req.Flag, req.Play, nil)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "获取播放地址失败: "+err.Error()))
	}

	return c.JSON(http.StatusOK, api.buildVodResponse(result))
}

// handleAction 处理自定义动作
func (api *VodAPI) handleAction(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	result := s.Action(req.Action)
	return c.JSON(http.StatusOK, map[string]any{
		"code":   0,
		"result": result,
	})
}

// handleRefresh 处理刷新请求
func (api *VodAPI) handleRefresh(c *echo.Context, s spider.Spider, req *dto.VodRequest) error {
	// 重新初始化 Spider
	ext := req.Extend
	if ext == "" {
		ext = "{}"
	}

	if err := s.Init(spider.SpiderExt(ext)); err != nil {
		return c.JSON(http.StatusInternalServerError, dto.Error[any](500, "刷新失败: "+err.Error()))
	}

	// 返回首页内容
	return api.handleHome(c, s, req)
}

// buildVodResponse 构建 VOD 响应
func (api *VodAPI) buildVodResponse(result *spider.Result) *dto.VodResponse {
	if result == nil {
		return &dto.VodResponse{Code: 0}
	}

	response := &dto.VodResponse{
		Code:      result.Code,
		Message:   result.Message,
		Page:      result.Page,
		PageCount: result.PageCount,
		Limit:     result.Limit,
		Total:     result.Total,
		URL:       result.Url,
		Parse:     result.Parse,
		Header:    result.Header,
		Danmaku:   result.Danmaku,
		Format:    result.Format,
	}

	// 转换分类
	if len(result.Class) > 0 {
		response.Class = make([]dto.VodClass, len(result.Class))
		for i, c := range result.Class {
			response.Class[i] = dto.VodClass{
				TypeID:   c.TypeID,
				TypeName: c.TypeName,
			}
		}
	}

	// 转换视频列表
	if len(result.List) > 0 {
		response.List = api.convertVodList(result.List)
	}

	// 转换筛选条件
	if result.Filters != nil {
		response.Filters = result.Filters
	}

	return response
}

// convertVodList 转换视频列表
func (api *VodAPI) convertVodList(list []spider.Vod) []dto.VodItem {
	items := make([]dto.VodItem, len(list))
	for i, v := range list {
		items[i] = dto.VodItem{
			VodID:       v.VodID,
			VodName:     v.VodName,
			VodPic:      v.VodPic,
			VodRemarks:  v.VodRemarks,
			VodYear:     v.VodYear,
			VodArea:     v.VodArea,
			VodActor:    v.VodActor,
			VodDirector: v.VodDirector,
			VodContent:  v.VodContent,
			VodPlayFrom: v.VodPlayFrom,
			VodPlayURL:  v.VodPlayURL,
		}
	}
	return items
}
