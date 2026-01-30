package get

import (
	"fmt"
	"testing"

	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/bzw1204/squirrel/pkg/spider"
	"github.com/bzw1204/squirrel/pkg/spider/app/utils"
)

// 测试配置
//
//	{
//		"site": "https://wsapi.dafenqi.mom/yuming.txt",
//		"dataKey": "bH5mI8iK0tK7aQ5x",
//		"dataIv": "bH5mI8iK0tK7aQ5x"
//	}
var testExtConfig = spider.SpiderExt(`{
	"site": "https://wsapi.dafenqi.mom/yuming.txt",
	"dataKey": "bH5mI8iK0tK7aQ5x",
	"dataIv": "bH5mI8iK0tK7aQ5x"
}`)

// setupSpider 创建并初始化爬虫实例
func setupSpider(t *testing.T) *AppGetSpider {
	// 初始化 logger，避免 nil pointer dereference
	logger.Init(logger.Config{
		Level:   "info",
		Format:  "console",
		Service: "squirrel",
		Env:     "dev",
		File:    false,
	})

	spider := &AppGetSpider{}
	err := spider.Init(testExtConfig)
	if err != nil {
		t.Fatalf("Failed to initialize spider: %v", err)
	}
	return spider
}

// setupSpiderForBenchmark 为性能测试创建爬虫实例（不使用 t.Fatalf）
func setupSpiderForBenchmark() *AppGetSpider {
	logger.Init(logger.Config{
		Level:   "info",
		Format:  "console",
		Service: "squirrel",
		Env:     "dev",
		File:    false,
	})
	spider := &AppGetSpider{}
	_ = spider.Init(testExtConfig)
	return spider
}

// TestInit 测试初始化功能
func TestInit(t *testing.T) {
	spider := &AppGetSpider{}
	err := spider.Init(testExtConfig)
	if err != nil {
		t.Fatalf("Init failed: %v", err)
	}

	// 验证配置是否正确加载
	ext := spider.BaseAppSpider.GetExt()
	if ext.DataKey != "bH5mI8iK0tK7aQ5x" {
		t.Errorf("Expected DataKey to be 'bH5mI8iK0tK7aQ5x', got '%s'", ext.DataKey)
	}
	if ext.DataIv != "bH5mI8iK0tK7aQ5x" {
		t.Errorf("Expected DataIv to be 'bH5mI8iK0tK7aQ5x', got '%s'", ext.DataIv)
	}
	if ext.Site != "https://wsapi.dafenqi.mom/yuming.txt" {
		t.Errorf("Expected Site to be 'https://wsapi.dafenqi.mom/yuming.txt', got '%s'", ext.Site)
	}

	t.Logf("Init test passed. URL: %s", ext.Url)
}

// TestHomeContent 测试获取首页内容
func TestHomeContent(t *testing.T) {
	spider := setupSpider(t)

	result, err := spider.HomeContent(false)
	if err != nil {
		t.Fatalf("HomeContent failed: %v", err)
	}

	if result == nil {
		t.Fatal("HomeContent returned nil result")
	}

	if result.Code != 1 {
		t.Errorf("Expected Code to be 1, got %d. Message: %s", result.Code, result.Message)
	}

	// 打印结果信息
	t.Logf("HomeContent test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  Classes count: %d", len(result.Class))
	t.Logf("  List count: %d", len(result.List))

	// 如果有分类，打印前几个
	if len(result.Class) > 0 {
		t.Logf("  First class: %s (ID: %v)", result.Class[0].TypeName, result.Class[0].TypeID)
	}

	// 如果有视频列表，打印前几个
	if len(result.List) > 0 {
		t.Logf("  First video: %s (ID: %v)", result.List[0].VodName, result.List[0].VodID)
	}
}

// TestHomeContentWithFilter 测试带筛选的首页内容
func TestHomeContentWithFilter(t *testing.T) {
	spider := setupSpider(t)

	result, err := spider.HomeContent(true)
	if err != nil {
		t.Fatalf("HomeContent with filter failed: %v", err)
	}

	if result == nil {
		t.Fatal("HomeContent returned nil result")
	}

	t.Logf("HomeContent with filter test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  Classes count: %d", len(result.Class))
	t.Logf("  Filters count: %d", len(result.Filters))
}

