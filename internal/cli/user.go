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

// createUser prompts for username/password and inserts a normal user.
// createUser 询问用户名和密码，校验后以 user 角色写入数据库。
func createUser(ctx context.Context, db *sql.DB) error {
	return promptAndCreate(ctx, db, "user", "User")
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
	return promptAndCreate(ctx, db, "admin", "Admin")
}

// promptAndCreate prompts for username/password, hashes the password and inserts a user of the given role.
// promptAndCreate 询问用户名和密码，计算哈希后以指定角色写入数据库。
func promptAndCreate(ctx context.Context, db *sql.DB, role, label string) error {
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
		Role:         role,
	}
	if err := repo.CreateUser(ctx, db, user); err != nil {
		return err
	}

	fmt.Printf("%s %q created.\n", label, username)
	return nil
}

// promptUsername asks for the username until validation passes.
// promptUsername 循环询问用户名，直到校验通过。
func promptUsername(r *bufio.Reader) (string, error) {
	for {
		fmt.Print("Username: ")
		line, err := r.ReadString('\n')
		if err != nil {
			// 读入失败（EOF、管道中断等），包装上下文便于定位
			return "", fmt.Errorf("cli: read username: %w", err)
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
			// 读入失败（EOF、管道中断等），包装上下文便于定位
			return "", fmt.Errorf("cli: read password: %w", err)
		}

		fmt.Print("Confirm password: ")
		p2, err := readPassword(r)
		if err != nil {
			return "", fmt.Errorf("cli: read password: %w", err)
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
