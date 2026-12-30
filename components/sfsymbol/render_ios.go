//go:build ios && cgo

package sfsymbol

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework UIKit -framework CoreGraphics -framework Foundation

#import <UIKit/UIKit.h>
#import <CoreGraphics/CoreGraphics.h>
#include <stdint.h>
#include <stdlib.h>

static UIImageSymbolWeight mapUIWeight(int w) {
	switch (w) {
	case 1: return UIImageSymbolWeightUltraLight;
	case 2: return UIImageSymbolWeightThin;
	case 3: return UIImageSymbolWeightLight;
	case 4: return UIImageSymbolWeightMedium;
	case 5: return UIImageSymbolWeightSemibold;
	case 6: return UIImageSymbolWeightBold;
	case 7: return UIImageSymbolWeightHeavy;
	case 8: return UIImageSymbolWeightBlack;
	default: return UIImageSymbolWeightRegular;
	}
}

static UIImageSymbolScale mapUIScale(int s) {
	switch (s) {
	case 1: return UIImageSymbolScaleSmall;
	case 2: return UIImageSymbolScaleLarge;
	default: return UIImageSymbolScaleMedium;
	}
}

static UIColor *uiColorFromRGBA(const uint8_t *rgba) {
	return [UIColor colorWithRed:rgba[0]/255.0
	                       green:rgba[1]/255.0
	                        blue:rgba[2]/255.0
	                       alpha:rgba[3]/255.0];
}

static uint8_t *renderSFSymbolIOS(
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
		NSString *symName = [NSString stringWithUTF8String:name];
		if (symName.length == 0) {
			return NULL;
		}

		UIImageSymbolConfiguration *cfg = [UIImageSymbolConfiguration
			configurationWithPointSize:(CGFloat)pointSize
			                    weight:mapUIWeight(weight)
			                     scale:mapUIScale(scale)];

		if (@available(iOS 15.0, *)) {
			if (mode == 1 && colorCount >= 1) {
				// Hierarchical
				UIImageSymbolConfiguration *cc = [UIImageSymbolConfiguration
					configurationWithHierarchicalColor:uiColorFromRGBA(colorsRGBA)];
				cfg = [cfg configurationByApplyingConfiguration:cc];
			} else if (mode == 2 && colorCount >= 1) {
				// Palette
				NSMutableArray<UIColor *> *arr = [NSMutableArray arrayWithCapacity:(NSUInteger)colorCount];
				for (int i = 0; i < colorCount && i < 3; i++) {
					[arr addObject:uiColorFromRGBA(colorsRGBA + i * 4)];
				}
				UIImageSymbolConfiguration *cc = [UIImageSymbolConfiguration configurationWithPaletteColors:arr];
				cfg = [cfg configurationByApplyingConfiguration:cc];
			} else if (mode == 3) {
				// Multicolor
				UIImageSymbolConfiguration *cc = [UIImageSymbolConfiguration configurationPreferringMulticolor];
				cfg = [cfg configurationByApplyingConfiguration:cc];
			}
		}

		UIImage *img = nil;
		if (variableValue >= 0.0) {
			if (@available(iOS 16.0, *)) {
				img = [UIImage systemImageNamed:symName variableValue:variableValue withConfiguration:cfg];
			}
		}
		if (!img) {
			img = [UIImage systemImageNamed:symName withConfiguration:cfg];
		}
		if (!img) {
			return NULL;
		}

		if (mode == 0) {
			// Monochrome: render as white template so GPU ImageOptions{Tint}
			// can recolor cleanly at draw time.
			img = [img imageWithTintColor:[UIColor whiteColor]
			                renderingMode:UIImageRenderingModeAlwaysOriginal];
		} else {
			img = [img imageWithRenderingMode:UIImageRenderingModeAlwaysOriginal];
		}

		CGSize sz = img.size;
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

		// UIImage.drawInRect expects a top-left origin UIKit graphics context.
		CGContextTranslateCTM(ctx, 0, (CGFloat)h);
		CGContextScaleCTM(ctx, (CGFloat)dpr, -(CGFloat)dpr);

		UIGraphicsPushContext(ctx);
		[img drawInRect:CGRectMake(0, 0, sz.width, sz.height)];
		UIGraphicsPopContext();

		CGContextRelease(ctx);
		*outW = w;
		*outH = h;
		return buf;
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
	ptr := C.renderSFSymbolIOS(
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
