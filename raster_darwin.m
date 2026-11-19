#import <AppKit/AppKit.h>
#include <stdlib.h>
#include <string.h>

void *mdRaster(const void *input, size_t size, size_t *length, double *width) {
	@autoreleasepool {
		NSImage *image = [[NSImage alloc] initWithData:[NSData dataWithBytes:input length:size]];
		if (!image) return NULL;
		*width = image.size.width;
		CGImageRef cg = [image CGImageForProposedRect:NULL context:nil hints:nil];
		NSBitmapImageRep *rep = cg ? [[NSBitmapImageRep alloc] initWithCGImage:cg] : nil;
		[image release];
		if (!rep) return NULL;
		NSData *png = [rep representationUsingType:NSBitmapImageFileTypePNG properties:@{}];
		*length = png.length;
		void *result = malloc(*length);
		memcpy(result, png.bytes, *length);
		[rep release];
		return result;
	}
}
