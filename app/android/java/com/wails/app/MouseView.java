package com.wails.app;

import android.content.Context;
import android.hardware.input.InputManager;
import android.view.InputDevice;
import android.view.MotionEvent;
import android.webkit.WebView;

final class MouseView extends WebView implements InputManager.InputDeviceListener {
    private final InputManager inputs;
    private WailsBridge bridge;
    private int buttons;
    private boolean requested;
    private boolean releasing;

    MouseView(Context context) {
        super(context);
        inputs = context.getSystemService(InputManager.class);
    }

    void bind(WailsBridge channel) {
        bridge = channel;
        inputs.registerInputDeviceListener(this, null);
    }

    void unbind() {
        inputs.unregisterInputDeviceListener(this);
        unlock();
        bridge = null;
    }

    private boolean hasMouse() {
        for (int id : inputs.getInputDeviceIds()) {
            InputDevice device = inputs.getInputDevice(id);
            if (device != null && !device.isVirtual() && device.supportsSource(InputDevice.SOURCE_MOUSE))
                return true;
        }
        return false;
    }

    private void report() {
        boolean connected = hasMouse();
        if (!connected) unlock();
        if (bridge != null) bridge.executeJavaScript("window.sandwichMouse?.(" + connected + ")");
    }

    @Override public void onInputDeviceAdded(int id) { report(); }
    @Override public void onInputDeviceRemoved(int id) { report(); }
    @Override public void onInputDeviceChanged(int id) { report(); }

    boolean receive(String body) {
        switch (body) {
            case "sandwich:mouse": report(); return true;
            case "sandwich:unlock": unlock(); return true;
            case "sandwich:lock":
                if (!hasMouse() || !hasWindowFocus() || !isFocused()) {
                    status("failed");
                    return true;
                }
                requested = true;
                requestPointerCapture();
                postDelayed(this::checkCapture, 500);
                return true;
            default: return false;
        }
    }

    private void checkCapture() {
        if (requested && !hasPointerCapture()) {
            requested = false;
            status("failed");
        }
    }

    private void status(String state) {
        if (bridge != null) bridge.executeJavaScript("window.sandwichLock?.('" + state + "')");
    }

    private void unlock() {
        requested = false;
        if (hasPointerCapture()) releasePointerCapture();
    }

    @Override public void onPointerCaptureChange(boolean captured) {
        super.onPointerCaptureChange(captured);
        buttons = 0;
        if (captured && !requested) { unlock(); return; }
        if (!captured) requested = false;
        status(captured ? "locked" : "released");
    }

    @Override public boolean onTouchEvent(MotionEvent event) {
        // 解除に使った指で相手の画面をタップしない。
        if (event.getActionMasked() == MotionEvent.ACTION_DOWN) {
            releasing = hasPointerCapture() || requested;
            if (releasing) unlock();
        }
        if (!releasing) return super.onTouchEvent(event);
        if (event.getActionMasked() == MotionEvent.ACTION_UP || event.getActionMasked() == MotionEvent.ACTION_CANCEL)
            releasing = false;
        return true;
    }

    @Override public boolean onCapturedPointerEvent(MotionEvent event) {
        if (!requested || !hasPointerCapture() || !hasWindowFocus() || bridge == null) return false;
        if (!event.isFromSource(InputDevice.SOURCE_MOUSE_RELATIVE)) return false;
        int action = event.getActionMasked();
        if (action == MotionEvent.ACTION_MOVE) {
            float x = event.getX(), y = event.getY();
            for (int i = 0; i < event.getHistorySize(); i++) {
                x += event.getHistoricalX(i);
                y += event.getHistoricalY(i);
            }
            if (Float.isFinite(x) && Float.isFinite(y))
                bridge.executeJavaScript("window.sandwichMotion?.(" + x + "," + y + ")");
        }
        int next = event.getButtonState();
        change(next, MotionEvent.BUTTON_PRIMARY, "left");
        change(next, MotionEvent.BUTTON_SECONDARY, "right");
        buttons = next;
        if (action == MotionEvent.ACTION_SCROLL) {
            float scroll = event.getAxisValue(MotionEvent.AXIS_VSCROLL);
            if (Float.isFinite(scroll)) bridge.executeJavaScript("window.sandwichWheel?.(" + scroll + ")");
        }
        return true;
    }

    private void change(int next, int mask, String code) {
        if (((next ^ buttons) & mask) != 0)
            bridge.executeJavaScript("window.sandwichButton?.('" + code + "'," + ((next & mask) != 0) + ")");
    }
}
