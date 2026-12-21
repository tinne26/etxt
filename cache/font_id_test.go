package cache

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"golang.org/x/image/font/sfnt"
)

func TestFontID(t *testing.T) {
	cache := NewDefaultCache(1024)
	if cache.FontID(nil) != 0 {
		t.Fatal("expected id 0 for the nil font")
	}

	a, b := new(sfnt.Font), new(sfnt.Font)
	idA, idB := cache.FontID(a), cache.FontID(b)
	if idA == 0 || idB == 0 || idA == idB {
		t.Fatalf("expected distinct non-zero IDs, got %d and %d", idA, idB)
	}
	if cache.FontID(a) != idA || cache.FontID(b) != idB {
		t.Fatal("expected each font to keep its ID")
	}
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
}

// ensure that font IDs are removed from the cache when fonts are GC'd
// and that the cleanup doesn't keep the cache alive
func TestFontIDCleanup(t *testing.T) {
	t.Run("forgets GC'd font IDs", func(t *testing.T) {
		cache := NewDefaultCache(1024)
		alive := new(sfnt.Font)
		aliveID := cache.FontID(alive)
		cache.FontID(new(sfnt.Font))

		// cleanups run in their own goroutine at some point after a GC
		numIDs := func() int {
			cache.mutex.RLock()
			defer cache.mutex.RUnlock()
			return len(cache.fontIDs)
		}
		for deadline := time.Now().Add(5 * time.Second); numIDs() != 1; {
			if time.Now().After(deadline) {
				t.Fatalf("expected the GC'd font's ID to be forgotten, %d IDs left", numIDs())
			}
			runtime.GC()
			time.Sleep(time.Millisecond)
		}

		if cache.FontID(alive) != aliveID {
			t.Fatal("expected a live font to keep its ID")
		}
		runtime.KeepAlive(alive)
	})

	t.Run("cache is not kept alive by cleanups", func(t *testing.T) {
		font := new(sfnt.Font)
		cache := NewDefaultCache(1024)
		cache.FontID(font)
		ptr := weak.Make(cache)
		cache = nil

		runtime.GC()
		if ptr.Value() != nil {
			t.Fatal("expected the cache to be GC'd while the font it saw lives")
		}

		// the font's cleanup will find the cache gone
		fontIDCleanup{ptr, weak.Make(font)}.forget()
		runtime.KeepAlive(font)
	})
}
