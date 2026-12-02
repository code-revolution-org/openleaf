package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/code-revolution-org/openleaf/internal/cli"
	"github.com/code-revolution-org/openleaf/internal/repo"
)

func main() {
	ctx := context.Background()
	args := os.Args[1:]

	// help 无需开库，提前处理 / handle help before opening the db
	if len(args) > 0 && cli.IsHelp(args[0]) {
		fmt.Println(cli.Usage())
		return
	}

	// 用法错误在开库前拦截 / reject usage errors before opening the db
	if !cli.ValidArgs(args) {
		cli.PrintUsageError(args)
		os.Exit(2)
	}

	db, err := repo.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	// 子命令走 CLI，如 openleaf admin create / subcommands go to the CLI
	// os.Exit 会跳过 defer，必须显式关库 / os.Exit skips defers, close the db explicitly
	if len(args) > 0 {
		code := cli.Run(ctx, db, args)
		_ = db.Close()
		os.Exit(code)
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("openleaf\n"))
	})

	srv := &http.Server{
		Addr:              ":8080",
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,  // 防慢速攻击 / slowloris protection
		ReadTimeout:       10 * time.Second, // 读请求超时 / max time to read request
		WriteTimeout:      30 * time.Second, // 写响应超时 / max time to write response
		IdleTimeout:       60 * time.Second, // 空闲连接超时 / keep-alive idle timeout
	}

	log.Printf("openleaf listening on %s", srv.Addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatal(err)
	}
}
