package com.wails.app;

import android.app.Activity;
import android.content.SharedPreferences;
import android.net.Uri;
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

    @Override protected void onCreate(Bundle state) {
        super.onCreate(state);
        SharedPreferences prefs = getSharedPreferences("sandwich", MODE_PRIVATE);
        String url = prefs.getString("endpoint", "");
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
            String value = field.getText().toString().trim().toLowerCase(Locale.ROOT);
            if (!value.matches("https://[a-z0-9][a-z0-9.-]*[a-z0-9]/?")) {
                field.setError("HTTPSのホスト名を指定してください。");
                return;
            }
            open(prefs, value.endsWith("/") ? value : value + "/");
        });
        panel.addView(field);
        panel.addView(save);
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
            String origin = url.substring(0,url.length()-1);
            String html = asset("screen.html").replace("<style>", "<style>" + asset("screen.css"));
            String script = "(()=>{if(location.href!==" + JSONObject.quote(url)
                + "||window!==top)return;" + asset("screen.js") + ";sandwichUI.mount("
                + JSONObject.quote(url) + "," + JSONObject.quote(html) + ")})()";
            byte[] seed = DeviceKey.load(prefs, url);
            try { bridge = new WailsBridge(view,url,getFilesDir().getAbsolutePath(),seed); }
            finally { Arrays.fill(seed,(byte)0); }
            WebViewCompat.addWebMessageListener(view,"sandwichAndroid",Collections.singleton(origin),
                (web, message, source, main, reply) -> {
                    if (!main || !origin.equals(source.toString()) || !url.equals(web.getUrl())) return;
                    String body = message.getData();
                    if ("sandwich:minimise".equals(body)) moveTaskToBack(true);
                    else bridge.receive(body);
                });
            view.setWebViewClient(new WebViewClient() {
                @Override public void onPageFinished(WebView web, String target) {
                    if (!url.equals(target) || !target.equals(web.getUrl())) return;
                    bridge.ready();
                    web.evaluateJavascript(script, null);
                }
            });
            prefs.edit().putString("endpoint",url).apply();
            setContentView(view);
            view.loadUrl(endpoint);
        } catch (Exception e) {
            TextView error = new TextView(this);
            error.setText("Android System WebView と端末鍵を確認してください。");
            setContentView(error);
        }
    }
    @Override protected void onDestroy() {
        if (bridge != null) bridge.close();
        if (view != null) view.destroy();
        super.onDestroy();
    }
}
