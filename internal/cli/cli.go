// Package cli 实现命令行交互 / command-line interface.
package cli

import (
	"bufio"
	"context"
	"database/sql"
	"fmt"
	"os"
	"strings"

	"golang.org/x/term"

	"github.com/code-revolution-org/openleaf/internal/repo"
	"github.com/code-revolution-org/openleaf/internal/service"
)

// Run dispatches CLI subcommands. Returns the process exit code.
// Run 分发 CLI 子命令，返回进程退出码。
func Run(ctx context.Context, db *sql.DB, args []string) int {
	// 目前只有 admin create 一个子命令 / only one subcommand for now
	if len(args) >= 2 && args[0] == "admin" && args[1] == "create" {
		return runAdminCreate(ctx, db)
	}

	fmt.Fprintln(os.Stderr, `Usage:
  openleaf                start the web server
  openleaf admin create   create the admin account (interactive)`)
	return 2
}

// runAdminCreate runs the interactive admin creation flow.
// runAdminCreate 执行交互式创建站长的流程。
func runAdminCreate(ctx context.Context, db *sql.DB) int {
	if err := createAdmin(ctx, db); err != nil {
		// 创建站长失败 / failed to create the admin
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

// createAdmin prompts for username/password and inserts the admin.
// createAdmin 询问用户名和密码，校验后写入数据库。
func createAdmin(ctx context.Context, db *sql.DB) error {
	// 唯一站长：已存在则拒绝 / the only admin: refuse if one already exists
	exists, err := repo.HasAdmin(ctx, db)
	if err != nil {
		return err
	}
	if exists {
		return repo.ErrAdminExists
	}

	r := bufio.NewReader(os.Stdin)

	username, err := promptUsername(r)
	if err != nil {
		return err
	}

	password, err := promptPassword(r)
	if err != nil {
		return err
	}

	passwordHash, err := service.HashPassword(password)
	if err != nil {
		return err
	}

	user := &repo.User{
		Username:     username,
		Nickname:     username, // 昵称默认与用户名相同 / nickname defaults to username
		PasswordHash: passwordHash,
		Role:         "admin",
	}
	if err := repo.CreateUser(ctx, db, user); err != nil {
		return err
	}

	fmt.Printf("Admin %q created.\n", username)
	return nil
}

// promptUsername asks for the username until validation passes.
// promptUsername 循环询问用户名，直到校验通过。
func promptUsername(r *bufio.Reader) (string, error) {
	for {
		fmt.Print("Username: ")
		line, err := r.ReadString('\n')
		if err != nil {
			return "", err
		}

		username := service.NormalizeUsername(line)
		if err := service.ValidateUsername(username); err != nil {
			// 校验失败提示后重新输入 / re-prompt after a failed validation
			fmt.Fprintf(os.Stderr, "Invalid username: %v\n", err)
			continue
		}
		return username, nil
	}
}

// promptPassword asks for the password twice until validation passes.
// promptPassword 两次询问密码（不回显），直到校验通过。
func promptPassword(r *bufio.Reader) (string, error) {
	for {
		fmt.Print("Password: ")
		p1, err := readPassword(r)
		if err != nil {
			return "", err
		}

		fmt.Print("Confirm password: ")
		p2, err := readPassword(r)
		if err != nil {
			return "", err
		}

		if p1 != p2 {
			// 两次输入不一致 / passwords do not match
			fmt.Fprintln(os.Stderr, "Passwords do not match.")
			continue
		}
		if err := service.ValidatePassword(p1); err != nil {
			fmt.Fprintf(os.Stderr, "Invalid password: %v\n", err)
			continue
		}
		fmt.Println()
		return p1, nil
	}
}

// readPassword reads a line without echo (falls back to plain read if stdin is not a terminal).
// readPassword 读取一行输入且不回显（stdin 不是终端时退化为普通读取）。
func readPassword(r *bufio.Reader) (string, error) {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		// 非终端环境（如管道），普通读取 / non-tty (e.g. pipe), plain read
		line, err := r.ReadString('\n')
		return strings.TrimRight(line, "\r\n"), err
	}
	b, err := term.ReadPassword(fd)
	fmt.Println() // 回显被关闭，手动换行 / echo is off, print newline manually
	if err != nil {
		return "", err
	}
	return strings.TrimRight(string(b), "\r\n"), nil
}
