package parser

import "context"

type JsonParser struct {
	BaseParser
}

func (p *JsonParser) Type() ParserType {
	return ParserTypeJSON
}

func (p *JsonParser) Parse(ctx context.Context, url string) (*Response, error) {
	return nil, nil
}
