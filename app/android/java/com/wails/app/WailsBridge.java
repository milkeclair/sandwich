package com.wails.app;

import android.webkit.WebView;

final class WailsBridge {
    static { System.loadLibrary("wails"); }
    static native boolean viewing(String id);
    static native boolean download(String path);
    private static native void nativeInit(WailsBridge bridge);
    private static native String nativeHandleMessage(String message);
    private static native void nativeOnPageFinished(String url);
    private static native void nativeShutdown();
    static native boolean canCreateKey(String url, String dir);
    static native boolean configure(String url, String dir, byte[] seed);

    private static native void nativeMainThreadCallback(int callbackID);
    public void runOnMainThread(int id) { view.post(() -> nativeMainThreadCallback(id)); }
    public boolean isMainThread() { return android.os.Looper.myLooper() == android.os.Looper.getMainLooper(); }
    public boolean isDarkMode() {
        return (view.getResources().getConfiguration().uiMode & 48) == 32;
    }
    public String getScreenInfoJson() {
        android.util.DisplayMetrics m = view.getResources().getDisplayMetrics();
        return "{\"widthPx\":" + m.widthPixels + ",\"heightPx\":" + m.heightPixels + ",\"density\":" + m.density + "}";
    }
    private final WebView view;
    static final String PAGE = "https://appassets.androidplatform.net/";

    WailsBridge(WebView view, String url, String dir, byte[] seed) {
        this.view = view;
        if (!configure(url, dir, seed)) throw new IllegalStateException();
        nativeInit(this);
    }

    void receive(String message) {
        if (message == null || message.length() > 55000) return;
        if (message.equals("wails:runtime:ready") || message.startsWith("sandwich:")) {
            nativeHandleMessage(message);
        }
    }

    void ready() { nativeOnPageFinished(PAGE); }
    void close() { nativeShutdown(); }

    public void executeJavaScript(String script) {
        view.post(() -> {
            if (PAGE.equals(view.getUrl())) view.evaluateJavascript(script, null);
        });
    }
}
