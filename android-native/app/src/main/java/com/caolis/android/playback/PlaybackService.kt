package com.caolis.android.playback

import android.content.Context
import android.media.AudioDeviceInfo
import android.media.AudioManager
import android.os.Bundle
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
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
        audioSink = DefaultAudioSink.Builder(this).build()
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
