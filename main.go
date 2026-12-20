package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"
)

type StatusResponse struct {
	Message   string `json:"message"`
	Hostname  string `json:"hostname"`
	GoVersion string `json:"go_version"`
	Timestamp string `json:"timestamp"`
}

func main() {
	// 1. 根路径：返回基础信息
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		fmt.Fprintf(w, "OpenShift Go S2I HTTP Server is running!\nPod: %s\nGo: %s\n", hostname, runtime.Version())
	})

	// 2. 健康检查探针接口（供 OpenShift Liveness/Readiness Probe 使用）
	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	// 3. JSON API 接口
	http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		resp := StatusResponse{
			Message:   "Built natively via OpenShift Source-to-Image (S2I)",
			Hostname:  hostname,
			GoVersion: runtime.Version(),
			Timestamp: time.Now().Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	// OpenShift 默认非 root 运行，必须监听 8080 端口
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Starting Go HTTP server on :%s...\n", port)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		os.Exit(1)
	}
}
