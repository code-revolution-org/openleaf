package repo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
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
var ErrAdminExists = errors.New("repo: admin already exists")

// ErrUsernameTaken 用户名已被占用 / username is taken.
var ErrUsernameTaken = errors.New("repo: username already taken")

// ErrUserNotFound 用户不存在 / user does not exist.
var ErrUserNotFound = errors.New("repo: user not found")

// HasAdmin reports whether an admin exists.
// HasAdmin 判断是否已存在站长。
func HasAdmin(ctx context.Context, db *sql.DB) (bool, error) {
	var n int
	// 部分唯一索引保证最多一个站长，这里直接数 admin 行 / at most one admin is guaranteed by the partial unique index
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM users WHERE role = 'admin'`).Scan(&n); err != nil {
		// 查询站长数量失败（库损坏、权限不足等）
		return false, fmt.Errorf("repo: count admins: %w", err)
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
		// 插入用户失败（字段超长、外键约束、库损坏等）
		return fmt.Errorf("repo: insert user: %w", err)
	}
	return nil
}

// GetUser returns the user with the given username.
// GetUser 返回指定用户名的用户，不存在时返回 ErrUserNotFound。
func GetUser(ctx context.Context, db *sql.DB, username string) (*User, error) {
	u := &User{}
	err := db.QueryRowContext(ctx,
		`SELECT id, username, nickname, password_hash, role FROM users WHERE username = ?`,
		username,
	).Scan(&u.ID, &u.Username, &u.Nickname, &u.PasswordHash, &u.Role)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUserNotFound
	}
	if err != nil {
		// 查询用户失败（库损坏、权限不足等）
		return nil, fmt.Errorf("repo: get user: %w", err)
	}
	return u, nil
}

// UpdatePasswordHash replaces the password hash of the given user.
// UpdatePasswordHash 替换指定用户名的密码哈希，用户不存在时返回 ErrUserNotFound。
func UpdatePasswordHash(ctx context.Context, db *sql.DB, username, passwordHash string) error {
	res, err := db.ExecContext(ctx,
		`UPDATE users SET password_hash = ? WHERE username = ?`,
		passwordHash, username,
	)
	if err != nil {
		// 更新密码失败（库损坏、权限不足等）
		return fmt.Errorf("repo: update password: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrUserNotFound
	}
	return nil
}
