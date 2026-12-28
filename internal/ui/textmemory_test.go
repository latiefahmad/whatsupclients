package ui

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func liveHeap() int64 {
	var m runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m)
	return int64(m.HeapAlloc)
}

// TestLongTextMemory types in a long message. Gio kept a layout of the whole
// paragraph for each of the last 1000 keys (patches/gio.patch, text/lru.go):
// hundreds of KB a key here, and nothing ever let go of them. The layout and
// outline caches are now bounded by bytes. Adapted from upstream's test
// (there the long text is typed through the bot builder's flow editor; this
// fork types it into the composer, which shapes the same way).
func TestLongTextMemory(t *testing.T) {
	st := newSlashTest(t, "citra")
	st.typeText(strings.Repeat("a rather long message ", 300))
	before := liveHeap()
	for range 200 {
		st.u.conv.composer.Insert("x")
		st.frame()
	}
	time.Sleep(300 * time.Millisecond) // what was used just now stays
	st.u.conv.composer.Insert("x")
	st.frame()
	if grew := liveHeap() - before; grew > 30<<20 {
		t.Errorf("200 keys in a long message kept %d MB", grew>>20)
	}
	runtime.KeepAlive(st)
}
