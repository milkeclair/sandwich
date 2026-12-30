package com.wails.app;

import android.app.Activity;
import android.content.SharedPreferences;
import android.content.Intent;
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
    private boolean fullscreen;
    private WailsBridge bridge;
    private MouseView view;
    private String endpoint;
    private Sharing sharing;
    private Updates updates;
    private LogExport logs;
    private TextSync textSync;

    private static String address(String raw) {
        String value = raw.trim().toLowerCase(Locale.ROOT);
        if (!value.matches("https://[a-z0-9][a-z0-9.-]*[a-z0-9]/?")) return "";
        return value.endsWith("/") ? value : value + "/";
    }

    private boolean changeEndpoint(String raw) {
        String next = address(raw);
        if (next.isEmpty() || sharing.busy()) return false;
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
        if (body == null || view.receive(body) || ViewerService.receive(this, bridge, body)) return;
        String clipboard = "sandwich:clipboard:";
        if (body.startsWith(clipboard)) {
            if (textSync != null) textSync.receive(body.substring(clipboard.length()));
            return;
        }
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
            android.net.Uri login = android.net.Uri.parse(address);
            String host = login.getHost();
            if ("https".equals(login.getScheme()) && login.getUserInfo() == null && host != null
                    && (address.startsWith(endpoint) || (host.endsWith(".cloudflareaccess.com") && login.getPort() == -1))
                    && "S256".equals(login.getQueryParameter("code_challenge_method"))) {
                Intent browser = new Intent(Intent.ACTION_VIEW, android.net.Uri.parse(address));
                try { startActivity(browser); }
                catch (android.content.ActivityNotFoundException unavailable) {
                    android.widget.Toast.makeText(this,"ブラウザを確認してください。",android.widget.Toast.LENGTH_LONG).show();
                }
            }
            return;
        }
        if ("sandwich:fullscreen".equals(body) || "sandwich:windowed".equals(body)) {
            fullscreen = "sandwich:fullscreen".equals(body) && !fullscreen;
            android.view.View decor = getWindow().getDecorView();
            decor.setSystemUiVisibility(fullscreen
                ? android.view.View.SYSTEM_UI_FLAG_FULLSCREEN | android.view.View.SYSTEM_UI_FLAG_HIDE_NAVIGATION
                    | android.view.View.SYSTEM_UI_FLAG_IMMERSIVE_STICKY
                : android.view.View.SYSTEM_UI_FLAG_VISIBLE);
            return;
        }
        if ("sandwich:minimise".equals(body)) { moveTaskToBack(true); return; }
        if ("sandwich:setup".equals(body)) sharing.setup();
        else if ("sandwich:finishRetry".equals(body)) sharing.finishRetry();
        else if (body.startsWith("sandwich:{")) sharing.receive(body);
        else bridge.receive(body);
    }

    // 回転でWebViewを読み直すと、接続中のGo側に二度目の初期化を要求してしまう。
    @Override public void onConfigurationChanged(android.content.res.Configuration config) {
        super.onConfigurationChanged(config);
        if (view != null) {
            view.requestLayout();
            view.postInvalidateOnAnimation();
        }
    }

    @Override public void onWindowFocusChanged(boolean active) {
        super.onWindowFocusChanged(active);
        if (textSync != null) textSync.focus(active);
    }

    @Override protected void onResume() {
        super.onResume();
        if (sharing != null) sharing.resumed(true);
    }

    @Override protected void onPause() {
        if (sharing != null) sharing.resumed(false);
        super.onPause();
    }

    @Override public void onRequestPermissionsResult(int request, String[] permissions, int[] results) {
        super.onRequestPermissionsResult(request, permissions, results);
        if (sharing != null) sharing.permissionResult(request);
    }

    @Override protected void onActivityResult(int request,int code,Intent data) {
        super.onActivityResult(request,code,data);
        if (request == LogExport.REQUEST) {
            if (logs != null) logs.finish(code, data);
        } else if (sharing != null) sharing.result(request,code,data);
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
        String failure = "Android System WebViewを初期化できません。";
        try {
            if (!WebViewFeature.isFeatureSupported(WebViewFeature.WEB_MESSAGE_LISTENER))
                throw new IllegalStateException();
            endpoint = url;
            view = new MouseView(this);
            view.getSettings().setJavaScriptEnabled(true);
            view.getSettings().setDomStorageEnabled(true);
            view.getSettings().setAllowFileAccess(false);
            view.getSettings().setAllowContentAccess(false);
            failure = "アプリの画面ファイルを読み込めません。";
            String origin = "https://appassets.androidplatform.net";
            String html = asset("screen.html").replace("<style>", "<style>" + asset("screen.css"));
            String script = "(()=>{" + asset("screen.js") + ";sandwichUI.local()})()";
            failure = "端末鍵を開けません。画面ロックを解除してから開き直してください。";
            byte[] seed = DeviceKey.load(prefs, url, getFilesDir().getAbsolutePath());
            failure = "接続処理を初期化できません。Sandwichを開き直してください。";
            try { bridge = new WailsBridge(view,url,getFilesDir().getAbsolutePath(),seed); }
            finally { Arrays.fill(seed,(byte)0); }
            failure = "操作画面を準備できません。";
            if (checkSelfPermission(android.Manifest.permission.UPDATE_PACKAGES_WITHOUT_USER_ACTION)
                        == android.content.pm.PackageManager.PERMISSION_GRANTED &&
                    getPackageManager().canRequestPackageInstalls()) {
                updates = new Updates(this, bridge);
            }
            sharing = new Sharing(this, bridge);
            sharing.resumed(hasWindowFocus());
            view.bind(bridge);
            logs = new LogExport(this, bridge);
            textSync = new TextSync(this, bridge);
            WebViewCompat.addWebMessageListener(view,"sandwichAndroid",Collections.singleton(origin),
                (web, message, source, main, reply) -> {
                    if (!main || !origin.equals(source.toString()) || !WailsBridge.PAGE.equals(web.getUrl())) return;
                    String body = message.getData();
                    receive(body);
                });
            view.setWebViewClient(new WebViewClient() {
                @Override public boolean shouldOverrideUrlLoading(WebView web, android.webkit.WebResourceRequest request) { return true; }
                @Override public void onPageStarted(WebView web,String target,android.graphics.Bitmap icon) {
                    if (sharing.busy()) sharing.end("画面を移動したため終了しました。");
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
            error.setText(failure);
            setContentView(error);
        }
    }
    @Override protected void onDestroy() {
        if (textSync != null) textSync.stop();
        if (updates != null) updates.close();
        if (bridge != null) {
            if (sharing != null) sharing.end("終了しました。");
            ViewerService.release(this, bridge);
            bridge.close();
        }
        if (view != null) { view.unbind(); view.destroy(); }
        super.onDestroy();
    }
}
