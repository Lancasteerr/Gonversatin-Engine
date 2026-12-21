package web

import (
	"net/http"
	"strconv"
)

// 采用唯一的十进制表示，拒绝符号、前导零和溢出。
func positiveID(value string) (int64, bool) {
	n, err := strconv.ParseInt(value, 10, 64)
	if err != nil || n <= 0 || strconv.FormatInt(n, 10) != value {
		return 0, false
	}
	return n, true
}

// 列表和历史使用相同的分页参数，各自解释游标内容。
func pageParams(r *http.Request) (int, string, bool) {
	q := r.URL.Query()
	limit := 20
	if q.Has("limit") {
		n, ok := positiveID(q.Get("limit"))
		if !ok || n > 50 || len(q["limit"]) != 1 {
			return 0, "", false
		}
		limit = int(n)
	}
	return limit, q.Get("cursor"), len(q["cursor"]) <= 1
}
