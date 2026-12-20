package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"runtime"
	"time"
)

// 以下变量将在 S2I assemble 阶段通过 go build -ldflags 动态注入
var (
	GitCommit = "unknown"
	BuildName = "local"
	BuildTime = "unknown"
)

type StatusResponse struct {
	Message   string `json:"message"`
	Hostname  string `json:"hostname"`
	GoVersion string `json:"go_version"`
	GitCommit string `json:"git_commit"`
	BuildName string `json:"build_name"`
	BuildTime string `json:"build_time"`
	Timestamp string `json:"timestamp"`
}

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		fmt.Fprintf(w, "OpenShift Go S2I Server\nPod: %s\nCommit: %s\nBuild: %s\n", hostname, GitCommit, BuildName)
	})

	http.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	})

	http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		hostname, _ := os.Hostname()
		resp := StatusResponse{
			Message:   "Built with custom .s2i/bin/assemble hook!",
			Hostname:  hostname,
			GoVersion: runtime.Version(),
			GitCommit: GitCommit,
			BuildName: BuildName,
			BuildTime: BuildTime,
			Timestamp: time.Now().Format(time.RFC3339),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(resp)
	})

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Starting server on :%s (Commit: %s)...\n", port, GitCommit)
	if err := http.ListenAndServe(":"+port, nil); err != nil {
		fmt.Fprintf(os.Stderr, "Server failed: %v\n", err)
		os.Exit(1)
	}
}
