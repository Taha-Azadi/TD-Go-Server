package logger

import (
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"time"
)

type Logger struct {
	mu     sync.Mutex
	file   *os.File
	stdout bool
}

func New(filePath string, stdout bool) (*Logger, error) {
	dir := "."
	if filePath != "" {
		dir = filePath[:len(filePath)-len(getFileName(filePath))]
		if dir != "" && dir != "." {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return nil, err
			}
		}
	}

	var file *os.File
	var err error

	if filePath != "" {
		file, err = os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			return nil, err
		}
	}

	return &Logger{
		file:   file,
		stdout: stdout,
	}, nil
}

func (l *Logger) Close() {
	if l.file != nil {
		l.file.Close()
	}
}

func (l *Logger) Info(msg string) {
	l.log("INFO", msg)
}

func (l *Logger) Error(msg string) {
	l.log("ERROR", msg)
}

func (l *Logger) Warn(msg string) {
	l.log("WARN", msg)
}

func (l *Logger) log(level, msg string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	line := fmt.Sprintf("[%s] %s: %s\n", timestamp, level, msg)

	if l.stdout {
		if level == "ERROR" {
			log.Print(line)
		} else {
			fmt.Print(line)
		}
	}

	if l.file != nil {
		l.file.WriteString(line)
		l.file.Sync()
	}
}

func (l *Logger) AccessLog(method, path, ip, status, duration string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	timestamp := time.Now().Format("02/Jan/2006:15:04:05 -0700")
	line := fmt.Sprintf("%s - - [%s] \"%s %s HTTP/1.1\" %s %s\n",
		ip, timestamp, method, path, status, duration)

	if l.stdout {
		fmt.Print(line)
	}

	if l.file != nil {
		l.file.WriteString(line)
	}
}

func getFileName(path string) string {
	for i := len(path) - 1; i >= 0; i-- {
		if path[i] == '/' || path[i] == '\\' {
			return path[i+1:]
		}
	}
	return path
}

func (l *Logger) Writer() io.Writer {
	if l.file != nil {
		return l.file
	}
	return os.Stdout
}