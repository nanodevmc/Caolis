package com.caolis.android.data

import android.content.Context
import android.media.AudioFormat
import android.media.MediaCodec
import android.media.MediaExtractor
import android.media.MediaFormat
import android.net.Uri
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.nio.ByteOrder
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.ln
import kotlin.math.max
import kotlin.math.min
import kotlin.math.sin

object AudioFeatureAnalyzer {
    const val FEATURE_COUNT = 128
    private const val FFT_SIZE = 2048
    private const val HOP_SIZE = 1024
    private const val MAX_SECONDS = 32

    suspend fun analyze(context: Context, mediaUri: String): List<Float>? = withContext(Dispatchers.IO) {
        val samples = decode(context, mediaUri) ?: return@withContext null
        extractLogBands(samples.first, samples.second)?.toList()
    }

    private fun decode(context: Context, mediaUri: String): Pair<FloatArray, Int>? {
        val extractor = MediaExtractor()
        var codec: MediaCodec? = null
        try {
            val uri = Uri.parse(mediaUri)
            if (uri.scheme == "content" || uri.scheme == "file" || uri.scheme == null) {
                extractor.setDataSource(context, uri, null)
            } else {
                extractor.setDataSource(mediaUri)
            }
            val trackIndex = (0 until extractor.trackCount).firstOrNull {
                extractor.getTrackFormat(it).getString(MediaFormat.KEY_MIME)?.startsWith("audio/") == true
            } ?: return null
            extractor.selectTrack(trackIndex)
            val format = extractor.getTrackFormat(trackIndex)
            val mime = format.getString(MediaFormat.KEY_MIME) ?: return null
            codec = MediaCodec.createDecoderByType(mime)
            codec.configure(format, null, null, 0)
            codec.start()

            val outputRate = if (format.containsKey(MediaFormat.KEY_SAMPLE_RATE)) format.getInteger(MediaFormat.KEY_SAMPLE_RATE) else 48_000
            val outputSamples = FloatArray(outputRate * MAX_SECONDS)
            val info = MediaCodec.BufferInfo()
            var inputEnded = false
            var outputEnded = false
            var written = 0
            var sampleRate = outputRate
            var channels = if (format.containsKey(MediaFormat.KEY_CHANNEL_COUNT)) format.getInteger(MediaFormat.KEY_CHANNEL_COUNT) else 2
            var pcmEncoding = AudioFormat.ENCODING_PCM_16BIT

            while (!outputEnded && written < outputSamples.size) {
                if (!inputEnded) {
                    val inputIndex = codec.dequeueInputBuffer(10_000)
                    if (inputIndex >= 0) {
                        val input = codec.getInputBuffer(inputIndex) ?: continue
                        val size = extractor.readSampleData(input, 0)
                        if (size < 0) {
                            codec.queueInputBuffer(inputIndex, 0, 0, 0L, MediaCodec.BUFFER_FLAG_END_OF_STREAM)
                            inputEnded = true
                        } else {
                            codec.queueInputBuffer(inputIndex, 0, size, extractor.sampleTime, 0)
                            extractor.advance()
                        }
                    }
                }

                when (val outputIndex = codec.dequeueOutputBuffer(info, 10_000)) {
                    MediaCodec.INFO_OUTPUT_FORMAT_CHANGED -> {
                        val out = codec.outputFormat
                        sampleRate = out.getInteger(MediaFormat.KEY_SAMPLE_RATE)
                        channels = max(1, out.getInteger(MediaFormat.KEY_CHANNEL_COUNT))
                        if (out.containsKey(MediaFormat.KEY_PCM_ENCODING)) pcmEncoding = out.getInteger(MediaFormat.KEY_PCM_ENCODING)
                    }
                    MediaCodec.INFO_TRY_AGAIN_LATER -> Unit
                    else -> if (outputIndex >= 0) {
                        if (info.size > 0) {
                            val buffer = codec.getOutputBuffer(outputIndex)?.duplicate()?.order(ByteOrder.LITTLE_ENDIAN)
                            if (buffer != null) {
                                buffer.position(info.offset)
                                buffer.limit(info.offset + info.size)
                                written = appendMono(buffer, channels, pcmEncoding, outputSamples, written)
                            }
                        }
                        outputEnded = info.flags and MediaCodec.BUFFER_FLAG_END_OF_STREAM != 0
                        codec.releaseOutputBuffer(outputIndex, false)
                    }
                }
            }
            if (written < FFT_SIZE) return null
            return outputSamples.copyOf(written) to sampleRate
        } catch (_: Exception) {
            return null
        } finally {
            runCatching { codec?.stop() }
            runCatching { codec?.release() }
            runCatching { extractor.release() }
        }
    }

