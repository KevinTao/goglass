//go:build darwin && !ios && cgo

package sfsymbol

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics -framework Foundation

#import <AppKit/AppKit.h>
#import <CoreGraphics/CoreGraphics.h>
#include <stdint.h>
#include <stdlib.h>

static NSFontWeight mapNSWeight(int w) {
	switch (w) {
	case 1: return NSFontWeightUltraLight;
	case 2: return NSFontWeightThin;
	case 3: return NSFontWeightLight;
	case 4: return NSFontWeightMedium;
	case 5: return NSFontWeightSemibold;
	case 6: return NSFontWeightBold;
	case 7: return NSFontWeightHeavy;
	case 8: return NSFontWeightBlack;
	default: return NSFontWeightRegular;
	}
}

static NSImageSymbolScale mapNSScale(int s) {
	switch (s) {
	case 1: return NSImageSymbolScaleSmall;
	case 2: return NSImageSymbolScaleLarge;
	default: return NSImageSymbolScaleMedium;
	}
}

static NSColor *nsColorFromRGBA(const uint8_t *rgba) {
	return [NSColor colorWithSRGBRed:rgba[0]/255.0
	                           green:rgba[1]/255.0
	                            blue:rgba[2]/255.0
	                           alpha:rgba[3]/255.0];
}

static uint8_t *renderSFSymbolMacOS(
	const char *name,
	double pointSize,
	double dpr,
	int weight,
	int scale,
	int mode,
	double variableValue,
	int colorCount,
	const uint8_t *colorsRGBA,
	int *outW,
	int *outH
) {
	@autoreleasepool {
		if (!name || pointSize <= 0 || dpr <= 0) {
			return NULL;
		}
		if (@available(macOS 11.0, *)) {
			NSString *symName = [NSString stringWithUTF8String:name];
			if (symName.length == 0) {
				return NULL;
			}
			NSImage *img = nil;
			if (variableValue >= 0.0) {
				if (@available(macOS 13.0, *)) {
					img = [NSImage imageWithSystemSymbolName:symName variableValue:variableValue accessibilityDescription:nil];
				}
			}
			if (!img) {
				img = [NSImage imageWithSystemSymbolName:symName accessibilityDescription:nil];
			}
			if (!img) {
				return NULL;
			}

			NSImageSymbolConfiguration *cfg = [NSImageSymbolConfiguration
				configurationWithPointSize:(CGFloat)pointSize
				                    weight:mapNSWeight(weight)
				                     scale:mapNSScale(scale)];

			if (@available(macOS 12.0, *)) {
				if (mode == 1 && colorCount >= 1) {
					NSImageSymbolConfiguration *cc = [NSImageSymbolConfiguration
						configurationWithHierarchicalColor:nsColorFromRGBA(colorsRGBA)];
					cfg = [cfg configurationByApplyingConfiguration:cc];
				} else if (mode == 2 && colorCount >= 1) {
					NSMutableArray<NSColor *> *arr = [NSMutableArray arrayWithCapacity:(NSUInteger)colorCount];
					for (int i = 0; i < colorCount && i < 3; i++) {
						[arr addObject:nsColorFromRGBA(colorsRGBA + i * 4)];
					}
					NSImageSymbolConfiguration *cc = [NSImageSymbolConfiguration configurationWithPaletteColors:arr];
					cfg = [cfg configurationByApplyingConfiguration:cc];
				} else if (mode == 3) {
					NSImageSymbolConfiguration *cc = [NSImageSymbolConfiguration configurationPreferringMulticolor];
					cfg = [cfg configurationByApplyingConfiguration:cc];
				}
			}

			NSImage *configured = [img imageWithSymbolConfiguration:cfg];
			if (configured) {
				img = configured;
			}

			NSSize sz = img.size;
			if (sz.width <= 0 || sz.height <= 0) {
				return NULL;
			}

			int w = (int)ceil(sz.width * dpr);
			int h = (int)ceil(sz.height * dpr);
			if (w <= 0 || h <= 0 || w > 1024 || h > 1024) {
				return NULL;
			}

			size_t byteLen = (size_t)w * (size_t)h * 4;
			uint8_t *buf = (uint8_t *)calloc(byteLen, 1);
			if (!buf) {
				return NULL;
			}

			CGColorSpaceRef cs = CGColorSpaceCreateDeviceRGB();
			CGContextRef ctx = CGBitmapContextCreate(
				buf, (size_t)w, (size_t)h, 8, (size_t)w * 4, cs,
				(CGBitmapInfo)(kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big)
			);
			CGColorSpaceRelease(cs);
			if (!ctx) {
				free(buf);
				return NULL;
			}

			CGContextScaleCTM(ctx, (CGFloat)dpr, (CGFloat)dpr);

			NSGraphicsContext *prev = [NSGraphicsContext currentContext];
			NSGraphicsContext *gc = [NSGraphicsContext graphicsContextWithCGContext:ctx flipped:NO];
			[NSGraphicsContext setCurrentContext:gc];

			[img drawInRect:NSMakeRect(0, 0, sz.width, sz.height)
			       fromRect:NSZeroRect
			      operation:NSCompositingOperationSourceOver
			       fraction:1.0];

			if (mode == 0) {
				// Convert monochrome symbol pixels into pure white while
				// preserving exact antialias alpha for GPU ImageOptions{Tint}.
				CGContextSetBlendMode(ctx, kCGBlendModeSourceIn);
				CGContextSetRGBFillColor(ctx, 1.0, 1.0, 1.0, 1.0);
				CGContextFillRect(ctx, CGRectMake(0, 0, sz.width, sz.height));
			}

			[gc flushGraphics];
			[NSGraphicsContext setCurrentContext:prev];
			CGContextRelease(ctx);

			*outW = w;
			*outH = h;
			return buf;
		}
		return NULL;
	}
}
*/
import "C"

import (
	"image"
	"unsafe"
)

func nativeSupported() bool { return true }

func renderNative(key cacheKey, pointSize, dpr float32) *image.RGBA {
	cName := C.CString(key.name)
	defer C.free(unsafe.Pointer(cName))

	var colors [12]C.uint8_t
	for i := 0; i < int(key.colorCount) && i < 3; i++ {
		colors[i*4+0] = C.uint8_t(key.colors[i][0])
		colors[i*4+1] = C.uint8_t(key.colors[i][1])
		colors[i*4+2] = C.uint8_t(key.colors[i][2])
		colors[i*4+3] = C.uint8_t(key.colors[i][3])
	}

	varVal := -1.0
	if key.varBucket >= 0 {
		varVal = float64(key.varBucket) / 20.0
	}

	var w, h C.int
	ptr := C.renderSFSymbolMacOS(
		cName,
		C.double(pointSize),
		C.double(dpr),
		C.int(key.weight),
		C.int(key.scale),
		C.int(key.mode),
		C.double(varVal),
		C.int(key.colorCount),
		&colors[0],
		&w,
		&h,
	)
	if ptr == nil {
		return nil
	}
	defer C.free(unsafe.Pointer(ptr))

	n := int(w) * int(h) * 4
	pix := C.GoBytes(unsafe.Pointer(ptr), C.int(n))
	return rgbaFromBytes(int(w), int(h), pix)
}
