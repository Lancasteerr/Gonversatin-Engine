package settings

import (
	"testing"
	"time"
)

// 单项常驻不应因未选择的另一项配置错误而无法启动。
func TestDreamingIntervals(t *testing.T) {
	env := map[string]string{}
	lookup := func(k string) (string, bool) { v, ok := env[k]; return v, ok }
	both, err := Dreaming(lookup, "all")
	if err != nil || both.ShortTerm != 30*time.Second || both.Snapshot != 2*time.Minute {
		t.Fatal(both, err)
	}
	env["DREAMING_SHORT_TERM_INTERVAL"] = "45s"
	for _, raw := range []string{"0", "-5s", "bad"} {
		env["DREAMING_SNAPSHOT_INTERVAL"] = raw
		if _, err := Dreaming(lookup, "all"); err == nil {
			t.Fatal(raw)
		}
		only, err := Dreaming(lookup, "short-term")
		if err != nil || only.ShortTerm != 45*time.Second || only.Snapshot != 0 {
			t.Fatal(only, err)
		}
	}
}