    private fun appendMono(
        buffer: java.nio.ByteBuffer,
        channels: Int,
        encoding: Int,
        destination: FloatArray,
        written: Int,
    ): Int {
        var position = written
        val channelCount = max(1, channels)
        if (encoding == AudioFormat.ENCODING_PCM_FLOAT) {
            val frames = buffer.remaining() / (4 * channelCount)
            repeat(min(frames, destination.size - position)) {
                var sum = 0f
                repeat(channelCount) { sum += buffer.float }
                destination[position++] = (sum / channelCount).coerceIn(-1f, 1f)
            }
        } else {
            val frames = buffer.remaining() / (2 * channelCount)
            repeat(min(frames, destination.size - position)) {
                var sum = 0f
                repeat(channelCount) { sum += buffer.short.toFloat() / Short.MAX_VALUE }
                destination[position++] = (sum / channelCount).coerceIn(-1f, 1f)
            }
        }
        return position
    }

    internal fun extractLogBands(samples: FloatArray, sampleRate: Int): FloatArray? {
        if (samples.size < FFT_SIZE || sampleRate <= 0) return null
        val accumulated = DoubleArray(FEATURE_COUNT)
        val bandCounts = IntArray(FEATURE_COUNT)
        val real = DoubleArray(FFT_SIZE)
        val imaginary = DoubleArray(FFT_SIZE)
        val nyquist = sampleRate / 2.0
        val low = 28.0
        val high = min(18_000.0, nyquist)
        if (high <= low) return null
        var frames = 0
        var start = 0
        while (start + FFT_SIZE <= samples.size) {
            for (i in 0 until FFT_SIZE) {
                val window = 0.5 - 0.5 * cos(2.0 * PI * i / (FFT_SIZE - 1))
                real[i] = samples[start + i] * window
                imaginary[i] = 0.0
            }
            fft(real, imaginary)
            for (bin in 1 until FFT_SIZE / 2) {
                val frequency = bin * sampleRate.toDouble() / FFT_SIZE
                if (frequency < low || frequency > high) continue
                val band = (ln(frequency / low) / ln(high / low) * FEATURE_COUNT).toInt().coerceIn(0, FEATURE_COUNT - 1)
                val power = real[bin] * real[bin] + imaginary[bin] * imaginary[bin]
                accumulated[band] += power
                bandCounts[band]++
            }
            frames++
            start += HOP_SIZE
        }
        if (frames == 0) return null
        val logarithmic = DoubleArray(FEATURE_COUNT) { index ->
            val mean = if (bandCounts[index] == 0) 0.0 else accumulated[index] / bandCounts[index] / frames
            ln(1.0 + mean)
        }
        val peak = logarithmic.maxOrNull()?.takeIf { it > 0.0 } ?: return null
        return FloatArray(FEATURE_COUNT) { (logarithmic[it] / peak).toFloat().coerceIn(0f, 1f) }
    }

    private fun fft(real: DoubleArray, imaginary: DoubleArray) {
        val n = real.size
        var j = 0
        for (i in 1 until n) {
            var bit = n shr 1
            while (j and bit != 0) { j = j xor bit; bit = bit shr 1 }
            j = j xor bit
            if (i < j) {
                val realValue = real[i]; real[i] = real[j]; real[j] = realValue
                val imaginaryValue = imaginary[i]; imaginary[i] = imaginary[j]; imaginary[j] = imaginaryValue
            }
        }
        var length = 2
        while (length <= n) {
            val angle = -2.0 * PI / length
            val rootReal = cos(angle)
            val rootImaginary = sin(angle)
            for (offset in 0 until n step length) {
                var factorReal = 1.0
                var factorImaginary = 0.0
                for (index in 0 until length / 2) {
                    val even = offset + index
                    val odd = even + length / 2
                    val oddReal = real[odd] * factorReal - imaginary[odd] * factorImaginary
                    val oddImaginary = real[odd] * factorImaginary + imaginary[odd] * factorReal
                    real[odd] = real[even] - oddReal
                    imaginary[odd] = imaginary[even] - oddImaginary
                    real[even] += oddReal
                    imaginary[even] += oddImaginary
                    val nextReal = factorReal * rootReal - factorImaginary * rootImaginary
                    factorImaginary = factorReal * rootImaginary + factorImaginary * rootReal
                    factorReal = nextReal
                }
            }
            length = length shl 1
        }
    }
}
