//go:build darwin && !ios && cgo

package input

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>

void focusMonitor(uint32_t monitor);

static int unlocked(void) {
 CFDictionaryRef session=CGSessionCopyCurrentDictionary();
 if(!session)return 0;
 int ok=CFDictionaryGetValue(session,kCGSessionOnConsoleKey)==kCFBooleanTrue &&
 CFDictionaryGetValue(session,CFSTR("CGSSessionScreenIsLocked"))!=kCFBooleanTrue;
 CFRelease(session);
 return ok;
}

static uint32_t focusedDisplay(void) {
 AXUIElementRef system=AXUIElementCreateSystemWide(),app=NULL,window=NULL;
 AXValueRef origin=NULL,size=NULL;
 CGPoint p;
 CGSize s;
 uint32_t result=0;
 if(!system)return 0;
 if(!AXUIElementCopyAttributeValue(system,kAXFocusedApplicationAttribute,(CFTypeRef*)&app)
 && !AXUIElementCopyAttributeValue(app,kAXFocusedWindowAttribute,(CFTypeRef*)&window)
 && !AXUIElementCopyAttributeValue(window,kAXPositionAttribute,(CFTypeRef*)&origin)
 && !AXUIElementCopyAttributeValue(window,kAXSizeAttribute,(CFTypeRef*)&size)
 && AXValueGetValue(origin,kAXValueCGPointType,&p)
 && AXValueGetValue(size,kAXValueCGSizeType,&s)){
  CGRect rect={p,s};
  CGDirectDisplayID ids[64];
  uint32_t count=0;
  CGFloat best=0;
  if(!CGGetDisplaysWithRect(rect,64,ids,&count)){
   for(uint32_t i=0;i<count;i++){
    CGRect part=CGRectIntersection(rect,CGDisplayBounds(ids[i]));
    CGFloat area=part.size.width*part.size.height;
    if(area>best){best=area;result=ids[i];}
   }
  }
 }
 if(size)CFRelease(size);
 if(origin)CFRelease(origin);
 if(window)CFRelease(window);
 if(app)CFRelease(app);
 CFRelease(system);
 return result;
}
static CGEventRef scroll(int amount){
 return CGEventCreateScrollWheelEvent(NULL,kCGScrollEventUnitLine,1,amount);
}
*/
import "C"

type keyboard struct {
	keys    map[string]bool
	buttons map[string]bool
	point   C.CGPoint
	reason  string
}

const (
	stopKey   = 111
	wheelStep = 120
)

// CanApprove はコンソールで承認画面を操作できるか確認する。
func CanApprove() bool { return C.unlocked() != 0 }

func newDevice() device {
	return &keyboard{keys: make(map[string]bool), buttons: make(map[string]bool)}
}

func (k *keyboard) safe() bool {
	switch {
	case !bool(C.CGPreflightScreenCaptureAccess()):
		k.reason = "このMacでシステム設定の「プライバシーとセキュリティ」から、sandwichの画面収録を許可してください。"
	case C.AXIsProcessTrusted() == 0:
		k.reason = "このMacでシステム設定の「プライバシーとセキュリティ」から、sandwichのアクセシビリティを許可してください。"
	case !CanApprove():
		k.reason = "このMacでログイン状態と画面ロックを確認してください。"
	case bool(C.CGEventSourceKeyState(C.kCGEventSourceStateHIDSystemState, stopKey)):
		k.reason = "F12で画面共有を中止しました。"
	default:
		k.reason = ""
	}
	return k.reason == ""
}

func (k *keyboard) blockReason() string { return k.reason }

func (*keyboard) foreground() uint32 { return uint32(C.focusedDisplay()) }

