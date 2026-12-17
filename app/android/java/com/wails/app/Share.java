package com.wails.app;

import android.app.*;
import android.content.Intent;
import android.graphics.Bitmap;
import android.graphics.PixelFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.media.Image;
import android.media.ImageReader;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.*;
import android.util.DisplayMetrics;
import android.view.WindowManager;
import java.io.ByteArrayOutputStream;

public final class Share extends Service {
    private static native boolean frame(int w,int h,byte[] data, long nanos);
    private static native String poll();
    private static native void halt();
    private static Share current;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final HandlerThread worker = new HandlerThread("capture");
    private MediaProjection projection;
    private ImageReader reader;
    private VirtualDisplay display;
    private volatile boolean running;
    private int width, height, rotation;
    private long last;
    private boolean ready;
    static Runnable onReady, onEnd;

    static void stop() {
        if (current != null) current.finish();
    }
    private synchronized void finish() {
        if (!running) return;
        running = false;
        halt();
        main.removeCallbacksAndMessages(null);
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
        running = true;
        current = this;
        try {
            NotificationManager manager = getSystemService(NotificationManager.class);
            manager.createNotificationChannel(new NotificationChannel("sharing","画面共有",NotificationManager.IMPORTANCE_DEFAULT));
            PendingIntent end = PendingIntent.getService(this,0,new Intent(this,Share.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
            startForeground(1,new Notification.Builder(this,"sharing").setContentTitle("sandwich 画面共有中")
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
            worker.start();
            reader = ImageReader.newInstance(width,height,PixelFormat.RGBA_8888,3);
            reader.setOnImageAvailableListener(this::capture,new Handler(worker.getLooper()));
            display = projection.createVirtualDisplay("sandwich",width,height,metrics.densityDpi,
                DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR,reader.getSurface(),null,main);
            tick();
        } catch (Exception e) { finish(); }
        return START_NOT_STICKY;
    }

    private void tick() {
        if (!running) return;
        if (!Gestures.enabled() || getSystemService(KeyguardManager.class).isKeyguardLocked()
            || !getSystemService(PowerManager.class).isInteractive()
            || rotation != getSystemService(WindowManager.class).getDefaultDisplay().getRotation()) {
            finish();
            return;
        }
        String event = poll();
        if (!event.isEmpty() && !Gestures.dispatch(event,width,height)) { finish(); return; }
        main.postDelayed(this::tick,32);
    }

    private void capture(ImageReader source) {
        try (Image image = source.acquireLatestImage()) {
            if (image == null || !running || SystemClock.elapsedRealtime()-last < 95) return;
            last = SystemClock.elapsedRealtime();
            Image.Plane plane = image.getPlanes()[0];
            if (plane.getPixelStride()!=4) { main.post(this::finish); return; }
            int stride = plane.getRowStride();
            java.nio.ByteBuffer pixels = plane.getBuffer();
            java.nio.ByteBuffer packed = java.nio.ByteBuffer.allocateDirect(width*height*4);
            for (int y=0;y<height;y++) {
                pixels.limit(y*stride+width*4);
                pixels.position(y*stride);
                packed.put(pixels);
            }
            packed.flip();
            Bitmap bitmap = Bitmap.createBitmap(width,height,Bitmap.Config.ARGB_8888);
            ByteArrayOutputStream bytes = new ByteArrayOutputStream();
            long elapsed;
            try {
                bitmap.copyPixelsFromBuffer(packed);
                long start = System.nanoTime();
                if (!bitmap.compress(Bitmap.CompressFormat.JPEG,72,bytes)) throw new IllegalStateException();
                elapsed = System.nanoTime() - start;
            } finally { bitmap.recycle(); }
            synchronized (this) {
                if (!running) return;
                if (!frame(width,height,bytes.toByteArray(),elapsed)) { main.post(this::finish); return; }
                if (!ready) {
                    ready = true;
                    main.post(() -> { if (running && onReady != null) onReady.run(); });
                }
            }
        } catch (Exception e) { main.post(this::finish); }
    }
}
