package com.caolis.android.playback

import android.content.Context
import android.content.SharedPreferences
import android.media.AudioDeviceInfo
import android.media.AudioDeviceCallback
import android.media.AudioManager
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.os.Process
import android.os.SystemClock
import androidx.media3.common.Timeline
import androidx.media3.common.AudioAttributes
import androidx.media3.common.C
import androidx.media3.common.MediaItem
import androidx.media3.common.Player
import androidx.media3.common.audio.AudioProcessor
import androidx.media3.common.audio.BaseAudioProcessor
import androidx.media3.common.util.UnstableApi
import androidx.media3.exoplayer.DefaultRenderersFactory
import androidx.media3.exoplayer.ExoPlayer
import androidx.media3.exoplayer.source.DefaultMediaSourceFactory
import androidx.media3.exoplayer.audio.AudioSink
import androidx.media3.exoplayer.audio.DefaultAudioSink
import androidx.media3.session.MediaSession
import androidx.media3.session.MediaSessionService
import androidx.media3.session.DefaultMediaNotificationProvider
import androidx.media3.session.CommandButton
import androidx.media3.session.SessionCommand
import androidx.media3.session.SessionError
import androidx.media3.session.SessionResult
import com.google.common.util.concurrent.Futures
import com.google.common.util.concurrent.ListenableFuture
import com.caolis.android.data.SettingsStore
import com.caolis.android.data.TrackCredit
import com.caolis.android.data.AppLogger
import com.caolis.android.data.AudioFeatureAnalyzer
import com.caolis.android.data.FeatureLearningQueue
import com.caolis.android.data.TrackFeatureStore
import com.caolis.android.data.RecommendationEngine
import com.caolis.android.data.EarlySkipSession
import com.caolis.android.data.EarlySkipStore
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.cancel
import kotlinx.coroutines.asCoroutineDispatcher
import java.util.concurrent.Executors
import kotlinx.coroutines.ensureActive
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.Job
import kotlinx.coroutines.launch
import kotlin.coroutines.coroutineContext

@androidx.annotation.OptIn(UnstableApi::class)
class PlaybackService : MediaSessionService() {
    private var mediaSession: MediaSession? = null
    private lateinit var audioSink: DefaultAudioSink
    private lateinit var audioManager: AudioManager
    private var automaticDeviceId: Int? = null
    private val deviceCallback = object : AudioDeviceCallback() {
        override fun onAudioDevicesAdded(addedDevices: Array<out AudioDeviceInfo>) {
            routePreferredOutput(addedDevices.toList())
        }
        override fun onAudioDevicesRemoved(removedDevices: Array<out AudioDeviceInfo>) {
            routePreferredOutput()
        }
    }
    private var countedMediaId: String? = null
    private val listeningSession = EarlySkipSession()
    private var listeningItem: MediaItem? = null
    private var listeningDuration = 0.0
    private var automaticSkipFrom: String? = null
    private fun recordEarlySkip() {
        val item = listeningItem ?: return
        val weight = listeningSession.takeSkip(item.mediaId, listeningDuration, SystemClock.elapsedRealtime())
        if (weight > 0) EarlySkipStore(this).record(WaveQueueMix.track(item, emptySet()), weight)
    }
    private val waveScope = CoroutineScope(SupervisorJob() + Dispatchers.Default)
    private var waveJob: Job? = null
    private var waveReordering = false
    private var waveArtists: List<String> = emptyList()
    private val refreshWave = Runnable { reorderWave() }

    private fun scheduleWave() {
        handler.removeCallbacks(refreshWave)
        handler.postDelayed(refreshWave, 150L)
    }