//nolint:mnd // macOS の仮想キーコードと Web の code の対応表。
var macKeys = map[string]C.CGKeyCode{
	"KeyA": 0, "KeyS": 1, "KeyD": 2, "KeyF": 3, "KeyH": 4, "KeyG": 5, "KeyZ": 6, "KeyX": 7, "KeyC": 8, "KeyV": 9, "KeyB": 11, "KeyQ": 12, "KeyW": 13, "KeyE": 14, "KeyR": 15, "KeyY": 16, "KeyT": 17,
	"Digit1": 18, "Digit2": 19, "Digit3": 20, "Digit4": 21, "Digit6": 22, "Digit5": 23, "Digit9": 25, "Digit7": 26, "Minus": 27, "Digit8": 28, "Digit0": 29,
	"KeyO": 31, "KeyU": 32, "KeyI": 34, "KeyP": 35, "Enter": 36, "KeyL": 37, "KeyJ": 38, "KeyK": 40, "Comma": 43, "Slash": 44, "KeyN": 45, "KeyM": 46, "Period": 47, "Tab": 48, "Space": 49, "Backspace": 51, "Escape": 53,
	"ShiftLeft": 56, "ControlLeft": 59, "ShiftRight": 60, "ControlRight": 62, "Home": 115, "PageUp": 116, "Delete": 117, "End": 119, "PageDown": 121, "ArrowLeft": 123, "ArrowRight": 124, "ArrowDown": 125, "ArrowUp": 126,
}

func (k *keyboard) apply(msg Event) bool {
	var event C.CGEventRef
	switch msg.Kind {
	case "focus":
		C.focusMonitor(C.uint32_t(msg.Monitor))
		return true
	case "key":
		code, ok := macKeys[msg.Code]
		if !ok || (!msg.Down && !k.keys[msg.Code]) {
			return true
		}
		event = C.CGEventCreateKeyboardEvent(0, code, C.bool(msg.Down))
		k.keys[msg.Code] = msg.Down
	case "move":
		k.point = C.CGPoint{x: C.CGFloat(msg.X), y: C.CGFloat(msg.Y)}
		if k.buttons["left"] {
			event = C.CGEventCreateMouseEvent(0, C.kCGEventLeftMouseDragged, k.point, 0)
		} else if k.buttons["right"] {
			event = C.CGEventCreateMouseEvent(0, C.kCGEventRightMouseDragged, k.point, 1)
		} else {
			event = C.CGEventCreateMouseEvent(0, C.kCGEventMouseMoved, k.point, 0)
		}
	case "button":
		if !msg.Down && !k.buttons[msg.Code] {
			return true
		}
		button, kind := C.CGMouseButton(0), C.CGEventType(C.kCGEventLeftMouseDown)
		if msg.Code == "right" {
			button, kind = 1, C.kCGEventRightMouseDown
		} else if msg.Code != "left" {
			return false
		}
		if !msg.Down {
			kind++
		}
		event = C.CGEventCreateMouseEvent(0, kind, k.point, button)
		k.buttons[msg.Code] = msg.Down
	case "wheel":
		if msg.Y != 120 && msg.Y != -120 {
			return false
		}
		event = C.scroll(C.int(msg.Y / wheelStep))
	default:
		return false
	}
	if event == 0 {
		return false
	}
	defer C.CFRelease(C.CFTypeRef(event))
	C.CGEventSetFlags(event, k.modifiers())
	C.CGEventPost(C.kCGHIDEventTap, event)
	return true
}

func (k *keyboard) release() {
	for code, down := range k.keys {
		if down {
			k.apply(Event{Kind: "key", Code: code})
		}
	}
	for code, down := range k.buttons {
		if down {
			k.apply(Event{Kind: "button", Code: code})
		}
	}
	clear(k.keys)
	clear(k.buttons)
}

func (k *keyboard) modifiers() C.CGEventFlags {
	var flags C.CGEventFlags
	if k.keys["ShiftLeft"] || k.keys["ShiftRight"] {
		flags |= C.kCGEventFlagMaskShift
	}
	if k.keys["ControlLeft"] || k.keys["ControlRight"] {
		flags |= C.kCGEventFlagMaskControl
	}
	return flags
}
