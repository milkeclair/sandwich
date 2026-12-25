package com.wails.app;

import android.app.Activity;
import android.content.SharedPreferences;
import android.content.Intent;
import android.media.projection.MediaProjectionManager;
import org.json.JSONException;
import android.os.Bundle;
import android.webkit.WebView;
import android.webkit.WebViewClient;
import android.widget.Button;
import android.widget.EditText;
import android.widget.LinearLayout;
import android.widget.TextView;
import androidx.webkit.WebViewCompat;
import androidx.webkit.WebViewFeature;
import java.io.InputStream;
import java.io.ByteArrayOutputStream;
import java.util.Arrays;
import java.util.Collections;
import java.util.Locale;
import org.json.JSONObject;

public final class MainActivity extends Activity {
    private WailsBridge bridge;
    private WebView view;
    private String endpoint;
    private String pending;
    private String session;
    private boolean asking;
    private Updates updates;
    private LogExport logs;

    private void end(String reason) {
        String id = session;
        pending = session = null;
        Share.onEnd = Share.onReady = null;
        Share.stop();
        if (id == null) return;
        bridge.receive("sandwich:{\"kind\":\"stop\",\"id\":" + JSONObject.quote(id) + "}");
        bridge.executeJavaScript("window.sandwichReply?.({kind:'end',id:"
            + JSONObject.quote(id) + ",value:" + JSONObject.quote(reason) + "})");
    }

    private static String address(String raw) {
        String value = raw.trim().toLowerCase(Locale.ROOT);
        if (!value.matches("https://[a-z0-9][a-z0-9.-]*[a-z0-9]/?")) return "";
        return value.endsWith("/") ? value : value + "/";
    }

    private boolean changeEndpoint(String raw) {
        String next = address(raw);
        if (next.isEmpty() || session != null || pending != null) return false;
        if (next.equals(endpoint)) return true;
        SharedPreferences prefs = getSharedPreferences("sandwich", MODE_PRIVATE);
        try {
            byte[] seed = DeviceKey.load(prefs, next, getFilesDir().getAbsolutePath());
            try {
                if (!WailsBridge.configure(next, getFilesDir().getAbsolutePath(), seed)) return false;
            } finally {
                Arrays.fill(seed, (byte) 0);
            }
            endpoint = next;
            prefs.edit().putString("endpoint", next).apply();
            return true;
        } catch (Exception unavailable) {
            return false;
        }
    }

