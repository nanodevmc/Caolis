package com.caolis.android

import org.json.JSONObject
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class AndroidReleaseAssetTest {
    @Test fun acceptsOnlyExpectedApkMetadata() {
        val metadata = JSONObject().put("name", "Caolis-Android.apk")
            .put("size", 1234L).put("sha256", "a".repeat(64))
        assertEquals(AndroidReleaseAsset("1.2.3", 1234L, "a".repeat(64)), AndroidReleaseAsset.from("1.2.3", metadata))
        assertNull(AndroidReleaseAsset.from("../1.2.3", metadata))
        assertNull(AndroidReleaseAsset.from("1.2.3", metadata.put("name", "other.apk")))
        metadata.put("name", "Caolis-Android.apk").put("sha256", "invalid")
        assertNull(AndroidReleaseAsset.from("1.2.3", metadata))
    }
}
