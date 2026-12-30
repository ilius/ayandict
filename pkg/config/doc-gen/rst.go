package main

import (
	"encoding/json"
	"fmt"
	"time"
)

func codeValue(x any) string {
	return fmt.Sprintf("``%v``", x)
}

func jsonCodeValue(x any) string {
	switch typed := x.(type) {
	case time.Duration:
		return fmt.Sprintf("``%#v``", typed.String())
	case int, float64, string, bool:
		return fmt.Sprintf("``%#v``", x)
	}
	b, _ := json.Marshal(x)
	return fmt.Sprintf("``%s``", string(b))
}
