package com.wails.app;

import android.media.AudioAttributes;
import android.media.AudioFormat;
import android.media.AudioPlaybackCaptureConfiguration;
import android.media.AudioRecord;
import android.media.projection.MediaProjection;
import java.nio.ByteBuffer;

final class Playback implements Runnable {
    private final MediaProjection projection;
    private volatile boolean stopped;
    private static native void publish(ByteBuffer samples);

    Playback(MediaProjection projection) { this.projection = projection; }

    void stop() { stopped = true; }

    @Override public void run() {
        AudioRecord record = null;
        try {
            AudioPlaybackCaptureConfiguration source = new AudioPlaybackCaptureConfiguration.Builder(projection)
                .addMatchingUsage(AudioAttributes.USAGE_MEDIA)
                .addMatchingUsage(AudioAttributes.USAGE_GAME)
                .addMatchingUsage(AudioAttributes.USAGE_UNKNOWN).build();
            AudioFormat format = new AudioFormat.Builder().setSampleRate(48000)
                .setChannelMask(AudioFormat.CHANNEL_IN_MONO).setEncoding(AudioFormat.ENCODING_PCM_16BIT).build();
            int min = AudioRecord.getMinBufferSize(48000,AudioFormat.CHANNEL_IN_MONO,AudioFormat.ENCODING_PCM_16BIT);
            record = new AudioRecord.Builder().setAudioPlaybackCaptureConfig(source).setAudioFormat(format)
                .setBufferSizeInBytes(Math.max(4800,min)).build();
            record.startRecording();
            ByteBuffer samples = ByteBuffer.allocateDirect(960);
            while (!stopped) {
                int n = record.read(samples,960,AudioRecord.READ_BLOCKING);
                if (n != 960 || stopped) break;
                publish(samples);
            }
        } catch (RuntimeException unavailable) {
            // 再生音を取得できない端末でも画面操作は継続する。
        } finally {
            if (record != null) record.release();
        }
    }
}