    private void receive(String body) {
        if (body == null) return;
        String metrics = "sandwich:metrics:";
        if (body.startsWith(metrics)) {
            logs.choose(body.substring(metrics.length()), "sandwich.jsonl");
            return;
        }
        if (body.length() > 55000) return;
        String save = "sandwich:save:";
        if (body.startsWith(save)) {
            logs.choose(body.substring(save.length()), "sandwich.log");
            return;
        }
        String prefix = "sandwich:endpoint:";
        if (body.startsWith(prefix)) {
            boolean saved = changeEndpoint(body.substring(prefix.length()));
            bridge.executeJavaScript("window.endpointReply?.(" + JSONObject.quote(endpoint) + "," + saved + ")");
            return;
        }
        if (updates != null && updates.receive(body)) return;
        if ("sandwich:ready".equals(body)) return;
        if ("sandwich:releases".equals(body)) {
            try { startActivity(new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(asset("releases")))); }
            catch (Exception unavailable) {
                android.widget.Toast.makeText(this,"配布ページを開けません。",android.widget.Toast.LENGTH_LONG).show();
            }
            return;
        }
        if (body.startsWith("login:")) {
            String address = body.substring(6);
            if (address.startsWith(endpoint + "cdn-cgi/access/cli?")) {
                Intent browser = new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(address));
                try { startActivity(browser); }
                catch (android.content.ActivityNotFoundException unavailable) {
                    android.widget.Toast.makeText(this,"ブラウザを確認してください。",android.widget.Toast.LENGTH_LONG).show();
                }
            }
            return;
        }
        if ("sandwich:minimise".equals(body)) { moveTaskToBack(true); return; }
        if (!body.startsWith("sandwich:{")) { bridge.receive(body); return; }
        try {
            JSONObject req = new JSONObject(body.substring(9));
            String id = req.getString("id");
            String kind = req.getString("kind");
            if ("allow".equals(kind)) {
                if (session != null || asking || id.length()!=36) return;
                session = id;
                if (!Gestures.enabled()) {
                    end("Androidのユーザー補助でsandwichを有効にしてください。");
                    return;
                }
                pending = body;
                asking = true;
                if (android.os.Build.VERSION.SDK_INT >= 33 &&
                        checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)
                            != android.content.pm.PackageManager.PERMISSION_GRANTED &&
                        !shouldShowRequestPermissionRationale(android.Manifest.permission.POST_NOTIFICATIONS)) {
                    requestPermissions(new String[]{android.Manifest.permission.POST_NOTIFICATIONS}, 52);
                } else {
                    requestAudio();
                }
            } else if (id.equals(session) && "stop".equals(kind)) {
                end("共有を終了しました。");
            }
        } catch (JSONException e) { end("接続要求が不正です。"); }
    }

    @Override public void onRequestPermissionsResult(int request, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(request, permissions, results);
        if (request != 52 && request != 53) return;
        // 権限ダイアログの表示中に相手が切断することがある。
        if (pending == null) {
            asking = false;
            return;
        }
        if (request == 52) requestAudio();
        else requestScreen();
    }

    private void requestAudio() {
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) != android.content.pm.PackageManager.PERMISSION_GRANTED) {
            requestPermissions(new String[]{android.Manifest.permission.RECORD_AUDIO}, 53);
        } else {
            requestScreen();
        }
    }

    private void requestScreen() {
        MediaProjectionManager manager = getSystemService(MediaProjectionManager.class);
        Intent consent = android.os.Build.VERSION.SDK_INT >= 34
            ? manager.createScreenCaptureIntent(android.media.projection.MediaProjectionConfig.createConfigForDefaultDisplay())
            : manager.createScreenCaptureIntent();
        startActivityForResult(consent, 51);
    }

    @Override protected void onActivityResult(int request,int code,Intent data) {
        super.onActivityResult(request,code,data);
        if (request == LogExport.REQUEST) {
            if (logs != null) logs.finish(code, data);
            return;
        }
        if (request!=51) return;
        asking = false;
        if (pending == null) return;
        if (code!=RESULT_OK || data==null) { end("画面共有をキャンセルしました。"); return; }
        Share.onReady = () -> {
            if (pending==null) return;
            bridge.receive(pending);
            pending = null;
        };
        Share.onEnd = () -> end("画面共有を終了しました。");
        startForegroundService(new Intent(this,Share.class).setAction("share").putExtra("permission",data));
    }

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        SharedPreferences prefs = getSharedPreferences("sandwich", MODE_PRIVATE);
        String url = prefs.getString("endpoint", "");
        if (url.isEmpty()) {
            try { url = asset("endpoint"); }
            catch (Exception unavailable) {
                TextView error = new TextView(this);
                error.setText("配布ファイルの設定を読み込めません。");
                setContentView(error);
                return;
            }
        }
        if (!url.isEmpty()) {
            open(prefs, url);
            return;
        }
        LinearLayout panel = new LinearLayout(this);
        panel.setOrientation(LinearLayout.VERTICAL);
        EditText field = new EditText(this);
        field.setHint("信頼する仲介先のURL（https://…）");
        Button save = new Button(this);
        save.setText("接続先を設定");
        save.setOnClickListener(v -> {
            String value = address(field.getText().toString());
            if (value.isEmpty()) {
                field.setError("HTTPSのホスト名を指定してください。");
                return;
            }
            open(prefs, value);
        });
        panel.addView(field);
        panel.addView(save);
        Button licenses = new Button(this);
        licenses.setText("ライセンス");
        licenses.setOnClickListener(v -> {
            String text;
            try { text = asset("THIRD_PARTY_NOTICES.txt"); }
            catch (Exception e) { text = "ライセンスを読み込めません。"; }
            new android.app.AlertDialog.Builder(this)
                .setTitle("ライセンス")
                .setMessage(text)
                .setPositiveButton("閉じる", null)
                .show();
        });
        panel.addView(licenses);
        setContentView(panel);
    }

    private String asset(String name) throws Exception {
        try (InputStream in = getAssets().open(name);
             ByteArrayOutputStream out = new ByteArrayOutputStream()) {
            byte[] buf = new byte[8192];
            int size;
            while ((size = in.read(buf)) != -1) out.write(buf, 0, size);
            return out.toString("UTF-8");
        }
    }

    private void open(SharedPreferences prefs, String url) {
        try {
            if (!WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER))
                throw new IllegalStateException();
            endpoint = url;
            view = new WebView(this);
            view.getSettings().setJavaScriptEnabled(true);
            view.getSettings().setDomStorageEnabled(true);
            view.getSettings().setAllowFileAccess(false);
            view.getSettings().setAllowContentAccess(false);
            String origin = "https://appassets.androidplatform.net";
            String html = asset("screen.html").replace("<style>", "<style>" + asset("screen.css"));
            String script = "(()=>{" + asset("screen.js") + ";sandwichUI.local()})()";
            byte[] seed = DeviceKey.load(prefs, url, getFilesDir().getAbsolutePath());
            try { bridge = new WailsBridge(view,url,getFilesDir().getAbsolutePath(),seed); }
            finally { Arrays.fill(seed,(byte)0); }
            if (android.os.Build.VERSION.SDK_INT >= 31 &&
                    checkSelfPermission(android.Manifest.permission.UPDATE_PACKAGES_WITHOUT_USER_ACTION)
                        == android.content.pm.PackageManager.PERMISSION_GRANTED &&
                    getPackageManager().canRequestPackageInstalls()) {
                updates = new Updates(this, bridge);
            }
            logs = new LogExport(this, bridge);
            WebViewCompat.addWebMessageListener(view,"sandwichAndroid",Collections.singleton(origin),
                (web, message, source, main, reply) -> {
                    if (!main || !origin.equals(source.toString()) || !WailsBridge.PAGE.equals(web.getUrl())) return;
                    String body = message.getData();
                    receive(body);
                });
            view.setWebViewClient(new WebViewClient() {
                @Override public boolean shouldOverrideUrlLoading(WebView web, android.webkit.WebResourceRequest request) { return true; }
                @Override public void onPageStarted(WebView web,String target,android.graphics.Bitmap icon) {
                    if (session != null) end("画面を移動したため終了しました。");
                }
                @Override public void onPageFinished(WebView web, String target) {
                    if (!WailsBridge.PAGE.equals(target) || !target.equals(web.getUrl())) return;
                    bridge.ready();
                    web.evaluateJavascript(script, null);
                }
            });
            prefs.edit().putString("endpoint",url).apply();
            setContentView(view);
            // 履歴URLもローカル画面と一致させ、表示URLが about:blank になることを防ぐ。
            view.loadDataWithBaseURL(WailsBridge.PAGE, html, "text/html", "UTF-8", WailsBridge.PAGE);
        } catch (Exception e) {
            TextView error = new TextView(this);
            error.setText("Android System WebView と端末鍵を確認してください。");
            setContentView(error);
        }
    }
    @Override protected void onDestroy() {
        if (updates != null) updates.close();
        if (bridge != null) {
            end("終了しました。");
            bridge.close();
        }
        if (view != null) view.destroy();
        super.onDestroy();
    }
}
