package com.wails.app;

import android.Manifest;
import android.app.Activity;
import android.app.AlertDialog;
import android.app.StatusBarManager;
import android.content.ComponentName;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.graphics.drawable.Icon;
import android.os.Build;
import android.provider.Settings;
import android.widget.Toast;
import java.util.ArrayList;

final class SharingSetup {
    static final int PREPARE = 54;
    static final int REQUEST = 52;

    static boolean ask(Activity activity, int request) {
        ArrayList<String> missing = new ArrayList<>();
        if (Build.VERSION.SDK_INT >= 33) add(activity, missing, Manifest.permission.POST_NOTIFICATIONS);
        add(activity, missing, Manifest.permission.RECORD_AUDIO);
        if (missing.isEmpty()) return false;
        activity.requestPermissions(missing.toArray(new String[0]), request);
        return true;
    }

    private static void add(Activity activity, ArrayList<String> missing, String permission) {
        if (activity.checkSelfPermission(permission) != PackageManager.PERMISSION_GRANTED) missing.add(permission);
    }

    static AlertDialog show(Activity activity, Runnable preparing) {
        return new AlertDialog.Builder(activity)
            .setTitle("共有の準備")
            .setItems(new String[]{"クイック設定に追加", "通知と再生音の許可", "ユーザー補助の設定"}, (dialog, index) -> {
                if (index == 0) tile(activity);
                if (index == 1) {
                    if (ask(activity, PREPARE)) preparing.run();
                    else message(activity, "許可済みです。");
                }
                if (index == 2) activity.startActivity(new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS));
            })
            .setNegativeButton("閉じる", null).show();
    }

    private static void tile(Activity activity) {
        if (Build.VERSION.SDK_INT < 33) {
            message(activity, "クイック設定の編集から sandwich を追加してください。");
            return;
        }
        activity.getSystemService(StatusBarManager.class).requestAddTileService(
            new ComponentName(activity, SharingTile.class), "sandwich",
            Icon.createWithResource(activity, android.R.drawable.ic_menu_view),
            activity.getMainExecutor(), result -> {
                if (result == StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ALREADY_ADDED)
                    message(activity, "追加済みです。");
                else if (result != StatusBarManager.TILE_ADD_REQUEST_RESULT_TILE_ADDED)
                    message(activity, "クイック設定の編集からも追加できます。");
            });
    }

    private static void message(Activity activity, String text) {
        Toast.makeText(activity, text, Toast.LENGTH_LONG).show();
    }
}
