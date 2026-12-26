//go:build windows && cgo

package main

/*
#include <windows.h>

static void alignPointer(void *handle, double x, double y) {
 HWND window = (HWND)handle;
 RECT bounds;
 POINT point;
 if (!window || GetForegroundWindow() != window || !GetClientRect(window, &bounds)) return;
 if (GetAsyncKeyState(VK_LBUTTON) < 0 || GetAsyncKeyState(VK_RBUTTON) < 0) return;
 if (!GetCursorPos(&point) || !ScreenToClient(window, &point) || !PtInRect(&bounds, point)) return;
 point.x = (LONG)(x * bounds.right);
 point.y = (LONG)(y * bounds.bottom);
 if (ClientToScreen(window, &point)) SetCursorPos(point.x, point.y);
}
*/
import "C"

import "github.com/wailsapp/wails/v3/pkg/application"

func (point cursorPoint) move(win application.Window) {
	C.alignPointer(win.NativeWindow(), C.double(point.X), C.double(point.Y))
}
