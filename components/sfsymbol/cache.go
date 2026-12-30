package sfsymbol

import (
	"image"
	"sync"

	"github.com/egoist/mygo/ui"
)

const maxCacheEntries = 512

type cacheKey struct {
	name       string
	pxSize     int
	weight     SymbolWeight
	scale      SymbolScale
	mode       RenderingMode
	dark       bool
	varBucket  int8 // -1 = disabled, 0..20 = quantized 0.0..1.0
	colorCount uint8
	colors     [3][4]uint8
}

type cacheEntry struct {
	bmp     *ui.Bitmap
	missing bool
}

var (
	cacheMu    sync.RWMutex
	cacheStore = make(map[cacheKey]cacheEntry, 64)

	// rasterizeFn is a package hook overridden in unit tests to verify
	// caching, tinting, and fallback behavior without relying on OS state.
	rasterizeFn = renderNative
)

func cachedBitmap(key cacheKey, pointSize, dpr float32) *ui.Bitmap {
	cacheMu.RLock()
	if entry, ok := cacheStore[key]; ok {
		cacheMu.RUnlock()
		if entry.missing {
			return nil
		}
		return entry.bmp
	}
	cacheMu.RUnlock()

	img := rasterizeFn(key, pointSize, dpr)
	var entry cacheEntry
	if img == nil {
		entry.missing = true
	} else {
		entry.bmp = ui.NewBitmap(img)
	}

	cacheMu.Lock()
	if len(cacheStore) >= maxCacheEntries {
		clear(cacheStore)
	}
	cacheStore[key] = entry
	cacheMu.Unlock()

	return entry.bmp
}

// ClearCache drops all cached SF Symbol bitmaps. Most applications never need
// to call this; it is primarily useful for memory-pressure hooks or tests.
func ClearCache() {
	cacheMu.Lock()
	clear(cacheStore)
	cacheMu.Unlock()
}

// rgbaFromBytes wraps a premultiplied RGBA pixel buffer of size w×h.
func rgbaFromBytes(w, h int, pix []byte) *image.RGBA {
	if w <= 0 || h <= 0 || len(pix) < w*h*4 {
		return nil
	}
	return &image.RGBA{
		Pix:    pix[:w*h*4],
		Stride: w * 4,
		Rect:   image.Rect(0, 0, w, h),
	}
}
