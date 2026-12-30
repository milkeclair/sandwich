package com.wails.app;

import android.hardware.display.VirtualDisplay;
import android.media.MediaCodec;
import android.media.MediaCodecInfo;
import android.media.MediaCodecList;
import android.media.MediaFormat;
import android.os.Bundle;
import android.os.Handler;
import android.view.Surface;
import java.io.IOException;
import java.nio.ByteBuffer;

final class Hardware {
    private static native void offer();
    private static native void settings(ByteBuffer plan);
    private static native void packet(int revision, ByteBuffer data, boolean key);
    private static final String TYPE = MediaFormat.MIMETYPE_VIDEO_AV1;
    private final ByteBuffer config = ByteBuffer.allocateDirect(24).order(java.nio.ByteOrder.nativeOrder());
    private final int[] plan = new int[6];

    private void readPlan() {
        settings(config);
        for (int i = 0; i < plan.length; i++) plan[i] = config.getInt(i * 4);
    }
    private final String name;
    private final MediaCodec.BufferInfo info = new MediaCodec.BufferInfo();
    private MediaCodec codec;
    private Surface input;
    private int revision, bitrate;
    private boolean closed;

    private Hardware(String name) { this.name = name; }

    static Hardware probe(int width, int height) {
        try {
            for (MediaCodecInfo info : new MediaCodecList(MediaCodecList.REGULAR_CODECS).getCodecInfos()) {
                if (!info.isEncoder() || !info.isHardwareAccelerated() || info.isSoftwareOnly()) continue;
                if (!java.util.Arrays.asList(info.getSupportedTypes()).contains(TYPE)) continue;
                Hardware encoder = new Hardware(info.getName());
                try {
                    MediaCodecInfo.CodecCapabilities caps = info.getCapabilitiesForType(TYPE);
                    if (!caps.getVideoCapabilities().areSizeAndRateSupported(width, height, 60)) continue;
                    encoder.open(width, height, 30, 4000000);
                    offer();
                    return encoder;
                } catch (IOException | RuntimeException unavailable) { encoder.close(); }
            }
        } catch (RuntimeException unavailable) { return null; }
        return null;
    }

    boolean selected() {
        readPlan();
        revision = plan[4];
        return revision != 0;
    }

    Surface surface() { return input; }

    private void open(int width, int height, int fps, int bps) throws IOException {
        MediaFormat format = MediaFormat.createVideoFormat(TYPE, width, height);
        format.setInteger(MediaFormat.KEY_COLOR_FORMAT, MediaCodecInfo.CodecCapabilities.COLOR_FormatSurface);
        format.setInteger(MediaFormat.KEY_PROFILE, MediaCodecInfo.CodecProfileLevel.AV1ProfileMain8);
        format.setInteger(MediaFormat.KEY_BIT_RATE, bps);
        format.setInteger(MediaFormat.KEY_FRAME_RATE, fps);
        format.setFloat(MediaFormat.KEY_MAX_FPS_TO_ENCODER, fps);
        format.setLong(MediaFormat.KEY_REPEAT_PREVIOUS_FRAME_AFTER, 250000L);
        format.setInteger(MediaFormat.KEY_I_FRAME_INTERVAL, 2);
        format.setInteger(MediaFormat.KEY_MAX_B_FRAMES, 0);
        // RTP受信側が途中からでも復号できるように同期画像にヘッダーを付ける。
        format.setInteger(MediaFormat.KEY_PREPEND_HEADER_TO_SYNC_FRAMES, 1);
        codec = MediaCodec.createByCodecName(name);
        codec.configure(format, null, null, MediaCodec.CONFIGURE_FLAG_ENCODE);
        input = codec.createInputSurface();
        codec.start();
        bitrate = bps;
    }

    private void release() {
        if (input != null) input.release();
        input = null;
        if (codec != null) codec.release();
        codec = null;
    }

    synchronized void close() {
        closed = true;
        release();
    }

    synchronized void pump(VirtualDisplay display, int density, Handler worker, Runnable failure) {
        if (closed) return;
        try {
            readPlan();
            if (plan[4] == 0) { failure.run(); return; }
            if (revision != plan[4]) {
                display.setSurface(null);
                release();
                open(plan[0], plan[1], plan[2], plan[3]);
                display.resize(plan[0], plan[1], density);
                display.setSurface(input);
                revision = plan[4];
            }
            if (plan[3] != bitrate || plan[5] != 0) apply();
            for (int count = 0; count < 4 && drain(); count++) {}
            worker.postDelayed(() -> pump(display, density, worker, failure), 5);
        } catch (IOException | RuntimeException error) { failure.run(); }
    }

    private void apply() {
        Bundle changes = new Bundle();
        if (plan[3] != bitrate) {
            bitrate = plan[3];
            changes.putInt(MediaCodec.PARAMETER_KEY_VIDEO_BITRATE, bitrate);
        }
        if (plan[5] != 0) changes.putInt(MediaCodec.PARAMETER_KEY_REQUEST_SYNC_FRAME, 0);
        codec.setParameters(changes);
    }

    private boolean drain() {
        int index = codec.dequeueOutputBuffer(info, 0);
        if (index < 0) return index == MediaCodec.INFO_OUTPUT_FORMAT_CHANGED;
        try {
            if ((info.flags & (MediaCodec.BUFFER_FLAG_END_OF_STREAM | MediaCodec.BUFFER_FLAG_PARTIAL_FRAME)) != 0)
                throw new IllegalStateException();
            if (info.size > 0 && (info.flags & MediaCodec.BUFFER_FLAG_CODEC_CONFIG) == 0) {
                ByteBuffer data = codec.getOutputBuffer(index);
                data.position(info.offset).limit(info.offset + info.size);
                packet(revision, data.slice(), (info.flags & MediaCodec.BUFFER_FLAG_KEY_FRAME) != 0);
            }
        } finally { codec.releaseOutputBuffer(index, false); }
        return true;
    }
}
