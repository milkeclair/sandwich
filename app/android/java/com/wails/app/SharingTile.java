package com.wails.app;

import android.app.PendingIntent;
import android.content.Intent;
import android.os.Build;
import android.provider.Settings;
import android.service.quicksettings.Tile;
import android.service.quicksettings.TileService;

public final class SharingTile extends TileService {
    private static SharingTile visible;

    @Override public void onStartListening() {
        visible = this;
        refresh();
    }

    @Override public void onStopListening() {
        if (visible == this) visible = null;
    }

    static void refresh() {
        if (visible == null) return;
        Tile tile = visible.getQsTile();
        if (tile == null) return;
        boolean enabled = Gestures.enabled();
        tile.setState(enabled ? Tile.STATE_ACTIVE : Tile.STATE_INACTIVE);
        tile.setSubtitle(enabled ? "ユーザー補助をオフ" : "ユーザー補助の設定");
        tile.updateTile();
    }

    @Override public void onClick() {
        if (Gestures.enabled()) {
            Gestures.disable();
        } else if (isLocked()) {
            unlockAndRun(this::settings);
        } else {
            settings();
        }
    }

    private void settings() {
        Intent intent = new Intent(Settings.ACTION_ACCESSIBILITY_SETTINGS)
            .addFlags(Intent.FLAG_ACTIVITY_NEW_TASK);
        if (Build.VERSION.SDK_INT >= 34) {
            startActivityAndCollapse(PendingIntent.getActivity(this, 0, intent, PendingIntent.FLAG_IMMUTABLE));
        } else {
            startActivityAndCollapse(intent);
        }
    }
}
