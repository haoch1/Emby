package service

import (
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"sync"
	"time"
)

type LogEntry struct {
	Time    string `json:"time"`
	Level   string `json:"level"`
	Scope   string `json:"scope"`
	Message string `json:"message"`
}

const runtimeLogCapacity = 500

type runtimeLog struct {
	mu          sync.Mutex
	entries     [runtimeLogCapacity]LogEntry
	next, count int
}

// Callers supply fixed messages so logs never contain credentials or stream URLs.
func (a *App) log(level, scope, message string) {
	l := &a.logs
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries[l.next] = LogEntry{time.Now().Format(time.RFC3339Nano), level, scope, message}
	l.next = (l.next + 1) % runtimeLogCapacity
	l.count = min(l.count+1, runtimeLogCapacity)
}

func (a *App) GetRuntimeLogs(level, query string, limit int) ([]LogEntry, error) {
	l := &a.logs
	l.mu.Lock()
	defer l.mu.Unlock()
	if limit <= 0 {
		limit = l.count
	}
	level = strings.ToUpper(strings.TrimSpace(level))
	query = strings.ToLower(strings.TrimSpace(query))
	out := make([]LogEntry, 0, min(limit, l.count))
	for i := 0; i < l.count && len(out) < limit; i++ {
		entry := l.entries[(l.next+runtimeLogCapacity-1-i)%runtimeLogCapacity]
		if (level == "" || level == "ALL" || entry.Level == level) &&
			strings.Contains(strings.ToLower(entry.Scope+" "+entry.Message), query) {
			out = append(out, entry)
		}
	}
	return out, nil
}

func (a *App) ClearRuntimeLogs() error {
	l := &a.logs
	l.mu.Lock()
	defer l.mu.Unlock()
	clear(l.entries[:])
	l.next, l.count = 0, 0
	return nil
}

func (a *App) OpenDataDir() error {
	name := "explorer.exe"
	switch runtime.GOOS {
	case "darwin":
		name = "open"
	case "linux":
		name = "xdg-open"
	}
	cmd := exec.Command(name, a.store.DataDir())
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("打开数据目录失败: %w", err)
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
