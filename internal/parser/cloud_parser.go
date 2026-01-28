package parser

import "context"

type CloudParser struct{}

func (p *CloudParser) Type() ParserType {
	return ParserTypeCloud
}

func (p *CloudParser) Parse(ctx context.Context, url string) (*Response, error) {
	return nil, nil
}
