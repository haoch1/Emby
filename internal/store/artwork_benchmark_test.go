package store

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// Measure a single poster update with an existing library-sized cache.
func BenchmarkArtworkPutWith1000Entries(b *testing.B) {
	root := b.TempDir()
	dir := filepath.Join(root, "artwork")
	if err := os.Mkdir(dir, 0700); err != nil {
		b.Fatal(err)
	}
	body := make([]byte, 4096)
	for i := range 1000 {
		if err := os.WriteFile(filepath.Join(dir, fmt.Sprintf("%d.img", i)), body, 0600); err != nil {
			b.Fatal(err)
		}
	}
	c := NewDiskCache(root, 32)
	b.ResetTimer()
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		if err := c.Put("poster", "image/jpeg", body); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkArtworkConcurrentHits(b *testing.B) {
	cache := NewDiskCache(b.TempDir(), 32)
	var keys [16]string
	for i := range keys {
		keys[i] = fmt.Sprint(i)
		if err := cache.Put(keys[i], "image/jpeg", make([]byte, 64<<10)); err != nil {
			b.Fatal(err)
		}
	}
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		i := 0
		for pb.Next() {
			if _, _, found := cache.Get(keys[i%len(keys)]); !found {
				b.Error("cached image missing")
				return
			}
			i++
		}
	})
}
