package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"net/http"

	"github.com/YOUCEFngg/modbus-live-dashboard/internal/config"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/models"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/modbus"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/server"
	"github.com/YOUCEFngg/modbus-live-dashboard/internal/storage"
)

//go:embed all:web
var webFS embed.FS

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	store := storage.NewMemoryStorage(1000)
	updates := make(chan models.MetricUpdate, 100)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	for _, device := range cfg.Devices {
		poller := modbus.NewPoller(device, store, updates)
		go poller.Start(ctx)
	}

	// Serve embedded web files
	webRoot, _ := fs.Sub(webFS, "web")
	http.Handle("/", http.FileServer(http.FS(webRoot)))

	srv := server.NewServer(store, updates)
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	
	log.Printf("Starting dashboard on http://%s", addr)
	if err := srv.Start(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}