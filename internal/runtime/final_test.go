package runtime

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestFinalProtocol(t *testing.T) {
	// 代码和换行必须原样交付，不能把转义后的 JSON 当成聊天正文。
	reply := strings.Repeat("fmt.Println(\"中文\")\n", 200)
	body, _ := json.Marshal(map[string]any{"Reply": reply, "Memories": []string{" 使用 Go "}})
	got, err := chatOutput.parseFinal(string(body))
	if err != nil || got.Reply != reply || got.CaptureFailed || len(got.Memories) != 1 || got.Memories[0] != "使用 Go" {
		t.Fatal(err)
	}
	for _, suffix := range []string{"", `,"Memories":null`, `,"Memories":1`, `,"Memories":["a",1]`, `,"Memories":["a",null]`, `,"Memories":[" "]`, `,"Memories":[]`} {
		got, err := chatOutput.parseFinal(`{"Reply":"完成"` + suffix + "}")
		if err != nil || got.Reply != "完成" || got.CaptureFailed != (suffix != `,"Memories":[]`) || len(got.Memories) != 0 {
			t.Fatalf("%s: %+v %v", suffix, got, err)
		}
	}
	for _, text := range []string{"普通文本", `{"Memories":["内部"]}`, `{"Reply":42}`, `{"Reply":"截断"`, `{"Reply":" "}`} {
		if got, err := chatOutput.parseFinal(text); err == nil || got.Reply != "" {
			t.Fatal(text)
		}
	}
}
