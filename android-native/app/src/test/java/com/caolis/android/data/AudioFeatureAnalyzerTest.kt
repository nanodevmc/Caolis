package com.caolis.android.data

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNotEquals
import org.junit.Assert.assertNotNull
import org.junit.Test
import kotlin.math.PI
import kotlin.math.sin

class AudioFeatureAnalyzerTest {
    @Test fun builds128LogFrequencyFeaturesFromAudioSamples() {
        val rate = 48_000
        val tone = FloatArray(rate / 2) { index -> sin(2.0 * PI * 440.0 * index / rate).toFloat() }
        val features = AudioFeatureAnalyzer.extractLogBands(tone, rate)
        assertNotNull(features)
        assertEquals(128, features!!.size)
        assertEquals(1f, features.maxOrNull()!!, 0.0001f)
    }

    @Test fun differentTonesProduceDifferentFeatureProfiles() {
        val rate = 48_000
        fun tone(frequency: Double) = FloatArray(rate / 4) { index -> sin(2.0 * PI * frequency * index / rate).toFloat() }
        val low = AudioFeatureAnalyzer.extractLogBands(tone(220.0), rate)!!
        val high = AudioFeatureAnalyzer.extractLogBands(tone(8_000.0), rate)!!
        assertNotEquals(low.toList(), high.toList())
    }
}
