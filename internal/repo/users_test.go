package repo

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"

	"github.com/code-revolution-org/openleaf/migrations"
)

// newTestDB opens an in-memory SQLite database with the schema applied.
// newTestDB 打开应用了 schema 的内存 SQLite 数据库。
func newTestDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("open in-memory db: %v", err)
	}
	// 内存库每个连接相互独立，限制单连接避免并行测试拿到无表的连接
	// each :memory: connection is its own db, so keep one connection
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })

	if _, err := db.Exec(migrations.Schema); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return db
}

// TestCreateUser covers inserting users and unique constraint handling.
// TestCreateUser 覆盖用户插入与唯一约束处理。
func TestCreateUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newTestDB(t)

	u := &User{Username: "alice", Nickname: "alice", PasswordHash: "hash", Role: "user"}
	if err := CreateUser(ctx, db, u); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	t.Run("duplicate username", func(t *testing.T) {
		t.Parallel()
		dup := &User{Username: "alice", Nickname: "alice", PasswordHash: "hash", Role: "user"}
		err := CreateUser(ctx, db, dup)
		if !errors.Is(err, ErrUsernameTaken) {
			t.Errorf("CreateUser duplicate = %v, want ErrUsernameTaken", err)
		}
	})
}

// TestHasAdmin covers admin detection and uniqueness.
// TestHasAdmin 覆盖站长检测与唯一性。
func TestHasAdmin(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newTestDB(t)

	exists, err := HasAdmin(ctx, db)
	if err != nil {
		t.Fatalf("HasAdmin: %v", err)
	}
	if exists {
		t.Error("HasAdmin = true on empty table, want false")
	}

	// 插入站长后再查询 / insert an admin then query again
	admin := &User{Username: "root", Nickname: "root", PasswordHash: "hash", Role: "admin"}
	if err := CreateUser(ctx, db, admin); err != nil {
		t.Fatalf("CreateUser admin: %v", err)
	}

	exists, err = HasAdmin(ctx, db)
	if err != nil {
		t.Fatalf("HasAdmin: %v", err)
	}
	if !exists {
		t.Error("HasAdmin = false after inserting admin, want true")
	}

	// 第二个站长必须被部分唯一索引拒绝 / a second admin must be rejected by the partial unique index
	second := &User{Username: "root2", Nickname: "root2", PasswordHash: "hash", Role: "admin"}
	err = CreateUser(ctx, db, second)
	if !errors.Is(err, ErrUsernameTaken) {
		t.Errorf("CreateUser second admin = %v, want ErrUsernameTaken", err)
	}
}

// TestGetUser covers lookup and missing-user handling.
// TestGetUser 覆盖按用户名查询与缺失处理。
func TestGetUser(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newTestDB(t)

	if err := CreateUser(ctx, db, &User{Username: "bob", Nickname: "bob", PasswordHash: "old", Role: "user"}); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	t.Run("existing user", func(t *testing.T) {
		t.Parallel()
		u, err := GetUser(ctx, db, "bob")
		if err != nil {
			t.Fatalf("GetUser: %v", err)
		}
		if u.Username != "bob" || u.PasswordHash != "old" || u.Role != "user" {
			t.Errorf("GetUser = %+v, want bob with old hash and user role", u)
		}
	})

	t.Run("missing user", func(t *testing.T) {
		t.Parallel()
		_, err := GetUser(ctx, db, "nobody")
		if !errors.Is(err, ErrUserNotFound) {
			t.Errorf("GetUser missing = %v, want ErrUserNotFound", err)
		}
	})
}

// TestUpdatePasswordHash covers hash replacement and missing-user handling.
// TestUpdatePasswordHash 覆盖哈希更新与缺失处理。
func TestUpdatePasswordHash(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	db := newTestDB(t)

	if err := CreateUser(ctx, db, &User{Username: "carol", Nickname: "carol", PasswordHash: "old", Role: "user"}); err != nil {
		t.Fatalf("CreateUser: %v", err)
	}

	if err := UpdatePasswordHash(ctx, db, "carol", "new"); err != nil {
		t.Fatalf("UpdatePasswordHash: %v", err)
	}

	u, err := GetUser(ctx, db, "carol")
	if err != nil {
		t.Fatalf("GetUser: %v", err)
	}
	if u.PasswordHash != "new" {
		t.Errorf("password hash = %q, want %q", u.PasswordHash, "new")
	}

	t.Run("missing user", func(t *testing.T) {
		t.Parallel()
		err := UpdatePasswordHash(ctx, db, "nobody", "new")
		if !errors.Is(err, ErrUserNotFound) {
			t.Errorf("UpdatePasswordHash missing = %v, want ErrUserNotFound", err)
		}
	})
}
