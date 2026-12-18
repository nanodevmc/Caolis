package com.caolis.android.playback

import androidx.media3.common.C
import androidx.media3.common.audio.AudioProcessor
import androidx.media3.common.audio.BaseAudioProcessor
import androidx.media3.common.util.UnstableApi
import java.nio.ByteBuffer
import java.nio.ByteOrder

internal object FadeEnvelope {
    const val DURATION_MS = 1_500L

    fun gain(positionMs: Long, durationMs: Long): Float {
        val start = (positionMs.coerceAtLeast(0).toFloat() / DURATION_MS).coerceIn(0f, 1f)
        val end = if (durationMs > 0) ((durationMs - positionMs).coerceAtLeast(0).toFloat() / DURATION_MS).coerceIn(0f, 1f) else 1f
        return minOf(start, end)
    }
}

/** Applies a smoothly interpolated envelope and bounded loudness adjustment to PCM. */
@androidx.annotation.OptIn(UnstableApi::class)
internal class FadeAudioProcessor : BaseAudioProcessor() {
    @Volatile var targetGain = 0f
    @Volatile var normalize = true
    private var currentGain = 0f
    private var normalizer: VolumeNormalizer? = null

    override fun onConfigure(inputAudioFormat: AudioProcessor.AudioFormat): AudioProcessor.AudioFormat =
        if (inputAudioFormat.encoding == C.ENCODING_PCM_16BIT || inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT)
            inputAudioFormat else AudioProcessor.AudioFormat.NOT_SET

    override fun queueInput(inputBuffer: ByteBuffer) {
        if (!inputBuffer.hasRemaining()) return
        val output = replaceOutputBuffer(inputBuffer.remaining()).order(ByteOrder.nativeOrder())
        val input = inputBuffer.order(ByteOrder.nativeOrder())
        val channels = inputAudioFormat.channelCount.coerceAtLeast(1)
        val floating = inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT
        val sampleBytes = if (floating) 4 else 2
        val frames = input.remaining() / (sampleBytes * channels)
        val target = targetGain.coerceIn(0f, 1f)
        if (!normalize && currentGain == 1f && target == 1f) {
            output.put(input)
        } else if (frames > 0) {
            val normal = if (normalize) normalizer ?: VolumeNormalizer(inputAudioFormat.sampleRate).also { normalizer = it } else null
            val step = (target - currentGain) / frames
            repeat(frames) {
                currentGain += step
                var adjustment = 1f
                if (normal != null) {
                    var energy = 0.0
                    var peak = 0.0
                    repeat(channels) { channel ->
                        val at = input.position() + channel * sampleBytes
                        val value = if (floating) input.getFloat(at).toDouble() else input.getShort(at).toDouble() / 32768
                        energy += value * value
                        peak = maxOf(peak, kotlin.math.abs(value))
                    }
                    adjustment = normal.gain(energy / channels, peak)
                }
                repeat(channels) {
                    if (floating) output.putFloat(input.float * currentGain * adjustment)
                    else output.putShort((input.short * currentGain * adjustment).toInt().coerceIn(-32768, 32767).toShort())
                }
            }
            currentGain = target
            output.put(input)
        } else output.put(input)
        output.flip()
    }

    @Suppress("OVERRIDE_DEPRECATION")
    override fun onFlush() {
        normalizer = null
    }
}
