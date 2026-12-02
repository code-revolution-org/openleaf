// Package service 实现业务逻辑层 / business logic layer.
package service

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/argon2"

	"crypto/rand"
	"encoding/base64"
)

// argon2id 参数：time=1, memory=64MB, threads=4, key=32B, salt=16B
// OWASP 推荐的均衡配置 / OWASP-recommended balanced settings
const (
	argon2Time    = 1
	argon2Memory  = 64 * 1024
	argon2Threads = 4
	argon2KeyLen  = 32
	argon2SaltLen = 16
)

// 用户名 / 密码的长度与字符约束 / username & password constraints
const (
	usernameMinLen = 2
	usernameMaxLen = 20
	passwordMinLen = 10
	passwordMaxLen = 64
	nicknameMaxLen = 20
)

// 校验失败错误 / validation errors
var (
	ErrUsernameLen  = errors.New("username must be 2-20 characters")  // 用户名长度 2~20
	ErrUsernameChar = errors.New("username only allows a-z, 0-9, _")  // 用户名只允许小写字母、数字、下划线
	ErrPasswordLen  = errors.New("password must be 10-64 characters") // 密码长度 10~64
	ErrNicknameLen  = errors.New("nickname must be 1-20 characters")  // 昵称长度 1~20
)

// NormalizeUsername lowercases and trims the username.
// NormalizeUsername 规范化用户名：去掉首尾空白并转小写。
func NormalizeUsername(raw string) string {
	return strings.ToLower(strings.TrimSpace(raw))
}

// ValidateUsername checks length and charset after normalization.
// ValidateUsername 校验规范化后的用户名长度与字符集。
func ValidateUsername(username string) error {
	if len(username) < usernameMinLen || len(username) > usernameMaxLen {
		return ErrUsernameLen
	}
	for _, r := range username {
		ok := (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_'
		if !ok {
			return ErrUsernameChar
		}
	}
	return nil
}

// ValidatePassword checks the password length.
// ValidatePassword 校验密码长度。
func ValidatePassword(password string) error {
	if len(password) < passwordMinLen || len(password) > passwordMaxLen {
		return ErrPasswordLen
	}
	return nil
}

// ValidateNickname checks the nickname length.
// ValidateNickname 校验昵称长度。
func ValidateNickname(nickname string) error {
	// 昵称允许中文，须按字符数而非字节数计算 / count runes, not bytes (Chinese nicknames)
	if n := utf8.RuneCountInString(nickname); n < 1 || n > nicknameMaxLen {
		return ErrNicknameLen
	}
	return nil
}

// phcArgon2ID is the PHC algorithm identifier: "$argon2" + "id".
// phcArgon2ID 是 PHC 格式中的算法标识。
var phcArgon2ID = "$argon2" + "id"

// HashPassword hashes the password with argon2 + id.
// Returns a PHC-format string safe to store in the database.
// HashPassword 用 argon2 + id 算法计算密码哈希，返回 PHC 标准格式字符串，可直接入库。
func HashPassword(password string) (string, error) {
	salt := make([]byte, argon2SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("service: generate salt: %w", err)
	}

	hash := argon2.IDKey([]byte(password), salt, argon2Time, argon2Memory, argon2Threads, argon2KeyLen)

	phc := fmt.Sprintf("%s$v=%d$m=%d,t=%d,p=%d$%s$%s",
		phcArgon2ID,
		argon2.Version, argon2Memory, argon2Time, argon2Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(hash),
	)
	return phc, nil
}
