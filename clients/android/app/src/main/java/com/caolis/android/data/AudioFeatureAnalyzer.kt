package com.caolis.android.data

import android.content.Context
import android.media.AudioFormat
import android.media.MediaCodec
import android.media.MediaExtractor
import android.media.MediaFormat
import android.net.Uri
import android.os.SystemClock
import com.caolis.core.Core
import com.caolis.android.playback.ZaycevStream
import kotlinx.coroutines.currentCoroutineContext
import kotlinx.coroutines.isActive
import java.nio.ByteBuffer
import java.nio.ByteOrder
import kotlin.math.max
import kotlin.math.min

object AudioFeatureAnalyzer {
    const val FEATURE_COUNT = 128
    private const val FFT_SIZE = 2048
    // Keep analysis short so decoding and FFT do not compete with playback.
    private const val MAX_SECONDS = 8
    private const val MAX_DECODE_MILLIS = 20_000L

    // Called on the service's dedicated background thread.
    internal suspend fun analyze(context: Context, mediaUri: String): List<Float>? {
        val jobContext = currentCoroutineContext()
        val samples = decode(context, mediaUri) { jobContext.isActive } ?: return null
        return extractLogBands(samples.first, samples.second)?.toList()
    }

    private fun decode(context: Context, mediaUri: String, isActive: () -> Boolean): Pair<FloatArray, Int>? {
        val deadline = SystemClock.elapsedRealtime() + MAX_DECODE_MILLIS
        val extractor = MediaExtractor()
        var codec: MediaCodec? = null
        try {
            val uri = ZaycevStream.resolve(Uri.parse(mediaUri))
            if (uri.scheme == "content" || uri.scheme == "file" || uri.scheme == null) {
                extractor.setDataSource(context, uri, null)
            } else {
                extractor.setDataSource(uri.toString())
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
            if (outputRate !in 8_000..384_000) return null
            val outputSamples = FloatArray(outputRate * MAX_SECONDS)
            val info = MediaCodec.BufferInfo()
            var inputEnded = false
            var outputEnded = false
            var written = 0
            var sampleRate = outputRate
            var channels = if (format.containsKey(MediaFormat.KEY_CHANNEL_COUNT)) format.getInteger(MediaFormat.KEY_CHANNEL_COUNT) else 2
            var pcmEncoding = AudioFormat.ENCODING_PCM_16BIT

            while (!outputEnded && written < outputSamples.size && SystemClock.elapsedRealtime() < deadline && isActive() && !Thread.currentThread().isInterrupted) {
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
        val pcm = ByteBuffer.allocate(samples.size * Float.SIZE_BYTES).order(ByteOrder.LITTLE_ENDIAN)
        samples.forEach(pcm::putFloat)
        val features = Core.analyzePCM(pcm.array(), sampleRate.toLong()) ?: return null
        if (features.size != FEATURE_COUNT * Float.SIZE_BYTES) return null
        val decoded = ByteBuffer.wrap(features).order(ByteOrder.LITTLE_ENDIAN)
        return FloatArray(FEATURE_COUNT) { decoded.float.coerceIn(0f, 1f) }
    }
}
