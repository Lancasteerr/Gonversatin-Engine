package web

import (
	"context"
	"net/http"
	"time"

	"gonversatin/internal/snapshot"
)

// 原样保留快照层级，空树统一编码为数组，便于页面直接格式化。
func memoryHandler(read func(context.Context) (snapshot.Tree, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
		defer cancel()
		tree, err := read(ctx)
		if err != nil {
			operationError(w, err, 0)
			return
		}
		if tree == nil {
			tree = snapshot.Tree{}
		}
		respond(w, http.StatusOK, tree)
	}
}
