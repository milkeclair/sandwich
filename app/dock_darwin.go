//go:build darwin && !ios && cgo

package main

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#import <AppKit/AppKit.h>

static void dockVisible(int visible) {
    NSApplicationActivationPolicy policy = visible ? NSApplicationActivationPolicyRegular : NSApplicationActivationPolicyAccessory;
    if (NSApp.activationPolicy != policy) [NSApp setActivationPolicy:policy];
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func showDock() { application.InvokeSync(func() { C.dockVisible(1) }) }
func hideDock() { application.InvokeSync(func() { C.dockVisible(0) }) }
