//go:build darwin && !ios && cgo

package input

/*
#cgo LDFLAGS: -framework ApplicationServices -framework CoreFoundation
#include <ApplicationServices/ApplicationServices.h>

void focusMonitor(uint32_t monitor);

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
static CGEventRef scroll(int amount, int pixels){
 return CGEventCreateScrollWheelEvent(NULL,pixels ? kCGScrollEventUnitPixel : kCGScrollEventUnitLine,1,amount);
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
	stopKey = 111
)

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

func (k *keyboard) apply(msg Event) bool {
	if msg.Relative {
		return k.relative(msg)
	}

	switch msg.Kind {
	case "focus":
		C.focusMonitor(C.uint32_t(msg.Monitor))
		return true
	case keyEvent:
		return k.key(msg)
	case "move":
		return k.post(k.move(msg.X, msg.Y))
	case buttonEvent:
		return k.button(msg)
	case "wheel":
		if !msg.validWheel() {
			return false
		}
		if msg.Code == wheelPixels {
			return k.post(C.scroll(C.int(msg.Y), 1))
		}
		return k.post(C.scroll(C.int(msg.Y/wheelStep), 0))
	default:
		return false
	}
}

func (k *keyboard) move(x, y int) C.CGEventRef {
	k.point = C.CGPoint{x: C.CGFloat(x), y: C.CGFloat(y)}
	if k.buttons["left"] {
		return C.CGEventCreateMouseEvent(0, C.kCGEventLeftMouseDragged, k.point, 0)
	}
	if k.buttons["right"] {
		return C.CGEventCreateMouseEvent(0, C.kCGEventRightMouseDragged, k.point, 1)
	}
	return C.CGEventCreateMouseEvent(0, C.kCGEventMouseMoved, k.point, 0)
}

func (k *keyboard) button(msg Event) bool {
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
	event := C.CGEventCreateMouseEvent(0, kind, k.point, button)
	k.buttons[msg.Code] = msg.Down
	return k.post(event)
}

func (k *keyboard) post(event C.CGEventRef) bool {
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
			k.apply(Event{Kind: keyEvent, Code: code})
		}
	}
	for code, down := range k.buttons {
		if down {
			k.apply(Event{Kind: buttonEvent, Code: code})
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

func (k *keyboard) key(msg Event) bool {
	if mark, ok := punctuation(msg.Code); ok {
		event := C.CGEventCreateKeyboardEvent(0, 0, C.bool(msg.Down))
		if event == 0 {
			return false
		}
		defer C.CFRelease(C.CFTypeRef(event))
		value := C.UniChar(mark)
		C.CGEventSetFlags(event, 0)
		C.CGEventKeyboardSetUnicodeString(event, 1, &value)
		C.CGEventPost(C.kCGHIDEventTap, event)
		return true
	}
	code, ok := macKeys[msg.Code]
	if !ok || (!msg.Down && !k.keys[msg.Code]) {
		return true
	}
	event := C.CGEventCreateKeyboardEvent(0, code, C.bool(msg.Down))
	k.keys[msg.Code] = msg.Down
	return k.post(event)
}
