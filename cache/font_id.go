package cache

import (
	"runtime"
	"weak"

	"golang.org/x/image/font/sfnt"
)

// FontID returns an ID for the given font, unique within this cache, using
// weak.Pointer so even recycled font addresses map to a different ID.
// [DefaultCache.GetMask]() and [DefaultCache.PassMask]() typically use this
// ID as key[0].
//
// The ID of a nil font is always 0.
//
// The IDs of collected fonts are forgotten once their cleanup runs.
func (self *DefaultCache) FontID(font *sfnt.Font) uint64 {
	if font == nil {
		return 0
	}

	ptr := weak.Make(font)
	self.mutex.RLock()
	id, found := self.fontIDs[ptr]
	self.mutex.RUnlock()
	if found {
		return id
	}

	// another goroutine may have issued the ID between the locks
	self.mutex.Lock()
	id, found = self.fontIDs[ptr]
	if !found {
		if self.fontIDs == nil { // zero value DefaultCache
			self.fontIDs = make(map[weak.Pointer[sfnt.Font]]uint64, 4)
		}
		self.lastFontID += 1
		id = self.lastFontID
		self.fontIDs[ptr] = id
	}
	self.mutex.Unlock()

	if !found {
		runtime.AddCleanup(font, fontIDCleanup.forget, fontIDCleanup{weak.Make(self), ptr})
	}
	return id
}

// helper struct for font ID cleanup
type fontIDCleanup struct {
	// weak, or the cleanup would keep the cache and all
	// its masks alive for as long as the font lives
	cache weak.Pointer[DefaultCache]
	font  weak.Pointer[sfnt.Font]
}

// remove the font ID from the cache
func (self fontIDCleanup) forget() {
	cache := self.cache.Value()
	if cache == nil { // a font can outlive its cache
		return
	}

	cache.mutex.Lock()
	delete(cache.fontIDs, self.font)
	cache.mutex.Unlock()
}
