package cli

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"

	"github.com/code-revolution-org/openleaf/internal/repo"
	"github.com/code-revolution-org/openleaf/internal/service"
)

// runAdminPasswd runs the interactive password reset flow.
// runAdminPasswd 执行交互式重置密码的流程。
func runAdminPasswd(ctx context.Context, db *sql.DB, username string) int {
	if err := resetPassword(ctx, db, username); err != nil {
		// 重置密码失败 / failed to reset the password
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

// resetPassword prompts for a new password twice and updates the user's password hash.
// resetPassword 询问两次新密码，校验后更新用户的密码哈希。
func resetPassword(ctx context.Context, db *sql.DB, username string) error {
	// 先确认用户存在，避免白输两遍密码 / check user first, avoid typing a new password twice for nothing
	if _, err := repo.GetUser(ctx, db, username); err != nil {
		return err
	}

	password, err := promptPassword(bufio.NewReader(os.Stdin))
	if err != nil {
		return err
	}

	passwordHash, err := service.HashPassword(password)
	if err != nil {
		return err
	}

	if err := repo.UpdatePasswordHash(ctx, db, username, passwordHash); err != nil {
		return err
	}

	fmt.Printf("Password for %q reset.\n", username)
	return nil
}
