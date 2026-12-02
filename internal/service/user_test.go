package service

import (
	"errors"
	"strings"
	"testing"
)

// TestNormalizeUsername covers username normalization.
// TestNormalizeUsername 覆盖用户名规范化。
func TestNormalizeUsername(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{"trims spaces", "  alice  ", "alice"},
		{"lowercases", "Alice", "alice"},
		{"trim and lowercase", " BoB_01 ", "bob_01"},
		{"already clean", "bob", "bob"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := NormalizeUsername(tt.raw); got != tt.want {
				t.Errorf("NormalizeUsername(%q) = %q, want %q", tt.raw, got, tt.want)
			}
		})
	}
}

// TestValidateUsername covers the username validation rules.
// TestValidateUsername 覆盖用户名校验规则。
func TestValidateUsername(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		username string
		wantErr  error
	}{
		{"min length", "ab", nil},
		{"max length", strings.Repeat("a", 20), nil},
		{"too short", "a", ErrUsernameLen},
		{"too long", strings.Repeat("a", 21), ErrUsernameLen},
		{"allowed charset", "a_b09", nil},
		{"uppercase rejected", "Alice", ErrUsernameChar},
		{"dash rejected", "a-b", ErrUsernameChar},
		{"chinese rejected", "小明", ErrUsernameChar},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateUsername(tt.username)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateUsername(%q) = %v, want %v", tt.username, err, tt.wantErr)
			}
		})
	}
}

// TestValidatePassword covers the password length rule.
// TestValidatePassword 覆盖密码长度校验。
func TestValidatePassword(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		password string
		wantErr  error
	}{
		{"min length", "0123456789", nil},
		{"max length", strings.Repeat("x", 64), nil},
		{"too short", "short", ErrPasswordLen},
		{"too long", strings.Repeat("x", 65), ErrPasswordLen},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidatePassword(tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidatePassword(%q) = %v, want %v", tt.password, err, tt.wantErr)
			}
		})
	}
}

// TestValidateNickname covers the nickname length rule (runes, not bytes).
// TestValidateNickname 覆盖昵称长度校验（按字符数而非字节数）。
func TestValidateNickname(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		nickname string
		wantErr  error
	}{
		{"one char", "A", nil},
		{"chinese 20 chars", strings.Repeat("叶", 20), nil},
		{"empty", "", ErrNicknameLen},
		{"chinese 21 chars", strings.Repeat("叶", 21), ErrNicknameLen},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateNickname(tt.nickname)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("ValidateNickname(%q) = %v, want %v", tt.nickname, err, tt.wantErr)
			}
		})
	}
}

// TestHashPassword covers the PHC format and salt uniqueness.
// TestHashPassword 覆盖 PHC 格式与盐值唯一性。
func TestHashPassword(t *testing.T) {
	t.Parallel()

	h1, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	// PHC 前缀应包含算法标识 / PHC prefix must contain the algorithm id
	if !strings.HasPrefix(h1, phcArgon2ID+"$v=") {
		t.Errorf("hash %q has no argon2id PHC prefix", h1)
	}

	// 同一密码两次哈希必须不同（随机盐）/ same password must yield different hashes (random salt)
	h2, err := HashPassword("password123")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if h1 == h2 {
		t.Error("two hashes of the same password are identical, salt is not random")
	}

	// PHC 应为 5 个 $ 分隔的字段 / PHC must have 5 $-separated fields
	if got := strings.Count(h1, "$"); got != 5 {
		t.Errorf("hash has %d '$' separators, want 5: %q", got, h1)
	}
}
