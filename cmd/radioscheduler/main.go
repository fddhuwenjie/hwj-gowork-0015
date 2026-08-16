package main

import (
	"log"
	"net/http"
	"os"
	"radioscheduler/internal/clock"
	"radioscheduler/internal/httpapi"
	"radioscheduler/internal/service"
	"radioscheduler/internal/storage"
)

func main() {
	store := storage.NewMemoryStore()
	clk := clock.NewRealClock()
	svc := service.NewScheduler(store, clk)
	handler := httpapi.NewServer(svc)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port
	log.Printf("服务启动，监听 %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