    // Move only future items. The playing item and its decoder stay untouched.
    private fun reorderWave() {
        val player = mediaSession?.player ?: return
        val current = player.currentMediaItem ?: return
        if (current.mediaMetadata.extras?.getBoolean("wave") != true) {
            if (waveArtists.isNotEmpty()) {
                waveArtists = emptyList()
                sessionStore.saveWaveArtists(waveArtists)
            }
            return
        }
        if (player.shuffleModeEnabled) return
        val track = WaveQueueMix.track(current, emptySet())
        val store = SettingsStore(applicationContext)
        val nextArtists = if (waveArtists.isEmpty()) {
            val plays = store.artistPlays().toMutableMap()
            store.listeningCounts(emptyList()).artists.forEach { (name, count) -> plays[name] = (plays[name] ?: 0) + count }
            RecommendationEngine.discoverySeeds(emptyList(), plays, track)
        } else RecommendationEngine.advanceWaveArtists(waveArtists, track)
        if (nextArtists != waveArtists) {
            waveArtists = nextArtists
            sessionStore.saveWaveArtists(waveArtists)
        }
        val artists = waveArtists
        val start = player.currentMediaItemIndex + 1
        val end = minOf(player.mediaItemCount, start + 128)
        if (start >= end) return
        val items = (start until end).map(player::getMediaItemAt)
        val original = items.map(MediaItem::mediaId)
        waveJob?.cancel()
        waveJob = waveScope.launch {
            val order = try {
                WaveQueueMix.order(current, items, SettingsStore(applicationContext), artists)
            } catch (error: Exception) {
                if (error is kotlinx.coroutines.CancellationException) throw error
                AppLogger.write(applicationContext, "WARN", "wave ordering failed", error)
                return@launch
            }
            coroutineContext.ensureActive()
            handler.post {
                val active = mediaSession?.player ?: return@post
                if (active.currentMediaItem?.mediaId != current.mediaId || active.currentMediaItemIndex + 1 != start ||
                    active.mediaItemCount < end || (start until end).map { active.getMediaItemAt(it).mediaId } != original) return@post
                val desired = order.distinct()
                if (desired == original) return@post
                waveReordering = true
                try {
                    // Ranking may exclude disliked tracks and sampled artist
                    // dislikes. Remove those future items from the queue.
                    val allowed = desired.toSet()
                    for (index in end - 1 downTo start) {
                        if (active.getMediaItemAt(index).mediaId !in allowed) active.removeMediaItem(index)
                    }
                    val remainingEnd = start + desired.size
                    for ((offset, id) in desired.withIndex()) {
                        val target = start + offset
                        val from = (target until remainingEnd).firstOrNull { active.getMediaItemAt(it).mediaId == id } ?: continue
                        if (from != target) active.moveMediaItem(from, target)
                    }
                } finally {
                    waveReordering = false
                    sessionStore.save(active, true)
                }
            }
        }
    }
    private val featureDispatcher = Executors.newSingleThreadExecutor { task ->
        Thread({
            runCatching { Process.setThreadPriority(Process.THREAD_PRIORITY_BACKGROUND) }
            task.run()
        }, "Caolis-feature-analysis")
    }.asCoroutineDispatcher()
    private val featureScope = CoroutineScope(SupervisorJob() + featureDispatcher)
    private val featureStore by lazy { TrackFeatureStore(applicationContext) }
    private lateinit var featureQueue: FeatureLearningQueue
    private lateinit var sessionStore: PlaybackSessionStore
    private lateinit var prefetch: AudioPrefetch
    private var lastSessionSave = 0L
    private val fade = FadeAudioProcessor()
    private val handler = Handler(Looper.getMainLooper())
    private val updateFade = object : Runnable {
        override fun run() {
            val player = mediaSession?.player ?: return
            PlaybackDiagnostics.updateBuffer(player.totalBufferedDuration)
            fade.targetGain = FadeEnvelope.gain(player.currentPosition, player.duration)
            if (!player.isPlaying) return
            if (SystemClock.elapsedRealtime() - lastSessionSave >= 4000L) {
                sessionStore.save(player, false)
                lastSessionSave = SystemClock.elapsedRealtime()
            }
            handler.postDelayed(this, 25L)
        }
    }
    private val preferencesListener = SharedPreferences.OnSharedPreferenceChangeListener { _, key ->
        if (key == SettingsStore.KEY_ARTIST_RATINGS) scheduleWave()
        if (key == SettingsStore.KEY_LIKED) {
            mediaSession?.let(::refreshButtons)
            scheduleWave()
        }
        if (key == SettingsStore.KEY_DISLIKED) {
            val player = mediaSession?.player
            if (player != null) {
                val disliked = SettingsStore(this).dislikedTracks().mapTo(mutableSetOf()) { it.id }
                for (index in player.mediaItemCount - 1 downTo 0) {
                    if (player.getMediaItemAt(index).mediaId in disliked) player.removeMediaItem(index)
                }
                scheduleWave()
            }
        }
    }

