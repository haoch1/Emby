package store

import (
	"bytes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestConcurrentArtworkHitsDuringReplacementAndClear(t *testing.T) {
	cache := NewDiskCache(t.TempDir(), 32)
	first := bytes.Repeat([]byte("aa"), 4096)
	second := bytes.Repeat([]byte("bb"), 4096)
	if err := cache.Put("cover", "image/jpeg", first); err != nil {
		t.Fatal(err)
	}
	var workers sync.WaitGroup
	start := make(chan struct{})
	for range 8 {
		workers.Go(func() {
			<-start
			for range 100 {
				data, contentType, ok := cache.Get("cover")
				if ok && (contentType != "image/jpeg" || !bytes.Equal(data, first) && !bytes.Equal(data, second)) {
					t.Error("read an incomplete or mixed cached record")
					return
				}
			}
		})
	}
	close(start)
	for range 4 {
		if err := cache.Put("cover", "image/jpeg", second); err != nil {
			t.Error(err)
		}
		cache.Clear("artwork")
		if err := cache.Put("cover", "image/jpeg", first); err != nil {
			t.Error(err)
		}
	}
	workers.Wait()
	data, _, ok := cache.Get("cover")
	if !ok || !bytes.Equal(data, first) || cache.Stats().ArtworkFiles != 1 {
		t.Error("final replacement missing")
	}
}

func TestArtworkCacheReplacementEvictionAndClear(t *testing.T) {
	c := NewDiskCache(t.TempDir(), 32)
	// Use a small quota to exercise exactly the same eviction path without large fixtures.
	c.artworkLimit = 8192
	for i := range 25 {
		if err := c.Put("replaced", "image/jpeg", bytes.Repeat([]byte{byte(i)}, 3072)); err != nil {
			t.Fatal(err)
		}
	}
	if stats := c.Stats(); stats.ArtworkFiles != 1 || c.used != stats.ArtworkBytes {
		t.Fatalf("size drift after replacing image: %+v vs %d", stats, c.used)
	}
	for _, key := range []string{"b", "c", "d"} {
		if err := c.Put(key, "image/jpeg", make([]byte, 3072)); err != nil {
			t.Fatal(err)
		}
	}
	if stats := c.Stats(); stats.ArtworkFiles != 2 || c.used != stats.ArtworkBytes || c.used > c.artworkLimit {
		t.Fatalf("quota accounting %+v vs %d", stats, c.used)
	}
	unrelated := filepath.Join(c.dir, "notes.txt")
	if err := os.WriteFile(unrelated, []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}
	c.Clear("artwork")
	if c.used != 0 {
		t.Fatal("size retained after clear")
	}
	if _, err := os.Stat(unrelated); err != nil {
		t.Fatal(err)
	}
}
