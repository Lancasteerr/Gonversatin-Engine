package modeloutput

import (
	"errors"
	"testing"
)

// 同名键即便使用不同的转义也不能覆盖。其他字段仍须可独立读取。
func TestObjectRejectsAmbiguity(t *testing.T) {
	fields, err := Object([]byte(`{"x":1,"\u0078":2,"x":3,"y":true}`), "x", "y")
	if err != nil || fields["x"] != nil || string(fields["y"]) != "true" {
		t.Fatal("重复字段没有隔离", err)
	}
	for _, input := range []string{"null", "[]", `{"X":1}`, `{"x":1} {}`, `{"x":1}text`, "{\"x\":\"\xff\"}"} {
		if _, err := Object([]byte(input), "x"); !errors.Is(err, ErrInvalid) {
			t.Errorf("应拒绝 %q", input)
		}
	}
}