    override fun onCreate() {
        super.onCreate()
        featureQueue = FeatureLearningQueue(
            featureScope,
            onError = { AppLogger.write(applicationContext, "WARN", "audio feature analysis failed", it) },
            onClosed = { featureStore.close() },
        ) { request ->
            val cached = featureStore.get(request.trackId)
            val features = cached.ifEmpty { AudioFeatureAnalyzer.analyze(applicationContext, request.mediaUri).orEmpty() }
            coroutineContext.ensureActive()
            if (features.isNotEmpty()) {
                if (cached.isEmpty()) featureStore.put(request.trackId, features)
                SettingsStore(applicationContext).recordAudioFeatures(request.trackId, features)
            }
        }
        setMediaNotificationProvider(
            DefaultMediaNotificationProvider.Builder(this).build().apply {
                setSmallIcon(com.caolis.android.R.drawable.ic_notification)
            },
        )
        audioManager = getSystemService(AUDIO_SERVICE) as AudioManager
        audioSink = DefaultAudioSink.Builder(this)
            .setAudioProcessors(arrayOf(fade, WaveformAudioProcessor()))
            .build()
        audioManager.registerAudioDeviceCallback(deviceCallback, handler)
        routePreferredOutput()
        val renderers = RoutableRenderersFactory(this, audioSink)
        val player = ExoPlayer.Builder(this, renderers)
            .setMediaSourceFactory(DefaultMediaSourceFactory(AudioCache.factory(this)))
            .setHandleAudioBecomingNoisy(true)
            .build()
        sessionStore = PlaybackSessionStore(this)
        waveArtists = sessionStore.loadWaveArtists()
        sessionStore.restore(player)
        prefetch = AudioPrefetch(this)
        player.setAudioAttributes(
            AudioAttributes.Builder()
                .setUsage(C.USAGE_MEDIA)
                .setContentType(C.AUDIO_CONTENT_TYPE_MUSIC)
                .build(),
            true,
        )
        player.addListener(object : Player.Listener {
            override fun onTimelineChanged(timeline: Timeline, reason: Int) {
                if (!waveReordering && reason == Player.TIMELINE_CHANGE_REASON_PLAYLIST_CHANGED) scheduleWave()
                if (!waveReordering) sessionStore.save(player, true)
            }
            override fun onEvents(player: Player, events: Player.Events) {
                prefetch.update(player)
            }

            override fun onPositionDiscontinuity(oldPosition: Player.PositionInfo, newPosition: Player.PositionInfo, reason: Int) {
                if (reason == Player.DISCONTINUITY_REASON_SEEK &&
                    oldPosition.mediaItem?.mediaId == newPosition.mediaItem?.mediaId &&
                    listeningDuration > 0 && newPosition.positionMs >= listeningDuration * 900 &&
                    newPosition.positionMs - oldPosition.positionMs >= 10_000) {
                    recordEarlySkip()
                }
                sessionStore.save(player, false)
            }

            override fun onRepeatModeChanged(repeatMode: Int) { sessionStore.save(player, false) }
            override fun onShuffleModeEnabledChanged(shuffleModeEnabled: Boolean) { sessionStore.save(player, false) }
            private fun countCurrent() {
                val item = player.currentMediaItem ?: return
                val id = item.mediaId.takeIf(String::isNotBlank) ?: return
                if (id != countedMediaId) {
                    val metadata = item.mediaMetadata
                    SettingsStore(this@PlaybackService).addPlay(
                        id, TrackCredit(metadata.artist?.toString().orEmpty(), metadata.extras?.getString("genre").orEmpty(),
                            metadata.extras?.getString("language").orEmpty()),
                    )
                    countedMediaId = id
                    if (metadata.extras?.getBoolean("preview") != true) {
                        val uri = item.localConfiguration?.uri?.toString() ?: metadata.extras?.getString("mediaUri").orEmpty()
                        featureQueue.submit(id, uri)
                    }
                }
            }

            override fun onMediaItemTransition(mediaItem: MediaItem?, reason: Int) {
                if (!waveReordering && listeningItem?.mediaId != automaticSkipFrom &&
                    listeningItem?.mediaId != mediaItem?.mediaId &&
                    (reason == Player.MEDIA_ITEM_TRANSITION_REASON_SEEK ||
                        reason == Player.MEDIA_ITEM_TRANSITION_REASON_PLAYLIST_CHANGED)) {
                    recordEarlySkip()
                }
                listeningItem = mediaItem
                automaticSkipFrom = null
                listeningDuration = (mediaItem?.mediaMetadata?.extras?.getInt("durationSeconds") ?: 0).toDouble()
                listeningSession.start(mediaItem?.mediaId.orEmpty(), player.isPlaying, SystemClock.elapsedRealtime())
                scheduleWave()
                PlaybackDiagnostics.newItem(SystemClock.elapsedRealtime())
                sessionStore.save(player, false)
                fade.targetGain = 0f
                countedMediaId = null
                if (player.isPlaying) countCurrent()
                mediaSession?.let(::refreshButtons)
            }

            override fun onIsPlayingChanged(isPlaying: Boolean) {
                listeningSession.setPlaying(isPlaying, SystemClock.elapsedRealtime())
                handler.removeCallbacks(updateFade)
                if (isPlaying) {
                    countCurrent()
                    handler.post(updateFade)
                } else {
                    sessionStore.save(player, false)
                }
            }

            override fun onPlaybackStateChanged(playbackState: Int) {
                PlaybackDiagnostics.state(playbackState == Player.STATE_READY, playbackState == Player.STATE_BUFFERING,
                    player.playWhenReady, SystemClock.elapsedRealtime())
                if (playbackState != Player.STATE_READY) return
                if (player.currentMediaItem?.mediaId == listeningItem?.mediaId && player.duration > 0) {
                    listeningDuration = player.duration / 1000.0
                }
                if (player.duration in 1 until 35_000L) {
                    if (player.hasNextMediaItem()) {
                        automaticSkipFrom = player.currentMediaItem?.mediaId
                        player.seekToNextMediaItem()
                    } else player.pause()
                }
            }
        })
        mediaSession = MediaSession.Builder(this, player)
            .setCallback(AudioRouteSessionCallback(audioManager, audioSink))
            .build()
        getSharedPreferences("caolis", MODE_PRIVATE).registerOnSharedPreferenceChangeListener(preferencesListener)
    }

