package tools

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func RunWithSignal(ctx context.Context, cancel func(), run func(context.Context)) {
	// 捕获退出信号（如 Ctrl+C, kill）
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)
	go run(ctx)
	// 等待退出信号
	<-sigChan
	log.Printf("Received shutdown signal, shutting down...\n")
	// 执行 cancel，会通知所有 goroutine 退出
	cancel()
	// 等待一些时间让 goroutine 完成清理
	time.Sleep(1 * time.Second)
}
