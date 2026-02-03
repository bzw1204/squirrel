package config

import (
	"fmt"
	"sync"

	"github.com/bzw1204/squirrel/pkg/logger"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

var (
	globalConfig     *Config
	configMu         sync.RWMutex
	onChangeHandlers []func(*Config)
)

// InitConfig 初始化配置（支持热更新）
func InitConfig(configPath string) (*Config, error) {
	v := viper.New()

	// 设置默认值
	setDefaults(v)

	// 配置文件设置
	if configPath != "" {
		v.SetConfigFile(configPath)
	} else {
		v.SetConfigName("config")
		v.SetConfigType("yaml")
		v.AddConfigPath(".")
		v.AddConfigPath("/etc/squirrel")
	}

	// 支持环境变量
	v.SetEnvPrefix("SQUIRREL")
	v.AutomaticEnv()

	// 读取配置
	if err := v.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("read config failed: %w", err)
		}
		logger.Warn("config file not found, using defaults")
	}

	// 解析配置
	var cfg Config
	if err := v.Unmarshal(&cfg); err != nil {
		return nil, fmt.Errorf("unmarshal config failed: %w", err)
	}

	// 验证配置
	if err := cfg.Validate(); err != nil {
		return nil, fmt.Errorf("invalid config: %w", err)
	}

	// 保存全局配置
	configMu.Lock()
	globalConfig = &cfg
	configMu.Unlock()

	// 监听配置变更
	v.WatchConfig()
	v.OnConfigChange(func(e fsnotify.Event) {
		logger.Info("config file changed, reloading",
			logger.String("file", e.Name))

		var newCfg Config
		if err := v.Unmarshal(&newCfg); err != nil {
			logger.Error("reload config failed", logger.Err(err))
			return
		}

		if err := newCfg.Validate(); err != nil {
			logger.Error("invalid config after reload", logger.Err(err))
			return
		}

		// 更新全局配置
		configMu.Lock()
		globalConfig = &newCfg
		configMu.Unlock()

		// 触发回调
		for _, handler := range onChangeHandlers {
			go handler(&newCfg)
		}

		logger.Info("config reloaded successfully")
	})

	return &cfg, nil
}

// GetConfig 获取全局配置（线程安全）
func GetConfig() *Config {
	configMu.RLock()
	defer configMu.RUnlock()
	return globalConfig
}

// OnConfigChange 注册配置变更回调
func OnConfigChange(handler func(*Config)) {
	onChangeHandlers = append(onChangeHandlers, handler)
}

func setDefaults(v *viper.Viper) {
	v.SetDefault("server.port", 2622)
	v.SetDefault("server.password", "")
	v.SetDefault("database.database", "squirrel.db")
	v.SetDefault("redis.port", 6379)
	v.SetDefault("redis.database", 0)
}
