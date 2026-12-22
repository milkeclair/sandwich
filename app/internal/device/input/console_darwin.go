//go:build darwin && !ios && cgo

package input

/*
#include <ApplicationServices/ApplicationServices.h>

typedef struct {
    long long owner;
    int active, loggedIn, locked;
} Console;

static Console currentConsole(void) {
    Console result = {.owner = -1};
    CFDictionaryRef session = CGSessionCopyCurrentDictionary();
    if (!session) return result;
    CFTypeRef owner = CFDictionaryGetValue(session, kCGSessionUserIDKey);
    long long uid;
    if (owner && CFGetTypeID(owner) == CFNumberGetTypeID() &&
        CFNumberGetValue(owner, kCFNumberLongLongType, &uid)) {
        result.owner = uid;
    }
    result.active = CFDictionaryGetValue(session, kCGSessionOnConsoleKey) == kCFBooleanTrue;
    result.loggedIn = CFDictionaryGetValue(session, kCGSessionLoginDoneKey) == kCFBooleanTrue;
    result.locked = CFDictionaryGetValue(session, CFSTR("CGSSessionScreenIsLocked")) == kCFBooleanTrue;
    CFRelease(session);
    return result;
}
*/
import "C"

import "os"

type console struct {
	owner                    int64
	active, loggedIn, locked bool
}

func (c console) matches(uid int) bool {
	return c.owner >= 0 && c.owner == int64(uid) && c.active && c.loggedIn && !c.locked
}

// CanApprove は利用者の切替中に前のセッションの入力が届くのを防ぐ。
func CanApprove() bool {
	current := C.currentConsole()
	screen := console{
		owner: int64(current.owner), active: current.active != 0,
		loggedIn: current.loggedIn != 0, locked: current.locked != 0,
	}
	return screen.matches(os.Getuid())
}
