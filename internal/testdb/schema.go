// Package testdb 仅供集成测试使用，不读取应用的数据库配置。
package testdb

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

// Open 在独立 schema 执行迁移并返回限定到该 schema 的连接串。
// 升级测试在指定迁移前写入旧版数据，其余测试从空库顺序执行全部迁移。
func Open(t *testing.T, before, seedSQL string) (string, *pgx.Conn) {
	t.Helper()
	dsn := os.Getenv("GONVERSATIN_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("需要设置 GONVERSATIN_TEST_DATABASE_URL 才运行 PostgreSQL 集成测试")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	admin, err := pgx.Connect(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	// 会话锁以数据库内的 ID 为键。不同包的独立 schema 都从 1 编号，需串行运行测试。
	// 使用双整数的测试专用锁，与引擎使用的单 bigint 锁分属不同的键空间。
	t.Cleanup(func() { _ = admin.Close(context.Background()) })
	if _, err := admin.Exec(ctx, "SELECT pg_advisory_lock(712409, 1231)"); err != nil {
		t.Fatal(err)
	}
	name := "gonversatin_test_" + strings.ToLower(rand.Text())
	schema := pgx.Identifier{name}.Sanitize()
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := admin.Exec(ctx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})
	if _, err := admin.Exec(ctx, "CREATE SCHEMA "+schema+"; SET search_path TO "+schema); err != nil {
		t.Fatal(err)
	}

	paths, err := filepath.Glob("../../migrations/*.sql")
	if err != nil {
		t.Fatal(err)
	}
	if len(paths) == 0 {
		t.Fatal("没有找到数据库迁移")
	}
	for _, path := range paths {
		if filepath.Base(path) == before {
			if _, err := admin.Exec(ctx, seedSQL); err != nil {
				t.Fatalf("在 %s 前写入旧版数据: %v", before, err)
			}
		}
		migration, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := admin.Exec(ctx, string(migration)); err != nil {
			t.Fatalf("应用 %s: %v", path, err)
		}
	}
	// pgx 同时支持 URL 和键值连接串，后续每条独立连接都要使用本次测试的 schema。
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			t.Fatal("测试数据库地址无效")
		}
		q := u.Query()
		q.Set("search_path", name)
		u.RawQuery = q.Encode()
		return u.String(), admin
	}
	return dsn + " search_path=" + name, admin
}
