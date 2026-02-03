package config

import (
	"errors"
	"fmt"
)

type Config struct {
	Server   ServerConfig   `json:"server" yaml:"server"`
	Database DatabaseConfig `json:"database" yaml:"database"`
	Redis    RedisConfig    `json:"redis" yaml:"redis"`
	Logger   LoggerConfig   `json:"logger" yaml:"logger"`
}

// Validate 验证配置
func (c *Config) Validate() error {
	if err := c.Server.Validate(); err != nil {
		return fmt.Errorf("server config: %w", err)
	}
	if err := c.Database.Validate(); err != nil {
		return fmt.Errorf("database config: %w", err)
	}
	if err := c.Redis.Validate(); err != nil {
		return fmt.Errorf("redis config: %w", err)
	}
	return nil
}

type LoggerConfig struct {
	Level      string `json:"level" yaml:"level"`
	Path       string `json:"path" yaml:"path"`
	MaxSize    int    `json:"maxSize" yaml:"maxSize"`
	MaxBackups int    `json:"maxBackups" yaml:"maxBackups"`
	MaxAge     int    `json:"maxAge" yaml:"maxAge"`
	Compress   bool   `json:"compress" yaml:"compress"`
}

type ServerConfig struct {
	Port     int    `json:"port" yaml:"port"`
	Password string `json:"password" yaml:"password"` // API 访问密码，用于 validatePwd 验证
}

func (c *ServerConfig) Validate() error {
	if c.Port <= 0 || c.Port > 65535 {
		return errors.New("port must be between 1 and 65535")
	}
	return nil
}

type DatabaseConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Username string `json:"username" yaml:"username"`
	Password string `json:"password" yaml:"password"`
	Database string `json:"database" yaml:"database"`
}

func (c *DatabaseConfig) Validate() error {
	// SQLite路径可以为空（使用默认值）
	return nil
}

type RedisConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Password string `json:"password" yaml:"password"`
	Database int    `json:"database" yaml:"database"`
}

func (c *RedisConfig) Validate() error {
	if c.Host == "" {
		return nil // Redis可选
	}
	if c.Port <= 0 || c.Port > 65535 {
		return errors.New("redis port must be between 1 and 65535")
	}
	if c.Database < 0 || c.Database > 15 {
		return errors.New("redis database must be between 0 and 15")
	}
	return nil
}

type SpiderConfig struct {
	// 基础源的来源地址，例如： https://9877.kstore.space/AnotherDS/movie.json
	Source string `json:"source" yaml:"source"`
	// 更新频率，单位：分钟
	UpdateInterval int `json:"updateInterval" yaml:"updateInterval"`
	// 是否启用加密，默认禁用，方便调试
	EnableCrypto bool `json:"enableCrypto" yaml:"enableCrypto"`
	// 自定义的logo地址
	Logo string `json:"logo" yaml:"logo"`
	// 自定义解析
	Parses []ParseServer `json:"parses" yaml:"parses"`
	// 自定义直播源
	Lives []LiveSource `json:"lives" yaml:"lives"`
}

// ParseServer 解析器配置
type ParseServer struct {
	Name string         `yaml:"name" json:"name" mapstructure:"name"`
	Type int            `yaml:"type" json:"type" mapstructure:"type"`
	URL  string         `yaml:"url" json:"url" mapstructure:"url"`
	Ext  map[string]any `yaml:"ext,omitempty" json:"ext,omitempty" mapstructure:"ext,omitempty"`
}

// LiveSource 直播源配置
type LiveSource struct {
	Name       string `yaml:"name" json:"name" mapstructure:"name"`
	Type       int    `yaml:"type" json:"type" mapstructure:"type"`
	URL        string `yaml:"url" json:"url" mapstructure:"url"`
	EPG        string `yaml:"epg,omitempty" json:"epg,omitempty" mapstructure:"epg,omitempty"`
	PlayerType int    `yaml:"player_type,omitempty" json:"player_type,omitempty" mapstructure:"player_type,omitempty"`
	Timeout    int    `yaml:"timeout,omitempty" json:"timeout,omitempty" mapstructure:"timeout,omitempty"`
}
