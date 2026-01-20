### Logger 封装说明（基于 zerolog）

本模块是对 rs/zerolog 的工程化封装，目标是：

- 统一日志初始化与输出规范
- 隔离具体日志实现（避免业务代码直接依赖 zerolog）
- 支持结构化日志、Context 注入、文件切割
- 适配本地开发、Docker、生产环境

### 一、设计目标

- 接口隔离：业务层只依赖 Logger 接口
- 结构化日志：统一使用 key-value 形式
- Context 友好：天然支持 request_id 等链路字段
- 可扩展：后续可无痛替换为 zap / slog

### 二、目录结构

```text
pkg/logger/
├── README.md        # 使用说明
├── logger.go        # 对外接口 & 全局方法
├── config.go        # 配置定义
├── zerolog.go       # zerolog 实现
├── context.go       # context 注入
├── fields.go        # 日志字段封装
├── file.go          # 文件切割（lumberjack）
├── logger_test.go   # 单元测试
└── test_helper.go   # 测试辅助
```

### 三、快速开始

#### 1. 初始化日志（必须）
```go
import "your_project/pkg/logger"

func main() {
    logger.Init(logger.Config{
        Level:   "info",
        Format: "json", // json | console
        Service: "user-service",
        Env:     "prod",

        File:       true,
        FilePath:   "./logs/app.log",
        MaxSize:    100, // MB
        MaxBackups: 7,
        MaxAge:     14,  // days
        Compress:   true,
    })

    logger.Info("service started")
}
```
#### 2. 基本使用

```go
logger.Debug("debug message")
logger.Info("info message")
logger.Warn("warn message")
logger.Error("error message")
```
#### 3. 结构化字段（推荐）

```go
logger.Info(
    "user login",
    logger.Str("user_id", "10001"),
    logger.Int("age", 18),
)
```
> 错误日志：
```go
logger.Error(
    "db query failed",
    logger.Err(err),
)
```
### 四、Context 日志（强烈推荐）

#### 1. 注入 request_id

```go
ctx := context.Background()
ctx = logger.WithRequestID(ctx, "req-123")
```

#### 2. 使用 context logger

```go
logger.Ctx(ctx).Info("handle request")
```
> 输出示例（JSON）：

```go 
{
  "level": "info",
  "service": "user-service",
  "env": "prod",
  "request_id": "req-123",
  "message": "handle request"
}
```

### 五、配置说明（Config）

```go
type Config struct {
    Level      string // debug | info | warn | error
    Format     string // json | console
    Service    string // 服务名
    Env        string // 环境

    File       bool   // 是否写文件
    FilePath   string // 文件路径
    MaxSize    int    // 单文件大小（MB）
    MaxBackups int    // 最大备份数
    MaxAge     int    // 保留天数
    Compress   bool   // 是否压缩
}
```

### 六、日志级别说明

| Level | 说明                   |
| ----- | -------------------- |
| debug | 开发调试                 |
| info  | 业务关键路径               |
| warn  | 可恢复异常                |
| error | 错误                   |
| fatal | 致命错误（会 `os.Exit(1)`） |

### 七、为什么不直接用 zerolog

本封装解决了 `zerolog` 在工程实践中的几个问题：

- 避免业务代码到处 zerolog.New(...)
- 统一字段（service / env / request_id）
- 方便测试（buffer / mock）
- 便于未来替换日志库

业务代码 `不应感知 zerolog` 的存在。

### 八、测试

>运行所有日志相关测试：
```bash
go test ./pkg/logger -v
```
测试覆盖：
- Logger 接口完整性
- 所有日志级别
- Field 注入
- Context 日志
- 错误字段输出

### 九、扩展建议（已预留结构）
当前封装可自然扩展为：

- Gin / Fiber / Echo 中间件
- 自动注入 trace_id / span_id
- 动态日志级别（HTTP / Signal）
- NamedLogger（模块日志）
- slog 兼容（Go 1.21+）

### 十、注意事项

- 必须在 main 启动阶段调用 Init
- Fatal 会直接退出进程
- 不建议在业务代码中直接使用 zerolog