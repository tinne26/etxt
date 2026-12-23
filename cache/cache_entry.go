package cache

import "sync/atomic"

// A cached mask with additional information to estimate how
// much the entry is being used.
type cachedMaskEntry struct {
	Mask       GlyphMask // Read-only.
	lastAccess atomic.Uint64
	byteSize   uint32 // Read-only.
}

func (self *cachedMaskEntry) UpdateAccess(accessTick uint64) {
	self.lastAccess.Store(accessTick)
}

func (self *cachedMaskEntry) LastAccess() uint64 {
	return self.lastAccess.Load()
}

func (self *cachedMaskEntry) ByteSize() uint32 {
	return self.byteSize
}

// Creates a new cached mask entry for the given GlyphMask.
func newCachedMaskEntry(mask GlyphMask, accessTick uint64) *cachedMaskEntry {
	entry := &cachedMaskEntry{Mask: mask, byteSize: GlyphMaskByteSize(mask)}
	entry.lastAccess.Store(accessTick)
	return entry
}
