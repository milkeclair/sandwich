package com.wails.app;

import android.app.Activity;
import android.content.Intent;
import android.net.Uri;
import java.io.IOException;
import java.io.OutputStream;
import java.nio.charset.StandardCharsets;

final class LogExport {
    static final int REQUEST = 54;
    private final Activity activity;
    private final WailsBridge bridge;
    private String pending;

    LogExport(Activity activity, WailsBridge bridge) {
        this.activity = activity;
        this.bridge = bridge;
    }

    void choose(String text, String name) {
        if (pending != null) return;
        if (text.isEmpty() || text.length() > 1024 * 1024 || text.indexOf(0) >= 0) {
            reply("failed");
            return;
        }
        pending = text;
        Intent intent = new Intent(Intent.ACTION_CREATE_DOCUMENT)
            .addCategory(Intent.CATEGORY_OPENABLE)
            .setType("text/plain")
            .putExtra(Intent.EXTRA_TITLE, name);
        try {
            activity.startActivityForResult(intent, REQUEST);
        } catch (android.content.ActivityNotFoundException | SecurityException e) {
            pending = null;
            reply("failed");
        }
    }

    void finish(int code, Intent data) {
        String text = pending;
        pending = null;
        if (text == null) return;
        if (code == Activity.RESULT_CANCELED) {
            reply("cancelled");
            return;
        }
        Uri uri = data == null ? null : data.getData();
        if (code != Activity.RESULT_OK || uri == null || !"content".equals(uri.getScheme())) {
            reply("failed");
            return;
        }
        new Thread(() -> write(uri, text), "log-export").start();
    }

    private void write(Uri uri, String text) {
        try (OutputStream out = activity.getContentResolver().openOutputStream(uri, "wt")) {
            if (out == null) {
                reply("failed");
                return;
            }
            out.write(text.getBytes(StandardCharsets.UTF_8));
        } catch (IOException | RuntimeException e) {
            reply("failed");
            return;
        }
        reply("saved");
    }

    private void reply(String result) {
        bridge.executeJavaScript("window.saveReply?.('" + result + "')");
    }
}
