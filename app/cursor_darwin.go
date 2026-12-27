//go:build darwin && !ios && cgo

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit -framework CoreGraphics
#import <AppKit/AppKit.h>

static void alignPointer(void *handle, double x, double y) {
 NSWindow *window = (NSWindow *)handle;
 if (!window.isKeyWindow || NSEvent.pressedMouseButtons != 0) return;
 NSView *view = window.contentView;
 NSPoint current = [view convertPoint:window.mouseLocationOutsideOfEventStream fromView:nil];
 if (!NSMouseInRect(current, view.bounds, view.isFlipped)) return;
 NSPoint target = NSMakePoint(x * NSWidth(view.bounds), (view.isFlipped ? y : 1-y) * NSHeight(view.bounds));
 NSPoint position = [window convertPointToScreen:[view convertPoint:target toView:nil]];
 CGWarpMouseCursorPosition(CGPointMake(position.x, NSMaxY(NSScreen.screens.firstObject.frame) - position.y));
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func (point cursorPoint) move(win application.Window) {
	C.alignPointer(win.NativeWindow(), C.double(point.X), C.double(point.Y))
}
