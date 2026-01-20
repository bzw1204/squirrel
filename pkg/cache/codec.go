package cache

import "encoding/json"

type Codec interface {
	Marshal(v any) ([]byte, error)
	Unmarshal(data []byte, v any) error
}
type JSONCodec struct{}

func (c *JSONCodec) Marshal(v any) ([]byte, error) {
	return json.Marshal(v)
}
func (c *JSONCodec) Unmarshal(b []byte, v any) error {
	return json.Unmarshal(b, v)
}
