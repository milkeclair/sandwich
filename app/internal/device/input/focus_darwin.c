//go:build darwin && !ios && cgo

#include <ApplicationServices/ApplicationServices.h>

static bool matches(AXUIElementRef window, CGRect bounds) {
    AXValueRef origin = NULL, size = NULL;
    CGPoint point;
    CGSize extent;
    bool ok = !AXUIElementCopyAttributeValue(window,kAXPositionAttribute,(CFTypeRef *)&origin)
        && !AXUIElementCopyAttributeValue(window,kAXSizeAttribute,(CFTypeRef *)&size)
        && AXValueGetValue(origin,kAXValueCGPointType,&point)
        && AXValueGetValue(size,kAXValueCGSizeType,&extent)
        && CGRectEqualToRect((CGRect){point,extent},bounds);
    if (origin) CFRelease(origin);
    if (size) CFRelease(size);
    return ok;
}

static void raiseWindow(pid_t pid, CGRect bounds) {
    AXUIElementRef app=AXUIElementCreateApplication(pid);
    if (!app) return;
    AXUIElementSetMessagingTimeout(app,0.25f);
    CFArrayRef windows=NULL;
    if (!AXUIElementCopyAttributeValue(app,kAXWindowsAttribute,(CFTypeRef *)&windows)) {
        for (CFIndex i=0;i<CFArrayGetCount(windows);i++) {
            AXUIElementRef window=CFArrayGetValueAtIndex(windows,i);
            if (!matches(window,bounds)) continue;
            if (!AXUIElementPerformAction(window,kAXRaiseAction)) {
                AXUIElementSetAttributeValue(app,kAXFrontmostAttribute,kCFBooleanTrue);
            }
            break;
        }
        CFRelease(windows);
    }
    CFRelease(app);
}

void focusMonitor(uint32_t monitor) {
    CFArrayRef list=CGWindowListCopyWindowInfo(kCGWindowListOptionOnScreenOnly |
        kCGWindowListExcludeDesktopElements,kCGNullWindowID);
    if (!list) return;
    for (CFIndex i=0;i<CFArrayGetCount(list);i++) {
        CFDictionaryRef entry=CFArrayGetValueAtIndex(list,i);
        int layer,pid;
        CGRect bounds;
        CFNumberRef level=CFDictionaryGetValue(entry,kCGWindowLayer);
        CFNumberRef owner=CFDictionaryGetValue(entry,kCGWindowOwnerPID);
        CFDictionaryRef rect=CFDictionaryGetValue(entry,kCGWindowBounds);
        if (!level || !owner || !rect ||
            !CFNumberGetValue(level,kCFNumberIntType,&layer) || layer!=0 ||
            !CFNumberGetValue(owner,kCFNumberIntType,&pid) ||
            !CGRectMakeWithDictionaryRepresentation(rect,&bounds) || CGRectIsEmpty(bounds)) continue;
        CGPoint center=CGPointMake(CGRectGetMidX(bounds),CGRectGetMidY(bounds));
        if (!CGRectContainsPoint(CGDisplayBounds(monitor),center)) continue;
        raiseWindow(pid,bounds);
        break;
    }
    CFRelease(list);
}
