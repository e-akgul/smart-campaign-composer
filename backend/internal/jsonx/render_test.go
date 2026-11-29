package jsonx_test

import "encoding/json"

func render(v any) string {
	b, _ := json.Marshal(v)
	return string(b)
}
