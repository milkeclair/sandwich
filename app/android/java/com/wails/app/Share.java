package com.wails.app;

import android.app.*;
import android.content.Intent;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaFormat;
import android.hardware.display.DisplayManager;
import android.hardware.display.VirtualDisplay;
import android.view.Surface;
import android.media.projection.MediaProjection;
import android.media.projection.MediaProjectionManager;
import android.os.*;
import android.util.DisplayMetrics;
import android.view.WindowManager;
import java.nio.ByteBuffer;

public final class Share extends Service {
    private static native boolean prepare(int w, int h);
    private static native boolean started();
    private static native boolean refresh();
    private static native int rate();
    private int fps;
    private static native boolean frame(byte[] data, long nanos);
    private static native String poll();
    private static native void halt();
    private static Share current;
    private final Handler main = new Handler(Looper.getMainLooper());
    private final HandlerThread worker = new HandlerThread("capture");
    private MediaProjection projection;
    private MediaCodec encoder;
    private Surface surface;
    private int density;
    private VirtualDisplay display;
    private volatile boolean running;
    private int width, height, rotation;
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
        if (encoder != null) encoder.release();
        if (surface != null) surface.release();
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
            density = metrics.densityDpi;
            if (!prepare(width, height) || onReady == null) { finish(); return START_NOT_STICKY; }
            onReady.run();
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
        int requested = rate();
        if (started()) {
            try {
                if (fps != requested) {
                    startVideo(requested);
                } else if (refresh()) {
                    Bundle params = new Bundle();
                    params.putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0);
                    encoder.setParameters(params);
                }
            } catch (Exception e) { finish(); return; }
        }
        String event = poll();
        if (!event.isEmpty() && !Gestures.dispatch(event,width,height)) { finish(); return; }
        main.postDelayed(this::tick,8);
    }

    private synchronized void startVideo(int requested) throws java.io.IOException {
        if (encoder == null) {
            worker.start();
        } else {
            display.setSurface(null);
            encoder.release();
            encoder = null;
            surface.release();
            surface = null;
        }
        fps = requested;
        MediaFormat format = MediaFormat.createVideoFormat(MediaFormat.MIMETYPE_VIDEO_VP8, width, height);
        format.setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
        format.setInteger(MediaFormat.KEY_BIT_RATE, 4000000);
        format.setInteger(MediaFormat.KEY_FRAME_RATE, fps);
        format.setFloat(MediaFormat.KEY_MAX_FPS_TO_ENCODER, (float)fps);
        format.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 1);
        format.setLong(MediaFormat.KEY_REPEAT_PREVIOUS_FRAME_AFTER, 200000L);
        encoder = MediaCodec.createEncoderByType(MediaFormat.MIMETYPE_VIDEO_VP8);
        encoder.setCallback(new MediaCodec.Callback() {
            @Override public void onInputBufferAvailable(MediaCodec codec, int index) {}
            @Override public void onOutputFormatChanged(MediaCodec codec, MediaFormat format) {}
            @Override public void onError(MediaCodec codec, MediaCodec.CodecException error) {
                main.post(() -> { if (codec == encoder) finish(); });
            }
            @Override public void onOutputBufferAvailable(MediaCodec codec, int index, MediaCodec.BufferInfo info) {
                publish(codec, index, info);
            }
        }, new Handler(worker.getLooper()));
        encoder.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
        surface = encoder.createInputSurface();
        encoder.start();
        // 同じ共有許可でVirtualDisplayを作り直せないため、出力先だけを交換する。
        if (display != null) {
            display.setSurface(surface);
            return;
        }
        display = projection.createVirtualDisplay("sandwich", width, height, density,
            DisplayManager.VIRTUAL_DISPLAY_FLAG_AUTO_MIRROR, surface, null, main);
        if (display == null) throw new IllegalStateException();
    }

    private synchronized void publish(MediaCodec codec, int index, MediaCodec.BufferInfo info) {
        if (!running || codec != encoder) return;
        try {
            if ((info.flags & MediaCodec.BUFFER_FLAG_END_OF_STREAM) != 0) {
                main.post(this::finish);
            } else if (info.size > 0 && (info.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) == 0) {
                ByteBuffer buffer = codec.getOutputBuffer(index);
                if (buffer == null || info.size > (1 << 24)) throw new IllegalStateException();
                byte[] data = new byte[info.size];
                buffer.get(data);
                // Surface入力の時刻は端末によって基準が異なるため、圧縮時間には使えない。
                if (!frame(data, -1)) main.post(this::finish);
            }
            codec.releaseOutputBuffer(index, false);
        } catch (RuntimeException error) { main.post(this::finish); }
    }
}
