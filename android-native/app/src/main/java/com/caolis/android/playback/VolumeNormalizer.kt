package com.caolis.android.playback

import kotlin.math.abs
import kotlin.math.exp
import kotlin.math.sqrt

/** Bounded streaming RMS adjustment. Keep constants aligned with internal/loudness. */
internal class VolumeNormalizer(rate: Int) {
    private val window = (rate.coerceAtLeast(1) * 2 / 5).coerceAtLeast(1)
    private val rise = 1 - exp(-1.0 / rate.coerceAtLeast(1))
    private val fall = 1 - exp(-1.0 / (rate.coerceAtLeast(1) * 0.2))
    private var frames = 0
    private var energy = 0.0
    private var gain = 1.0
    private var target = 1.0

    fun gain(energyPerFrame: Double, peak: Double): Float {
        energy += energyPerFrame
        if (++frames >= window) {
            val rms = sqrt(energy / frames)
            target = if (rms > 0.003) (0.1259 / rms).coerceIn(0.25, 2.0) else 1.0
            frames = 0
            energy = 0.0
        }
        gain += (target - gain) * if (target < gain) fall else rise
        return (if (peak > 0) minOf(gain, 0.98 / abs(peak)) else gain).toFloat()
    }
}
