package parser

import (
	"context"

	"github.com/bzw1204/squirrel/pkg/cache"
)

type Response struct {
	Code     int    `json:"code"`
	Msg      string `json:"msg"`
	Url      string `json:"url,omitempty"`
	From     string `json:"from,omitempty"`
	Platform string `json:"platform,omitempty"`
}
type ParserType string

const (
	ParserTypeJSON  ParserType = "json"
	ParserTypeWeb   ParserType = "web"
	ParserTypeCloud ParserType = "cloud"
)

type BaseParser struct {
	Redis cache.Cache
}

type Parser interface {
	Type() ParserType
	Parse(ctx context.Context, url string) (*Response, error)
}

type PlatformRule struct {
	Platform string `json:"platform"`
	Rule     string `json:"rule"`
}

func (this *BaseParser) ParsePlatform(url string) (ParserType, error) {
	// 从缓存中获取平台规则
	var result ParserType
	err := this.Redis.Get(context.Background(), cache.DefaultKey("platform", url), &result)
	if err != nil {
		return "", err
	}
	return result, nil
}
