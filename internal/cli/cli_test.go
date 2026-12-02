package cli

import "testing"

// TestValidArgs covers the syntax validation of command lines.
// TestValidArgs 覆盖命令行语法校验。
func TestValidArgs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		args []string
		want bool
	}{
		{"start web server", nil, true},
		{"help command", []string{"help"}, true},
		{"help flag", []string{"-h"}, true},
		{"admin create", []string{"admin", "create"}, true},
		{"admin passwd with username", []string{"admin", "passwd", "alice"}, true},
		{"user create", []string{"user", "create"}, true},
		{"unknown command", []string{"foo"}, false},
		{"admin missing subcommand", []string{"admin"}, false},
		{"admin unknown subcommand", []string{"admin", "foo"}, false},
		{"admin passwd missing username", []string{"admin", "passwd"}, false},
		{"user missing subcommand", []string{"user"}, false},
		{"user unknown subcommand", []string{"user", "foo"}, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if got := ValidArgs(tt.args); got != tt.want {
				t.Errorf("ValidArgs(%v) = %v, want %v", tt.args, got, tt.want)
			}
		})
	}
}
