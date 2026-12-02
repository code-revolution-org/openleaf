package repo

import (
	"context"
	"database/sql"
	"errors"
	"strings"
)

// User 用户表记录 / one row of the users table.
type User struct {
	ID           int64
	Username     string
	Nickname     string
	PasswordHash string
	Role         string
}

// ErrAdminExists 已存在站长 / an admin already exists.
var ErrAdminExists = errors.New("admin already exists")

// ErrUsernameTaken 用户名已被占用 / username is taken.
var ErrUsernameTaken = errors.New("username already taken")

// HasAdmin reports whether an admin exists.
// HasAdmin 判断是否已存在站长。
func HasAdmin(ctx context.Context, db *sql.DB) (bool, error) {
	var n int
	// 部分唯一索引保证最多一个站长，这里直接数 admin 行 / at most one admin is guaranteed by the partial unique index
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// CreateUser inserts a new user.
// CreateUser 插入一个新用户。
func CreateUser(ctx context.Context, db *sql.DB, u *User) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO users (username, nickname, password_hash, role) VALUES (?, ?, ?, ?)`,
		u.Username, u.Nickname, u.PasswordHash, u.Role,
	)
	if err != nil {
		// SQLite 唯一约束冲突 / UNIQUE constraint violation
		if strings.Contains(err.Error(), "UNIQUE constraint failed") {
			return ErrUsernameTaken
		}
		return err
	}
	return nil
}
