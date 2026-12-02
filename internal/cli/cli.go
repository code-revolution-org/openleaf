// Package cli 实现命令行交互 / command-line interface.
package cli

import (
	"context"
	"database/sql"
	"fmt"
	"os"
)

// Run dispatches CLI subcommands. Returns the process exit code.
// Args are assumed to be validated by ValidArgs beforehand.
// Run 分发 CLI 子命令，返回进程退出码；args 须经 ValidArgs 预先校验。
func Run(ctx context.Context, db *sql.DB, args []string) int {
	switch args[0] {
	case "admin":
		switch args[1] {
		case "create":
			return runAdminCreate(ctx, db)
		case "passwd":
			return runAdminPasswd(ctx, db, args[2])
		}

	case "user":
		return runUserCreate(ctx, db)
	}

	// ValidArgs 已保证不会走到这里，防御性兜底 / unreachable via ValidArgs, defensive fallback
	fmt.Fprintln(os.Stderr, usage)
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

// runUserCreate runs the interactive user creation flow.
// runUserCreate 执行交互式创建普通用户的流程。
func runUserCreate(ctx context.Context, db *sql.DB) int {
	if err := createUser(ctx, db); err != nil {
		// 创建用户失败 / failed to create the user
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		return 1
	}
	return 0
}

// ValidArgs reports whether the command line is syntactically valid.
// ValidArgs 在不开库的前提下校验命令行语法。
func ValidArgs(args []string) bool {
	if len(args) == 0 {
		// 无参数启动 web 服务 / no args: start the web server
		return true
	}

	switch args[0] {
	case "help", "-h", "--help":
		return true
	case "admin":
		// create 无额外参数；passwd 必须带用户名 / create takes none; passwd needs a username
		if len(args) < 2 {
			return false
		}
		switch args[1] {
		case "create":
			return true
		case "passwd":
			return len(args) >= 3
		}
		return false
	case "user":
		return len(args) >= 2 && args[1] == "create"
	default:
		return false
	}
}

// PrintUsageError writes the usage error for invalid args to stderr.
// PrintUsageError 把无效命令行的错误提示输出到 stderr。
func PrintUsageError(args []string) {
	if len(args) == 0 {
		return
	}

	switch args[0] {
	case "help", "-h", "--help":
		return
	case "admin":
		// passwd 缺少用户名参数 / passwd missing the username argument
		if len(args) >= 2 && args[1] == "passwd" {
			fmt.Fprintln(os.Stderr, `Error: "passwd" requires a username argument

Usage: openleaf admin passwd <username>`)
			return
		}
	}

	// admin/user 存在但子命令缺失或写错 / known command word but missing/invalid subcommand
	if args[0] == "admin" || args[0] == "user" {
		fmt.Fprintf(os.Stderr, "Error: %q requires a subcommand\n\n", args[0])
	} else {
		// 未知命令 / unknown command
		fmt.Fprintf(os.Stderr, "Unknown command %q\n\n", args[0])
	}
	fmt.Fprintln(os.Stderr, usage)
}
