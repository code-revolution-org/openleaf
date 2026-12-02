package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/code-revolution-org/openleaf/internal/cli"
	"github.com/code-revolution-org/openleaf/internal/repo"
)

func main() {
	ctx := context.Background()

	db, err := repo.Open(ctx)
	if err != nil {
		log.Fatal(err)
	}
	defer func() { _ = db.Close() }()

	// 子命令走 CLI，如 openleaf admin create / subcommands go to the CLI
	if len(os.Args) > 1 {
		os.Exit(cli.Run(ctx, db, os.Args[1:]))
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
