//go:build !cgo || (!ios && !darwin)

package sfsymbol

import "image"

func nativeSupported() bool { return false }

func renderNative(cacheKey, float32, float32) *image.RGBA { return nil }
