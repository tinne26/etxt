package cache

import (
	"runtime"
	"testing"
	"time"
	"weak"

	"golang.org/x/image/font/sfnt"
)

func TestFontID(t *testing.T) {
	if FontID(nil) != 0 {
		t.Fatal("expected ID 0 for the nil font")
	}

	a, b := new(sfnt.Font), new(sfnt.Font)
	idA, idB := FontID(a), FontID(b)
	if idA == 0 || idB == 0 || idA == idB {
		t.Fatalf("expected distinct non-zero IDs, got %d and %d", idA, idB)
	}
	if FontID(a) != idA || FontID(b) != idB {
		t.Fatal("expected each font to keep its ID")
	}
	runtime.KeepAlive(a)
	runtime.KeepAlive(b)
}

// ensure that font IDs are forgotten when fonts are GC'd
func TestFontIDCleanup(t *testing.T) {
	alive := new(sfnt.Font)
	aliveID := FontID(alive)
	dropped := new(sfnt.Font)
	FontID(dropped)
	ptr := weak.Make(dropped)
	dropped = nil

	// cleanups run in their own goroutine at some point after a GC
	isKnown := func() bool {
		fontIDsMutex.RLock()
		defer fontIDsMutex.RUnlock()
		_, found := fontIDs[ptr]
		return found
	}
	for deadline := time.Now().Add(5 * time.Second); isKnown(); {
		if time.Now().After(deadline) {
			t.Fatal("expected the GC'd font's ID to be forgotten")
		}
		runtime.GC()
		time.Sleep(time.Millisecond)
	}

	if FontID(alive) != aliveID {
		t.Fatal("expected a live font to keep its ID")
	}
	runtime.KeepAlive(alive)
}
