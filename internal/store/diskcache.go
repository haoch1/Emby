package store

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
)

type CacheStats struct {
	ArtworkBytes  int64 `json:"artworkBytes"`
	ArtworkFiles  int   `json:"artworkFiles"`
	PlaybackBytes int64 `json:"playbackBytes"`
	PlaybackFiles int   `json:"playbackFiles"`
}

type cacheMeta struct {
	ContentType string `json:"contentType"`
}

type DiskCache struct {
	mu           sync.RWMutex
	dir          string
	artworkLimit int64
	used         int64
}

func NewDiskCache(cacheRoot string, artworkLimitMB int) *DiskCache {
	c := &DiskCache{dir: filepath.Join(cacheRoot, "artwork")}
	c.Configure(artworkLimitMB)
	return c
}

func (c *DiskCache) Configure(artworkLimitMB int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	limit := int64(min(max(artworkLimitMB, 32), 16384)) << 20
	if limit == c.artworkLimit {
		return
	}
	c.artworkLimit = limit
	c.evictLocked()
}

func (c *DiskCache) Get(key string) ([]byte, string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	imgPath := c.keyPath(key) + ".img"
	f, err := os.Open(imgPath)
	if err != nil {
		return nil, "", false
	}
	info, statErr := f.Stat()
	var payload []byte
	if statErr == nil && info.Size() > 0 && info.Size() <= (16<<20)+1024 {
		payload = make([]byte, info.Size())
		n, readErr := io.ReadFull(f, payload)
		if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
			_ = f.Close()
			return nil, "", false
		}
		payload = payload[:n]
	} else {
		var readErr error
		payload, readErr = io.ReadAll(f)
		if readErr != nil {
			_ = f.Close()
			return nil, "", false
		}
	}
	_ = f.Close()
	separator := bytes.IndexByte(payload[:min(len(payload), 1024)], '\n')
	if separator < 0 || separator == len(payload)-1 {
		return nil, "", false
	}
	var meta cacheMeta
	if json.Unmarshal(payload[:separator], &meta) != nil {
		return nil, "", false
	}
	if statErr == nil {
		now := time.Now()
		if now.Sub(info.ModTime()) > 15*time.Minute {
			_ = os.Chtimes(imgPath, now, now)
		}
	}
	return payload[separator+1:], meta.ContentType, true
}

func (c *DiskCache) Put(key, contentType string, data []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(data) == 0 || len(contentType) > 255 || int64(len(data)) > c.artworkLimit {
		return nil
	}
	if err := os.MkdirAll(c.dir, 0o700); err != nil {
		return err
	}
	meta, err := json.Marshal(cacheMeta{ContentType: contentType})
	if err != nil {
		return err
	}
	payload := append(meta, '\n')
	payload = append(payload, data...)
	path := c.keyPath(key) + ".img"
	var oldSize int64
	if info, err := os.Stat(path); err == nil {
		oldSize = info.Size()
	}
	if err := writeConfigAtomic(path, payload); err != nil {
		return err
	}
	c.used += int64(len(payload)) - oldSize
	if c.used > c.artworkLimit {
		c.evictLocked()
	}
	return nil
}

func (c *DiskCache) Stats() CacheStats {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.statsLocked()
}

func (c *DiskCache) Clear(scope string) CacheStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "", "all", "artwork", "images":
		entries, _ := os.ReadDir(c.dir)
		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".img") {
				_ = os.Remove(filepath.Join(c.dir, entry.Name()))
			}
		}
	}
	stats := c.statsLocked()
	c.used = stats.ArtworkBytes
	return stats
}

func (c *DiskCache) statsLocked() CacheStats {
	var stats CacheStats
	for _, file := range c.entriesLocked() {
		stats.ArtworkFiles++
		stats.ArtworkBytes += file.size
	}
	return stats
}

type cacheEntry struct {
	name    string
	size    int64
	updated time.Time
}

func (c *DiskCache) entriesLocked() []cacheEntry {
	entries, _ := os.ReadDir(c.dir)
	var files []cacheEntry
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".img") {
			continue
		}
		info, err := entry.Info()
		if err != nil {
			continue
		}
		path := filepath.Join(c.dir, entry.Name())
		files = append(files, cacheEntry{name: path, size: info.Size(), updated: info.ModTime()})
	}
	return files
}

func (c *DiskCache) evictLocked() {
	files := c.entriesLocked()
	var size int64
	for _, entry := range files {
		size += entry.size
	}
	c.used = size
	if size <= c.artworkLimit {
		return
	}
	slices.SortFunc(files, func(a, b cacheEntry) int { return a.updated.Compare(b.updated) })
	// Leave room for the next shelf so a full cache does not enumerate and sort
	// its entire directory again for every poster.
	target := c.artworkLimit - min(c.artworkLimit/10, 32<<20)
	for index, entry := range files {
		if size <= target || (index == len(files)-1 && size <= c.artworkLimit) {
			return
		}
		if os.Remove(entry.name) == nil {
			size -= entry.size
			c.used = size
		}
	}
}

func (c *DiskCache) keyPath(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(c.dir, hex.EncodeToString(sum[:]))
}
