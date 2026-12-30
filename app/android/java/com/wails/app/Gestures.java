package com.wails.app;

import android.accessibilityservice.AccessibilityService;
import android.accessibilityservice.GestureDescription;
import android.graphics.Path;
import android.view.accessibility.AccessibilityEvent;
import org.json.JSONObject;

public final class Gestures extends AccessibilityService {
    private static Gestures service;
    static Runnable changed;
    @Override protected void onServiceConnected() {
        service = this;
        update();
    }
    private static void update() {
        SharingTile.refresh();
        if (changed != null) changed.run();
    }
    static void disable() {
        if (service == null) return;
        service.disableSelf();
        service = null;
        update();
        Share.stop();
    }
    @Override public void onAccessibilityEvent(AccessibilityEvent event) {}
    @Override public void onInterrupt() { Share.stop(); }
    @Override public void onDestroy() {
        if (service == this) {
            service = null;
            update();
            Share.stop();
        }
        super.onDestroy();
    }
    static boolean enabled() { return service != null; }
    private GestureDescription.StrokeDescription previous;
    private int lastX, lastY;
    private boolean pending, stopping;

    static boolean keyboard() { return service != null && service.getInputMethod() != null; }
    static boolean busy() { return service != null && service.pending; }

    static void release() {
        if (service == null) return;
        if (service.pending) service.stopping = true;
        else service.lift();
    }

    private void lift() {
        if (previous == null) return;
        Path path = new Path();
        path.moveTo(lastX, lastY);
        submit(path, lastX, lastY, false, 1);
    }

    static boolean dispatch(String message, int width, int height) {
        if (service == null) return false;
        try {
            JSONObject action = new JSONObject(message);
            String kind = action.getString("Kind");
            if ("reset".equals(kind)) {
                release();
                return true;
            }
            if ("clipboard".equals(kind)) {
                TextSync.write(service.getSystemService(android.content.ClipboardManager.class), action.getString("Text"));
                return true;
            }
            if ("key".equals(kind)) {
                Keyboard.send(service, action.getJSONObject("Key"));
                return true;
            }
            int x = action.getInt("X"), y = action.getInt("Y");
            if (x < 0 || x >= width || y < 0 || y >= height) return false;
            if ("wheel".equals(kind)) return service.scroll(x, y, action.getInt("Delta"), height);
            if ("hold".equals(kind)) return service.hold(x, y);
            return service.touch(kind, x, y);
        } catch (Exception e) { return false; }
    }

    private boolean hold(int x, int y) {
        if (previous != null) return true;
        Path path = new Path();
        path.moveTo(x, y);
        return submit(path, x, y, false, android.view.ViewConfiguration.getLongPressTimeout() + 100);
    }

    private boolean touch(String kind, int x, int y) {
        Path path = new Path();
        if ("down".equals(kind)) {
            if (previous != null) return false;
            path.moveTo(x, y);
        } else {
            if (!"move".equals(kind) && !"up".equals(kind)) return false;
            // 端末側の操作で中断された指を移動イベントだけで再開しない。
            if (previous == null) return true;
            path.moveTo(lastX, lastY);
            if (x != lastX || y != lastY) path.lineTo(x, y);
        }
        return submit(path, x, y, !"up".equals(kind), 8);
    }

    private boolean scroll(int x, int y, int delta, int height) {
        if (previous != null || delta == 0 || height < 4) return true;
        int distance = Math.max(1, Math.abs(delta) * height / 1200);
        int dy = Integer.signum(delta) * Math.min(distance, height / 3);
        int from = Math.max(1 - Math.min(0, dy), Math.min(y, height - 2 - Math.max(0, dy)));
        Path path = new Path();
        path.moveTo(x, from);
        path.lineTo(x, from + dy);
        return submit(path, x, from + dy, false, 80);
    }

    private boolean submit(Path path, int x, int y, boolean hold, int duration) {
        GestureDescription.StrokeDescription stroke = previous == null
            ? new GestureDescription.StrokeDescription(path, 0, duration, hold)
            : previous.continueStroke(path, 0, duration, hold);
        previous = null;
        lastX = x;
        lastY = y;
        GestureDescription gesture = new GestureDescription.Builder().addStroke(stroke).build();
        pending = dispatchGesture(gesture, new GestureResultCallback() {
            @Override public void onCompleted(GestureDescription result) {
                previous = hold ? stroke : null;
                ready();
            }
            @Override public void onCancelled(GestureDescription result) { ready(); }
        }, null);
        return pending;
    }

    private void ready() {
        pending = false;
        if (stopping) {
            stopping = false;
            lift();
        }
        if (service == this) Share.inputReady();
    }
}
