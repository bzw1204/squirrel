package parser

import "context"

type WebParser struct {
}

func (p *WebParser) Type() ParserType {
	return ParserTypeWeb
}

func (p *WebParser) Parse(ctx context.Context, url string) (*Response, error) {
	return nil, nil
}
