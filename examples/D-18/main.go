package main

import (
	"log/slog"
	"os"
	"time"
)

func main() {
	l := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	start := time.Now()
	l.Info("scan completed", "status", "ok", "duration_ms", time.Since(start).Milliseconds())
}
