package com.caolis.android.playback

import android.content.Context
import android.media.AudioDeviceInfo
import android.media.AudioManager
import android.os.Bundle
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.audio.AudioProcessor
import androidx.media3.common.audio.BaseAudioProcessor
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.DefaultRenderersFactory
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.audio.AudioSink
import androidx.media3.exoplayer.audio.DefaultAudioSink
import androidx.media3.session.MediaSession
import androidx.media3.session.MediaSessionService
import androidx.media3.session.SessionCommand
import androidx.media3.session.SessionResult
import com.google.common.util.concurrent.Futures
import com.google.common.util.concurrent.ListenableFuture

@OptIn(UnstableApi::class)
class PlaybackService : MediaSessionService() {
    private var mediaSession: MediaSession? = null
    private lateinit var audioSink: DefaultAudioSink
    private lateinit var audioManager: AudioManager

    override fun onCreate() {
        super.onCreate()
        audioManager = getSystemService(AUDIO_SERVICE) as AudioManager
        audioSink = DefaultAudioSink.Builder(this)
            .setAudioProcessors(arrayOf(WaveformAudioProcessor()))
            .build()
        val renderers = RoutableRenderersFactory(this, audioSink)
        val player = ExoPlayer.Builder(this, renderers)
            .setHandleAudioBecomingNoisy(true)
            .build()
        player.setAudioAttributes(
            AudioAttributes.Builder()
                .setUsage(C.USAGE_MEDIA)
                .setContentType(C.AUDIO_CONTENT_TYPE_MUSIC)
                .build(),
            true,
        )
        mediaSession = MediaSession.Builder(this, player)
            .setCallback(AudioRouteSessionCallback(audioManager, audioSink))
            .build()
    }

    override fun onGetSession(controllerInfo: MediaSession.ControllerInfo): MediaSession? = mediaSession

    override fun onDestroy() {
        mediaSession?.run {
            player.release()
            release()
        }
        mediaSession = null
        super.onDestroy()
    }

    private class AudioRouteSessionCallback(
        private val audioManager: AudioManager,
        private val sink: DefaultAudioSink,
    ) : MediaSession.Callback {
        override fun onConnectAsync(
            session: MediaSession,
            controller: MediaSession.ControllerInfo,
        ): ListenableFuture<MediaSession.ConnectionResult> {
            val commands = MediaSession.ConnectionResult.DEFAULT_SESSION_COMMANDS.buildUpon()
                .add(SELECT_AUDIO_OUTPUT)
                .build()
            return Futures.immediateFuture(
                MediaSession.ConnectionResult.AcceptedResultBuilder(session, controller)
                    .setAvailableSessionCommands(commands)
                    .build(),
            )
        }

        override fun onCustomCommand(
            session: MediaSession,
            controller: MediaSession.ControllerInfo,
            customCommand: SessionCommand,
            args: Bundle,
        ): ListenableFuture<SessionResult> {
            if (customCommand.customAction != SELECT_AUDIO_OUTPUT.customAction) {
                return Futures.immediateFuture(SessionResult(SessionResult.RESULT_ERROR_NOT_SUPPORTED))
            }
            val id = args.getInt(EXTRA_AUDIO_DEVICE_ID, DEFAULT_AUDIO_DEVICE_ID)
            val device = if (id == DEFAULT_AUDIO_DEVICE_ID) null else {
                audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS).firstOrNull { it.id == id }
            }
            if (id != DEFAULT_AUDIO_DEVICE_ID && device == null) {
                return Futures.immediateFuture(SessionResult(SessionResult.RESULT_ERROR_BAD_VALUE))
            }
            sink.setPreferredDevice(device)
            return Futures.immediateFuture(SessionResult(SessionResult.RESULT_SUCCESS))
        }
    }

    private class RoutableRenderersFactory(context: Context, private val sink: DefaultAudioSink) : DefaultRenderersFactory(context) {
        override fun buildAudioSink(
            context: Context,
            enableFloatOutput: Boolean,
            enableAudioOutputPlaybackParams: Boolean,
        ): AudioSink = sink
    }

    companion object {
        const val SELECT_AUDIO_OUTPUT_ACTION = "com.caolis.action.SELECT_AUDIO_OUTPUT"
        const val EXTRA_AUDIO_DEVICE_ID = "audioDeviceId"
        const val DEFAULT_AUDIO_DEVICE_ID = -1
        val SELECT_AUDIO_OUTPUT = SessionCommand(SELECT_AUDIO_OUTPUT_ACTION, Bundle.EMPTY)

        fun audioDeviceKey(device: AudioDeviceInfo): String = "${device.type}:${device.productName}"
    }
}

/** Observes the same PCM buffers sent to AudioTrack; playback bytes are copied through unchanged. */
@OptIn(UnstableApi::class)
internal class WaveformAudioProcessor : BaseAudioProcessor() {
    override fun onConfigure(inputAudioFormat: AudioProcessor.AudioFormat): AudioProcessor.AudioFormat =
        if (inputAudioFormat.encoding == C.ENCODING_PCM_16BIT || inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) {
            inputAudioFormat
        } else {
            AudioProcessor.AudioFormat.NOT_SET
        }

    override fun queueInput(inputBuffer: java.nio.ByteBuffer) {
        if (!inputBuffer.hasRemaining()) return
        val source = inputBuffer.duplicate().order(java.nio.ByteOrder.nativeOrder())
        val channels = inputAudioFormat.channelCount.coerceAtLeast(1)
        val bytesPerSample = if (inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) 4 else 2
        val samples = source.remaining() / (bytesPerSample * channels)
        if (samples > 0) {
            val bars = FloatArray(PlaybackWaveform.BAR_COUNT)
            for (bar in bars.indices) {
                val start = bar * samples / bars.size
                val end = ((bar + 1) * samples / bars.size).coerceAtLeast(start + 1).coerceAtMost(samples)
                var peak = 0f
                for (frame in start until end) {
                    var sum = 0f
                    repeat(channels) {
                        val value = if (inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) source.float else source.short.toFloat() / Short.MAX_VALUE
                        sum += kotlin.math.abs(value)
                    }
                    peak = maxOf(peak, sum / channels)
                }
                bars[bar] = peak
            }
            PlaybackWaveform.publish(bars)
        }
        val output = replaceOutputBuffer(inputBuffer.remaining())
        output.put(inputBuffer)
        output.flip()
    }
}

internal object PlaybackWaveform {
    const val BAR_COUNT = 48
    @Volatile private var values = FloatArray(BAR_COUNT)
    fun publish(next: FloatArray) { values = next }
    fun snapshot(): FloatArray = values.copyOf()
    fun clear() { values = FloatArray(BAR_COUNT) }
}
