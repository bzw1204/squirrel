package config

type Config struct {
	Server   ServerConfig   `json:"server" yaml:"server"`
	Database DatabaseConfig `json:"database" yaml:"database"`
	Redis    RedisConfig    `json:"redis" yaml:"redis"`
	Logger   LoggerConfig   `json:"logger" yaml:"logger"`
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
type DatabaseConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Username string `json:"username" yaml:"username"`
	Password string `json:"password" yaml:"password"`
	Database string `json:"database" yaml:"database"`
}
type RedisConfig struct {
	Host     string `json:"host" yaml:"host"`
	Port     int    `json:"port" yaml:"port"`
	Password string `json:"password" yaml:"password"`
	Database int    `json:"database" yaml:"database"`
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
