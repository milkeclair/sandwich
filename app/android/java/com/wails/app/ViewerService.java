package com.wails.app;

import android.app.Notification;
import android.app.NotificationChannel;
import android.app.NotificationManager;
import android.app.PendingIntent;
import android.app.Service;
import android.content.Context;
import android.content.Intent;
import android.content.pm.ServiceInfo;
import android.os.Handler;
import android.os.IBinder;
import android.os.Looper;
import org.json.JSONObject;

public final class ViewerService extends Service {
    private static final String CHANNEL = "viewer";
    private static final String STOP = "stop";
    private static final int NOTICE = 2;
    private static WailsBridge bridge;
    private static String session;
    private String owner;
    private final Handler main = new Handler(Looper.getMainLooper());

    static boolean receive(Context context, WailsBridge client, String message) {
        String prefix = "sandwich:keep:";
        if (!message.startsWith(prefix)) return false;
        String id = message.substring(prefix.length());
        if (id.isEmpty()) {
            release(context, client);
            return true;
        }
        if (id.length() != 36 || !WailsBridge.viewing(id) || id.equals(session)) return true;
        NotificationManager manager = context.getSystemService(NotificationManager.class);
        if (!manager.areNotificationsEnabled()) return true;
        manager.createNotificationChannel(new NotificationChannel(CHANNEL, "遠隔接続", NotificationManager.IMPORTANCE_LOW));
        if (manager.getNotificationChannel(CHANNEL).getImportance() == NotificationManager.IMPORTANCE_NONE) return true;
        session = id;
        bridge = client;
        try {
            context.startForegroundService(new Intent(context, ViewerService.class).setAction(id));
        } catch (IllegalStateException | SecurityException unavailable) {
            release(context, client);
        }
        return true;
    }

    static void release(Context context, WailsBridge client) {
        if (bridge != client) return;
        bridge = null;
        session = null;
        context.stopService(new Intent(context, ViewerService.class));
    }

    @Override public IBinder onBind(Intent intent) { return null; }

    @Override public int onStartCommand(Intent intent, int flags, int startId) {
        if (bridge == null || session == null || intent == null) {
            stopSelf(startId);
            return START_NOT_STICKY;
        }
        if ((STOP + session).equals(intent.getAction())) {
            signal("stop");
            release(this, bridge);
        } else if (session.equals(intent.getAction())) {
            try {
                owner = session;
                startForeground(NOTICE, notification(), ServiceInfo.FOREGROUND_SERVICE_TYPE_CONNECTED_DEVICE);
                main.removeCallbacksAndMessages(null);
                pulse();
            } catch (SecurityException | IllegalStateException unavailable) {
                release(this, bridge);
            }
        }
        return START_NOT_STICKY;
    }

    private Notification notification() {
        PendingIntent stop = PendingIntent.getService(this, NOTICE,
            new Intent(this, ViewerService.class).setAction(STOP + session), PendingIntent.FLAG_IMMUTABLE);
        PendingIntent open = PendingIntent.getActivity(this, NOTICE,
            new Intent(this, MainActivity.class).addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP),
            PendingIntent.FLAG_IMMUTABLE);
        return new Notification.Builder(this, CHANNEL).setSmallIcon(android.R.drawable.ic_menu_view)
            .setOngoing(true).setContentIntent(open).setContentTitle("Sandwich · 接続中")
            .addAction(new Notification.Action.Builder(null, "切断", stop).build()).build();
    }

    private void signal(String action) {
        bridge.executeJavaScript("window.sandwichKeep?.(" + JSONObject.quote(session) + ",'" + action + "')");
    }

    private void pulse() {
        if (bridge == null || owner == null || !owner.equals(session) || !WailsBridge.viewing(session)) {
            stopSelf();
            return;
        }
        signal("pulse");
        main.postDelayed(this::pulse, 900);
    }

    @Override public void onDestroy() {
        main.removeCallbacksAndMessages(null);
        if (bridge != null && owner != null && owner.equals(session)) {
            signal("ended");
            bridge = null;
            session = null;
        }
        super.onDestroy();
    }
}
