//go:build windows && amd64 && cgo

package platform

/*
#cgo LDFLAGS: -lgdi32 -luser32
#include <windows.h>
#include <stdint.h>

static int cursorPixels(uintptr_t handle, unsigned char *result) {
    HCURSOR cursor = (HCURSOR)handle;
    ICONINFO info;
    if (!GetIconInfo(cursor, &info)) return 0;
    BITMAP source = {0};
    int valid = GetObjectW(info.hbmColor ? info.hbmColor : info.hbmMask, sizeof(source), &source);
    if (info.hbmColor) DeleteObject(info.hbmColor);
    else source.bmHeight /= 2;
    DeleteObject(info.hbmMask);
    if (!valid || source.bmWidth <= 0 || source.bmHeight <= 0) return 0;

    enum { side = 32, bytes = side * side * 4 };
    result[0] = info.xHotspot * side / source.bmWidth;
    result[1] = info.yHotspot * side / source.bmHeight;
    BITMAPINFO spec = {0};
    spec.bmiHeader.biSize = sizeof(BITMAPINFOHEADER);
    spec.bmiHeader.biWidth = side;
    spec.bmiHeader.biHeight = -side;
    spec.bmiHeader.biPlanes = 1;
    spec.bmiHeader.biBitCount = 32;
    HDC dc = CreateCompatibleDC(NULL);
    if (!dc) return 0;
    unsigned char *pixels = NULL;
    HBITMAP bitmap = CreateDIBSection(dc, &spec, DIB_RGB_COLORS, (void**)&pixels, NULL, 0);
    if (!bitmap) { DeleteDC(dc); return 0; }
    HGDIOBJ old = SelectObject(dc, bitmap);
    unsigned char black[bytes];
    // 白黒の背景で描き分け、マスク式のカーソルでも透過部分を求める。
    valid = old != NULL;
    for (int pass = 0; valid && pass < 2; pass++) {
        memset(pixels, pass * 255, bytes);
        valid = DrawIconEx(dc, 0, 0, cursor, side, side, 0, NULL, DI_NORMAL);
        GdiFlush();
        if (!pass) memcpy(black, pixels, bytes);
    }
    if (valid) {
        for (int i = 0; i < bytes; i += 4) {
            int a = 255 - pixels[i] + black[i];
            if (a > 255) a = 255;
            for (int c = 0; c < 3; c++) {
                int value = a ? black[i+2-c] * 255 / a : 0;
                result[2+i+c] = value > 255 ? 255 : value;
            }
            result[2+i+3] = a;
        }
    }
    if (old) SelectObject(dc, old);
    DeleteObject(bitmap);
    DeleteDC(dc);
    return valid;
}
*/
import "C"

import "encoding/base64"

func cursorIcon(handle uintptr) string {
	const size = 32*32*4 + 2
	var pixels [size]byte
	if C.cursorPixels(C.uintptr_t(handle), (*C.uchar)(&pixels[0])) == 0 {
		return ""
	}

	return base64.StdEncoding.EncodeToString(pixels[:])
}
