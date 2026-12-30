//go:build darwin && !ios && cgo

#import <AppKit/AppKit.h>
#import <Carbon/Carbon.h>
#import <WebKit/WebKit.h>

static NSWindow *viewer;
static id events, resigned, closed, selection, focused;
static BOOL locked, acceptedMovement;

static WKWebView *browser(NSView *root) {
    if ([root isKindOfClass:WKWebView.class]) return (WKWebView *)root;
    for (NSView *child in root.subviews) {
        WKWebView *found = browser(child);
        if (found) return found;
    }
    return nil;
}

static void notifyViewer(NSString *message) {
    [browser(viewer.contentView) evaluateJavaScript:message completionHandler:nil];
}

static void unlockViewer(void) {
    if (locked) {
        CGAssociateMouseAndMouseCursorPosition(true);
        viewer.acceptsMouseMovedEvents = acceptedMovement;
        [NSCursor unhide];
        locked = NO;
    }
    notifyViewer(@"window.sandwichLock?.('released')");
}

void lockViewer(void *handle, int enabled) {
    NSWindow *window = (NSWindow *)handle;
    if (!window || window != viewer) return;
    if (!enabled) {
        unlockViewer();
        return;
    }
    if (locked) return;
    if (!events || !NSApp.active || !window.keyWindow || !browser(window.contentView) ||
        NSEvent.pressedMouseButtons || CGAssociateMouseAndMouseCursorPosition(false) != kCGErrorSuccess) {
        notifyViewer(@"window.sandwichLock?.('failed')");
        return;
    }
    NSView *view = window.contentView;
    NSPoint middle = NSMakePoint(NSMidX(view.bounds), NSMidY(view.bounds));
    NSPoint point = [window convertPointToScreen:[view convertPoint:middle toView:nil]];
    if (CGWarpMouseCursorPosition(CGPointMake(point.x, NSMaxY(NSScreen.screens.firstObject.frame)-point.y)) != kCGErrorSuccess) {
        CGAssociateMouseAndMouseCursorPosition(true);
        notifyViewer(@"window.sandwichLock?.('failed')");
        return;
    }
    acceptedMovement = window.acceptsMouseMovedEvents;
    window.acceptsMouseMovedEvents = YES;
    locked = YES;
    [NSCursor hide];
    notifyViewer(@"window.sandwichLock?.('locked')");
}

static void inputMode(BOOL japanese) {
    notifyViewer(japanese ? @"window.sandwichIme?.('IMEOn')" : @"window.sandwichIme?.('IMEOff')");
}

static void currentMode(NSWindow *window) {
    if (viewer != window || !NSApp.active || !window.keyWindow) return;
    TISInputSourceRef source = TISCopyCurrentKeyboardInputSource();
    if (!source) return;
    NSArray *languages = TISGetInputSourceProperty(source, kTISPropertyInputSourceLanguages);
    NSString *identifier = TISGetInputSourceProperty(source, kTISPropertyInputSourceID);
    NSNumber *ascii = TISGetInputSourceProperty(source, kTISPropertyInputSourceIsASCIICapable);
    if ([identifier isEqualToString:@"com.apple.keylayout.ABC"] ||
        [identifier isEqualToString:@"com.apple.keylayout.US"] ||
        [identifier hasSuffix:@".Roman"]) {
        inputMode(NO);
    } else if ([identifier hasSuffix:@".Japanese"] || ([languages.firstObject isEqualToString:@"ja"] && !ascii.boolValue)) {
        inputMode(YES);
    }
    CFRelease(source);
}

static NSEvent *handleEvent(NSEvent *event) {
    if (event.window != viewer || !viewer.keyWindow || !NSApp.active) return event;
    if (event.type == NSEventTypeKeyDown) {
        if (locked && event.keyCode == kVK_Escape) {
            unlockViewer();
            return nil;
        }
        if (!event.isARepeat && (event.keyCode == kVK_JIS_Kana || event.keyCode == kVK_JIS_Eisu))
            inputMode(event.keyCode == kVK_JIS_Kana);
    } else if (locked) {
        if (event.deltaX || event.deltaY)
            notifyViewer([NSString stringWithFormat:@"window.sandwichMotion?.(%f,%f)",event.deltaX,event.deltaY]);
        return nil;
    }
    return event;
}

static void stopViewer(void) {
    if (!viewer) return;
    if (locked) unlockViewer();
    if (events) [NSEvent removeMonitor:events];
    [NSNotificationCenter.defaultCenter removeObserver:resigned];
    [NSNotificationCenter.defaultCenter removeObserver:closed];
    [NSNotificationCenter.defaultCenter removeObserver:selection];
    [NSNotificationCenter.defaultCenter removeObserver:focused];
    events = resigned = closed = selection = focused = nil;
    viewer = nil;
}

void observeViewer(void *handle, int active) {
    NSWindow *window = (NSWindow *)handle;
    if (!active) {
        if (window == viewer) stopViewer();
        return;
    }
    if (!window || viewer == window) return;
    stopViewer();
    viewer = window;
    // 監視対象は操作中のアプリに届くイベントだけ。別アプリのキーは取得しない。
    NSEventMask mask = NSEventMaskKeyDown | NSEventMaskMouseMoved |
                       NSEventMaskLeftMouseDragged | NSEventMaskRightMouseDragged;
    events = [NSEvent addLocalMonitorForEventsMatchingMask:mask handler:^NSEvent *(NSEvent *event) {
        return handleEvent(event);
    }];
    NSNotificationCenter *center = NSNotificationCenter.defaultCenter;
    resigned = [center addObserverForName:NSWindowDidResignKeyNotification object:window queue:nil usingBlock:^(NSNotification *note) {
        if (locked) unlockViewer();
    }];
    closed = [center addObserverForName:NSWindowWillCloseNotification object:window queue:nil usingBlock:^(NSNotification *note) {
        stopViewer();
    }];
    selection = [center addObserverForName:NSTextInputContextKeyboardSelectionDidChangeNotification
                   object:nil queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
        dispatch_async(dispatch_get_main_queue(), ^{ currentMode(window); });
    }];
    focused = [center addObserverForName:NSWindowDidBecomeKeyNotification object:window
                 queue:NSOperationQueue.mainQueue usingBlock:^(NSNotification *note) {
        dispatch_async(dispatch_get_main_queue(), ^{ currentMode(window); });
    }];
}
