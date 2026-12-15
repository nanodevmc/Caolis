package com.caolis.android.data;

import static org.junit.Assert.assertTrue;

import org.junit.Test;

public class ProfileTransferCodecTest {
    @Test public void sharedGoCoreOwnsProfileNormalizationAndEncryption() throws Exception {
        var methods = Class.forName("com.caolis.core.Core", false, getClass().getClassLoader()).getMethods();
        assertTrue("Go core must normalize profile data", hasMethod(methods, "normalizeProfileJSON"));
        assertTrue("Go core must encrypt profile QR data", hasMethod(methods, "encryptProfileJSON"));
        assertTrue("Go core must decrypt profile QR data", hasMethod(methods, "decryptProfileQR"));
    }

    private static boolean hasMethod(java.lang.reflect.Method[] methods, String name) {
        for (var method : methods) if (method.getName().equals(name)) return true;
        return false;
    }
}
