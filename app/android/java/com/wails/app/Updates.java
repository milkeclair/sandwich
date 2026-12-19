package com.wails.app;

import android.app.Activity;
import android.app.PendingIntent;
import android.content.BroadcastReceiver;
import android.content.Context;
import android.content.Intent;
import android.content.pm.PackageInfo;
import android.content.pm.PackageInstaller;
import android.content.pm.PackageManager;
import java.io.File;
import java.io.FileInputStream;
import java.io.OutputStream;
import java.lang.ref.WeakReference;
import java.nio.file.Files;
import java.util.Arrays;

public final class Updates {
    private final Activity activity;
    private final WailsBridge bridge;
    private final PackageInstaller installer;
    private static WeakReference<Updates> current = new WeakReference<>(null);
    private int pending = -1;
    private boolean checking;
    private volatile boolean closed;

    Updates(Activity activity, WailsBridge bridge) {
        this.activity = activity;
        this.bridge = bridge;
        installer = activity.getPackageManager().getPackageInstaller();
        current = new WeakReference<>(this);
    }

    boolean receive(String message) {
        switch (message) {
            case "sandwich:ready":
                bridge.executeJavaScript("window.scheduleUpdate?.(false,false," + BuildConfig.UPDATE_ACCESS + ")");
                return true;
            case "sandwich:check":
                if (!checking && !closed) {
                    checking = true;
                    new Thread(this::download).start();
                }
                return true;
            case "sandwich:later":
                finish();
                return true;
            case "sandwich:apply":
                commit();
                return true;
            default:
                return false;
        }
    }

    private void download() {
        int id = -1;
        File dir = null;
        File apk = null;
        try {
            dir = Files.createTempDirectory(activity.getCacheDir().toPath(),"update").toFile();
            apk = new File(dir,"sandwich.apk");
            if (!WailsBridge.download(apk.getAbsolutePath()) || closed || !valid(apk)) return;
            id = stage(apk);
        } catch (Exception ignored) {
            // 更新の取得失敗で接続画面を閉じない。
        } finally {
            if (apk != null) apk.delete();
            if (dir != null) dir.delete();
            int staged = id;
            activity.runOnUiThread(() -> {
                pending = staged;
                if (closed || staged < 0) finish();
                else bridge.executeJavaScript("window.prepareUpdate?.()");
            });
        }
    }

    private boolean valid(File apk) throws Exception {
        PackageManager pm = activity.getPackageManager();
        PackageInfo old = pm.getPackageInfo(activity.getPackageName(),PackageManager.GET_SIGNING_CERTIFICATES);
        PackageInfo next = pm.getPackageArchiveInfo(apk.getAbsolutePath(),PackageManager.GET_SIGNING_CERTIFICATES);
        return next != null && old.packageName.equals(next.packageName)
            && next.getLongVersionCode() > old.getLongVersionCode()
            && Arrays.equals(old.signingInfo.getApkContentsSigners(),next.signingInfo.getApkContentsSigners());
    }

    private int stage(File apk) throws Exception {
        PackageInstaller.SessionParams params = new PackageInstaller.SessionParams(
            PackageInstaller.SessionParams.MODE_FULL_INSTALL);
        params.setAppPackageName(activity.getPackageName());
        params.setRequireUserAction(PackageInstaller.SessionParams.USER_ACTION_NOT_REQUIRED);
        int id = installer.createSession(params);
        try (PackageInstaller.Session session = installer.openSession(id);
             FileInputStream in = new FileInputStream(apk);
             OutputStream out = session.openWrite("base.apk",0,apk.length())) {
            byte[] buf = new byte[65536];
            int size;
            while ((size = in.read(buf)) != -1) out.write(buf,0,size);
            session.fsync(out);
        } catch (Exception failure) {
            installer.abandonSession(id);
            throw failure;
        }
        return id;
    }

    private void commit() {
        if (closed || pending < 0) return;
        Intent result = new Intent(activity,Result.class);
        PendingIntent reply = PendingIntent.getBroadcast(activity,pending,result,PendingIntent.FLAG_MUTABLE);
        try (PackageInstaller.Session session = installer.openSession(pending)) {
            session.commit(reply.getIntentSender());
        } catch (Exception failure) {
            finish();
        }
    }

    private void finish() {
        if (pending >= 0) abandon(installer,pending);
        pending = -1;
        checking = false;
        if (!closed) bridge.executeJavaScript("window.finishUpdate?.()");
    }

    void close() {
        closed = true;
        finish();
    }

    private static void abandon(PackageInstaller installer,int id) {
        try { installer.abandonSession(id); }
        catch (SecurityException ended) { /* 完了済みのセッション */ }
    }

    public static final class Result extends BroadcastReceiver {
        @Override public void onReceive(Context context, Intent intent) {
            int id = intent.getIntExtra(PackageInstaller.EXTRA_SESSION_ID,-1);
            if (id < 0) return;
            int status = intent.getIntExtra(PackageInstaller.EXTRA_STATUS,PackageInstaller.STATUS_FAILURE);
            if (status == PackageInstaller.STATUS_SUCCESS) return;
            Updates owner = current.get();
            if (owner != null && owner.pending == id) owner.finish();
            else if (status == PackageInstaller.STATUS_PENDING_USER_ACTION)
                abandon(context.getPackageManager().getPackageInstaller(),id);
        }
    }
}
