//go:build darwin && !ios && cgo

#import <ScreenCaptureKit/ScreenCaptureKit.h>

int snapshot(CGRect bounds, void *pixels, size_t width, size_t height) {
    @autoreleasepool {
        if (@available(macOS 15.2, *)) {
            dispatch_semaphore_t done = dispatch_semaphore_create(0);
            __block NSData *result = nil;
            // タイムアウト後にも完了処理が走るため、非同期処理からGoのメモリに触れない。
            [SCScreenshotManager captureImageInRect:bounds completionHandler:^(CGImageRef image, NSError *error) {
                if (image && !error) {
                    CGColorSpaceRef rgb = CGColorSpaceCreateDeviceRGB();
                    CGContextRef ctx = CGBitmapContextCreate(NULL, width, height, 8, width*4, rgb,
                        kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big);
                    CGColorSpaceRelease(rgb);
                    if (ctx) {
                        CGContextDrawImage(ctx, CGRectMake(0, 0, width, height), image);
                        result = [[NSData alloc] initWithBytes:CGBitmapContextGetData(ctx) length:width*height*4];
                        CGContextRelease(ctx);
                    }
                }
                dispatch_semaphore_signal(done);
            }];
            long expired = dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 2*NSEC_PER_SEC));
            if (expired || !result) return 0;
            memcpy(pixels, result.bytes, result.length);
            return 1;
        }
        return 0;
    }
}
