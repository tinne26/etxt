package cache

import (
	"runtime"
	"sync"
	"weak"

	"golang.org/x/image/font/sfnt"
)

// variables used for FontID()
var (
	fontIDsMutex sync.RWMutex
	fontIDs      = make(map[weak.Pointer[sfnt.Font]]uint64, 4)
	lastFontID   uint64
)

// FontID returns a unique ID for the given font, using weak.Pointer so even
// recycled font addresses map to a different ID. [DefaultCache.GetMask]() and
// [DefaultCache.PassMask]() typically use this ID as key[0].
//
// The ID of a nil font is always 0.
//
// The IDs of collected fonts are forgotten once their cleanup runs.
func FontID(font *sfnt.Font) uint64 {
	if font == nil {
		return 0
	}

	ptr := weak.Make(font)
	fontIDsMutex.RLock()
	id, found := fontIDs[ptr]
	fontIDsMutex.RUnlock()
	if found {
		return id
	}

	// another goroutine may have issued the ID between the locks
	fontIDsMutex.Lock()
	id, found = fontIDs[ptr]
	if !found {
		lastFontID += 1
		id = lastFontID
		fontIDs[ptr] = id
	}
	fontIDsMutex.Unlock()

	if !found {
		runtime.AddCleanup(font, forgetFontID, ptr)
	}
	return id
}

// cleanup for FontID(), removes the font's ID
func forgetFontID(font weak.Pointer[sfnt.Font]) {
	fontIDsMutex.Lock()
	delete(fontIDs, font)
	fontIDsMutex.Unlock()
}
