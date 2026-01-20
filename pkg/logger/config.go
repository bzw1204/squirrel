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
}
