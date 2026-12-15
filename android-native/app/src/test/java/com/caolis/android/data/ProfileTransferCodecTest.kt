package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class ProfileTransferCodecTest {
    @Test
    fun encodesAndDecodesProfileWithAcousticFeatures() {
        val profile = ProfileTransfer(
            profileName = "Night drive",
            preferredArtists = setOf("Artist A", "Artist B"),
            preferredGenres = setOf("ambient"),
            artistPlays = mapOf("artist a" to 12),
            genrePlays = mapOf("ambient" to 4),
            languagePlays = mapOf("en" to 9, "ru" to 2),
            audioFeatures = List(AudioFeatureAnalyzer.FEATURE_COUNT) { it / 128f },
        )

        val encoded = ProfileTransferCodec.encode(profile)
        val decoded = ProfileTransferCodec.decode(encoded)

        assertEquals(profile, decoded)
    }

    @Test
    fun rejectsInvalidAndUnknownProfilePayloads() {
        assertNull(ProfileTransferCodec.decode("not a Caolis QR"))
        assertNull(ProfileTransferCodec.decode("caolis-profile:v1:bm90LWpzb24"))
        assertNull(ProfileTransferCodec.decode("caolis-profile:v2:bm90LWpzb24"))
    }

    @Test
    fun encryptedQrRequiresTheOneTimeCode() {
        val profile = ProfileTransfer("Encrypted", setOf("Artist"), setOf("ambient"), emptyMap(), emptyMap(), emptyMap(), emptyList())
        val qr = ProfileTransferCodec.encryptPayload(ProfileTransferCodec.encode(profile))

        assertEquals(profile, ProfileTransferCodec.decode(qr.payload, qr.code))
        assertNull(ProfileTransferCodec.decode(qr.payload, "000000".takeUnless { it == qr.code } ?: "111111"))
    }
}
