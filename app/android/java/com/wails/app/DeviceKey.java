package com.wails.app;

import android.content.SharedPreferences;
import android.security.keystore.KeyGenParameterSpec;
import android.security.keystore.KeyProperties;
import android.util.Base64;
import java.security.KeyStore;
import java.security.SecureRandom;
import javax.crypto.Cipher;
import javax.crypto.KeyGenerator;
import javax.crypto.SecretKey;
import javax.crypto.spec.GCMParameterSpec;

final class DeviceKey {
    static byte[] load(SharedPreferences prefs, String url, String dir) throws Exception {
        String alias = "sandwich:" + url;
        KeyStore keys = KeyStore.getInstance("AndroidKeyStore");
        keys.load(null);
        SecretKey key = (SecretKey) keys.getKey(alias, null);
        Cipher cipher = Cipher.getInstance("AES/GCM/NoPadding");
        if (prefs.contains(alias)) {
            byte[] iv = Base64.decode(prefs.getString(alias + ":iv", ""), Base64.NO_WRAP);
            cipher.init(Cipher.DECRYPT_MODE, key, new GCMParameterSpec(128, iv));
            return cipher.doFinal(Base64.decode(prefs.getString(alias, ""), Base64.NO_WRAP));
        }
        if (prefs.contains(alias + ":iv") || !WailsBridge.canCreateKey(url, dir))
            throw new IllegalStateException("登録済みの端末鍵を読み込めません。");
        if (key == null) {
            KeyGenerator generator = KeyGenerator.getInstance("AES", "AndroidKeyStore");
            generator.init(new KeyGenParameterSpec.Builder(alias,
                KeyProperties.PURPOSE_ENCRYPT | KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE)
                .setUnlockedDeviceRequired(true).build());
            key = generator.generateKey();
        }
        byte[] seed = new byte[32];
        new SecureRandom().nextBytes(seed);
        cipher.init(Cipher.ENCRYPT_MODE, key);
        byte[] data = cipher.doFinal(seed);
        if (!prefs.edit().putString(alias, Base64.encodeToString(data, Base64.NO_WRAP))
            .putString(alias + ":iv", Base64.encodeToString(cipher.getIV(), Base64.NO_WRAP))
            .commit()) throw new IllegalStateException();
        return seed;
    }
}
