package com.wails.app;

import android.app.*;
import android.content.Intent;
import android.media.Image;
import android.media.ImageReader;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.graphics.PixelFormat;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.*;
import android.util.DisplayMetrics;
import android.view.WindowManager;
import java.nio.ByteBuffer;

public final class Share extends Service {
    private static native boolean prepare(int w, int h, boolean keyboard);
    private static native boolean started();
    private static native int size();
    private static native boolean frame(ByteBuffer data, int stride, int width, int height);
    private static native String poll(boolean busy);
    private static native void halt();
    private static Share current;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final HandlerThread worker = new HandlerThread("capture");
    private MediaProjection projection;
    private Playback playback;
    private Hardware hardware;
    private ImageReader reader;
    private int density;
    private VirtualDisplay display;
    private volatile boolean running;
    private int width, height, rotation;
    static Runnable onReady, onEnd;
    static String session;

    static void stop() {
        if (current != null) current.finish();
    }
    private synchronized void finish() {
        if (!running) return;
        running = false;
        if (playback != null) playback.stop();
        halt();
        Gestures.release();
        main.removeCallbacksAndMessages(null);
        if (hardware != null) hardware.close();
        if (display != null) display.release();
        if (projection != null) projection.stop();
        if (reader != null) reader.close();
        worker.quitSafely();
        current = null;
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf();
        if (onEnd != null) onEnd.run();
    }
    @Override public IBinder onBind(Intent intent) { return null; }
    @Override public void onDestroy() { finish(); super.onDestroy(); }
    @Override public int onStartCommand(Intent intent,int flags,int id) {
        if (intent == null || !"share".equals(intent.getAction()) || current != null || onReady == null) {
            stop();
            stopSelf();
            return START_NOT_STICKY;
        }
        if (session == null || !session.equals(intent.getStringExtra("session"))) {
            stopSelf(id);
            return START_NOT_STICKY;
        }
        running = true;
        current = this;
        try {
            NotificationManager manager = getSystemService(NotificationManager.class);
            manager.createNotificationChannel(new NotificationChannel("sharing","画面共有",NotificationManager.IMPORTANCE_DEFAULT));
            PendingIntent end = PendingIntent.getService(this,0,new Intent(this,Share.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
            startForeground(1,new Notification.Builder(this,"sharing").setContentTitle(checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) == android.content.pm.PackageManager.PERMISSION_GRANTED
                    ? "sandwich 画面と再生音を共有中" : "sandwich 画面共有中")
                .setSmallIcon(android.R.drawable.ic_menu_view).setOngoing(true)
                .addAction(new Notification.Action.Builder(null,"共有停止",end).build()).build());
            Intent result = intent.getParcelableExtra("permission");
            projection = getSystemService(MediaProjectionManager.class)
                .getMediaProjection(Activity.RESULT_OK,result);
            DisplayMetrics metrics = new DisplayMetrics();
            android.view.Display screen = getSystemService(WindowManager.class).getDefaultDisplay();
            screen.getRealMetrics(metrics);
            width = metrics.widthPixels;
            height = metrics.heightPixels;
            rotation = screen.getRotation();
            projection.registerCallback(new MediaProjection.Callback() {
                @Override public void onStop() { finish(); }
                @Override public void onCapturedContentResize(int w,int h) {
                    if (w != width || h != height) finish();
                }
            },main);
            density = metrics.densityDpi;
            if (!prepare(width, height, Gestures.keyboard()) || onReady == null) { finish(); return START_NOT_STICKY; }
            hardware = Hardware.probe(width, height);
            onReady.run();
            tick();
        } catch (Exception e) { finish(); }
        return START_NOT_STICKY;
    }

    private final Runnable heartbeat = this::tick;
    static void inputReady() {
        Share share = current;
        if (share == null || !share.running) return;
        share.main.removeCallbacks(share.heartbeat);
        share.main.post(share.heartbeat);
    }

    private void tick() {
        if (!running) return;
        if (!Gestures.enabled() || getSystemService(KeyguardManager.class).isKeyguardLocked()
            || !getSystemService(PowerManager.class).isInteractive()
            || rotation != getSystemService(WindowManager.class).getDefaultDisplay().getRotation()) {
            finish();
            return;
        }
        if (started() && display == null) {
            try { startVideo(); }
            catch (RuntimeException error) { finish(); return; }
        }
        if (reader != null) {
            int target = size();
            if (target == 0) { finish(); return; }
            try { resize(target >>> 16, target & 0xffff); }
            catch (RuntimeException error) { finish(); return; }
        }
        String event = poll(Gestures.busy());
        if (!event.isEmpty() && !Gestures.dispatch(event,width,height)) { finish(); return; }
        main.postDelayed(heartbeat, Gestures.busy() ? 32 : 8);
    }

    private synchronized void startVideo() {
        if (!running) return;
        if (checkSelfPermission(android.Manifest.permission.RECORD_AUDIO) == android.content.pm.PackageManager.PERMISSION_GRANTED) {
            playback = new Playback(projection);
            new Thread(playback,"playback").start();
        }
        worker.start();
        if (hardware != null && hardware.selected()) {
            display = projection.createVirtualDisplay("sandwich", width, height, density,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, hardware.surface(), null, main);
            if (display == null) throw new IllegalStateException();
            Handler handler = new Handler(worker.getLooper());
            handler.post(() -> hardware.pump(display, density, handler, () -> main.post(this::finish)));
            return;
        }
        if (hardware != null) hardware.close();
        reader = ImageReader.newInstance(width, height, PixelFormat.RGBA_8888, 3);
        reader.setOnImageAvailableListener(this::publish, new Handler(worker.getLooper()));
        display = projection.createVirtualDisplay("sandwich", width, height, density,
            DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, reader.getSurface(), null, main);
        if (display == null) throw new IllegalStateException();
    }

    private synchronized void resize(int w, int h) {
        if (reader.getWidth() == w && reader.getHeight() == h) return;
        ImageReader next = ImageReader.newInstance(w, h, PixelFormat.RGBA_8888, 3);
        ImageReader old = reader;
        try {
            next.setOnImageAvailableListener(this::publish, new Handler(worker.getLooper()));
            display.setSurface(null);
            display.resize(w, h, density);
            display.setSurface(next.getSurface());
            reader = next;
        } finally {
            if (reader == next) old.close();
            else next.close();
        }
    }

    private synchronized void publish(ImageReader source) {
        if (!running || reader != source) return;
        try (Image image = source.acquireLatestImage()) {
            if (image == null) return;
            Image.Plane plane = image.getPlanes()[0];
            if (image.getWidth() != source.getWidth() || image.getHeight() != source.getHeight() ||
                plane.getPixelStride() != 4 || !frame(plane.getBuffer().slice(), plane.getRowStride(), image.getWidth(), image.getHeight())) {
                main.post(this::finish);
            }
        } catch (RuntimeException error) { main.post(this::finish); }
    }
}
