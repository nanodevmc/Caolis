package com.caolis.android.playback

import org.junit.Assert.assertTrue
import org.junit.Test

class VolumeNormalizerTest {
    @Test fun adjustsGraduallyAndLimitsPeaks() {
        val quiet = VolumeNormalizer(1000)
        var gain = 1f
        repeat(400) { gain = quiet.gain(.0004, .02) }
        assertTrue(gain in 1f..1.02f)
        repeat(10_000) { gain = quiet.gain(.0004, .02) }
        assertTrue(gain in 1.9f..2.01f)
        assertTrue(quiet.gain(1.0, 1.0) <= .98f)
        val loud = VolumeNormalizer(1000)
        repeat(10_000) { gain = loud.gain(.64, .8) }
        assertTrue(gain in 0.25f..0.3f)
    }
}
