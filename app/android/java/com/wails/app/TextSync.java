package com.wails.app;

import android.app.Activity;
import android.content.ClipData;
import android.content.ClipDescription;
import android.content.ClipboardManager;
import android.util.Base64;

import org.json.JSONException;
import org.json.JSONObject;

import java.nio.ByteBuffer;
import java.nio.charset.CharacterCodingException;
import java.nio.charset.StandardCharsets;

final class TextSync {
    private static final int LIMIT = 8192;
    private final Activity activity;
    private final WailsBridge bridge;
    private final ClipboardManager clipboard;
    private final ClipboardManager.OnPrimaryClipChangedListener listener = this::changed;
    private String session;
    private long since;

    TextSync(Activity activity, WailsBridge bridge) {
        this.activity = activity;
        this.bridge = bridge;
        clipboard = activity.getSystemService(ClipboardManager.class);
    }

    void stop() {
        if (session != null) clipboard.removePrimaryClipChangedListener(listener);
        session = null;
    }

    void focus(boolean active) {
        // 他のアプリにいた間のコピーを、復帰時に遡って共有しない。
        since = active ? System.currentTimeMillis() : Long.MAX_VALUE;
    }

    private boolean active() {
        return session != null && activity.hasWindowFocus() && WailsBridge.viewing(session);
    }

    void receive(String raw) {
        if (raw.length() > 12288) return;
        try {
            JSONObject message = new JSONObject(raw);
            String action = message.getString("action");
            String id = message.getString("id");
            if (id.isEmpty()) return;
            if ("start".equals(action) && WailsBridge.viewing(id)) {
                stop();
                session = id;
                focus(activity.hasWindowFocus());
                clipboard.addPrimaryClipChangedListener(listener);
            } else if (id.equals(session)) {
                if ("stop".equals(action)) stop();
                if ("write".equals(action) && active()) write(clipboard, message.getString("value"));
            }
        } catch (JSONException | SecurityException ignored) {
            // クリップボードの拒否で画面共有を終了しない。
        }
    }

    static void write(ClipboardManager clipboard, String encoded) {
        try {
            byte[] bytes = Base64.decode(encoded, Base64.NO_WRAP);
            if (bytes.length == 0 || bytes.length > LIMIT) return;
            String text = StandardCharsets.UTF_8.newDecoder().decode(ByteBuffer.wrap(bytes)).toString();
            if (text.indexOf(0) >= 0) return;
            ClipData clip = ClipData.newPlainText("Sandwich", text);
            android.os.PersistableBundle extras = new android.os.PersistableBundle();
            extras.putBoolean(ClipDescription.EXTRA_IS_SENSITIVE, true);
            clip.getDescription().setExtras(extras);
            clipboard.setPrimaryClip(clip);
        } catch (IllegalArgumentException | CharacterCodingException | SecurityException ignored) {
            // 書き込みが拒否されても共有は継続する。
        }
    }

    private void changed() {
        if (!active()) return;
        try {
            ClipDescription info = clipboard.getPrimaryClipDescription();
            if (info == null || info.getTimestamp() <= since ||
                (info.getExtras() != null && info.getExtras().getBoolean(ClipDescription.EXTRA_IS_SENSITIVE))) return;
            ClipData clip = clipboard.getPrimaryClip();
            if (clip == null || clip.getItemCount() != 1) return;
            ClipDescription description = clip.getDescription();
            if (description.getTimestamp() != info.getTimestamp() ||
                !description.hasMimeType(ClipDescription.MIMETYPE_TEXT_PLAIN)) return;
            if (description.getExtras() != null &&
                description.getExtras().getBoolean(ClipDescription.EXTRA_IS_SENSITIVE)) return;
            CharSequence text = clip.getItemAt(0).getText();
            if (text == null || text.length() == 0 || text.length() > LIMIT) return;
            byte[] bytes = text.toString().getBytes(StandardCharsets.UTF_8);
            if (bytes.length > LIMIT || text.toString().indexOf(0) >= 0) return;
            String value = Base64.encodeToString(bytes, Base64.NO_WRAP);
            bridge.executeJavaScript("window.textReply?.(" + JSONObject.quote(session) + "," + JSONObject.quote(value) + ")");
        } catch (SecurityException ignored) {
            // 通知と読み取りの間にフォーカスを失う場合がある。
        }
    }
}
