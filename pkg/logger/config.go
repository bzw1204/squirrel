package logger

type Config struct {
	Level   string // debug/info/warn/error
	Format  string // console/json
	Service string
	Env     string

	File       bool
	FilePath   string
	MaxSize    int
	MaxBackups int
	MaxAge     int
	Compress   bool

	// Console 格式自定义选项
	FieldSeparator string // 字段分隔符，默认为 "="，可设置为 ":" 或其他
}
