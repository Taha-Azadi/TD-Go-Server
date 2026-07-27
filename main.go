package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Taha-Azadi/TD-Go-Server/logger"
	"github.com/Taha-Azadi/TD-Go-Server/middleware"
	"github.com/Taha-Azadi/TD-Go-Server/router"
)

type Config struct {
	Server struct {
		Host           string `json:"host"`
		Port           string `json:"port"`
		ReadTimeout    int    `json:"read_timeout"`
		WriteTimeout   int    `json:"write_timeout"`
		IdleTimeout    int    `json:"idle_timeout"`
		MaxHeaderBytes int    `json:"max_header_bytes"`
	} `json:"server"`
	Static struct {
		Enabled bool   `json:"enabled"`
		Path    string `json:"path"`
		Dir     string `json:"dir"`
	} `json:"static"`
	Logging struct {
		Enabled bool   `json:"enabled"`
		File    string `json:"file"`
		Format  string `json:"format"`
		Stdout  bool   `json:"stdout"`
	} `json:"logging"`
	Compression struct {
		Enabled bool `json:"enabled"`
		Level   int  `json:"level"`
		MinSize int  `json:"min_size"`
	} `json:"compression"`
	RateLimit struct {
		Enabled           bool `json:"enabled"`
		RequestsPerSecond int  `json:"requests_per_second"`
		Burst             int  `json:"burst"`
		CleanupInterval   int  `json:"cleanup_interval"`
	} `json:"ratelimit"`
	Routes []struct {
		Method  string `json:"method"`
		Path    string `json:"path"`
		Handler string `json:"handler"`
	} `json:"routes"`
}

func loadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var cfg Config
	if err := json.NewDecoder(file).Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func main() {
	cfg, err := loadConfig("config.json")
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	appLogger, err := logger.New(cfg.Logging.File, cfg.Logging.Stdout)
	if err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer appLogger.Close()

	r := router.New()

	for _, route := range cfg.Routes {
		switch route.Handler {
		case "home":
			r.Handle(route.Method, route.Path, homeHandler)
		case "health":
			r.Handle(route.Method, route.Path, healthHandler)
		case "info":
			r.Handle(route.Method, route.Path, infoHandler)
		}
	}

	if cfg.Static.Enabled {
		r.Static(cfg.Static.Path, cfg.Static.Dir)
	}

	var handler http.Handler = r

	if cfg.RateLimit.Enabled {
		rl := middleware.NewRateLimiter(
			cfg.RateLimit.RequestsPerSecond,
			cfg.RateLimit.Burst,
			time.Duration(cfg.RateLimit.CleanupInterval)*time.Second,
		)
		handler = rl.Middleware(handler)
	}

	if cfg.Compression.Enabled {
		handler = middleware.Compression(cfg.Compression.Level, cfg.Compression.MinSize)(handler)
	}

	if cfg.Logging.Enabled {
		handler = middleware.Logging(appLogger)(handler)
	}

	addr := fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	server := &http.Server{
		Addr:           addr,
		Handler:        handler,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second,
		IdleTimeout:    time.Duration(cfg.Server.IdleTimeout) * time.Second,
		MaxHeaderBytes: cfg.Server.MaxHeaderBytes,
	}

	idleConnsClosed := make(chan struct{})
	go func() {
		sigChan := make(chan os.Signal, 1)
		signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
		<-sigChan

		appLogger.Info("Shutting down server gracefully...")
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := server.Shutdown(ctx); err != nil {
			appLogger.Error(fmt.Sprintf("Server shutdown error: %v", err))
		}
		close(idleConnsClosed)
	}()

	appLogger.Info(fmt.Sprintf("TD-Go-Server v1.0.0 starting on http://%s", addr))
	appLogger.Info(fmt.Sprintf("Static files: %s -> %s", cfg.Static.Path, cfg.Static.Dir))
	appLogger.Info(fmt.Sprintf("Rate limit: %d req/s (burst: %d)", cfg.RateLimit.RequestsPerSecond, cfg.RateLimit.Burst))

	if err := server.ListenAndServe(); err != http.ErrServerClosed {
		appLogger.Error(fmt.Sprintf("Server error: %v", err))
	}

	<-idleConnsClosed
	appLogger.Info("Server stopped.")
}

func homeHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintln(w, `<!DOCTYPE html>
<html>
<head><title>TD-Go-Server</title></head>
<body>
<h1>TD-Go-Server v1.0.0</h1>
<p>A mini Nginx-like HTTP server written in Go.</p>
<p><a href="/static/">Static Files</a> | <a href="/api/health">Health</a> | <a href="/api/info">Info</a></p>
</body>
</html>`)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"status":    "healthy",
		"timestamp": time.Now().UTC().Format(time.RFC3339),
		"version":   "v1.0.0",
	}
	json.NewEncoder(w).Encode(response)
}

func infoHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	response := map[string]interface{}{
		"server":  "TD-Go-Server",
		"version": "v1.0.0",
		"author":  "Taha-Azadi",
		"repo":    "github.com/Taha-Azadi/TD-Go-Server",
		"features": []string{
			"Static file serving",
			"Dynamic routing",
			"Structured logging",
			"Gzip compression",
			"Rate limiting",
			"Graceful shutdown",
			"JSON config",
		},
	}
	json.NewEncoder(w).Encode(response)
}