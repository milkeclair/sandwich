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
    static boolean dispatch(String message, int width, int height) {
        if (service == null) return false;
        try {
            JSONObject action = new JSONObject(message);
            JSONObject key = action.optJSONObject("Key");
            if (key != null) {
                if (android.os.Build.VERSION.SDK_INT >= 33) Keyboard.send(service,key);
                return true;
            }
            int x = action.getInt("X"), y = action.getInt("Y");
            int toX = action.getInt("ToX"), toY = action.getInt("ToY");
            if (Math.min(x,toX) < 0 || Math.max(x,toX) >= width ||
                Math.min(y,toY) < 0 || Math.max(y,toY) >= height) return false;
            Path path = new Path();
            path.moveTo(x, y);
            boolean swipe = x != toX || y != toY;
            if (swipe) path.lineTo(toX, toY);
            GestureDescription.StrokeDescription stroke =
                new GestureDescription.StrokeDescription(path,0,swipe ? 250 : 65);
            return service.dispatchGesture(new GestureDescription.Builder()
                .addStroke(stroke).build(),null,null);
        } catch (Exception e) { return false; }
    }
}
