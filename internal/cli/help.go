package cli

// usage is the CLI usage text.
// usage 是 CLI 的使用说明文本。
const usage = `Usage:
  openleaf                       start the web server
  openleaf help, -h, --help      show this help
  openleaf admin create          create the admin account (interactive)
  openleaf user create           create a user account (interactive)
  openleaf admin passwd <user>   reset a user's password (interactive)`

// Usage returns the CLI usage text.
// Usage 返回 CLI 的使用说明文本。
func Usage() string {
	return usage
}

// IsHelp reports whether the first argument is a help flag or command.
// IsHelp 判断第一个参数是否为帮助命令或标志。
func IsHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "--help"
}
