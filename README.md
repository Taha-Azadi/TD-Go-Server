# 🚀 TD-Go-Server

[![Go Version](https://img.shields.io/badge/go-1.22+-00ADD8?style=flat&logo=go)](https://golang.org)
[![Version](https://img.shields.io/badge/version-v1.0.0-blue)](https://github.com/Taha-Azadi/TD-Go-Server)
[![License](https://img.shields.io/badge/license-MIT-green)](LICENSE)

> A lightweight, Nginx-inspired HTTP server written in Go with production-ready features.

## ✨ Features

| Feature | Description |
|---------|-------------|
| 📁 **Static File Serving** | Serve static files with directory traversal protection |
| 🛣️ **Dynamic Routing** | Clean router with method-based matching |
| 📝 **Structured Logging** | File + stdout logging with access logs |
| 🗜️ **Gzip Compression** | Automatic compression for text/json responses |
| ⏱️ **Rate Limiting** | Per-IP token bucket rate limiter |
| 🧵 **Multi-threaded** | Goroutine-based concurrent request handling |
| ⚙️ **JSON Config** | Easy configuration via `config.json` |
| 🛑 **Graceful Shutdown** | Clean shutdown on SIGINT/SIGTERM |

## 🚀 Quick Start

```bash
# Clone
git clone https://github.com/Taha-Azadi/TD-Go-Server.git
cd TD-Go-Server

# Download dependencies
go mod tidy

# Run
go run main.go

# Or build
go build -o td-server main.go
./td-server
```
# 📡 API Endpoints
```Table
 ______________________________________
|Method     ||Path       ||Description |
|GET	    ||/          ||Home page   |
|GET	    ||/api/health||Health check|
|GET	    ||/api/info	 ||Server info |
|GET	    ||/static/*	 ||Static files|
 ______________________________________
```
# ⚙️ Configuration
## Edit config.json to customize:
```JSON
{
  "server": { "port": "8080" },
  "ratelimit": { "requests_per_second": 10, "burst": 20 },
  "compression": { "enabled": true, "level": 6 }
}
```
# 📁 Project Structure
```plain
TD-Go-Server/
├── main.go              # Entry point
├── config.json          # Configuration
├── router/              # HTTP router
├── logger/              # Structured logging
├── middleware/          # Compression, rate limit, logging
└── static/              # Static files directory
```
# 🧪 Benchmark
```bash
# Rate limit test
for i in {1..15}; do curl -s http://localhost:8080/api/health; done

# Compression test
curl -H "Accept-Encoding: gzip" http://localhost:8080/api/info | gunzip

# Static file
curl http://localhost:8080/static/test.txt
```