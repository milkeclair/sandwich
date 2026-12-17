package com.wails.app;

import android.webkit.WebView;

final class WailsBridge {
    static { System.loadLibrary("wails"); }
    private static native void nativeInit(WailsBridge bridge);
    private static native String nativeHandleMessage(String message);
    private static native void nativeOnPageFinished(String url);
    private static native void nativeShutdown();
    private static native boolean configure(String url, String dir, byte[] seed);

    private final WebView view;
    private final String endpoint;

    WailsBridge(WebView view, String url, String dir, byte[] seed) {
        this.view = view;
        endpoint = url;
        if (!configure(url, dir, seed)) throw new IllegalStateException();
        nativeInit(this);
    }

    void receive(String message) {
        if (message == null || message.length() > 55000) return;
        if (message.equals("wails:runtime:ready") || message.startsWith("sandwich:")) {
            nativeHandleMessage(message);
        }
    }

    void ready() { nativeOnPageFinished(endpoint); }
    void close() { nativeShutdown(); }

    public void executeJavaScript(String script) {
        view.post(() -> {
            if (endpoint.equals(view.getUrl())) view.evaluateJavascript(script, null);
        });
    }
}
