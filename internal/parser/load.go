package parser

func LoadParsers() []Parser {
	return []Parser{
		&JsonParser{},
		&WebParser{},
		&CloudParser{},
	}
}