// TestHomeVideoContent 测试获取首页视频内容
func TestHomeVideoContent(t *testing.T) {
	spider := setupSpider(t)

	result, err := spider.HomeVideoContent()
	if err != nil {
		t.Fatalf("HomeVideoContent failed: %v", err)
	}

	if result == nil {
		t.Fatal("HomeVideoContent returned nil result")
	}

	t.Logf("HomeVideoContent test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  List count: %d", len(result.List))
}

// TestCategoryContent 测试获取分类内容
func TestCategoryContent(t *testing.T) {
	spider := setupSpider(t)

	// 先获取首页以获取分类ID
	homeResult, err := spider.HomeContent(false)
	if err != nil {
		t.Fatalf("Failed to get home content: %v", err)
	}

	if len(homeResult.Class) == 0 {
		t.Skip("No categories available, skipping category content test")
	}

	// 使用第一个分类ID
	typeID := fmt.Sprintf("%v", homeResult.Class[0].TypeID)
	t.Logf("Testing category: %s (ID: %s)", homeResult.Class[0].TypeName, typeID)

	// 测试第一页
	result, err := spider.CategoryContent(typeID, 1, false, "")
	if err != nil {
		t.Fatalf("CategoryContent failed: %v", err)
	}

	if result == nil {
		t.Fatal("CategoryContent returned nil result")
	}

	t.Logf("CategoryContent test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  Page: %d", result.Page)
	t.Logf("  List count: %d", len(result.List))

	if len(result.List) > 0 {
		t.Logf("  First video: %s", result.List[0].VodName)
	}
}

// TestCategoryContentWithFilter 测试带筛选的分类内容
func TestCategoryContentWithFilter(t *testing.T) {
	s := setupSpider(t)

	// 先获取首页以获取分类ID
	homeResult, err := s.HomeContent(true)
	if err != nil {
		t.Fatalf("Failed to get home content: %v", err)
	}

	if len(homeResult.Class) == 0 {
		t.Skip("No categories available, skipping category content test")
	}

	typeID := fmt.Sprintf("%v", homeResult.Class[0].TypeID)

	// 构建筛选条件（使用包名避免变量名冲突）
	filterExt := spider.SpiderExt(`{"class": "全部", "area": "全部", "lang": "全部", "year": "全部"}`)

	result, err := s.CategoryContent(typeID, 1, true, filterExt)
	if err != nil {
		t.Fatalf("CategoryContent with filter failed: %v", err)
	}

	if result == nil {
		t.Fatal("CategoryContent returned nil result")
	}

	t.Logf("CategoryContent with filter test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  List count: %d", len(result.List))
}

// TestSearchContent 测试搜索功能
func TestSearchContent(t *testing.T) {
	spider := setupSpider(t)

	// 使用一个常见的搜索关键词
	keyword := "测试"
	result, err := spider.SearchContent(keyword, false)
	if err != nil {
		t.Fatalf("SearchContent failed: %v", err)
	}

	if result == nil {
		t.Fatal("SearchContent returned nil result")
	}

	t.Logf("SearchContent test passed:")
	t.Logf("  Code: %d", result.Code)
	t.Logf("  List count: %d", len(result.List))

	if len(result.List) > 0 {
		t.Logf("  First result: %s (ID: %v)", result.List[0].VodName, result.List[0].VodID)
	}
}

// TestDetailContent 测试获取详情内容
func TestDetailContent(t *testing.T) {
	spider := setupSpider(t)

	// 先搜索或获取首页以获取一个视频ID
	homeResult, err := spider.HomeContent(false)
	if err != nil {
		t.Fatalf("Failed to get home content: %v", err)
	}

	// 如果有视频列表，使用第一个视频的ID
	if len(homeResult.List) == 0 {
		// 如果没有首页视频，尝试搜索
		searchResult, err := spider.SearchContent("测试", false)
		if err != nil || len(searchResult.List) == 0 {
			t.Skip("No videos available for detail test")
			return
		}
		homeResult = searchResult
	}

	vodID := fmt.Sprintf("%v", homeResult.List[1].VodID)
	t.Logf("Testing detail for video ID: %s", vodID)

	result, err := spider.DetailContent([]string{vodID})
	if err != nil {
		t.Fatalf("DetailContent failed: %v", err)
	}

	if result == nil {
		t.Fatal("DetailContent returned nil result")
	}

	if result.Code != 1 {
		t.Errorf("Expected Code to be 1, got %d. Message: %s", result.Code, result.Message)
	}

	if len(result.List) == 0 {
		t.Fatal("DetailContent returned empty list")
	}

	t.Logf("DetailContent test passed: %+v", result)
}

