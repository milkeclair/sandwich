//go:build darwin && !ios && cgo

#import <AppKit/AppKit.h>


static NSData *render(NSCursor *cursor) {
    NSImage *image = cursor.image;
    NSSize size = image.size;
    if (!image || size.width <= 0 || size.height <= 0) return nil;
    CGImageRef source = [image CGImageForProposedRect:NULL context:nil hints:nil];
    if (!source) return nil;
    const NSInteger side = 32;
    CGFloat scale = MIN(1, side / MAX(size.width, size.height));
    NSPoint tip = cursor.hotSpot;
    NSMutableData *data = [NSMutableData dataWithLength:2 + side * side * 4];
    unsigned char *bytes = data.mutableBytes;
    bytes[0] = MIN(side - 1, MAX(0, round(tip.x * scale)));
    bytes[1] = MIN(side - 1, MAX(0, round(tip.y * scale)));
    CGColorSpaceRef rgb = CGColorSpaceCreateDeviceRGB();
    CGContextRef context = CGBitmapContextCreate(NULL, side, side, 8, side * 4, rgb,
        kCGImageAlphaPremultipliedLast | kCGBitmapByteOrder32Big);
    CGColorSpaceRelease(rgb);
    if (!context) return nil;
    CGFloat height = size.height * scale;
    CGContextDrawImage(context, CGRectMake(0, side - height, size.width * scale, height), source);
    memcpy(bytes + 2, CGBitmapContextGetData(context), data.length - 2);
    CGContextRelease(context);
    // Canvas の ImageData は RGB に不透明度を掛けない。
    for (NSUInteger i = 2; i < data.length; i += 4) {
        int alpha = bytes[i+3];
        if (alpha == 0 || alpha == 255) continue;
        for (int j = 0; j < 3; j++) bytes[i+j] = MIN(255, bytes[i+j] * 255 / alpha);
    }
    return data;
}

int readCursorIcon(void *out, size_t length) {
    @autoreleasepool {
        __block NSData *image = nil;
        if (NSThread.isMainThread) {
            image = render(NSCursor.currentSystemCursor);
        } else {
            // ウィンドウ終了と競合してもメインスレッドを待ち続けない。
            dispatch_semaphore_t done = dispatch_semaphore_create(0);
            dispatch_async(dispatch_get_main_queue(), ^{
                image = render(NSCursor.currentSystemCursor);
                dispatch_semaphore_signal(done);
            });
            if (dispatch_semaphore_wait(done, dispatch_time(DISPATCH_TIME_NOW, 3 * NSEC_PER_MSEC))) return -1;
        }
        if (image.length != length) return 0;
        memcpy(out, image.bytes, length);
        return 1;
    }
}
