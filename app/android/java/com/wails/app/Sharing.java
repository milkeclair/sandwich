package com.wails.app;

import android.app.Activity;
import android.app.AlertDialog;
import android.content.Intent;
import android.media.projection.MediaProjectionConfig;
import android.media.projection.MediaProjectionManager;
import android.os.Build;
import android.os.Handler;
import android.os.Looper;
import android.os.SystemClock;
import android.provider.Settings;
import org.json.JSONException;
import org.json.JSONObject;

final class Sharing {
    private static final int SCREEN = 51;
    private static final long LIMIT = 120_000;
    private final Activity activity;
    private final WailsBridge bridge;
    private final Handler timer = new Handler(Looper.getMainLooper());
    private AlertDialog dialog;
    private String session, pending;
    private long deadline;
    private boolean resumed, retrying, enabled;
    // OSのダイアログは切断時に閉じられない。古い結果が届くまで次の要求には使わない。
    private int request;

    Sharing(Activity activity, WailsBridge bridge) {
        this.activity = activity;
        this.bridge = bridge;
    }

    boolean busy() { return session != null || retrying; }

    void setup() {
        if (resumed && !busy() && request == 0 && (dialog == null || !dialog.isShowing()))
            dialog = SharingSetup.show(activity, () -> request = SharingSetup.PREPARE);
    }

    void receive(String body) {
        try {
            JSONObject msg = new JSONObject(body.substring(9));
            String id = msg.getString("id");
            String kind = msg.getString("kind");
            if ("allow".equals(kind) && session == null && id.length() == 36) {
                session = id;
                if (request != 0 && request != SharingSetup.PREPARE) {
                    end("前の確認画面を閉じてから、もう一度接続してください。");
                    return;
                }
                if (dialog != null) dialog.dismiss();
                dialog = null;
                retrying = false;
                timer.removeCallbacksAndMessages(null);
                pending = body;
                deadline = SystemClock.elapsedRealtime() + LIMIT;
                timer.postDelayed(this::timeout, LIMIT);
                Gestures.changed = this::changed;
                changed();
            } else if (id.equals(session)) {
                if ("stop".equals(kind)) end("共有を終了しました。");
                if ("retry".equals(kind)) finish("", true);
            }
        } catch (JSONException e) { end("接続要求が不正です。"); }
    }

    void resumed(boolean value) {
        resumed = value;
        if (value && pending != null) changed();
    }

    private void timeout() { end("共有の準備が時間切れになりました。"); }

    private boolean waiting() {
        if (pending == null) return false;
        if (SystemClock.elapsedRealtime() < deadline) return true;
        timeout();
        return false;
    }

    private void changed() {
        if (enabled && !Gestures.enabled()) {
            end("ユーザー補助がオフになりました。");
            return;
        }
        enabled = Gestures.enabled();
        if (!waiting() || !resumed || request != 0 || Share.session != null) return;
        if (!enabled) {
            if (dialog == null) prompt();
            return;
        }
        if (dialog != null) dialog.dismiss();
        if (SharingSetup.ask(activity, SharingSetup.REQUEST)) request = SharingSetup.REQUEST;
        else screen();
    }

    private void prompt() {
        dialog = new AlertDialog.Builder(activity)
            .setTitle("ユーザー補助の許可待ち")
            .setMessage("設定で sandwich をオンにしてアプリに戻ってください。共有終了時にオフになります。")
            .setNegativeButton("キャンセル", (d, i) -> end("共有を中止しました。"))
            .setPositiveButton("設定を開く", (d, i) -> {
                dialog = null;
                activity.startActivity(new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS));
            })
            .setOnCancelListener(d -> end("共有を中止しました。")).show();
    }

    void permissionResult(int code) {
        if (code == SharingSetup.PREPARE && request == code) {
            request = 0;
            if (pending != null) changed();
            return;
        }
        if (code != SharingSetup.REQUEST || request != code) return;
        request = 0;
        if (waiting()) screen();
    }

    private void screen() {
        request = SCREEN;
        MediaProjectionManager manager = activity.getSystemService(MediaProjectionManager.class);
        Intent consent = Build.VERSION.SDK_INT >= 34
            ? manager.createScreenCaptureIntent(MediaProjectionConfig.createConfigForDefaultDisplay())
            : manager.createScreenCaptureIntent();
        activity.startActivityForResult(consent, SCREEN);
    }

    void result(int code, int status, Intent data) {
        if (code != SCREEN || request != code) return;
        request = 0;
        if (!waiting()) return;
        if (status != Activity.RESULT_OK || data == null || !Gestures.enabled()) {
            end("画面共有をキャンセルしました。");
            return;
        }
        String id = session;
        Share.onReady = () -> {
            if (!id.equals(session) || !waiting()) return;
            timer.removeCallbacksAndMessages(null);
            bridge.receive(pending);
            pending = null;
        };
        Share.onEnd = () -> end("画面共有を終了しました。");
        Share.session = id;
        try {
            activity.startForegroundService(new Intent(activity, Share.class).setAction("share")
                .putExtra("session", id).putExtra("permission", data));
        } catch (IllegalStateException | SecurityException unavailable) {
            end("画面共有を開始できません。");
        }
    }

    void finishRetry() {
        if (retrying) end("再接続を終了しました。");
    }

    void end(String reason) { finish(reason, false); }

    private void finish(String reason, boolean retry) {
        if (dialog != null) dialog.dismiss();
        dialog = null;
        if (!busy()) return;
        String id = session;
        pending = session = Share.session = null;
        enabled = false;
        Gestures.changed = Share.onEnd = Share.onReady = null;
        timer.removeCallbacksAndMessages(null);
        Share.stop();
        retrying = retry;
        if (retry) timer.postDelayed(this::finishRetry, 30_000);
        else Gestures.disable();
        if (id == null) return;
        bridge.receive("sandwich:{\"kind\":\"stop\",\"id\":" + JSONObject.quote(id) + "}");
        if (!retry) bridge.executeJavaScript("window.sandwichReply?.({kind:'end',id:"
            + JSONObject.quote(id) + ",value:" + JSONObject.quote(reason) + "})");
    }
}