    override fun onGetSession(controllerInfo: MediaSession.ControllerInfo): MediaSession? = mediaSession

    override fun onDestroy() {
        handler.removeCallbacks(refreshWave)
        waveScope.cancel()
        prefetch.close()
        featureQueue.close()
        featureScope.cancel()
        featureDispatcher.close()
        mediaSession?.player?.let { sessionStore.save(it, true) }
        audioManager.unregisterAudioDeviceCallback(deviceCallback)
        handler.removeCallbacks(updateFade)
        getSharedPreferences("caolis", MODE_PRIVATE).unregisterOnSharedPreferenceChangeListener(preferencesListener)
        mediaSession?.run {
            player.release()
            release()
        }
        mediaSession = null
        super.onDestroy()
    }

    private fun routePreferredOutput(added: List<AudioDeviceInfo> = emptyList()) {
        val devices = audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS).toList()
        val preferred = SettingsStore(this).audioOutputKey
        val device = when {
            preferred == AudioRoutePolicy.SYSTEM -> null
            preferred.isNotBlank() -> devices.firstOrNull { audioDeviceKey(it) == preferred }
            else -> AudioRoutePolicy.choose(devices, added, automaticDeviceId)
        }
        automaticDeviceId = if (preferred.isBlank()) device?.id else null
        audioSink.setPreferredDevice(device)
    }

    private fun refreshButtons(session: MediaSession) {
        val id = session.player.currentMediaItem?.mediaId
        if (id.isNullOrBlank()) {
            session.setMediaButtonPreferences(emptyList())
            return
        }
        val settings = SettingsStore(this)
        val liked = id in settings.likedIds()
        val label = if (settings.language == "ru") {
            if (liked) "Убрать из понравившихся" else "Нравится"
        } else if (liked) "Remove from liked" else "Like"
        val button = CommandButton.Builder(if (liked) CommandButton.ICON_HEART_FILLED else CommandButton.ICON_HEART_UNFILLED)
            .setDisplayName(label)
            .setSessionCommand(TOGGLE_LIKE)
            .setSlots(CommandButton.SLOT_OVERFLOW)
            .build()
        session.setMediaButtonPreferences(listOf(button))
    }

    private inner class AudioRouteSessionCallback(
        private val audioManager: AudioManager,
        private val sink: DefaultAudioSink,
    ) : MediaSession.Callback {
        override fun onConnectAsync(
            session: MediaSession,
            controller: MediaSession.ControllerInfo,
        ): ListenableFuture<MediaSession.ConnectionResult> {
            // Only the app and controllers trusted by Android may change playback
            // or invoke the custom preference commands.
            if (controller.packageName != packageName && !controller.isTrusted) {
                return Futures.immediateFuture(MediaSession.ConnectionResult.reject())
            }
            val commands = MediaSession.ConnectionResult.DEFAULT_SESSION_COMMANDS.buildUpon()
                .add(SELECT_AUDIO_OUTPUT)
                .add(TOGGLE_LIKE)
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
            if (customCommand.customAction == TOGGLE_LIKE.customAction) {
                val id = session.player.currentMediaItem?.mediaId?.takeIf(String::isNotBlank)
                    ?: return Futures.immediateFuture(SessionResult(SessionError.ERROR_BAD_VALUE))
                val settings = SettingsStore(this@PlaybackService)
                val metadata = session.player.currentMediaItem?.mediaMetadata
                settings.setLiked(id, id !in settings.likedIds(), TrackCredit(
                    metadata?.artist?.toString().orEmpty(), metadata?.extras?.getString("genre").orEmpty(),
                    metadata?.extras?.getString("language").orEmpty(),
                ))
                refreshButtons(session)
                return Futures.immediateFuture(SessionResult(SessionResult.RESULT_SUCCESS))
            }
            if (customCommand.customAction != SELECT_AUDIO_OUTPUT.customAction) {
                return Futures.immediateFuture(SessionResult(SessionError.ERROR_NOT_SUPPORTED))
            }
            val id = args.getInt(EXTRA_AUDIO_DEVICE_ID, DEFAULT_AUDIO_DEVICE_ID)
            if (id == AUTO_AUDIO_DEVICE_ID) {
                routePreferredOutput()
                return Futures.immediateFuture(SessionResult(SessionResult.RESULT_SUCCESS))
            }
            val device = if (id == DEFAULT_AUDIO_DEVICE_ID) null else {
                audioManager.getDevices(AudioManager.GET_DEVICES_OUTPUTS).firstOrNull { it.id == id }
            }
            if (id != DEFAULT_AUDIO_DEVICE_ID && device == null) {
                return Futures.immediateFuture(SessionResult(SessionError.ERROR_BAD_VALUE))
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
        const val AUTO_AUDIO_DEVICE_ID = -2
        val SELECT_AUDIO_OUTPUT = SessionCommand(SELECT_AUDIO_OUTPUT_ACTION, Bundle.EMPTY)
        val TOGGLE_LIKE = SessionCommand("com.caolis.action.TOGGLE_LIKE", Bundle.EMPTY)

        fun audioDeviceKey(device: AudioDeviceInfo): String = "${device.type}:${device.productName}"
    }
}

/** Observes the same PCM buffers sent to AudioTrack; playback bytes are copied through unchanged. */
@androidx.annotation.OptIn(UnstableApi::class)
internal class WaveformAudioProcessor : BaseAudioProcessor() {
    private var lastPublishedNs = 0L
    private val peaks = FloatArray(PlaybackWaveform.BAR_COUNT)
    private var bar = 0
    private var framesInBar = 0
    override fun onConfigure(inputAudioFormat: AudioProcessor.AudioFormat): AudioProcessor.AudioFormat =
        if (inputAudioFormat.encoding == C.ENCODING_PCM_16BIT || inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) {
            inputAudioFormat
        } else {
            AudioProcessor.AudioFormat.NOT_SET
        }

    override fun queueInput(inputBuffer: java.nio.ByteBuffer) {
        if (!inputBuffer.hasRemaining()) return
        val now = System.nanoTime()
        val source = inputBuffer.order(java.nio.ByteOrder.LITTLE_ENDIAN)
        val channels = inputAudioFormat.channelCount.coerceAtLeast(1)
        val bytesPerSample = if (inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) 4 else 2
        val frames = source.remaining() / (bytesPerSample * channels)
        val framesPerBar = (inputAudioFormat.sampleRate / 200).coerceAtLeast(4)
        val offset = source.position()
        for (frame in 0 until frames step 4) {
            var peak = 0f
            for (channel in 0 until channels) {
                val at = offset + (frame * channels + channel) * bytesPerSample
                val value = if (inputAudioFormat.encoding == C.ENCODING_PCM_FLOAT) source.getFloat(at) else source.getShort(at).toFloat() / 32768f
                peak = maxOf(peak, kotlin.math.abs(value))
            }
            peaks[bar] = maxOf(peaks[bar], peak)
            framesInBar += 4
            if (framesInBar >= framesPerBar) {
                framesInBar -= framesPerBar
                bar = (bar + 1) % peaks.size
                peaks[bar] = 0f
            }
        }
        if (now - lastPublishedNs >= 16_000_000L) {
            val ordered = FloatArray(peaks.size) { peaks[(bar + 1 + it) % peaks.size] }
            PlaybackWaveform.publish(ordered)
            lastPublishedNs = now
        }
        val output = replaceOutputBuffer(inputBuffer.remaining())
        output.put(inputBuffer)
        output.flip()
    }

    override fun onFlush() {
        peaks.fill(0f); bar = 0; framesInBar = 0; lastPublishedNs = 0
        PlaybackWaveform.clear()
    }
}

internal object PlaybackWaveform {
    const val BAR_COUNT = 48
    @Volatile private var values = FloatArray(BAR_COUNT)
    fun publish(next: FloatArray) { values = next }
    // Published arrays are immutable after publication.
    fun snapshot(): FloatArray = values
    fun clear() { values = FloatArray(BAR_COUNT) }
}