// TestPlayerContent 测试播放内容（需要有效的播放URL）
func TestPlayerContent(t *testing.T) {
	spider := setupSpider(t)

	// 先获取一个视频的详情
	homeResult, err := spider.HomeContent(false)
	if err != nil {
		t.Fatalf("Failed to get home content: %v", err)
	}

	if len(homeResult.List) == 0 {
		searchResult, err := spider.SearchContent("测试", false)
		if err != nil || len(searchResult.List) == 0 {
			t.Skip("No videos available for player test")
			return
		}
		homeResult = searchResult
	}

	vodID := fmt.Sprintf("%v", homeResult.List[1].VodID)
	detailResult, err := spider.DetailContent([]string{vodID})
	if err != nil {
		t.Skip("Failed to get video detail for player test")
		return
	}

	if len(detailResult.List) == 0 {
		t.Skip("No play URL available for player test")
		return
	}

	// result, err := spider.PlayerContent("", "eyJmcm9tIjoibGVrYW56eXciLCJuYW1lIjoi56ysMDHpm4YiLCJuaWQiOjEsInBhcnNlIjoiMjdiMDAxNjAwZjM5NzYyNTg0ZWJjNWQ4OGQwNzNkYTIiLCJwYXJzZV9hcGlfdXJsIjoiMjdiMDAxNjAwZjM5NzYyNTg0ZWJjNWQ4OGQwNzNkYTJCWVgtY2xadmRWbFVhSGg0ZEd4eFlqZDZPVnBMUm5sbU1tTXZWbFY2VkdSRk9FaGpUMmRWVlVKMVdEVkdWMVZ6UVVoVFIydEJkakZ0YkRGMGR5OW9ZV042VlE9PSIsInRva2VuIjoiIiwidXJsIjoiQllYLWNsWnZkVmxVYUhoNGRHeHhZamQ2T1ZwTFJubG1NbU12VmxWNlZHUkZPRWhqVDJkVlZVSjFXRFZHVjFWelFVaFRSMnRCZGpGdGJERjBkeTlvWVdONlZRPT0iLCJ1c2VyX2FnZW50IjoiIiwidmlkIjoiNCJ9", nil)
	t.Logf("播放链接: %s", detailResult.List[0].VodPlayURL)
	result, err := spider.PlayerContent("", utils.Base64Encode([]byte(detailResult.List[0].VodPlayURL)), nil)
	if err != nil {
		t.Logf("PlayerContent returned error (may be expected): %v", err)
		return
	}

	if result != nil {
		t.Logf("PlayerContent test passed:")
		t.Logf("  Code: %d", result.Code)
		t.Logf("  URL: %s", result.Url)
		t.Logf("  Danmaku: %s", result.Danmaku)
	}
}

// TestInvalidInput 测试无效输入处理
func TestInvalidInput(t *testing.T) {
	spider := setupSpider(t)

	// 测试空的视频ID
	_, err := spider.DetailContent([]string{})
	if err == nil {
		t.Error("Expected error for empty video ID list")
	}

	// 测试空的搜索关键词（应该返回空结果而不是错误）
	result, err := spider.SearchContent("", false)
	if err != nil {
		t.Logf("SearchContent with empty keyword returned error: %v", err)
	} else if result != nil {
		t.Logf("SearchContent with empty keyword returned result with %d items", len(result.List))
	}
}

// BenchmarkHomeContent 性能测试
func BenchmarkHomeContent(b *testing.B) {
	spider := setupSpiderForBenchmark()
	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		_, err := spider.HomeContent(false)
		if err != nil {
			b.Fatalf("HomeContent failed: %v", err)
		}
	}
}
