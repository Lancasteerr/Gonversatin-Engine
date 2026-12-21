package web

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"gonversatin/internal/snapshot"
)

// 原样保留快照层级，空树统一编码为数组，便于页面直接格式化。
func memoryHandler(read func(context.Context) (snapshot.Tree, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 10*time.Second)
		defer cancel()
		tree, err := read(ctx)
		if err != nil {
			operationError(c.Writer, err, 0)
			return
		}
		if tree == nil {
			tree = snapshot.Tree{}
		}
		respond(c.Writer, http.StatusOK, tree)
	}
}
