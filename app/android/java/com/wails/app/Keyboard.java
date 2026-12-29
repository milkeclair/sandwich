package com.wails.app;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.InputMethod;
import android.os.SystemClock;
import android.view.KeyEvent;
import android.view.KeyCharacterMap;
import android.view.InputDevice;
import org.json.JSONObject;

final class Keyboard {
    static void send(AccessibilityService service, JSONObject key) {
        InputMethod method = service.getInputMethod();
        if (method == null) return;
        InputMethod.AccessibilityInputConnection editor = method.getCurrentInputConnection();
        if (editor == null) return;
        String symbol = key.optString("Code");
        if (symbol.length() == 1) {
            editor.commitText(symbol, 1, null);
            return;
        }
        int code = translate(key.optString("Code"));
        if (code == KeyEvent.KEYCODE_UNKNOWN) return;
        int meta = key.optBoolean("Shift") ? KeyEvent.META_SHIFT_ON : 0;
        if (key.optBoolean("Ctrl")) meta |= KeyEvent.META_CTRL_ON;
        long now = SystemClock.uptimeMillis();
        KeyEvent press = new KeyEvent(now, now, KeyEvent.ACTION_DOWN, code, 0, meta,
            KeyCharacterMap.VIRTUAL_KEYBOARD, 0, KeyEvent.FLAG_SOFT_KEYBOARD, InputDevice.SOURCE_KEYBOARD);
        editor.sendKeyEvent(press);
        editor.sendKeyEvent(KeyEvent.changeAction(press, KeyEvent.ACTION_UP));
    }

    private static int translate(String code) {
        if (code.matches("Key[A-Z]")) return KeyEvent.KEYCODE_A + code.charAt(3) - 'A';
        if (code.matches("Digit[0-9]")) return KeyEvent.KEYCODE_0 + code.charAt(5) - '0';
        switch (code) {
            case "IMEOn": return KeyEvent.KEYCODE_HENKAN;
            case "IMEOff": return KeyEvent.KEYCODE_MUHENKAN;
            case "ArrowUp": return KeyEvent.KEYCODE_DPAD_UP;
            case "ArrowDown": return KeyEvent.KEYCODE_DPAD_DOWN;
            case "ArrowLeft": return KeyEvent.KEYCODE_DPAD_LEFT;
            case "ArrowRight": return KeyEvent.KEYCODE_DPAD_RIGHT;
            case "Home": return KeyEvent.KEYCODE_MOVE_HOME;
            case "End": return KeyEvent.KEYCODE_MOVE_END;
            case "Enter": return KeyEvent.KEYCODE_ENTER;
            case "Tab": return KeyEvent.KEYCODE_TAB;
            case "Space": return KeyEvent.KEYCODE_SPACE;
            case "Backspace": return KeyEvent.KEYCODE_DEL;
            case "Delete": return KeyEvent.KEYCODE_FORWARD_DEL;
            case "Escape": return KeyEvent.KEYCODE_ESCAPE;
            case "PageUp": return KeyEvent.KEYCODE_PAGE_UP;
            case "PageDown": return KeyEvent.KEYCODE_PAGE_DOWN;
            case "Comma": return KeyEvent.KEYCODE_COMMA;
            case "Period": return KeyEvent.KEYCODE_PERIOD;
            case "Slash": return KeyEvent.KEYCODE_SLASH;
            case "Minus": return KeyEvent.KEYCODE_MINUS;
            case "Equal": return KeyEvent.KEYCODE_EQUALS;
            default: return KeyEvent.KEYCODE_UNKNOWN;
        }
    }
}
