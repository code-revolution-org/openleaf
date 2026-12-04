package handler

import "net/http"

// Root writes the service name.
// Root 输出服务名，保持原有响应。
func Root(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("openleaf\n"))
}
